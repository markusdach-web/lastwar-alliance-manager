// lastintel_alliances.go: other alliances from lastintel, in place of LastRank while it is in
// use: the registry's refresh and the Scout Report.
//
// lastintel's permission covers only the latest figures of an alliance that isn't ours, so both
// overwrite the registry row and write no history. The report's members are never stored.

package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"lastwar-alliance/internal/lastintel"
)

const lastIntelAllianceTimeout = 15 * time.Second

// lastIntelRosterByID is a variable so tests can stand in for the service.
var lastIntelRosterByID = lastintel.GetRoster

// saveLastIntelAlliance overwrites a registry row's figures. A figure lastintel doesn't know
// keeps its stored value.
func saveLastIntelAlliance(id int, a *lastintel.Roster) error {
	_, err := db.Exec(`UPDATE external_alliances SET name = COALESCE(NULLIF(?, ''), name),
		power = COALESCE(?, power), kills = COALESCE(?, kills), member_count = COALESCE(NULLIF(?, 0), member_count),
		lastintel_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		a.Name, a.Power, a.Kills, a.Count, id)
	return err
}

// refreshFromLastIntel is the registry refresh's step for one row: read, fetch, write.
func refreshFromLastIntel(ctx context.Context, id int) (jobStep, error) {
	var tag string
	var server int
	err := db.QueryRow(`SELECT COALESCE(tag, ''), COALESCE(server, 0) FROM external_alliances WHERE id = ?`, id).Scan(&tag, &server)
	if errors.Is(err, sql.ErrNoRows) {
		return jobStep{State: "skip", Detail: "no longer in the registry"}, nil
	}
	if err != nil {
		return jobStep{}, err
	}
	fetchCtx, cancel := context.WithTimeout(ctx, lastIntelAllianceTimeout)
	defer cancel()
	a, err := lastIntelRoster(fetchCtx, strings.TrimSpace(tag), server)
	if err != nil {
		return jobStep{}, err
	}
	if a == nil {
		return jobStep{State: "skip", Detail: "not on lastintel"}, nil
	}
	if err := saveLastIntelAlliance(id, a); err != nil {
		return jobStep{}, err
	}
	num := func(v *int64) string {
		if v == nil {
			return "?"
		}
		return formatBigInt(*v)
	}
	return jobStep{
		State:    "done",
		Detail:   fmt.Sprintf("✓ %s power · %s kills · %d/100", num(a.Power), num(a.Kills), a.Count),
		Counters: map[string]int{"refreshed": 1},
	}, nil
}

// lastIntelReport answers the Scout Report from lastintel: by its id when the officer picked a
// search hit, else by tag and server.
func lastIntelReport(w http.ResponseWriter, r *http.Request, id, tag string, server int) {
	ctx, cancel := context.WithTimeout(r.Context(), lastIntelAllianceTimeout)
	defer cancel()
	var a *lastintel.Roster
	var err error
	if id != "" {
		a, err = lastIntelRosterByID(ctx, id)
	} else {
		a, err = lastIntelRoster(ctx, tag, server)
	}
	if err != nil {
		slog.Error("lastintel scout report failed", "error", err)
		http.Error(w, "lastintel can't be reached right now", http.StatusBadGateway)
		return
	}
	if a == nil {
		http.Error(w, "lastintel lists no alliance with this tag on this server", http.StatusNotFound)
		return
	}
	value := func(v *int64) int64 {
		if v == nil {
			return 0
		}
		return *v
	}
	out := AllianceReport{
		Tag: a.Tag, Name: a.Name, ServerID: a.ServerID, Power: value(a.Power), Kills: value(a.Kills),
		MemberCount: a.Count, MaxMember: a.MaxMember, LastSeenAt: a.Day, SourceURL: a.URL,
		FetchedAt: time.Now().UTC().Format(time.RFC3339),
		Members:   make([]AllianceReportMember, 0, len(a.Members)),
	}
	for _, m := range a.Members {
		row := AllianceReportMember{Name: m.Name, Country: nullableStr(m.Country), Power: value(m.Power), Kills: m.Kills, HeroPower: m.Metrics.HeroPower}
		if row.HeroPower == nil && m.HeroPowerEst != nil {
			row.HeroPower, row.HeroEstimated = m.HeroPowerEst, true
		}
		if m.Rank > 0 {
			rank := m.Rank
			row.AllianceRank = &rank
		}
		if m.HQLevel != nil {
			hq := int(*m.HQLevel)
			row.BaseLevel = &hq
		}
		out.Members = append(out.Members, row)
	}

	// Only a row already there is refreshed, matched by tag and server: tags repeat.
	var ourServer int
	if err := db.QueryRow(`SELECT COALESCE(our_server_id, 0) FROM settings LIMIT 1`).Scan(&ourServer); err != nil {
		slog.Error("scout report: our server", "error", err)
	}
	var rowID int
	switch {
	case isOwnAlliance("", a.Tag) && a.ServerID == ourServer:
		out.Registry.IsOwn = true
	default:
		err := db.QueryRow(`SELECT id FROM external_alliances WHERE tag = ? COLLATE NOCASE AND server = ? ORDER BY updated_at DESC LIMIT 1`,
			a.Tag, a.ServerID).Scan(&rowID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			slog.Error("scout report: registry lookup failed", "error", err)
		}
		if err == nil {
			out.Registry.InRegistry, out.Registry.ExternalAllianceID = true, &rowID
			if err := saveLastIntelAlliance(rowID, a); err != nil {
				slog.Error("scout report: alliance figures write failed", "error", err)
			} else {
				out.Registry.StatsApplied = true
				logReportAllianceSave(getAuthUser(r), a.Tag, out.Registry)
			}
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, out)
}
