package app

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"lastwar-alliance/internal/lastintel"
)

func TestBuildSeasonCard(t *testing.T) {
	at := func(s string) time.Time {
		x, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	shiny := at("2026-12-31T02:00:00Z")
	var s lastintel.Season
	raw := `{"serverId":7,"seasonId":4,"open":false,"endTime":1000,"group":{"warzones":[1,7]},
		"upcoming":{"seasonId":5,"startTime":1799632800000,"group":{"warzones":[7,9]}}}`
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		t.Fatal(err)
	}
	s.NextShinyDay = shiny.UnixMilli()

	for _, c := range []struct{ now, from string }{
		{"2026-12-29T15:00:00Z", "2026-12-31T02:00:00Z"},
		{"2027-01-01T01:59:59Z", "2026-12-31T02:00:00Z"}, // still running
		{"2027-01-01T02:00:00Z", "2027-01-03T02:00:00Z"},
	} {
		got := buildSeasonCard(&s, at(c.now))
		if got.ShinyFrom != at(c.from).UnixMilli() || got.ShinyTo-got.ShinyFrom != 86400000 {
			t.Errorf("%s: shiny from %v, want %s", c.now, time.UnixMilli(got.ShinyFrom).UTC(), c.from)
		}
		if got.State != "upcoming" || got.Season != 5 || got.Group[1] != 9 {
			t.Errorf("%s: %+v", c.now, got)
		}
	}
	if got := buildSeasonCard(&s, at("2027-01-12T02:00:00Z")); got.State != "running" || got.Season != 5 || got.At != 0 {
		t.Errorf("after the start: %+v", got)
	}
	s.Upcoming = nil
	if got := buildSeasonCard(&s, shiny); got.State != "ended" || got.Season != 4 || got.At != 1000 || got.Group[0] != 1 {
		t.Errorf("no preview: %+v", got)
	}
	if got := buildSeasonCard(&lastintel.Season{}, shiny); got.State != "" || got.ShinyFrom != 0 || got.Group == nil {
		t.Errorf("unknown: %+v", got)
	}
}

func TestSeasonEndpointAndCard(t *testing.T) {
	setupPreviewTestDB(t)
	db.Exec(`UPDATE settings SET our_server_id = 7`)
	calls, fail := 0, false
	old := lastIntelSeason
	lastIntelSeason = func(_ context.Context, server int) (*lastintel.Season, error) {
		calls++
		if fail {
			return nil, errors.New("down")
		}
		return &lastintel.Season{ServerID: server, SeasonID: 4, Open: true}, nil
	}
	reset := func() { seasonCache.server = -1 }
	reset()
	t.Cleanup(func() { lastIntelSeason = old; reset() })
	get := func(user int) int {
		return serveRouter(t, "GET", "/api/lastintel/season", "", sessionCookie(t, user, "")).Code
	}

	t.Setenv("LASTINTEL", "admins")
	if get(3) != 403 || get(1) != 200 {
		t.Error("limited to administrators, only they read the season")
	}
	t.Setenv("LASTINTEL", "on")
	t.Setenv("LASTINTEL_TOKEN", "tok")
	if get(3) != 200 || calls != 1 {
		t.Errorf("shared: code %d after %d calls", get(3), calls)
	}
	for id, want := range map[string]bool{"2026-01-01T00:00:00Z": true, "": false} {
		if hasCard(allowedCards(PageData{LastIntelAt: id}), "season") != want {
			t.Errorf("season card with LastIntelAt %q", id)
		}
	}

	// A failed fetch keeps the old answer and waits before the next one.
	fail = true
	later := time.Now().Add(lastIntelSeasonAge)
	for range 2 {
		if s, _ := cachedSeason(context.Background(), 7, later); s == nil {
			t.Error("the old answer was dropped")
		}
	}
	if calls != 2 {
		t.Errorf("%d calls, want 2", calls)
	}
	reset()
	if get(1) != 502 {
		t.Error("nothing to show must say so")
	}
}
