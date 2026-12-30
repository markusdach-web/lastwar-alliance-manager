package app

import (
	"context"
	"net/http"
	"time"

	"lastwar-alliance/internal/lastintel"
)

// The dashboard's Season card: our server's season group and its next starred-task day, read
// from lastintel.

const (
	shinyDayLength = 24 * time.Hour
	shinyDayCycle  = 3 * shinyDayLength
)

// lastIntelSeason is swapped by tests.
var lastIntelSeason = lastintel.GetSeason

var seasonCache lastIntelCache[lastintel.Season]

type seasonCard struct {
	Server    int    `json:"server"`
	URL       string `json:"url"`
	Season    int    `json:"season"`
	State     string `json:"state"` // upcoming, running, ended; "" when nothing is known
	At        int64  `json:"at"`    // Unix ms: when it starts, or ends or ended; 0 unknown
	Group     []int  `json:"group"`
	ShinyFrom int64  `json:"shiny_from"` // Unix ms, 0 unknown
	ShinyTo   int64  `json:"shiny_to"`
	FetchedAt string `json:"fetched_at"`
}

// buildSeasonCard picks the season to show, the previewed next one before the current, and
// steps the starred-task day on from the fetched one.
func buildSeasonCard(s *lastintel.Season, now time.Time) seasonCard {
	c := seasonCard{Server: s.ServerID, URL: s.URL, Season: s.SeasonID, Group: s.Group.Servers}
	switch {
	case s.Upcoming != nil && now.UnixMilli() < s.Upcoming.Start:
		c.Season, c.State, c.At, c.Group = s.Upcoming.SeasonID, "upcoming", s.Upcoming.Start, s.Upcoming.Group.Servers
	case s.Upcoming != nil: // it began after the fetch
		c.Season, c.State, c.Group = s.Upcoming.SeasonID, "running", s.Upcoming.Group.Servers
	case s.SeasonID == 0:
	case s.Open:
		c.State, c.At = "running", s.End
	default:
		c.State, c.At = "ended", s.End
	}
	if c.Group == nil {
		c.Group = []int{}
	}
	if s.NextShinyDay > 0 {
		from := time.UnixMilli(s.NextShinyDay)
		for !now.Before(from.Add(shinyDayLength)) {
			from = from.Add(shinyDayCycle)
		}
		c.ShinyFrom, c.ShinyTo = from.UnixMilli(), from.Add(shinyDayLength).UnixMilli()
	}
	return c
}

// getLastIntelSeason is GET /api/lastintel/season.
func getLastIntelSeason(w http.ResponseWriter, r *http.Request) {
	if !lastIntelEnabledFor(getAuthUser(r)) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	var server int
	if err := db.QueryRow(`SELECT COALESCE(our_server_id, 0) FROM settings WHERE id = 1`).Scan(&server); err != nil {
		dbError(w, "getLastIntelSeason: settings", err)
		return
	}
	if server == 0 {
		http.Error(w, "Set the server in the settings first", http.StatusConflict)
		return
	}
	season, fetched := cachedSeason(r.Context(), server, time.Now())
	if season == nil {
		http.Error(w, errLastIntelUnreachable.Error(), http.StatusBadGateway)
		return
	}
	card := buildSeasonCard(season, time.Now())
	card.FetchedAt = fetched.UTC().Format(time.RFC3339)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, card)
}

// cachedSeason returns the server's season, fetched at most every lastIntelSeasonAge.
func cachedSeason(ctx context.Context, server int, now time.Time) (*lastintel.Season, time.Time) {
	return seasonCache.get(ctx, server, now, lastIntelSeason)
}
