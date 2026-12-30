package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestStormBanCovers(t *testing.T) {
	b := StormBan{From: "2026-12-14", To: "2026-12-20", Desert: true}
	for _, c := range []struct {
		kind, date string
		want       bool
	}{
		{"DS", "2026-12-18", true},
		{"DS", "2026-12-11", false},
		{"DS", "2026-12-25", false},
		{"CS", "2026-12-17", false},
	} {
		if got := b.covers(c.kind, c.date); got != c.want {
			t.Errorf("covers(%s, %s) = %v", c.kind, c.date, got)
		}
	}
	// One day is enough: the ban's last day is the Monday of the battle's week.
	if b.To = "2026-12-21"; !b.covers("DS", "2026-12-25") {
		t.Error("a ban ending on Monday must cover that week")
	}
}

func TestCheckStormWeek(t *testing.T) {
	slot := func(tf, role string, pos, id int) StormWeekSlot {
		return StormWeekSlot{TaskForce: tf, Role: role, Position: pos, MemberID: id}
	}
	for _, c := range []struct {
		name  string
		slots []StormWeekSlot
		want  string
	}{
		{"both teams", []StormWeekSlot{slot("A", "starter", 20, 1), slot("B", "sub", 10, 2)}, ""},
		{"no 11th substitute", []StormWeekSlot{slot("A", "sub", 11, 1)}, "Unknown place"},
		{"unknown role", []StormWeekSlot{slot("A", "x", 1, 1)}, "Unknown place"},
		{"unknown team", []StormWeekSlot{slot("C", "sub", 1, 1)}, "Unknown place"},
		{"place twice", []StormWeekSlot{slot("A", "sub", 1, 1), slot("A", "sub", 1, 2)}, "only one member"},
		{"member in both teams", []StormWeekSlot{slot("A", "sub", 1, 1), slot("B", "sub", 1, 1)}, "only once"},
	} {
		msg := checkStormWeek(&StormWeek{Slots: c.slots})
		if (c.want == "") != (msg == "") || !strings.Contains(msg, c.want) {
			t.Errorf("%s: %q", c.name, msg)
		}
	}
}

