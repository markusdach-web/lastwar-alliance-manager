// teampower.go - combat power per team (T1–T4): reading it from a roster CSV, storing it
// change-only, loading each member's latest figures, and each team's type.

package app

import (
	"cmp"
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
	"time"

	"lastwar-alliance/internal/gametime"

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

// parseRosterDate turns the game date a roster file shows into the instant its readings are
// stored under: noon UTC of that day, or "" (now) for today or no date. A roster has no
// time of day, and an old export may be of any age.
func parseRosterDate(raw string, now time.Time) (string, error) {
	today := gametime.DateOf(now)
	if raw == "" || raw == today {
		return "", nil
	}
	d, err := time.Parse(gametime.DateLayout, raw)
	if err != nil {
		return "", fmt.Errorf("the roster date %q is not a YYYY-MM-DD date", raw)
	}
	if raw > today {
		return "", fmt.Errorf("the roster date %s is after today's game date (%s)", raw, today)
	}
	return d.Add(12 * time.Hour).Format(sqliteTimeLayout), nil
}

// isRosterBackfill reports whether newer power readings than asOf are already stored. Such
// a file only fills in history: the ranks, names and members in it are out of date.
func isRosterBackfill(asOf string) (bool, error) {
	if asOf == "" {
		return false, nil
	}
	var newer bool
	err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM team_power_history WHERE datetime(recorded_at) > datetime(?1))
		OR EXISTS (SELECT 1 FROM squad_power_history WHERE datetime(recorded_at) > datetime(?1))
		OR EXISTS (SELECT 1 FROM power_history WHERE datetime(recorded_at) > datetime(?1))`, asOf).Scan(&newer)
	return newer, err
}

// recordTeamPower is recordTeamReading for a source that doesn't know the team's type.
func recordTeamPower(q historyExecer, memberID, team int, power int64, source, at string) (bool, error) {
	return recordTeamReading(q, memberID, team, power, "", source, at)
}

// recordTeamReading appends a team's reading unless it equals the one before it, and reports
// whether it wrote. at works as in recordHistoryIfChanged: "" is now, otherwise the reading
// is compared with the latest at or before that time and stored under it. A type completes
// an equal reading that has none; a different type at the same power is a new reading.
func recordTeamReading(q historyExecer, memberID, team int, power int64, typ, source, at string) (bool, error) {
	if at == "" {
		at = time.Now().UTC().Format(sqliteTimeLayout)
	}
	var curID, cur int64
	var curType string
	err := q.QueryRow(`SELECT id, power, type FROM team_power_history
		WHERE member_id = ? AND team = ? AND datetime(recorded_at) <= datetime(?)
		ORDER BY datetime(recorded_at) DESC, id DESC LIMIT 1`, memberID, team, at).Scan(&curID, &cur, &curType)
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}
	if err == nil && cur == power && (typ == "" || curType == "" || typ == curType) {
		if typ != "" && curType == "" {
			_, err = q.Exec(`UPDATE team_power_history SET type = ? WHERE id = ?`, typ, curID)
		}
		return false, err
	}
	_, err = q.Exec(`INSERT INTO team_power_history (member_id, team, power, type, source, recorded_at) VALUES (?, ?, ?, ?, ?, ?)`,
		memberID, team, power, typ, source, at)
	return err == nil, err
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
	Heroes *teamLineups      `json:"heroes"` // absent leaves the lineup as it is
	Levels *heroLevels       `json:"levels"` // absent leaves the heroes' levels as they are
	// absent leaves gorilla and drone as they are
	Companions *companionLevels `json:"companions"`
}

// problem names the first value out of range, or "".
func (req teamsRequest) problem() string {
	for i := range teamCount {
		if req.Powers[i] < 0 || req.Powers[i] > 1e12 {
			return fmt.Sprintf("T%d power is out of range", i+1)
		}
		if req.Types[i] != "" && !slices.Contains(ValidTeamTypes, req.Types[i]) {
			return fmt.Sprintf("T%d type is not one of %s", i+1, strings.Join(ValidTeamTypes, ", "))
		}
	}
	return ""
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
	if msg := req.problem(); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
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

	var names map[int]string
	var oldHeroes map[int]teamLineups
	var oldLevels map[int]heroLevels
	if req.Heroes != nil || req.Levels != nil {
		names, err = heroNames()
		if err == nil {
			oldHeroes, err = memberLineups()
		}
		if err == nil {
			oldLevels, err = memberHeroLevels()
		}
		if err != nil {
			dbError(w, "saveTeams: load heroes failed", err)
			return
		}
		if req.Heroes != nil {
			if msg := req.Heroes.problem(names); msg != "" {
				badRequest(w, msg)
				return
			}
		}
		if req.Levels != nil {
			if msg := req.Levels.problem(names); msg != "" {
				badRequest(w, msg)
				return
			}
		}
	}

	var oldCompanions map[int]*companionLevels
	if req.Companions != nil {
		if msg := req.Companions.problem(); msg != "" {
			badRequest(w, msg)
			return
		}
		if oldCompanions, err = memberCompanions(); err != nil {
			dbError(w, "saveTeams: load gorilla and drone failed", err)
			return
		}
	}

	changes, err := writeTeams(memberID, req, oldPowers[memberID], oldTypes[memberID], oldHeroes[memberID], oldLevels[memberID], oldCompanions[memberID], names)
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
func writeTeams(memberID int, req teamsRequest, oldPowers [teamCount]int64, oldTypes [teamCount]string, oldHeroes teamLineups, oldLevels heroLevels, oldCompanions *companionLevels, names map[int]string) ([]string, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var changes []string
	for i := range teamCount {
		if p := req.Powers[i]; p > 0 && p != oldPowers[i] {
			if _, err := recordTeamReading(tx, memberID, i+1, p, req.Types[i], "manual", ""); err != nil {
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
	if req.Heroes != nil {
		lineups, err := writeLineups(tx, memberID, *req.Heroes, oldHeroes, names)
		if err != nil {
			return nil, err
		}
		changes = append(changes, lineups...)
	}
	if req.Levels != nil {
		levels, err := writeHeroLevels(tx, memberID, *req.Levels, oldLevels, names)
		if err != nil {
			return nil, err
		}
		changes = append(changes, levels...)
	}
	if req.Companions != nil {
		companions, err := writeCompanions(tx, memberID, *req.Companions, oldCompanions)
		if err != nil {
			return nil, err
		}
		changes = append(changes, companions...)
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

// totalTeams is how many teams a member's total adds up: T1–T3, as the alliance counts it.
// TOTAL_TEAMS in static/global.js is the same number.
const totalTeams = 3

// TeamPowerStat is one member's row on the Tracking page's Teams tab.
type TeamPowerStat struct {
	MemberID       int               `json:"member_id"`
	MemberName     string            `json:"member_name"`
	MemberRank     string            `json:"member_rank"`
	Powers         [teamCount]int64  `json:"powers"`
	Types          [teamCount]string `json:"types"`
	Total          int64             `json:"total"`     // T1–T3; T4 stands on its own
	Powers7d       [teamCount]int64  `json:"powers_7d"` // as they were then; 0 = no reading that old
	Powers30d      [teamCount]int64  `json:"powers_30d"`
	LastRecordedAt string            `json:"last_recorded_at"`
}

// getTeamPowerHistory returns every active member's T1–T4, now and 7 and 30 days ago.
// GET /api/team-power-history
func getTeamPowerHistory(w http.ResponseWriter, r *http.Request) {
	types, err := teamTypes()
	if err != nil {
		slog.Error("Failed to load team types", "error", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	rows, err := db.Query(`
		SELECT m.id, m.name, m.rank, t.team,
			(SELECT power FROM team_power_history WHERE member_id = m.id AND team = t.team
				ORDER BY recorded_at DESC, id DESC LIMIT 1),
			COALESCE((SELECT power FROM team_power_history WHERE member_id = m.id AND team = t.team
				AND recorded_at <= datetime('now', '-7 days') ORDER BY recorded_at DESC, id DESC LIMIT 1), 0),
			COALESCE((SELECT power FROM team_power_history WHERE member_id = m.id AND team = t.team
				AND recorded_at <= datetime('now', '-30 days') ORDER BY recorded_at DESC, id DESC LIMIT 1), 0),
			COALESCE((SELECT recorded_at FROM team_power_history WHERE member_id = m.id ORDER BY recorded_at DESC LIMIT 1), '')
		FROM members m
		JOIN (SELECT DISTINCT member_id, team FROM team_power_history) t ON t.member_id = m.id
		WHERE m.rank != 'EX'
		ORDER BY m.id, t.team`)
	if err != nil {
		slog.Error("Failed to query team power history", "error", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	result := []TeamPowerStat{}
	for rows.Next() {
		var s TeamPowerStat
		var team int
		var cur, old7, old30 int64
		if err := rows.Scan(&s.MemberID, &s.MemberName, &s.MemberRank, &team, &cur, &old7, &old30, &s.LastRecordedAt); err != nil {
			slog.Error("Failed to scan team power history row", "error", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if n := len(result); n == 0 || result[n-1].MemberID != s.MemberID {
			s.Types = types[s.MemberID]
			result = append(result, s)
		}
		m := &result[len(result)-1]
		m.Powers[team-1] = cur
		if team <= totalTeams {
			m.Total += cur
		}
		m.Powers7d[team-1] = old7
		m.Powers30d[team-1] = old30
	}
	if err := rows.Err(); err != nil {
		slog.Error("Failed to read team power history", "error", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	slices.SortStableFunc(result, func(a, b TeamPowerStat) int { return cmp.Compare(b.Total, a.Total) })

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
