package app

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"lastwar-alliance/internal/lastintel"
)

func TestLastIntelImportIsForAdminsAlone(t *testing.T) {
	setupPreviewTestDB(t)
	t.Setenv("LASTINTEL", "admins")
	db.Exec(`UPDATE settings SET alliance_tag = 'ALP', our_server_id = 7`)
	db.Exec(`UPDATE rank_permissions SET permissions = json_set(permissions, '$.manage_allies', json('true'), '$.manage_members', json('true')) WHERE rank = 'R3'`)
	n := func(v int64) *int64 { return &v }
	roster := &lastintel.Roster{Day: "2026-12-20", Members: []lastintel.RosterMember{
		{Name: "leader", Rank: 5, Power: n(100), Kills: n(5), HQLevel: n(30), HeroPowerEst: n(60)},
		{Name: "Stranger", Rank: 1, Power: n(1)}}}
	old := lastIntelRoster
	lastIntelRoster = func(_ context.Context, tag string, server int) (*lastintel.Roster, error) {
		if tag != "ALP" || server != 7 {
			t.Errorf("asked for %s on %d", tag, server)
		}
		return roster, nil
	}
	t.Cleanup(func() { lastIntelRoster = old })
	router := buildRouter()
	serve := func(method, p string, user int, preview string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, p, nil)
		req.AddCookie(sessionCookie(t, user, preview))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	for _, c := range []struct {
		user    int
		preview string
	}{{3, ""}, {1, "R5"}} {
		for _, p := range [][2]string{{"GET", "/api/lastintel/members"}, {"POST", "/api/lastintel/import"}, {"GET", "/lastintel"}} {
			if w := serve(p[0], p[1], c.user, c.preview); w.Code != 403 {
				t.Errorf("%s %s as user %d preview %q = %d, want 403", p[0], p[1], c.user, c.preview, w.Code)
			}
		}
		if b := serve("GET", "/profile", c.user, c.preview).Body.String(); strings.Contains(b, `href="/lastintel"`) {
			t.Errorf("menu entry shown to user %d preview %q", c.user, c.preview)
		}
	}
	if b := serve("GET", "/lastintel", 1, "").Body.String(); !strings.Contains(b, `href="/lastintel"`) {
		t.Error("menu entry missing for an administrator")
	}

	if w := serve("POST", "/api/lastintel/import", 1, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"unmatched":["Stranger"]`) {
		t.Fatalf("import = %d %s", w.Code, w.Body)
	}
	roster.Day, roster.Members[0].Power = "2026-12-27", n(110)
	serve("POST", "/api/lastintel/import", 1, "")
	b := serve("GET", "/api/lastintel/members", 1, "").Body.String()
	if !strings.Contains(b, `"power":110,"power_7d":100,"power_30d":null`) || !strings.Contains(b, `"hero_estimated":true`) {
		t.Errorf("rows = %s", b)
	}

	count := func(table string) (c int) {
		db.QueryRow(`SELECT COUNT(*) FROM ` + table + ` WHERE source = 'lastintel'`).Scan(&c)
		return
	}
	if count("power_history") != 0 {
		t.Error("readings reached the shared history while limited to administrators")
	}
	t.Setenv("LASTINTEL", "on")
	serve("POST", "/api/lastintel/import", 1, "")
	if count("power_history") == 0 || count("hero_power_history") != 0 {
		t.Errorf("shared: power %d, estimated hero %d", count("power_history"), count("hero_power_history"))
	}

	t.Setenv("LASTINTEL", "")
	if w := serve("GET", "/api/lastintel/members", 1, ""); w.Code != 403 {
		t.Errorf("switched off = %d, want 403", w.Code)
	}
}
