// lastintel_map.go: the app's side of internal/lastintel.

package app

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"lastwar-alliance/internal/lastintel"
)

// lastIntelEnabledFor is the operator's switch, LASTINTEL: "on" for everyone who may manage
// external alliances, "admins" for administrators only, anything else off. "on" without an
// API token counts as "admins": lastintel's permission asks for one. Off by default, because
// its terms ask for written permission before its data is shown inside another product.
// Whoever it is off for keeps the LastRank search.
func lastIntelEnabledFor(user *AuthUser) bool {
	if demoMode() || user == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("LASTINTEL"))) {
	case "on":
		return user.IsAdmin || lastIntelShared()
	case "admins":
		return user.IsAdmin
	}
	return false
}

// lastIntelShared reports whether lastintel's figures may be shown to everyone. Only then do
// they enter the members' own histories.
func lastIntelShared() bool {
	return !demoMode() && strings.EqualFold(strings.TrimSpace(os.Getenv("LASTINTEL")), "on") && lastintel.Token() != ""
}

// lastIntelFetchedAt is when our roster was last fetched, as an RFC 3339 instant; "" while
// the figures aren't shared or nothing was fetched. The pages in lastIntelPages then name the
// source and this time, which lastintel asks for wherever its figures appear.
func lastIntelFetchedAt() string {
	if !lastIntelShared() {
		return ""
	}
	var at string
	if err := db.QueryRow(`SELECT COALESCE(strftime('%Y-%m-%dT%H:%M:%SZ', MAX(read_at)), '') FROM lastintel_readings`).Scan(&at); err != nil {
		slog.Error("lastIntelFetchedAt", "error", err)
	}
	return at
}

// lastIntelPages are the pages (by ActivePage) that can show lastintel's figures: a member's
// power, hero power, kills or HQ level, or another alliance's. A page that starts to show one
// belongs here. The lastintel page names the source itself.
var lastIntelPages = map[string]bool{
	"dashboard":          true, // season card, total power
	"members":            true,
	"profile":            true,
	"rankings":           true,
	"reports":            true, // power growth
	"storm":              true, // total power
	"desert-storm":       true, // hero power
	"canyon-storm":       true,
	"vs":                 true, // VS League figures
	"season-hub":         true, // War
	"allies":             true, // NAP list
	"external-alliances": true,
}

// ShowsLastIntel reports whether the layout names lastintel as a source under this page.
func (d PageData) ShowsLastIntel() bool {
	return d.LastIntelAt != "" && lastIntelPages[d.ActivePage]
}

// lastIntelFields names, per member, the current figures that came from lastintel. They stay
// out of file exports, which its permission excludes.
func lastIntelFields(q rowQueryer) (map[int][]string, error) {
	out := map[int][]string{}
	for _, field := range []string{"power", "hero_power", "kills", "hq_level"} {
		rows, err := q.Query(`SELECT member_id FROM (
			SELECT member_id, source, ROW_NUMBER() OVER (PARTITION BY member_id ORDER BY recorded_at DESC) AS rn
			FROM ` + memberStats[field].Table + `) WHERE rn = 1 AND source = 'lastintel'`)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id int
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return nil, err
			}
			out[id] = append(out[id], field)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// lastIntelSearchAlliances maps lastintel's hits into the picker's shape. They carry no
// LastRank id: lastintel's ids are its own.
func lastIntelSearchAlliances(ctx context.Context, query string, server *int, limit int) ([]VSLeagueAllianceSearchResult, error) {
	hits, err := lastintel.SearchAlliances(ctx, query, server, limit)
	if err != nil {
		return nil, err
	}
	out := make([]VSLeagueAllianceSearchResult, 0, len(hits))
	for _, h := range hits {
		tag, name, srv := h.Tag, h.Name, h.ServerID
		out = append(out, VSLeagueAllianceSearchResult{
			Tag: &tag, Name: &name, Server: &srv, Power: h.Power, Kills: h.Kills,
			Source: "lastintel", LastIntelID: h.ID,
		})
	}
	return out, nil
}
