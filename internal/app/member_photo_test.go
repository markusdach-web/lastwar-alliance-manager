package app

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

const testPNG = "\x89PNG\r\n\x1a\n0000"

// An uploaded photo replaces LastRank's wherever a member is shown, and a rank limited to
// its own profile is served its own photo alone.
func TestMemberPhoto(t *testing.T) {
	setupPreviewTestDB(t)
	var id int
	if err := db.QueryRow(`SELECT member_id FROM users WHERE id = 3`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	db.Exec(`UPDATE members SET lastrank_photo_url = 'https://cdn.example/x.jpg'`)
	db.Exec(`UPDATE rank_permissions SET permissions = json_set(permissions, '$.view_alliance', json('false')) WHERE rank = 'R3'`)
	router := buildRouter()
	admin, own := sessionCookie(t, 1, ""), sessionCookie(t, 3, "")
	path := "/api/members/" + strconv.Itoa(id) + "/photo"
	serve := func(method, p, body string, c *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, p, strings.NewReader(body))
		req.AddCookie(c)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	if w := serve("PUT", path, "<svg onload=alert(1)>", admin); w.Code != 400 {
		t.Errorf("svg = %d, want 400", w.Code)
	}
	if w := serve("PUT", path, testPNG+strings.Repeat("x", maxMemberPhotoSize), admin); w.Code != 413 {
		t.Errorf("oversized = %d, want 413", w.Code)
	}
	if w := serve("PUT", "/api/members/9999/photo", testPNG, admin); w.Code != 404 {
		t.Errorf("unknown member = %d, want 404", w.Code)
	}
	if w := serve("PUT", path, testPNG, own); w.Code != 403 {
		t.Errorf("upload without the right = %d, want 403", w.Code)
	}
	for range 2 {
		if w := serve("PUT", path, testPNG, admin); w.Code != 200 {
			t.Fatalf("upload = %d %s", w.Code, w.Body)
		}
	}
	if n := countRows(t, `SELECT COUNT(*) FROM activity_log WHERE entity_type = 'member_photo'`); n != 1 {
		t.Errorf("%d activity rows, want 1 (the same photo again changes nothing)", n)
	}
	for _, p := range []string{"/api/members", "/api/member-map"} {
		if b := serve("GET", p, "", admin).Body.String(); !strings.Contains(b, path+"?v=") {
			t.Errorf("%s does not name the uploaded photo", p)
		}
	}
	if w := serve("GET", path, "", admin); w.Body.String() != testPNG || w.Header().Get("Content-Type") != "image/png" {
		t.Errorf("photo = %d %q", w.Code, w.Header().Get("Content-Type"))
	}

	if w := serve("GET", path, "", own); w.Code != 403 {
		t.Errorf("profile-only user, member photo = %d, want 403", w.Code)
	}
	if w := serve("GET", "/api/profile/me/photo", "", own); w.Body.String() != testPNG {
		t.Errorf("own photo = %d", w.Code)
	}
	if b := serve("GET", "/profile", "", own).Body.String(); !strings.Contains(b, `data-photo="/api/profile/me/photo?v=`) {
		t.Error("the sidebar does not show the own photo")
	}

	if w := serve("DELETE", path, "", admin); w.Code != 204 {
		t.Errorf("delete = %d", w.Code)
	}
	if b := serve("GET", "/api/members", "", admin).Body.String(); !strings.Contains(b, "cdn.example") {
		t.Error("LastRank's photo should be back after the delete")
	}
}
