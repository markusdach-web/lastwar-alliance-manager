package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"lastwar-alliance/internal/lastintel"
)

// lastIntelRoster is swapped by tests.
var lastIntelRoster = fetchLastIntelRoster

// lastIntelShared reports whether lastintel's figures may be shown to everyone. Only then do
// they enter the members' own histories.
func lastIntelShared() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("LASTINTEL")), "on")
}

// lastIntelPageFor gates the lastintel page and its endpoints: administrators, and only while
// the operator has the source switched on.
func lastIntelPageFor(user *AuthUser) bool {
	return user != nil && user.IsAdmin && lastIntelEnabledFor(user)
}

func requireLastIntel(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !lastIntelPageFor(getAuthUser(r)) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

// fetchLastIntelRoster finds the alliance by tag on its server and reads its roster. nil
// means lastintel lists no such alliance.
func fetchLastIntelRoster(ctx context.Context, tag string, server int) (*lastintel.Roster, error) {
	hits, err := lastintel.SearchAlliances(ctx, tag, &server, 20)
	if err != nil {
		return nil, err
	}
	for _, h := range hits {
		if h.ServerID == server && strings.EqualFold(h.Tag, tag) {
			return lastintel.GetRoster(ctx, h.ID)
		}
	}
	return nil, nil
}

type lastIntelRow struct {
	MemberID      int    `json:"member_id"`
	Name          string `json:"name"`
	Rank          string `json:"rank"`
	SourceRank    string `json:"source_rank"`
	Day           string `json:"day"`
	Power         *int64 `json:"power"`
	Power7        *int64 `json:"power_7d"`
	Power30       *int64 `json:"power_30d"`
	Kills         *int64 `json:"kills"`
	Kills7        *int64 `json:"kills_7d"`
	Kills30       *int64 `json:"kills_30d"`
	HQLevel       *int64 `json:"hq_level"`
	HeroPower     *int64 `json:"hero_power"`
	HeroEstimated bool   `json:"hero_estimated"`
}

// loadLastIntelRows returns each active member's latest reading, with the figures of 7 and 30
// days before it (the latest reading at least that old; nil when there is none).
func loadLastIntelRows(q rowQueryer) ([]lastIntelRow, error) {
	rows, err := q.Query(`
		SELECT m.id, m.name, m.rank, l.rank, l.day, l.power, l.kills, l.hq_level, l.hero_power, l.hero_estimated
		FROM lastintel_readings l JOIN members m ON m.id = l.member_id
		WHERE m.rank != 'EX'
		ORDER BY m.id, l.day DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []lastIntelRow{}
	for rows.Next() {
		var x lastIntelRow
		if err := rows.Scan(&x.MemberID, &x.Name, &x.Rank, &x.SourceRank, &x.Day, &x.Power, &x.Kills,
			&x.HQLevel, &x.HeroPower, &x.HeroEstimated); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].MemberID != x.MemberID {
			out = append(out, x)
			continue
		}
		cur := &out[len(out)-1]
		latest, err := time.Parse("2006-01-02", cur.Day)
		if err != nil {
			return nil, err
		}
		if cur.Power7 == nil && x.Day <= latest.AddDate(0, 0, -7).Format("2006-01-02") {
			cur.Power7, cur.Kills7 = x.Power, x.Kills
		}
		if cur.Power30 == nil && x.Day <= latest.AddDate(0, 0, -30).Format("2006-01-02") {
			cur.Power30, cur.Kills30 = x.Power, x.Kills
		}
	}
	return out, rows.Err()
}

// getLastIntelMembers is GET /api/lastintel/members.
func getLastIntelMembers(w http.ResponseWriter, r *http.Request) {
	rows, err := loadLastIntelRows(db)
	if err != nil {
		dbError(w, "getLastIntelMembers: query failed", err)
		return
	}
	writeJSON(w, map[string]any{"members": rows, "shared": lastIntelShared()})
}

// importLastIntelMembers is POST /api/lastintel/import: read our roster once and store it as
// that day's readings; a second import on the same day replaces them.
func importLastIntelMembers(w http.ResponseWriter, r *http.Request) {
	user := getAuthUser(r)
	var tag string
	var server int
	if err := db.QueryRow(`SELECT COALESCE(alliance_tag, ''), COALESCE(our_server_id, 0) FROM settings WHERE id = 1`).
		Scan(&tag, &server); err != nil {
		dbError(w, "importLastIntelMembers: settings", err)
		return
	}
	tag = strings.TrimSpace(tag)
	if tag == "" || server == 0 {
		http.Error(w, "Set the alliance tag and server in the settings first", http.StatusConflict)
		return
	}
	roster, err := lastIntelRoster(r.Context(), tag, server)
	if err != nil {
		slog.Error("importLastIntelMembers: fetch failed", "error", err)
		http.Error(w, "lastintel can't be reached right now", http.StatusBadGateway)
		return
	}
	if roster == nil {
		http.Error(w, "lastintel lists no alliance with this tag on this server", http.StatusNotFound)
		return
	}
	if _, err := time.Parse("2006-01-02", roster.Day); err != nil {
		slog.Error("importLastIntelMembers: roster day", "day", roster.Day)
		http.Error(w, "lastintel can't be reached right now", http.StatusBadGateway)
		return
	}

	saved, unmatched, err := saveLastIntelRoster(roster, user.ID, lastIntelShared())
	if err != nil {
		dbError(w, "importLastIntelMembers: save", err)
		return
	}
	logActivity(user.ID, user.Username, "imported", "lastintel_readings", roster.Day, true,
		fmt.Sprintf("%d members, %d names not matched", saved, len(unmatched)))
	writeJSON(w, map[string]any{"saved": saved, "unmatched": unmatched, "day": roster.Day})
}

// saveLastIntelRoster stores the roster's readings, and with share set also brings every
// stored reading into the members' histories. It returns the names that matched nobody.
func saveLastIntelRoster(roster *lastintel.Roster, userID int, share bool) (int, []string, error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, nil, err
	}
	defer tx.Rollback()
	idx, err := buildFoldedNameIndex(tx, userID)
	if err != nil {
		return 0, nil, err
	}
	saved, unmatched := 0, []string{}
	for _, m := range roster.Members {
		member, _, err := resolveMemberAliasWithIndex(tx, m.Name, userID, idx)
		if err != nil || member == nil {
			unmatched = append(unmatched, m.Name)
			continue
		}
		hero, estimated := m.Metrics.HeroPower, false
		if hero == nil && m.HeroPowerEst != nil {
			hero, estimated = m.HeroPowerEst, true
		}
		rank := ""
		if m.Rank >= 1 && m.Rank <= 5 {
			rank = "R" + strconv.Itoa(m.Rank)
		}
		if _, err := tx.Exec(`
			INSERT INTO lastintel_readings (member_id, day, rank, power, kills, hq_level, hero_power, hero_estimated)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(member_id, day) DO UPDATE SET rank = excluded.rank, power = excluded.power,
				kills = excluded.kills, hq_level = excluded.hq_level, hero_power = excluded.hero_power,
				hero_estimated = excluded.hero_estimated, read_at = CURRENT_TIMESTAMP`,
			member.ID, roster.Day, rank, m.Power, m.Kills, m.HQLevel, hero, estimated); err != nil {
			return 0, nil, err
		}
		saved++
	}
	sort.Strings(unmatched)
	if share {
		if err := shareLastIntelReadings(tx); err != nil {
			return 0, nil, err
		}
	}
	return saved, unmatched, tx.Commit()
}

// shareLastIntelReadings records every stored reading in the member histories, dated by when
// it was read. Estimated hero power stays out: the histories hold readings, not estimates.
func shareLastIntelReadings(tx *sql.Tx) error {
	rows, err := tx.Query(`
		SELECT member_id, strftime('%Y-%m-%d %H:%M:%S', read_at), power, kills, hq_level,
		       CASE WHEN hero_estimated THEN NULL ELSE hero_power END
		FROM lastintel_readings ORDER BY read_at`)
	if err != nil {
		return err
	}
	type reading struct {
		member int
		at     string
		values [4]sql.NullInt64
	}
	var all []reading
	for rows.Next() {
		var x reading
		if err := rows.Scan(&x.member, &x.at, &x.values[0], &x.values[1], &x.values[2], &x.values[3]); err != nil {
			rows.Close()
			return err
		}
		all = append(all, x)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, x := range all {
		for i, category := range []string{"power", "kills", "hq_level", "hero_power"} {
			v := x.values[i]
			if !v.Valid || checkMemberStat(category, v.Int64) != nil {
				continue
			}
			st := memberStats[category]
			if st.NoDecrease {
				var best int64
				if err := tx.QueryRow("SELECT COALESCE(MAX("+st.Column+"), 0) FROM "+st.Table+" WHERE member_id = ?", x.member).Scan(&best); err != nil {
					return err
				}
				if v.Int64 <= best {
					continue
				}
			}
			if _, err := recordHistoryIfChanged(tx, st.Table, st.Column, x.member, v.Int64, "lastintel", x.at); err != nil {
				return err
			}
		}
	}
	return nil
}
