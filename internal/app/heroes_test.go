package app

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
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
	if got := send("name=Kimberly&look=30", png+"30"); got != 200 {
		t.Errorf("level 30 picture: %d", got)
	}
	for query, want := range map[string]string{"": png, "look=30": png + "30"} {
		w := httptest.NewRecorder()
		getHeroPicture(w, mux.SetURLVars(httptest.NewRequest("GET", "/?"+query, nil), map[string]string{"id": "1"}))
		if w.Body.String() != want {
			t.Errorf("picture %q: %d %q", query, w.Code, w.Body)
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

// Hero levels are saved with the teams; a request without them leaves them alone, and a
// hero sent without any level loses its row.
func TestHeroLevels(t *testing.T) {
	f := setupMobileTestDB(t)
	heroes, err := loadHeroes()
	if err != nil || len(heroes) < 2 {
		t.Fatalf("%d heroes, %v", len(heroes), err)
	}
	a, b := heroes[0].ID, heroes[1].ID
	save := func(l *heroLevels) *httptest.ResponseRecorder {
		body, _ := json.Marshal(teamsRequest{Levels: l})
		w := httptest.NewRecorder()
		saveTeams(w, asTestAdmin(httptest.NewRequest("PUT", "/", strings.NewReader(string(body)))), f.other)
		return w
	}
	check := func(what string, w *httptest.ResponseRecorder, code int, want heroLevels) {
		t.Helper()
		all, err := memberHeroLevels()
		if err != nil {
			t.Fatal(err)
		}
		if w.Code != code || !maps.Equal(all[f.other], want) {
			t.Errorf("%s: %d %s, stored %v", what, w.Code, w.Body, all[f.other])
		}
	}

	first := heroLevels{a: {Weapon: 30, Skills: [4]int{39, 39, 39, heroSkillMax}, Modules: [3]int{1, 2, 3}, Gear: [4]int{40, 30, 20, 10}, Stars: [4]int{5, 4, 3, 0}}, b: {Skills: [4]int{30, 0, 0, 0}}}
	check("save", save(&first), http.StatusNoContent, first)
	if n := countRows(t, `SELECT COUNT(*) FROM activity_log WHERE details LIKE '%`+heroes[0].Name+`: weapon 30, skills 39/39/39/Max, modules 1/2/3, equipment 40★5/30★4/20★3/10★0%'`); n != 1 {
		t.Error("the levels are not in the activity log")
	}
	check("absent", save(nil), http.StatusNoContent, first)
	for _, bad := range []heroLevels{{a: {Weapon: -1}}, {a: {Weapon: 101}}, {a: {Skills: [4]int{41}}}, {a: {Skills: [4]int{-2}}}, {a: {Modules: [3]int{-1}}}, {a: {Gear: [4]int{101}}}, {a: {Stars: [4]int{6}}}, {99999: {Weapon: 1}}} {
		check("bad", save(&bad), http.StatusBadRequest, first)
	}
	second := heroLevels{a: {Weapon: 31}}
	check("replace", save(&heroLevels{a: second[a], b: {}}), http.StatusNoContent, second)
}

func TestSaveHeroSkills(t *testing.T) {
	setupMobileTestDB(t)
	send := func(id, body string) int {
		w := httptest.NewRecorder()
		r := mux.SetURLVars(httptest.NewRequest("PUT", "/", strings.NewReader(body)), map[string]string{"id": id})
		saveHeroSkills(w, asTestAdmin(r))
		return w.Code
	}
	long := strings.Repeat("x", 61)
	for _, c := range []struct {
		id, body string
		want     int
	}{
		{"1", `{"skills":[" Erste ","Zweite","",""]}`, 204},
		{"99999", `{"skills":["a","","",""]}`, 404},
		{"1", `{"skills":["` + long + `","","",""]}`, 400},
		{"1", `nonsense`, 400},
	} {
		if got := send(c.id, c.body); got != c.want {
			t.Errorf("%s %s: %d, want %d", c.id, c.body, got, c.want)
		}
	}
	heroes, err := loadHeroes()
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range heroes {
		if h.ID == 1 && h.Skills != [4]string{"Erste", "Zweite"} {
			t.Errorf("stored %q", h.Skills)
		}
	}
}
