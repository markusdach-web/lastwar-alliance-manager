package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestMemberMapSaveAndDelete(t *testing.T) {
	setupFileTagsTestDB(t)
	if _, err := db.Exec(`INSERT INTO members (id, name, rank) VALUES (1, 'Alpha', 'R3'), (2, 'Gone', 'EX')`); err != nil {
		t.Fatal(err)
	}
	do := func(h http.HandlerFunc, id int, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("PUT", "/", strings.NewReader(body))
		r = mux.SetURLVars(r, map[string]string{"id": strconv.Itoa(id)})
		r = r.WithContext(context.WithValue(r.Context(), authUserKey, &AuthUser{ID: 10, Username: "r5user"}))
		w := httptest.NewRecorder()
		h(w, r)
		return w
	}
	for _, c := range []struct {
		body string
		want int
	}{
		{`{"country":"DE","postcode":"02625","place":"Bautzen"}`, 204},
		{`{"country":"DE","postcode":"","place":"Berlin"}`, 204},
		{`{"country":"FJ"}`, 204},
		{`{"country":"DE","postcode":"02625","place":"Berlin"}`, 400},
		{`{"country":"","place":"Berlin"}`, 400},
	} {
		if w := do(saveMemberLocation, 1, c.body); w.Code != c.want {
			t.Errorf("%s: got %d %s, want %d", c.body, w.Code, w.Body, c.want)
		}
	}
	if w := do(saveMemberLocation, 99, `{"country":"DE"}`); w.Code != 404 {
		t.Errorf("unknown member: %d", w.Code)
	}
	w := do(getMemberMap, 0, "")
	if b := w.Body.String(); !strings.Contains(b, `"country":"FJ"`) || !strings.Contains(b, `"lat":null`) || strings.Contains(b, "Gone") {
		t.Errorf("map lists active members with their latest place: %s", b)
	}
	var leaked int
	db.QueryRow(`SELECT COUNT(*) FROM activity_log WHERE entity_type = 'member_location' AND (is_sensitive = 0 OR details LIKE '%Berlin%')`).Scan(&leaked)
	if leaked != 0 {
		t.Error("a location change must log as sensitive and name no place")
	}
	if w := do(deleteMemberLocation, 1, ""); w.Code != 204 {
		t.Errorf("delete: %d %s", w.Code, w.Body)
	}
	if w := do(deleteMemberLocation, 1, ""); w.Code != 404 {
		t.Errorf("second delete: %d", w.Code)
	}
}
