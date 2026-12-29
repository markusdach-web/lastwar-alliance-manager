package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestWikiThroughTheRouter(t *testing.T) {
	setupMobileTestDB(t)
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
	list := func(path string) (p []WikiPage) {
		t.Helper()
		if err := json.Unmarshal([]byte(call("GET", path, "", 200)), &p); err != nil {
			t.Fatal(err)
		}
		return p
	}

	call("POST", "/api/wiki", `{"title":" "}`, 400)
	call("POST", "/api/wiki", `{"title":"a]b"}`, 400)
	call("POST", "/api/wiki", `{"title":"Rules","body":"one"}`, 200)
	call("POST", "/api/wiki", `{"title":"rules"}`, 409)
	call("POST", "/api/wiki", `{"title":"Start","body":"see [[Rules]]"}`, 200)

	pages := list("/api/wiki")
	if len(pages) != 2 || pages[0].Title != "Rules" || pages[0].UpdatedBy == "" {
		t.Fatalf("pages = %+v", pages)
	}
	rules := fmt.Sprintf("/api/wiki/%d", pages[0].ID)
	call("PUT", rules, `{"title":"House rules","body":"two","version":1}`, 200)
	call("PUT", rules, `{"title":"House rules","body":"stale","version":1}`, 409)
	if v := list(rules + "/versions"); len(v) != 2 || v[0].Body != "two" || v[1].Body != "one" {
		t.Errorf("versions = %+v", v)
	}
	if p := list("/api/wiki"); p[1].Body != "see [[House rules]]" {
		t.Errorf("a renamed page's links: %q", p[1].Body)
	}

	call("POST", "/api/wiki/images", "not a picture", 400)
	png := "\x89PNG\x0D\x0A\x1A\x0A"
	first := call("POST", "/api/wiki/images", png, 200)
	if again := call("POST", "/api/wiki/images", png, 200); again != first {
		t.Errorf("the same picture was stored twice: %s, %s", first, again)
	}
	call("POST", "/api/wiki/images", png+"2", 200)
	if got := call("GET", "/api/wiki/images/1", "", 200); got != png {
		t.Errorf("image = %q", got)
	}
	// Deleting a page clears old pictures nothing shows; one that is shown stays.
	call("POST", "/api/wiki", `{"title":"Map","body":"![](img:1)"}`, 200)
	db.Exec(`UPDATE wiki_images SET created_at = datetime('now', '-2 days')`)
	call("DELETE", rules, "", 204)
	call("DELETE", rules, "", 404)
	call("GET", "/api/wiki/images/1", "", 200)
	call("GET", "/api/wiki/images/2", "", 404)
	var left int
	db.QueryRow(`SELECT COUNT(*) FROM wiki_versions WHERE page_id = ?`, pages[0].ID).Scan(&left)
	if left != 0 {
		t.Errorf("%d versions left behind", left)
	}
}

func TestWikiPermissionsByRank(t *testing.T) {
	setupMobileTestDB(t)
	if store == nil {
		initSessionStore()
	}
	for rank, want := range map[string][2]int{"R1": {403, 403}, "R3": {200, 403}, "R4": {200, 200}} {
		c := sessionCookie(t, 1, rank)
		if w := serveRouter(t, "GET", "/api/wiki", "", c); w.Code != want[0] {
			t.Errorf("%s read = %d, want %d", rank, w.Code, want[0])
		}
		if w := serveRouter(t, "POST", "/api/wiki", fmt.Sprintf(`{"title":"by %s"}`, rank), c); w.Code != want[1] {
			t.Errorf("%s write = %d %s, want %d", rank, w.Code, strings.TrimSpace(w.Body.String()), want[1])
		}
	}
}
