package app

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTeamFromHeader(t *testing.T) {
	for h, want := range map[string]int{"KK T1": 1, "kk t4": 4, "T2": 2, "Team 3": 3, "KK T5": 0, "1": 0, "Power": 0, "Letzte Profilaktualisierung": 0} {
		if got := teamFromHeader(h); got != want {
			t.Errorf("%q = %d, want %d", h, got, want)
		}
	}
}

func TestParseTeamPower(t *testing.T) {
	for raw, want := range map[string]int64{
		"40.16": 40160000, "40,16": 40160000, "40.16M": 40160000, "41.2": 41200000, "52": 52000000,
		"40160000": 40160000, "40.160.000": 40160000, "40,160,000": 40160000,
		"": 0, "-": 0, "abc": 0, "0": 0,
	} {
		if got, ok := parseTeamPower(raw); got != want || ok != (want > 0) {
			t.Errorf("%q = %d %v, want %d", raw, got, ok, want)
		}
	}
}

func asTestAdmin(r *http.Request) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), authUserKey, &AuthUser{ID: 1, Username: "admin", IsAdmin: true}))
}

func previewCSV(t *testing.T, content string) (int, []DetectedMember) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "members.csv")
	fw.Write([]byte(content))
	mw.Close()
	r := httptest.NewRequest("POST", "/api/members/import", &body)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	importCSV(w, asTestAdmin(r))
	var res struct {
		Detected []DetectedMember `json:"detected_members"`
	}
	json.Unmarshal(w.Body.Bytes(), &res)
	return w.Code, res.Detected
}

// The German export: a byte-order mark, quoted headers, "Rang" and power in millions.
func TestImportGermanExportWithTeams(t *testing.T) {
	setupMobileTestDB(t)
	comma := "\ufeff\"Name\",\"Rang\",\"KK T1\",\"KK T2\",\"KK T3\",\"KK T4\",\"Letzte Profilaktualisierung\"\n" +
		"\"Neu Eins\",\"R4\",\"40.16\",\"30.5\",\"20\",\"\",\"26.12.2026\"\n"
	semicolon := strings.ReplaceAll(strings.ReplaceAll(comma, ",", ";"), "40.16", "40,16")

	for name, content := range map[string]string{"comma": comma, "semicolon": semicolon} {
		code, got := previewCSV(t, content)
		if code != http.StatusOK || len(got) != 1 {
			t.Fatalf("%s: code %d, %d members", name, code, len(got))
		}
		m := got[0]
		if m.Name != "Neu Eins" || m.Rank != "R4" || m.TeamPowers != [teamCount]int64{40160000, 30500000, 20000000, 0} {
			t.Errorf("%s: %+v", name, m)
		}
	}

	_, got := previewCSV(t, comma)
	body, _ := json.Marshal(ConfirmRequest{Members: got})
	for i := 0; i < 2; i++ { // the second import changes nothing
		w := httptest.NewRecorder()
		confirmMemberUpdates(w, asTestAdmin(httptest.NewRequest("POST", "/api/members/import/confirm", bytes.NewReader(body))))
		if w.Code != http.StatusOK {
			t.Fatalf("confirm: %d %s", w.Code, w.Body.String())
		}
	}
	var id int
	db.QueryRow(`SELECT id FROM members WHERE name = 'Neu Eins'`).Scan(&id)
	if n := countRows(t, `SELECT COUNT(*) FROM team_power_history`); n != 3 {
		t.Errorf("team rows = %d, want 3", n)
	}
	if n := countRows(t, `SELECT COUNT(*) FROM squad_power_history WHERE power = 40160000`); n != 1 {
		t.Errorf("main squad rows = %d, want 1", n)
	}
	latest, err := latestTeamPowers()
	if err != nil || latest[id] != [teamCount]int64{40160000, 30500000, 20000000, 0} {
		t.Errorf("latest = %v, %v", latest[id], err)
	}

	tx, _ := db.Begin()
	if err := deleteMemberTx(tx, id); err != nil {
		t.Fatal(err)
	}
	tx.Commit()
	if n := countRows(t, `SELECT COUNT(*) FROM team_power_history`); n != 0 {
		t.Errorf("%d team rows remain after the delete", n)
	}
}

// A member with an account saves their own teams; T1 becomes the primary squad.
func TestSaveTeams(t *testing.T) {
	f := setupMobileTestDB(t)
	save := func(body string) *httptest.ResponseRecorder {
		r := asTestAdmin(httptest.NewRequest("PUT", "/api/profile/me/teams", strings.NewReader(body)))
		getAuthUser(r).MemberID = &f.other
		w := httptest.NewRecorder()
		updateProfileTeams(w, r)
		return w
	}
	good := `{"powers":[40160000,30000000,0,5000000],"types":["Tank Hybrid","Missile","","Aircraft Hybrid"]}`
	for i := 0; i < 2; i++ {
		if w := save(good); w.Code != http.StatusNoContent {
			t.Fatalf("save: %d %s", w.Code, w.Body.String())
		}
	}
	if n := countRows(t, `SELECT COUNT(*) FROM team_power_history`); n != 3 {
		t.Errorf("power rows = %d, want 3", n)
	}
	var squad string
	db.QueryRow(`SELECT squad_type FROM members WHERE id = ?`, f.other).Scan(&squad)
	if squad != "Tank" {
		t.Errorf("primary squad = %q, want Tank", squad)
	}
	types, err := teamTypes()
	if err != nil || types[f.other] != [teamCount]string{"Tank Hybrid", "Missile", "", "Aircraft Hybrid"} {
		t.Errorf("types = %v, %v", types[f.other], err)
	}
	for _, bad := range []string{`{"types":["Hybrid"]}`, `{"powers":[-1]}`} {
		if w := save(bad); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400", bad, w.Code)
		}
	}
}

