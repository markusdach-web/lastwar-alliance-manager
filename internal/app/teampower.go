// teampower.go - combat power per team (T1–T4): reading it from a roster CSV, storing it
// change-only, loading each member's latest figures, and each team's type.

package app

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

const teamCount = 4

var teamHeaderPattern = regexp.MustCompile(`^(?:kk|team|squad|power)?\s*t?([1-4])$`)

// teamFromHeader returns the team a CSV column holds ("KK T1", "T2", "Team 3"), or 0.
func teamFromHeader(header string) int {
	h := strings.ToLower(strings.TrimSpace(header))
	m := teamHeaderPattern.FindStringSubmatch(h)
	if m == nil || h == m[1] { // a bare digit names no team
		return 0
	}
	return int(m[1][0] - '0')
}

var (
	plainDecimal  = regexp.MustCompile(`^\d+(?:[.,]\d{1,2})?$`)
	groupedNumber = regexp.MustCompile(`^\d{1,3}(?:([.,\s])\d{3})(?:[.,\s]\d{3})*$`)
)

// parseTeamPower reads a team's power as full units. The game shows it in millions, so
// "40.16", "40,16" and "40.16M" are 40160000; a number of 10,000 or more, with or without
// thousands separators, is already in full units. ok is false for a blank or unreadable cell.
func parseTeamPower(raw string) (value int64, ok bool) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	millions := strings.HasSuffix(s, "M")
	s = strings.TrimSpace(strings.TrimSuffix(s, "M"))
	if !millions && groupedNumber.MatchString(s) {
		s = strings.NewReplacer(".", "", ",", "", " ", "").Replace(s)
	}
	if !plainDecimal.MatchString(s) {
		return 0, false
	}
	f, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	if err != nil || f <= 0 || f > 1e12 {
		return 0, false
	}
	if millions || f < 10000 {
		f *= 1e6
	}
	return int64(math.Round(f)), true
}

// recordTeamPower appends a team's reading unless it equals the member's latest one.
func recordTeamPower(q historyExecer, memberID, team int, power int64, source string) error {
	var cur int64
	err := q.QueryRow(`SELECT power FROM team_power_history WHERE member_id = ? AND team = ?
		ORDER BY recorded_at DESC, id DESC LIMIT 1`, memberID, team).Scan(&cur)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if err == nil && cur == power {
		return nil
	}
	_, err = q.Exec(`INSERT INTO team_power_history (member_id, team, power, source) VALUES (?, ?, ?, ?)`,
		memberID, team, power, source)
	return err
}

