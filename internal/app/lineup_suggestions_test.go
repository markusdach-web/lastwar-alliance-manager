package app

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// An officer's suggestion leaves the member's lineup alone until the member accepts it, and
// a member reaches only their own suggestions.
func TestLineupSuggestions(t *testing.T) {
	f := setupMobileTestDB(t)
	heroes, err := loadHeroes()
	if err != nil {
		t.Fatal(err)
	}
	a, b := heroes[0].ID, heroes[1].ID
	mustExec(t, `INSERT INTO member_team_heroes (member_id, team, slot, hero_id) VALUES (?, 1, 1, ?)`, f.other, a)
	own := teamLineups{{a}}
	want := teamLineups{{b, a}}

	// as = the member who asks on /api/profile/me; 0 = an officer on /api/members/{id}.
	call := func(method, query, body string, member, as int) *httptest.ResponseRecorder {
		r := asTestAdmin(httptest.NewRequest(method, "/?"+query, strings.NewReader(body)))
		if as > 0 {
			getAuthUser(r).MemberID = &as
		} else {
			r = mux.SetURLVars(r, map[string]string{"id": fmt.Sprint(member)})
		}
		w := httptest.NewRecorder()
		switch {
		case method == "GET":
			getLineupSuggestions(w, r)
		case method == "DELETE":
			deleteLineupSuggestion(w, r)
		case as > 0:
			acceptLineupSuggestion(w, r)
		default:
			createLineupSuggestion(w, r)
		}
		return w
	}
	create := func(l teamLineups, note string) int {
		body, _ := json.Marshal(map[string]any{"heroes": l, "note": note})
		return call("POST", "", string(body), f.other, 0).Code
	}
	list := func(as int) []lineupSuggestion {
		t.Helper()
		var out []lineupSuggestion
		if err := json.Unmarshal(call("GET", "", "", f.other, as).Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	stored := func() teamLineups {
		t.Helper()
		all, err := memberLineups()
		if err != nil {
			t.Fatal(err)
		}
		return all[f.other]
	}

	for what, got := range map[string]int{
		"same lineup": create(own, ""), "twice": create(teamLineups{{a, a}}, ""), "unknown": create(teamLineups{{99999}}, ""),
		"long note": create(want, strings.Repeat("x", 501)),
	} {
		if got != 400 {
			t.Errorf("%s: %d, want 400", what, got)
		}
	}
	if got := create(want, " try it "); got != 201 {
		t.Fatalf("create: %d", got)
	}
	s := list(f.other)
	if len(s) != 1 || s[0].Heroes != want || s[0].Note != "try it" || s[0].Author == "" || len(list(0)) != 1 {
		t.Fatalf("listed %+v", s)
	}
	if stored() != own {
		t.Errorf("a suggestion changed the lineup: %v", stored())
	}
	id := fmt.Sprintf("suggestion=%d", s[0].ID)
	if len(list(f.r3Member)) != 0 || call("POST", id, "", 0, f.r3Member).Code != 404 || call("DELETE", id, "", 0, f.r3Member).Code != 404 {
		t.Error("another member reached the suggestion")
	}
	if got := call("POST", id, "", 0, f.other).Code; got != 204 || stored() != want || len(list(0)) != 0 {
		t.Errorf("accept: %d, lineup %v, %d left", got, stored(), len(list(0)))
	}
	for range maxLineupSuggestions {
		create(own, "")
	}
	if got := create(own, ""); got != 409 {
		t.Errorf("one too many: %d", got)
	}
	if got := call("DELETE", fmt.Sprintf("suggestion=%d", list(0)[0].ID), "", f.other, 0).Code; got != 204 || len(list(0)) != maxLineupSuggestions-1 {
		t.Errorf("delete: %d, %d left", got, len(list(0)))
	}
}
