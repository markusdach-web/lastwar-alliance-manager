package app

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// openRoutes need no session, or belong to signing in and out; they are not this gate's.
var openRoutes = regexp.MustCompile(`^/(login|setup|invite|reset-password|wopi|api/(health|login|logout|setup|force-change-password|demo|mobile/login)|accountability/report$)`)

// A rank without view_alliance reaches its own profile and nothing else, over every
// registered route, although it still holds other keys.
func TestProfileOnlyRankReachesNothingElse(t *testing.T) {
	setupPreviewTestDB(t)
	if _, err := db.Exec(`UPDATE rank_permissions SET permissions =
		json_set(permissions, '$.view_alliance', json('false'), '$.manage_members', json('true'), '$.manage_settings', json('true'),
		'$.view_wiki', json('false'), '$.manage_wiki', json('false'))
		WHERE rank = 'R3'`); err != nil {
		t.Fatal(err)
	}
	router := buildRouter()
	cookie, token := sessionCookie(t, 3, ""), mobileToken(t, 3)
	serve := func(method, path string, c *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		if strings.HasPrefix(path, "/api/mobile/") {
			req.Header.Set("Authorization", "Bearer "+token)
		} else {
			req.AddCookie(c)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	param := regexp.MustCompile(`\{[^}]*\}`)
	checked := 0
	router.Walk(func(route *mux.Route, _ *mux.Router, _ []*mux.Route) error {
		tpl, err := route.GetPathTemplate()
		methods, merr := route.GetMethods()
		if err != nil || merr != nil || openRoutes.MatchString(tpl) || strings.HasSuffix(tpl, ".html") || tpl == "/profile" {
			return nil
		}
		path := param.ReplaceAllString(tpl, "1")
		for _, m := range methods {
			if profileOnlyRoutes[m+" "+path] || m == "GET" && path == "/api/heroes/1/picture" {
				continue
			}
			w := serve(m, path, cookie)
			want := http.StatusForbidden
			if strings.HasPrefix(path, "/api/import-key/") {
				want = http.StatusUnauthorized // opened by an import key, never by a session
			}
			if tpl == "/" {
				if w.Header().Get("Location") != "/profile" {
					t.Errorf("/ leads to %q, want /profile", w.Header().Get("Location"))
				}
			} else if w.Code != want {
				t.Errorf("%s %s = %d, want %d", m, path, w.Code, want)
			}
			checked++
		}
		return nil
	})
	if checked < 200 {
		t.Errorf("only %d routes checked", checked)
	}

	for _, p := range []string{"/profile", "/api/profile/me", "/api/participation/me", "/api/settings"} {
		if w := serve("GET", p, cookie); w.Code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", p, w.Code)
		}
	}
	page := serve("GET", "/profile", cookie).Body.String()
	for _, link := range []string{`href="/"`, `href="/members"`, `href="/settings"`} {
		if strings.Contains(page, link) {
			t.Errorf("the profile page links %s", link)
		}
	}
	if s := serve("GET", "/api/settings", cookie).Body.String(); !strings.Contains(s, "pwd_min_length") || strings.Contains(s, "login_message") {
		t.Errorf("settings for a profile-only user: %s", s)
	}

	// view_wiki opens the wiki to such a rank for reading, and nothing more.
	if strings.Contains(page, `href="/wiki"`) {
		t.Error("the wiki is linked without view_wiki")
	}
	if _, err := db.Exec(`UPDATE rank_permissions SET permissions =
		json_set(permissions, '$.view_wiki', json('true'), '$.manage_wiki', json('true')) WHERE rank = 'R3'`); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"/wiki", "/api/wiki"} {
		if w := serve("GET", p, cookie); w.Code != http.StatusOK {
			t.Errorf("GET %s with view_wiki = %d, want 200", p, w.Code)
		}
	}
	if w := serve("GET", "/api/wiki/images/1", cookie); w.Code != http.StatusNotFound {
		t.Errorf("a missing wiki picture = %d, want 404", w.Code)
	}
	if w := serve("POST", "/api/wiki", cookie); w.Code != http.StatusForbidden {
		t.Errorf("writing the wiki = %d, want 403", w.Code)
	}
	if w := serve("GET", "/api/members", cookie); w.Code != http.StatusForbidden {
		t.Errorf("members with view_wiki = %d, want 403", w.Code)
	}
	if !strings.Contains(serve("GET", "/profile", cookie).Body.String(), `href="/wiki"`) {
		t.Error("the menu does not link the wiki")
	}

	// An admin previewing the rank sees the same, and can still leave the preview.
	preview := sessionCookie(t, 1, "R3")
	if w := serve("GET", "/api/members", preview); w.Code != http.StatusForbidden {
		t.Errorf("preview: members = %d, want 403", w.Code)
	}
	if w := serve("DELETE", "/api/preview-rank", preview); w.Code >= 300 {
		t.Errorf("leaving the preview = %d", w.Code)
	}
}
