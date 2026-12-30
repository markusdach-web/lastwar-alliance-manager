package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A lineup is saved with the teams, replaced as a whole, and left alone by a request without one.
func TestTeamLineups(t *testing.T) {
	f := setupMobileTestDB(t)
	heroes, err := loadHeroes()
	if err != nil || len(heroes) < 5 {
		t.Fatalf("%d heroes, %v", len(heroes), err)
	}
	a, b := heroes[0].ID, heroes[1].ID
	save := func(l *teamLineups) *httptest.ResponseRecorder {
		body, _ := json.Marshal(teamsRequest{Heroes: l})
		w := httptest.NewRecorder()
		saveTeams(w, asTestAdmin(httptest.NewRequest("PUT", "/", strings.NewReader(string(body)))), f.other)
		return w
	}
	stored := func() teamLineups {
		t.Helper()
		all, err := memberLineups()
		if err != nil {
			t.Fatal(err)
		}
		return all[f.other]
	}

	want := teamLineups{{a, 0, 0, 0, b}}
	if w := save(&want); w.Code != http.StatusNoContent || stored() != want {
		t.Fatalf("save: %d %s, stored %v", w.Code, w.Body, stored())
	}
	if n := countRows(t, `SELECT COUNT(*) FROM activity_log WHERE details LIKE '%T1 heroes: `+heroes[0].Name+`, `+heroes[1].Name+`%'`); n != 1 {
		t.Error("the lineup is not in the activity log")
	}
	if w := save(nil); w.Code != http.StatusNoContent || stored() != want {
		t.Errorf("a request without a lineup changed it: %d %v", w.Code, stored())
	}
	// The two change places across teams.
	want = teamLineups{{b}, {a}}
	if w := save(&want); w.Code != http.StatusNoContent || stored() != want {
		t.Errorf("move: %d %v", w.Code, stored())
	}
	for _, bad := range []teamLineups{{{a, a}}, {{a}, {a}}, {{99999}}, {{-1}}} {
		if w := save(&bad); w.Code != http.StatusBadRequest || stored() != want {
			t.Errorf("%v: %d, stored %v", bad, w.Code, stored())
		}
	}
}

func TestSaveHeroAndPicture(t *testing.T) {
	setupMobileTestDB(t)
	png := "\x89PNG\r\n\x1a\n-not-really-"
	send := func(query, body string) int {
		w := httptest.NewRecorder()
		saveHero(w, asTestAdmin(httptest.NewRequest("POST", "/api/heroes?"+query, strings.NewReader(body))))
		return w.Code
	}
	for q, want := range map[string]int{"name=kimberly": 200, "name=Newcomer&type=Missile": 200, "name=": 400, "name=X&type=Boat": 400} {
		if got := send(q, png); got != want {
			t.Errorf("%s: %d, want %d", q, got, want)
		}
	}
	if got := send("name=Newcomer", "just text"); got != 400 {
		t.Errorf("text as a picture: %d", got)
	}
	if got := send("name=Kimberly", ""); got != 200 {
		t.Errorf("no picture: %d", got)
	}
	heroes, err := loadHeroes()
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, h := range heroes {
		if h.Name == "Kimberly" && h.Type == "Tank" && h.Picture != "" || h.Name == "Newcomer" && h.Type == "Missile" && h.Picture != "" {
			seen++
		}
	}
	if seen != 2 {
		t.Errorf("Kimberly and Newcomer should keep type and picture: %+v", heroes)
	}
}
