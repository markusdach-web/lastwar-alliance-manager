// lastintel_map.go: the app's side of internal/lastintel.

package app

import (
	"context"
	"os"
	"strings"

	"lastwar-alliance/internal/lastintel"
)

// lastIntelEnabled is the operator's switch. Off by default: lastintel's terms ask for
// written permission before its data is shown inside another product.
func lastIntelEnabled() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("LASTINTEL")), "on") && !demoMode()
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
			Source: "lastintel",
		})
	}
	return out, nil
}
