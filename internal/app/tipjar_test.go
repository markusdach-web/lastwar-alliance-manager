package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTipJarNeedsAnHTTPSAddress(t *testing.T) {
	for raw, want := range map[string]string{
		"": "", "javascript:alert(1)": "", "http://example.com/x": "", "https://": "",
		" https://example.com/tip ": "https://example.com/tip",
	} {
		t.Setenv("TIP_JAR_URL", raw)
		if got := tipJarURL(); got != want {
			t.Errorf("TIP_JAR_URL %q = %q, want %q", raw, got, want)
		}
	}
}

// The page and its menu entry exist only while an address is set, and only signed in; then a
// rank limited to its own profile sees them too.
func TestTipJarPage(t *testing.T) {
	setupPreviewTestDB(t)
	if _, err := db.Exec(`UPDATE rank_permissions SET permissions =
		json_set(permissions, '$.view_alliance', json('false')) WHERE rank = 'R3'`); err != nil {
		t.Fatal(err)
	}
	router := buildRouter()
	cookie := sessionCookie(t, 3, "")
	serve := func(method, path string, c *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if c != nil {
			req.AddCookie(c)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	t.Setenv("TIP_JAR_URL", "")
	if w := serve("GET", "/tip-jar", cookie); w.Code != http.StatusForbidden {
		t.Errorf("without an address: %d, want 403", w.Code)
	}
	if strings.Contains(serve("GET", "/profile", cookie).Body.String(), `href="/tip-jar"`) {
		t.Error("the menu links the tip jar without an address")
	}
	t.Setenv("TIP_JAR_URL", "https://example.com/tip")
	if w := serve("GET", "/tip-jar", cookie); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `href="https://example.com/tip"`) {
		t.Errorf("with an address: %d", w.Code)
	}
	if !strings.Contains(serve("GET", "/profile", cookie).Body.String(), `href="/tip-jar"`) {
		t.Error("the menu does not link the tip jar")
	}
	if w := serve("GET", "/tip-jar", nil); w.Code != http.StatusTemporaryRedirect {
		t.Errorf("signed out: %d, want a redirect to the sign-in", w.Code)
	}
}
