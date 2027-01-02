package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestStaySignedIn(t *testing.T) {
	setupPreviewTestDB(t)
	hash, _ := bcrypt.GenerateFromPassword([]byte("Old-pass-1"), bcrypt.MinCost)
	if _, err := db.Exec(`UPDATE users SET password = ?, force_password_change = 0, password_changed_at = datetime('now', '-1 day') WHERE id = 3`, string(hash)); err != nil {
		t.Fatal(err)
	}
	var name string
	if err := db.QueryRow(`SELECT username FROM users WHERE id = 3`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	router := buildRouter()
	serve := func(method, path, body string, c *http.Cookie) (*httptest.ResponseRecorder, *http.Cookie) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if c != nil {
			req.AddCookie(c)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		var out *http.Cookie
		for _, k := range w.Result().Cookies() {
			if k.Name == "session" {
				out = k
			}
		}
		return w, out
	}
	signIn := func(remember string) *http.Cookie {
		t.Helper()
		w, c := serve("POST", "/api/login", `{"username":"`+name+`","password":"Old-pass-1","remember":`+remember+`}`, nil)
		if w.Code != 200 || c == nil {
			t.Fatalf("login: %d %s", w.Code, w.Body)
		}
		return c
	}
	plain, here, other := signIn("false"), signIn("true"), signIn("true")
	if plain.MaxAge != SessionMaxAge || here.MaxAge != SessionRememberAge {
		t.Fatalf("cookie ages %d and %d", plain.MaxAge, here.MaxAge)
	}
	// Every request renews the cookie at its own length.
	for c, want := range map[*http.Cookie]int{plain: SessionMaxAge, here: SessionRememberAge} {
		if w, n := serve("GET", "/api/profile/me", "", c); w.Code != 200 || n == nil || n.MaxAge != want {
			t.Fatalf("renewal: %d %v, want %d", w.Code, n, want)
		}
	}

	// Seconds decide, so age both sign-ins before the change.
	age := func(c *http.Cookie) *http.Cookie {
		req := httptest.NewRequest("GET", "/", nil)
		req.AddCookie(c)
		s, _ := store.Get(req, "session")
		s.Values[rememberKey] = s.Values[rememberKey].(int64) - 60
		w := httptest.NewRecorder()
		if err := s.Save(req, w); err != nil {
			t.Fatal(err)
		}
		return w.Result().Cookies()[0]
	}
	here, other = age(here), age(other)
	w, fresh := serve("POST", "/api/change-password", `{"current_password":"Old-pass-1","new_password":"New-Pass-22!x"}`, here)
	if w.Code != 200 {
		t.Fatalf("change: %d %s", w.Code, w.Body)
	}
	// The last Set-Cookie wins in a browser, as in serve.
	if w, _ := serve("GET", "/api/profile/me", "", fresh); w.Code != 200 {
		t.Errorf("the browser that changed the password is signed out: %d", w.Code)
	}
	if w, _ := serve("GET", "/api/profile/me", "", other); w.Code != 401 {
		t.Errorf("another remembered browser = %d after a password change, want 401", w.Code)
	}
	// Its login page shows the form rather than bouncing back to a page that refuses it.
	if w, _ := serve("GET", "/login", "", other); w.Code != 200 {
		t.Errorf("/login for an ended session = %d, want the form", w.Code)
	}
}
