package app

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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
	if serve("POST", "/api/lastintel/import", 1, ""); count("power_history") != 0 {
		t.Error("shared without an API token")
	}
	t.Setenv("LASTINTEL_TOKEN", "tok")
	serve("POST", "/api/lastintel/import", 1, "")
	if count("power_history") == 0 || count("hero_power_history") != 0 {
		t.Errorf("shared: power %d, estimated hero %d", count("power_history"), count("hero_power_history"))
	}

	if b := serve("GET", "/profile", 3, "").Body.String(); !strings.Contains(b, `class="data-source"`) {
		t.Error("source and fetch time missing on a page")
	}
	if b := serve("GET", "/api/members", 1, "").Body.String(); !strings.Contains(b, `"lastintel_fields":["power","kills","hq_level"]`) {
		t.Errorf("members = %s", b)
	}

	t.Setenv("LASTINTEL", "")
	if w := serve("GET", "/api/lastintel/members", 1, ""); w.Code != 403 {
		t.Errorf("switched off = %d, want 403", w.Code)
	}
}

// The mark follows the figures: a save from the search sets it, other figures clear it.
func TestExternalAllianceLastIntelMark(t *testing.T) {
	setupPreviewTestDB(t)
	router := buildRouter()
	save := func(method, p, body string) {
		req := httptest.NewRequest(method, p, strings.NewReader(body))
		req.AddCookie(sessionCookie(t, 1, ""))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code >= 300 {
			t.Fatalf("%s %s = %d %s", method, p, w.Code, w.Body)
		}
	}
	marked := func() (b bool) {
		if err := db.QueryRow(`SELECT lastintel_at IS NOT NULL FROM external_alliances`).Scan(&b); err != nil {
			t.Fatal(err)
		}
		return
	}
	save("POST", "/api/external-alliances", `{"tag":"ALP","power":5,"from_lastintel":true}`)
	if !marked() {
		t.Error("not marked on create")
	}
	save("PUT", "/api/external-alliances/1", `{"tag":"ALP","name":"Alpha","power":5}`)
	if !marked() {
		t.Error("a rename cleared the mark")
	}
	save("PUT", "/api/external-alliances/1", `{"tag":"ALP","power":6}`)
	if marked() {
		t.Error("typed figures kept the mark")
	}
	save("PUT", "/api/external-alliances/1", `{"tag":"ALP","power":7,"from_lastintel":true}`)
	if !marked() {
		t.Error("not marked on update")
	}
}

func TestLastIntelDailyImport(t *testing.T) {
	setupPreviewTestDB(t)
	db.Exec(`UPDATE settings SET alliance_tag = 'ALP', our_server_id = 7`)
	calls, power := 0, int64(100)
	var fail error
	old := lastIntelRoster
	lastIntelRoster = func(context.Context, string, int) (*lastintel.Roster, error) {
		calls++
		return &lastintel.Roster{Day: "2026-12-20", Members: []lastintel.RosterMember{{Name: "leader", Rank: 5, Power: &power}}}, fail
	}
	t.Cleanup(func() { lastIntelRoster = old })
	now := time.Now()
	step := func(what string, at, attempted time.Time, want int) time.Time {
		t.Helper()
		got := lastIntelDailyTick(at, attempted)
		if calls != want {
			t.Fatalf("%s: %d calls, want %d", what, calls, want)
		}
		return got
	}
	t.Setenv("LASTINTEL_TOKEN", "tok")
	t.Setenv("LASTINTEL", "admins")
	step("not shared", now, time.Time{}, 0)
	t.Setenv("LASTINTEL", "on")
	fail = lastintel.ErrUpstream
	failed := step("first", now, time.Time{}, 1)
	step("just failed", now.Add(time.Hour), failed, 1)
	fail = nil
	step("retry", now.Add(7*time.Hour), failed, 2)
	step("fresh, after a restart", now.Add(time.Hour), time.Time{}, 2)
	step("a day later", now.Add(24*time.Hour), time.Time{}, 3)
	var user sql.NullInt64
	if err := db.QueryRow(`SELECT user_id FROM activity_log WHERE entity_type = 'lastintel_readings' LIMIT 1`).Scan(&user); err != nil || user.Valid {
		t.Errorf("activity user = %v, %v", user, err)
	}
}