func confirmRoster(t *testing.T, req ConfirmRequest) ConfirmResult {
	t.Helper()
	body, _ := json.Marshal(req)
	w := httptest.NewRecorder()
	confirmMemberUpdates(w, asTestAdmin(httptest.NewRequest("POST", "/api/members/import/confirm", bytes.NewReader(body))))
	if w.Code != http.StatusOK {
		t.Fatalf("confirm: %d %s", w.Code, w.Body.String())
	}
	var res ConfirmResult
	json.Unmarshal(w.Body.Bytes(), &res)
	return res
}

// Dated rosters: oldest first builds the roster, and a file older than what is stored
// only fills in history.
func TestImportDatedRosters(t *testing.T) {
	setupMobileTestDB(t)
	member := func(rank string, t1, t2 int64) []DetectedMember {
		return []DetectedMember{{Name: "Alt", Rank: rank, SquadPower: t1, TeamPowers: [teamCount]int64{t1, t2}}}
	}
	day := func(n int) string { return gameNow().AddDate(0, 0, n).Format("2006-01-02") }

	if res := confirmRoster(t, ConfirmRequest{Members: member("R3", 40e6, 30e6), Source: "csv", AsOf: day(-20)}); res.Added != 1 || res.Readings != 2 {
		t.Errorf("first: %+v", res)
	}
	if res := confirmRoster(t, ConfirmRequest{Members: member("R4", 44e6, 30e6), Source: "csv", AsOf: day(-2)}); res.Updated != 1 || res.Readings != 1 {
		t.Errorf("second: %+v", res)
	}

	// Between the two, with an outdated rank, a member since gone, a rename and a removal.
	var id int
	var joined, rank string
	db.QueryRow(`SELECT id FROM members WHERE name = 'Alt'`).Scan(&id)
	old := append(member("R1", 42e6, 30e6), DetectedMember{Name: "Weg", Rank: "R3", TeamPowers: [teamCount]int64{1e6}})
	res := confirmRoster(t, ConfirmRequest{Members: old, Source: "csv", AsOf: day(-10),
		RemoveMemberIDs: []int{id}, Renames: []RenameInfo{{OldName: "Alt", NewName: "Neu"}}})
	if res.Added+res.Updated+res.Removed != 0 || res.Readings != 1 {
		t.Errorf("backfill: %+v", res)
	}
	db.QueryRow(`SELECT rank, date(joined_at) FROM members WHERE name = 'Alt'`).Scan(&rank, &joined)
	if rank != "R4" || joined != day(-20) {
		t.Errorf("rank %q joined %q, want R4 and %s", rank, joined, day(-20))
	}
	if n := countRows(t, `SELECT COUNT(*) FROM members WHERE name IN ('Weg', 'Neu')`); n != 0 {
		t.Errorf("backfill changed the roster")
	}
	if latest, _ := latestTeamPowers(); latest[id][0] != 44e6 {
		t.Errorf("latest T1 = %d, want the newest file's", latest[id][0])
	}
	if n := countRows(t, `SELECT COUNT(*) FROM squad_power_history WHERE source = 'csv' AND power IN (40000000, 42000000, 44000000)`); n != 3 {
		t.Errorf("main squad rows = %d, want 3", n)
	}

	// T4 is new today: it raises the total, not the growth.
	now := member("R4", 45e6, 30e6)
	now[0].TeamPowers[3] = 10e6
	confirmRoster(t, ConfirmRequest{Members: now, Source: "csv"})
	w := httptest.NewRecorder()
	getTeamPowerHistory(w, httptest.NewRequest("GET", "/api/team-power-history", nil))
	var stats []TeamPowerStat
	json.Unmarshal(w.Body.Bytes(), &stats)
	if len(stats) != 1 || stats[0].Total != 85e6 || stats[0].Delta7d == nil || *stats[0].Delta7d != 3e6 || stats[0].Delta30d != nil {
		t.Errorf("stats: %s", w.Body.String())
	}

	body, _ := json.Marshal(ConfirmRequest{AsOf: day(2)})
	w = httptest.NewRecorder()
	confirmMemberUpdates(w, asTestAdmin(httptest.NewRequest("POST", "/", bytes.NewReader(body))))
	if w.Code != http.StatusBadRequest {
		t.Errorf("future date: %d, want 400", w.Code)
	}
}
