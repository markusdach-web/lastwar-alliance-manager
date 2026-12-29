package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"lastwar-alliance/internal/lastintel"
)

// lastIntelRoster is swapped by tests.
var lastIntelRoster = fetchLastIntelRoster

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
	FetchedAt     string `json:"fetched_at"`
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
		SELECT m.id, m.name, m.rank, l.rank, l.day, l.power, l.kills, l.hq_level, l.hero_power, l.hero_estimated,
			strftime('%Y-%m-%dT%H:%M:%SZ', l.read_at)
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
			&x.HQLevel, &x.HeroPower, &x.HeroEstimated, &x.FetchedAt); err != nil {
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
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, map[string]any{"members": rows, "shared": lastIntelShared()})
}

// Why an import can't run; the wording is the page's.
var (
	errLastIntelNoIdentity  = errors.New("Set the alliance tag and server in the settings first")
	errLastIntelNotListed   = errors.New("lastintel lists no alliance with this tag on this server")
	errLastIntelUnreachable = errors.New("lastintel can't be reached right now")
)

// importLastIntelMembers is POST /api/lastintel/import.
func importLastIntelMembers(w http.ResponseWriter, r *http.Request) {
	user := getAuthUser(r)
	day, saved, unmatched, err := runLastIntelImport(r.Context(), user.ID, user.Username)
	switch {
	case errors.Is(err, errLastIntelNoIdentity):
		http.Error(w, errLastIntelNoIdentity.Error(), http.StatusConflict)
	case errors.Is(err, errLastIntelNotListed):
		http.Error(w, errLastIntelNotListed.Error(), http.StatusNotFound)
	case errors.Is(err, errLastIntelUnreachable):
		slog.Error("importLastIntelMembers: fetch failed", "error", err)
		http.Error(w, errLastIntelUnreachable.Error(), http.StatusBadGateway)
	case err != nil:
		dbError(w, "importLastIntelMembers", err)
	default:
		writeJSON(w, map[string]any{"saved": saved, "unmatched": unmatched, "day": day})
	}
}

// runLastIntelImport reads our roster once and stores it as that day's readings; a second
// import of the same day replaces them. userID 0 is the daily import, which nobody's private
// aliases influence.
func runLastIntelImport(ctx context.Context, userID int, username string) (string, int, []string, error) {
	var tag string
	var server int
	if err := db.QueryRow(`SELECT COALESCE(alliance_tag, ''), COALESCE(our_server_id, 0) FROM settings WHERE id = 1`).
		Scan(&tag, &server); err != nil {
		return "", 0, nil, err
	}
	tag = strings.TrimSpace(tag)
	if tag == "" || server == 0 {
		return "", 0, nil, errLastIntelNoIdentity
	}
	roster, err := lastIntelRoster(ctx, tag, server)
	if err != nil {
		return "", 0, nil, fmt.Errorf("%w: %v", errLastIntelUnreachable, err)
	}
	if roster == nil {
		return "", 0, nil, errLastIntelNotListed
	}
	if _, err := time.Parse("2006-01-02", roster.Day); err != nil {
		return "", 0, nil, fmt.Errorf("%w: roster day %q", errLastIntelUnreachable, roster.Day)
	}
	saved, unmatched, err := saveLastIntelRoster(roster, userID, lastIntelShared())
	if err != nil {
		return "", 0, nil, err
	}
	details := fmt.Sprintf("%d members, %d names not matched", saved, len(unmatched))
	if userID == 0 {
		details += ", daily import"
	}
	logActivity(userID, username, "imported", "lastintel_readings", roster.Day, true, details)
	return roster.Day, saved, unmatched, nil
}

// The daily import: a minute after boot, then hourly, it runs once the last fetch is
// lastIntelDailyAge old. The age is read from the readings, so a server that slept through the
// hour catches up when it wakes. A failed attempt waits lastIntelRetry.
const (
	lastIntelDailyAge = 23 * time.Hour
	lastIntelRetry    = 6 * time.Hour
)

func startLastIntelDaily() {
	go func() {
		var attempted time.Time
		time.Sleep(time.Minute)
		for {
			attempted = lastIntelDailyTick(time.Now(), attempted)
			time.Sleep(time.Hour)
		}
	}()
}

// lastIntelDailyTick imports when due and returns the time of the last attempt.
func lastIntelDailyTick(now, attempted time.Time) time.Time {
	if !lastIntelShared() || now.Sub(attempted) < lastIntelRetry {
		return attempted
	}
	if at, err := time.Parse(time.RFC3339, lastIntelFetchedAt()); err == nil && now.Sub(at) < lastIntelDailyAge {
		return attempted
	}
	if !beginWrite() { // an update is being installed
		return attempted
	}
	defer endWrite()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	day, saved, unmatched, err := runLastIntelImport(ctx, 0, "system")
	if err != nil {
		slog.Error("lastintel daily import failed", "error", err)
	} else {
		slog.Info("lastintel daily import", "day", day, "saved", saved, "unmatched", len(unmatched))
	}
	return now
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