func TestStormWeeksThroughTheRouter(t *testing.T) {
	f := setupMobileTestDB(t)
	if store == nil {
		initSessionStore()
	}
	admin := sessionCookie(t, 1, "")
	call := func(method, path, body string, want int) string {
		t.Helper()
		w := serveRouter(t, method, path, body, admin)
		if w.Code != want {
			t.Fatalf("%s %s = %d %s, want %d", method, path, w.Code, w.Body, want)
		}
		return w.Body.String()
	}
	newWeek := func(kind, date string) (id int) {
		t.Helper()
		var res struct{ ID int }
		json.Unmarshal([]byte(call("POST", "/api/storm-weeks", fmt.Sprintf(`{"kind":%q,"battle_date":%q}`, kind, date), 201)), &res)
		return res.ID
	}
	call("POST", "/api/storm-weeks", `{"kind":"DS","battle_date":"2026-12-17"}`, 400) // a Thursday
	newWeek("CS", "2026-12-17")
	first, second := newWeek("DS", "2026-12-18"), newWeek("DS", "2026-12-25")
	call("POST", "/api/storm-weeks", `{"kind":"DS","battle_date":"2026-12-25"}`, 409)

	lineup := func(version int, role string, absent bool) string {
		return fmt.Sprintf(`{"version":%d,"result_a":"win","slots":[{"task_force":"A","role":%q,"position":1,"member_id":%d,"absent":%v}]}`,
			version, role, f.r3Member, absent)
	}
	path := func(id int) string { return fmt.Sprintf("/api/storm-weeks/%d", id) }
	call("PUT", path(first), lineup(1, "starter", true), 200)
	call("PUT", path(first), lineup(1, "starter", false), 409) // the page's version is old
	call("PUT", path(second), lineup(1, "sub", false), 200)
	call("PUT", path(second), `{"version":2,"slots":[{"task_force":"A","role":"sub","position":1,"member_id":99999}]}`, 409)

	// The map: a starter's position is stored and logged, and belongs to its own storm.
	post := func(version int, role, post string) string {
		return fmt.Sprintf(`{"version":%d,"slots":[{"task_force":"A","role":%q,"position":1,"member_id":%d,"post":%q}]}`, version, role, f.r3Member, post)
	}
	third, canyon := newWeek("DS", "2027-01-01"), newWeek("CS", "2026-12-31")
	call("PUT", path(third), post(1, "starter", "nowhere"), 400)
	call("PUT", path(third), post(1, "sub", "arsenal"), 400)
	call("PUT", path(canyon), post(1, "starter", "arsenal"), 400)
	call("PUT", path(third), post(1, "starter", "arsenal"), 200)
	if b := call("GET", path(third), "", 200); !strings.Contains(b, `"post":"arsenal"`) {
		t.Errorf("post not stored: %s", b)
	}
	call("PUT", path(third), post(2, "starter", "nuclear_silo"), 200)
	if n := countT(t, `SELECT COUNT(*) FROM activity_log WHERE details LIKE '%Arsenal → Nuclear Silo%'`); n != 1 {
		t.Errorf("%d log rows for a changed position, want 1", n)
	}
	call("PUT", path(third), post(3, "starter", "virus_lab"), 400)
	call("PUT", path(canyon), post(1, "starter", "virus_lab"), 200)

	// A floater field holds three starters of a team, and the map shows T1 to T3.
	floaters := func(version, n int) string {
		var slots []string
		for i := 1; i <= n; i++ {
			mustExecT(t, fmt.Sprintf(`INSERT OR IGNORE INTO members (id, name, rank) VALUES (%d, 'Floater %d', 'R1')`, 900+i, i))
			slots = append(slots, fmt.Sprintf(`{"task_force":"A","role":"starter","position":%d,"member_id":%d,"post":"floater_left"}`, i, 900+i))
		}
		return fmt.Sprintf(`{"version":%d,"slots":[%s]}`, version, strings.Join(slots, ","))
	}
	call("PUT", path(canyon), floaters(2, 4), 400)
	call("PUT", path(canyon), floaters(2, 3), 200)
	mustExecT(t, `INSERT INTO team_power_history (member_id, team, power) VALUES (901, 1, 51), (901, 2, 42), (901, 3, 33)`)
	mustExecT(t, `UPDATE rank_permissions SET permissions = json_set(permissions, '$.view_storm', json('true'), '$.manage_storm', json('false')) WHERE rank = 'R3'`)
	if b := serveRouter(t, "GET", path(canyon), "", sessionCookie(t, 1, "R3")).Body.String(); !strings.Contains(b, `"t1":51,"t2":42,"t3":33`) {
		t.Errorf("a viewer's canyon week has no T1 to T3: %s", b)
	}
	call("DELETE", path(third), "", 204)
	call("DELETE", path(canyon), "", 204)

	member := func() (m StormMember) {
		t.Helper()
		var res struct{ Members []StormMember }
		json.Unmarshal([]byte(call("GET", path(second), "", 200)), &res)
		for _, x := range res.Members {
			if x.ID == f.r3Member {
				return x
			}
		}
		t.Fatal("member missing from the week")
		return
	}
	if m := member(); m.Counted != 0 || m.Starts != 1 || m.Subs != 0 {
		t.Errorf("before booking: %+v", m)
	}
	call("POST", path(first)+"/apply", `{"applied":true}`, 204)
	call("POST", "/api/storm-bans", fmt.Sprintf(`{"member_id":%d,"from":"2026-12-22","to":"2026-12-22","desert":true}`, f.r3Member), 201)
	if m := member(); m.Counted != 1 || m.Absent != 1 || !m.Banned {
		t.Errorf("after booking and a ban: %+v", m)
	}
	if b := call("GET", "/api/storm-weeks/reliability?kind=DS", "", 200); !strings.Contains(b, `"starts":1,"subs":1,"counted":1,"absent":1`) {
		t.Errorf("reliability = %s", b)
	}

	roles, err := stormWeekRoles(db, "DS", "2026-12-18", "A")
	if err != nil || len(roles) != 1 || roles[0].Role != "starter" {
		t.Errorf("roles = %+v, %v", roles, err)
	}

	// Someone who may only look sees names, not judgements.
	mustExecT(t, `UPDATE rank_permissions SET permissions = json_set(permissions, '$.view_storm', json('true'), '$.manage_storm', json('false')) WHERE rank = 'R3'`)
	viewer := sessionCookie(t, 1, "R3")
	b := serveRouter(t, "GET", path(first), "", viewer).Body.String()
	if !strings.Contains(b, `"result_a":"win"`) || strings.Contains(b, `"absent":true`) || strings.Contains(b, `"absent":1`) {
		t.Errorf("viewer sees %s", b)
	}
	for _, p := range []string{"/api/storm-weeks/reliability?kind=DS", "/api/storm-bans"} {
		if w := serveRouter(t, "GET", p, "", viewer); w.Code != 403 {
			t.Errorf("viewer GET %s = %d", p, w.Code)
		}
	}
	if w := serveRouter(t, "GET", "/canyon-storm", "", viewer); w.Code != 200 || strings.Contains(w.Body.String(), "sw-ban-form") {
		t.Errorf("viewer page = %d", w.Code)
	}

	call("DELETE", path(first), "", 204)
	if n := countT(t, fmt.Sprintf(`SELECT COUNT(*) FROM storm_week_slots WHERE week_id = %d`, first)); n != 0 {
		t.Error("slots left behind")
	}
}
