package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Gorilla and drone are saved with the teams; a request without them leaves them alone, and
// all zeros removes the row.
func TestCompanions(t *testing.T) {
	f := setupMobileTestDB(t)
	check := func(what string, send *companionLevels, code int, want companionLevels) {
		t.Helper()
		body, _ := json.Marshal(teamsRequest{Companions: send})
		w := httptest.NewRecorder()
		saveTeams(w, asTestAdmin(httptest.NewRequest("PUT", "/", strings.NewReader(string(body)))), f.other)
		all, err := memberCompanions()
		if err != nil {
			t.Fatal(err)
		}
		var got companionLevels
		if all[f.other] != nil {
			got = *all[f.other]
		}
		if w.Code != code || got != want {
			t.Errorf("%s: %d %s, stored %v", what, w.Code, w.Body, got)
		}
	}

	var first companionLevels
	first.Gorilla.Level = 12
	first.Gorilla.Skills = [4]int{heroSkillMax, 10, 0, 3}
	first.Gorilla.Stars = [4]int{3, 6, 2, 0}
	first.Gorilla.Training = [3]int{101, 102, 103}
	first.Drone.Level = 150
	first.Drone.Parts = [6]int{1, 2, 3, 4, 5, 6}
	first.Drone.Chips[1] = [4]int{10, 4, 3, 0}
	check("save", &first, http.StatusNoContent, first)
	if n := countRows(t, `SELECT COUNT(*) FROM activity_log WHERE details LIKE '%gorilla: level 12, skills Max/10/0/3, skill stars 3/6/2/0, training 101/102/103; drone: level 150, components 1/2/3/4/5/6, chip stars 0/0/0/0 10/4/3/0 %'`); n != 1 {
		t.Error("gorilla and drone are not in the activity log")
	}
	check("absent", nil, http.StatusNoContent, first)
	for _, spoil := range []func(*companionLevels){
		func(c *companionLevels) { c.Gorilla.Level = -1 },
		func(c *companionLevels) { c.Gorilla.Training[2] = 1000 },
		func(c *companionLevels) { c.Gorilla.Skills[0] = 41 },
		func(c *companionLevels) { c.Gorilla.Stars[1] = 7 },
		func(c *companionLevels) { c.Drone.Parts[5] = -1 },
		func(c *companionLevels) { c.Drone.Chips[3][3] = 11 },
	} {
		bad := first
		spoil(&bad)
		check("bad", &bad, http.StatusBadRequest, first)
	}
	check("clear", &companionLevels{}, http.StatusNoContent, companionLevels{})
	if n := countRows(t, `SELECT COUNT(*) FROM member_companions`); n != 0 {
		t.Error("an empty row was kept")
	}
}
