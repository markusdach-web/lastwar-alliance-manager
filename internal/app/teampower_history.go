// teampower_history.go - one member's T1–T4 readings over time, and taking over readings
// kept elsewhere under the time they were made.

package app

import (
	"cmp"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// TeamPowerReading is one stored reading of one team.
type TeamPowerReading struct {
	Team       int    `json:"team"`
	Power      int64  `json:"power"`
	Type       string `json:"type"` // "" = not known
	RecordedAt string `json:"recorded_at"`
	Source     string `json:"source"`
}

// getMemberTeamHistory returns a member's T1–T4 readings, oldest first.
// GET /api/members/{id}/team-power-history
func getMemberTeamHistory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, "Invalid member ID", http.StatusBadRequest)
		return
	}
	rows, err := db.Query(`SELECT team, power, type, strftime('%Y-%m-%dT%H:%M:%SZ', recorded_at), source
		FROM team_power_history WHERE member_id = ? ORDER BY datetime(recorded_at), team, id`, id)
	if err != nil {
		dbError(w, "getMemberTeamHistory: query failed", err)
		return
	}
	defer rows.Close()
	out := []TeamPowerReading{}
	for rows.Next() {
		var t TeamPowerReading
		if err := rows.Scan(&t.Team, &t.Power, &t.Type, &t.RecordedAt, &t.Source); err != nil {
			dbError(w, "getMemberTeamHistory: scan failed", err)
			return
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		dbError(w, "getMemberTeamHistory: read failed", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

type teamHistoryRow struct {
	MemberID   int       `json:"member_id"`
	RecordedAt time.Time `json:"recorded_at"`
	teamsRequest
}

// importTeamHistory stores dated T1–T4 readings, all or none. A reading equal to the one
// before it is skipped, so sending the same rows again adds nothing. A member's current
// type is only filled in where none is set. POST /api/team-power-history/import
func importTeamHistory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Rows []teamHistoryRow `json:"rows"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	latest := time.Now().Add(10 * time.Minute)
	for i, row := range req.Rows {
		msg := row.problem()
		if row.RecordedAt.IsZero() || row.RecordedAt.After(latest) {
			msg = "recorded_at is missing or in the future"
		}
		if msg != "" {
			http.Error(w, fmt.Sprintf("Row %d: %s", i+1, msg), http.StatusBadRequest)
			return
		}
	}
	slices.SortStableFunc(req.Rows, func(a, b teamHistoryRow) int { return cmp.Compare(a.RecordedAt.Unix(), b.RecordedAt.Unix()) })

	tx, err := db.Begin()
	if err != nil {
		dbError(w, "importTeamHistory: begin failed", err)
		return
	}
	defer tx.Rollback()
	type slot struct{ member, team int }
	newest := map[slot]string{}
	written, unchanged := 0, 0
	for i, row := range req.Rows {
		var known bool
		if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM members WHERE id = ?)`, row.MemberID).Scan(&known); err != nil {
			dbError(w, "importTeamHistory: member lookup failed", err)
			return
		}
		if !known {
			http.Error(w, fmt.Sprintf("Row %d: member not found", i+1), http.StatusBadRequest)
			return
		}
		at := row.RecordedAt.UTC().Format(sqliteTimeLayout)
		for t, p := range row.Powers {
			if p == 0 {
				continue
			}
			wrote, err := recordTeamReading(tx, row.MemberID, t+1, p, row.Types[t], "manual", at)
			if err == nil && t == 0 {
				_, err = recordHistoryIfChanged(tx, "squad_power_history", "power", row.MemberID, p, "manual", at)
			}
			if err != nil {
				dbError(w, "importTeamHistory: write failed", err)
				return
			}
			if wrote {
				written++
			} else {
				unchanged++
			}
			if row.Types[t] != "" {
				newest[slot{row.MemberID, t + 1}] = row.Types[t]
			}
		}
	}
	for s, typ := range newest {
		_, err := tx.Exec(`INSERT INTO member_team_types (member_id, team, type) VALUES (?, ?, ?) ON CONFLICT DO NOTHING`, s.member, s.team, typ)
		if err == nil && s.team == 1 {
			_, err = tx.Exec(`UPDATE members SET squad_type = ? WHERE id = ? AND COALESCE(squad_type, '') = ''`,
				strings.TrimSuffix(typ, " Hybrid"), s.member)
		}
		if err != nil {
			dbError(w, "importTeamHistory: type write failed", err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		dbError(w, "importTeamHistory: commit failed", err)
		return
	}
	if written > 0 {
		user := getAuthUser(r)
		logActivity(user.ID, user.Username, "imported", "member", "T1–T4 history", false, strconv.Itoa(written)+" dated team power readings")
	}
	slog.Info("team power history imported", "written", written, "unchanged", unchanged)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"written": written, "unchanged": unchanged})
}
