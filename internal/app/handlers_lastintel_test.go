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
	if b := serve("GET", "/changelog", 1, "").Body.String(); !strings.Contains(b, "changelog.js") || strings.Contains(b, `class="data-source"`) {
		t.Error("source named on a page without lastintel figures")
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

func TestLastIntelHistoryJob(t *testing.T) {
	setupPreviewTestDB(t)
	t.Setenv("LASTINTEL", "on")
	t.Setenv("LASTINTEL_TOKEN", "tok")
	db.Exec(`UPDATE settings SET alliance_tag = 'ALP', our_server_id = 7`)
	oldRoster, oldHistory := lastIntelRoster, lastIntelHistory
	t.Cleanup(func() { lastIntelRoster, lastIntelHistory = oldRoster, oldHistory })
	lastIntelRoster = func(context.Context, string, int) (*lastintel.Roster, error) {
		return &lastintel.Roster{Members: []lastintel.RosterMember{{UID: "u1", Name: "leader"}, {UID: "u2", Name: "Stranger"}}}, nil
	}
	day := time.Now().UTC().Truncate(24 * time.Hour)
	at := func(back, hour int) time.Time { return day.AddDate(0, 0, -back).Add(time.Duration(hour) * time.Hour) }
	lastIntelHistory = func(_ context.Context, id string, hours int) ([]lastintel.Series, error) {
		if id != "u1" || hours != 720 {
			t.Errorf("asked %s for %d", id, hours)
		}
		return []lastintel.Series{
			{Stat: "power", Points: []lastintel.Point{{At: at(3, 5), Value: 10}, {At: at(3, 20), Value: 11},
				{At: at(2, 5), Value: 12}, {At: at(2, 20), Value: 13}, {At: at(0, 0), Value: 99}}},
			{Stat: "hq", Points: []lastintel.Point{{At: at(3, 6), Value: 30}, {At: at(2, 6), Value: 31}}},
		}, nil
	}
	var member int
	db.QueryRow(`SELECT id FROM members WHERE name = 'Leader'`).Scan(&member)
	db.Exec(`DELETE FROM hq_level_history`)
	db.Exec(`INSERT INTO hq_level_history (member_id, hq_level) VALUES (?, 32)`, member)

	job := &lastIntelHistoryJob{actor: jobActor{UserID: 1, Username: "admin"}}
	items, err := job.Plan(context.Background())
	if err != nil || len(items) != 1 || items[0].RefID != member {
		t.Fatalf("plan = %+v, %v", items, err)
	}
	for i, want := range []int{2, 0} { // the second run adds nothing
		step, err := job.Step(context.Background(), items[0])
		if err != nil || step.Counters["days"] != want {
			t.Fatalf("run %d = %+v, %v", i, step, err)
		}
	}
	list := func(q string) (s string) {
		db.QueryRow(q, member).Scan(&s)
		return
	}
	if got := list(`SELECT GROUP_CONCAT(power || '@' || strftime('%H', recorded_at)) FROM (SELECT * FROM power_history WHERE member_id = ? AND source = 'lastintel' ORDER BY recorded_at)`); got != "10@05,13@20" {
		t.Errorf("power history = %s", got)
	}
	if got := list(`SELECT GROUP_CONCAT(hq_level) FROM (SELECT * FROM hq_level_history WHERE member_id = ? ORDER BY recorded_at)`); got != "30,31,32" {
		t.Errorf("hq history = %s", got)
	}
	if lastIntelPageFor(&AuthUser{ID: 2, Rank: "R5"}) {
		t.Error("open to an officer")
	}
}

// The registry refresh and the Scout Report read lastintel while it is shared: the latest
// figures replace a row's, and no history, new row or member is stored.
func TestOtherAlliancesFromLastIntel(t *testing.T) {
	setupPreviewTestDB(t)
	t.Setenv("LASTINTEL_TOKEN", "tok")
	t.Setenv("LASTINTEL", "on")
	db.Exec(`UPDATE settings SET alliance_tag = 'ALP', our_server_id = 7`)
	db.Exec(`INSERT INTO external_alliances (tag, name, server, power, kills, member_count) VALUES
		('BET', 'Old', 9, 1, 2, 3), ('GON', 'Gone', 9, 1, 2, 3), ('NOS', 'No server', NULL, 1, 2, 3), ('BET', 'Namesake', 10, 1, 2, 3)`)
	n := func(v int64) *int64 { return &v }
	beta := &lastintel.Roster{URL: "https://lastintel.io/a/b", Name: "Beta", Tag: "BET", ServerID: 9, Power: n(500), Kills: n(60), Count: 2, MaxMember: 100, Day: "2026-12-20",
		Members: []lastintel.RosterMember{{Name: "One", Rank: 5, Power: n(300), Kills: n(40), HQLevel: n(30), HeroPowerEst: n(90), Country: "DE"}, {Name: "Two", Power: n(200)}}}
	oldRoster, oldByID := lastIntelRoster, lastIntelRosterByID
	lastIntelRoster = func(_ context.Context, tag string, server int) (*lastintel.Roster, error) {
		if tag == "BET" && server == 9 {
			return beta, nil
		}
		return nil, nil
	}
	lastIntelRosterByID = func(_ context.Context, id string) (*lastintel.Roster, error) {
		return &lastintel.Roster{Name: "Us", Tag: "ALP", ServerID: 7, Power: n(1)}, nil
	}
	t.Cleanup(func() { lastIntelRoster, lastIntelRosterByID = oldRoster, oldByID })

	row := func(id int) (name string, power, kills, members int64, marked bool) {
		if err := db.QueryRow(`SELECT name, power, kills, member_count, lastintel_at IS NOT NULL FROM external_alliances WHERE id = ?`, id).
			Scan(&name, &power, &kills, &members, &marked); err != nil {
			t.Fatal(err)
		}
		return
	}
	job := &extGatherJob{}
	items, err := job.Plan(context.Background())
	if err != nil || len(items) != 3 {
		t.Fatalf("plan = %v, %v; want the 3 rows with a server", items, err)
	}
	for _, it := range items {
		step, err := job.Step(context.Background(), it)
		if err != nil {
			t.Fatal(err)
		}
		if want := map[bool]string{true: "done", false: "skip"}[it.RefID == 1]; step.State != want {
			t.Errorf("row %d = %q, want %q", it.RefID, step.State, want)
		}
	}
	if name, p, k, m, marked := row(1); name != "Beta" || p != 500 || k != 60 || m != 2 || !marked {
		t.Errorf("refreshed row = %s %d %d %d %v", name, p, k, m, marked)
	}
	if name, p, _, _, marked := row(4); name != "Namesake" || p != 1 || marked {
		t.Errorf("the namesake on another server changed: %s %d %v", name, p, marked)
	}

	router := buildRouter()
	report := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/external-alliances/report", strings.NewReader(body))
		req.AddCookie(sessionCookie(t, 1, ""))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	beta.Power = n(700)
	w := report(`{"tag":"BET","server":9}`)
	for _, want := range []string{`"name":"One"`, `"kills":40`, `"hero_power":90,`, `"hero_estimated":true`, `"country":"DE"`, `"in_registry":true`, `"source_url":"https://lastintel.io/a/b"`, `"fetched_at":"`} {
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("report = %d, lacks %s: %s", w.Code, want, w.Body)
		}
	}
	if _, p, _, _, _ := row(1); p != 700 {
		t.Errorf("report left power at %d", p)
	}
	if w := report(`{"tag":"XXX","server":9}`); w.Code != 404 {
		t.Errorf("unknown alliance = %d", w.Code)
	}
	if w := report(`{"lastintel_id":"us"}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"is_own":true`) {
		t.Errorf("own alliance = %d %s", w.Code, w.Body)
	}
	var rows, history int
	db.QueryRow(`SELECT (SELECT COUNT(*) FROM external_alliances), (SELECT COUNT(*) FROM alliance_stats_history)`).Scan(&rows, &history)
	if rows != 4 || history != 0 {
		t.Errorf("%d registry rows and %d history rows, want 4 and 0", rows, history)
	}
}