// latestTeamPowers returns every member's latest power per team; index 0 is T1, 0 = none.
func latestTeamPowers() (map[int][teamCount]int64, error) {
	rows, err := db.Query(`
		SELECT member_id, team, power FROM (
			SELECT member_id, team, power,
				ROW_NUMBER() OVER (PARTITION BY member_id, team ORDER BY recorded_at DESC, id DESC) AS rn
			FROM team_power_history
		) WHERE rn = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int][teamCount]int64{}
	for rows.Next() {
		var id, team int
		var power int64
		if err := rows.Scan(&id, &team, &power); err != nil {
			return nil, err
		}
		p := out[id]
		p[team-1] = power
		out[id] = p
	}
	return out, rows.Err()
}

// teamTypes returns every member's type per team; index 0 is T1, "" = not set.
func teamTypes() (map[int][teamCount]string, error) {
	rows, err := db.Query(`SELECT member_id, team, type FROM member_team_types`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int][teamCount]string{}
	for rows.Next() {
		var id, team int
		var typ string
		if err := rows.Scan(&id, &team, &typ); err != nil {
			return nil, err
		}
		t := out[id]
		t[team-1] = typ
		out[id] = t
	}
	return out, rows.Err()
}

type teamsRequest struct {
	Powers [teamCount]int64  `json:"powers"` // full units; 0 leaves the last reading as it is
	Types  [teamCount]string `json:"types"`  // "" clears the type
}

// updateMemberTeams saves a member's T1–T4. PUT /api/members/{id}/teams
func updateMemberTeams(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, "Invalid member ID", http.StatusBadRequest)
		return
	}
	saveTeams(w, r, id)
}

// updateProfileTeams saves the caller's own T1–T4. PUT /api/profile/me/teams
func updateProfileTeams(w http.ResponseWriter, r *http.Request) {
	user := getAuthUser(r)
	if user.MemberID == nil {
		http.Error(w, "Forbidden: No linked member profile", http.StatusForbidden)
		return
	}
	saveTeams(w, r, *user.MemberID)
}

func saveTeams(w http.ResponseWriter, r *http.Request, memberID int) {
	var req teamsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	for i := range teamCount {
		if req.Powers[i] < 0 || req.Powers[i] > 1e12 {
			http.Error(w, fmt.Sprintf("T%d power is out of range", i+1), http.StatusBadRequest)
			return
		}
		if req.Types[i] != "" && !slices.Contains(ValidTeamTypes, req.Types[i]) {
			http.Error(w, fmt.Sprintf("T%d type is not one of %s", i+1, strings.Join(ValidTeamTypes, ", ")), http.StatusBadRequest)
			return
		}
	}

	var name string
	if err := db.QueryRow(`SELECT name FROM members WHERE id = ?`, memberID).Scan(&name); err != nil {
		http.Error(w, "Member not found", http.StatusNotFound)
		return
	}
	oldPowers, err := latestTeamPowers()
	if err != nil {
		slog.Error("saveTeams: load powers failed", "error", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	oldTypes, err := teamTypes()
	if err != nil {
		slog.Error("saveTeams: load types failed", "error", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	changes, err := writeTeams(memberID, req, oldPowers[memberID], oldTypes[memberID])
	if err != nil {
		slog.Error("saveTeams: write failed", "member_id", memberID, "error", err)
		http.Error(w, "Failed to save teams", http.StatusInternalServerError)
		return
	}
	if len(changes) > 0 {
		user := getAuthUser(r)
		logActivity(user.ID, user.Username, "updated", "member", name, false, strings.Join(changes, "; "))
	}
	w.WriteHeader(http.StatusNoContent)
}

// writeTeams stores what changed and describes it. T1 is the main squad, so it also
// becomes the member's primary squad type and squad power.
func writeTeams(memberID int, req teamsRequest, oldPowers [teamCount]int64, oldTypes [teamCount]string) ([]string, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var changes []string
	for i := range teamCount {
		if p := req.Powers[i]; p > 0 && p != oldPowers[i] {
			if err := recordTeamPower(tx, memberID, i+1, p, "manual"); err != nil {
				return nil, err
			}
			changes = append(changes, fmt.Sprintf("T%d power: %d → %d", i+1, oldPowers[i], p))
		}
		if typ := req.Types[i]; typ != oldTypes[i] {
			if _, err := tx.Exec(`DELETE FROM member_team_types WHERE member_id = ? AND team = ?`, memberID, i+1); err != nil {
				return nil, err
			}
			if typ != "" {
				if _, err := tx.Exec(`INSERT INTO member_team_types (member_id, team, type) VALUES (?, ?, ?)`, memberID, i+1, typ); err != nil {
					return nil, err
				}
			}
			changes = append(changes, fmt.Sprintf("T%d type: %q → %q", i+1, oldTypes[i], typ))
		}
	}
	if p := req.Powers[0]; p > 0 {
		if _, err := recordHistoryIfChanged(tx, "squad_power_history", "power", memberID, p, "manual", ""); err != nil {
			return nil, err
		}
	}
	if typ := req.Types[0]; typ != "" {
		if _, err := tx.Exec(`UPDATE members SET squad_type = ? WHERE id = ?`, strings.TrimSuffix(typ, " Hybrid"), memberID); err != nil {
			return nil, err
		}
	}
	return changes, tx.Commit()
}
