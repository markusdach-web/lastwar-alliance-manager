package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestImportKeyOpensOnlyVSAndDonations(t *testing.T) {
	setupMobileTestDB(t)
	res, err := db.Exec(`INSERT INTO users (username, password, is_admin) VALUES ('keyadmin', 'x', 1)`)
	if err != nil {
		t.Fatal(err)
	}
	uid, _ := res.LastInsertId()
	const key = importKeyPrefix + "test"
	if _, err := db.Exec(`INSERT INTO import_keys (name, key_hash, user_id) VALUES ('k', ?, ?)`, hashImportKey(key), uid); err != nil {
		t.Fatal(err)
	}
	get := func(path, token string, want int) string {
		t.Helper()
		w := serveMobile(t, "GET", path, "", token)
		if w.Code != want {
			t.Fatalf("GET %s: %d %s, want %d", path, w.Code, w.Body, want)
		}
		return w.Body.String()
	}
	var members []importKeyMember
	if err := json.Unmarshal([]byte(get("/api/import-key/members", key, 200)), &members); err != nil || len(members) == 0 {
		t.Fatalf("members: %v %v", members, err)
	}
	get("/api/import-key/vs-points?week=2026-12-28", key, 200)
	get("/api/import-key/donations?week=2026-12-28", key, 200)
	get("/api/import-key/members", key+"x", 401)
	get("/api/import-key/members", "", 401)
	// The key opens nothing beyond its own routes.
	for _, p := range []string{"/api/members", "/api/mobile/members", "/api/admin/users", "/api/admin/import-keys", "/api/settings"} {
		get(p, key, 401)
	}

	commit := func(cat, aliases string, want int) {
		t.Helper()
		body := `{"week_date":"2026-12-28","records":[{"member_id":` + jsonInt(members[0].ID) + `,"original_name":"x","category":"` + cat + `","score":1234}],"save_aliases":` + aliases + `}`
		w := serveMobile(t, "POST", "/api/import-key/commit", body, key)
		if w.Code != want || (want == 200 && !strings.Contains(w.Body.String(), `"errors":`)) {
			t.Fatalf("commit %s: %d %s, want %d", cat, w.Code, w.Body, want)
		}
	}
	commit("friday", "[]", 200)
	commit("donation_weekly", "[]", 200)
	if n := countRows(t, `SELECT friday FROM vs_points WHERE member_id = ? AND week_date = '2026-12-28'`, members[0].ID); n != 1234 {
		t.Fatalf("friday = %d", n)
	}
	for _, c := range []string{"power", "kills", "hq_level", "squad_power", "nonsense"} {
		commit(c, "[]", 403)
	}
	commit("friday", `[{"failed_alias":"a","member_id":1,"category":"global"}]`, 403)

	// The key dies with the administrator's rights.
	if _, err := db.Exec(`UPDATE users SET is_admin = 0 WHERE id = ?`, uid); err != nil {
		t.Fatal(err)
	}
	get("/api/import-key/members", key, http.StatusUnauthorized)
}

func TestUserDeleteRemovesImportKeys(t *testing.T) {
	setupMobileTestDB(t)
	if _, err := db.Exec(`INSERT INTO import_keys (name, key_hash, user_id) VALUES ('k', 'h', 77), ('l', 'i', 78)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users (id, username, password) VALUES (77, 'key-owner-gone', 'x')`); err != nil {
		t.Fatal(err)
	}
	if err := clearUserReferences(db, "id = ?", 77); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, `SELECT COUNT(*) FROM import_keys`); n != 1 {
		t.Fatalf("%d keys left, want 1", n)
	}
}

func jsonInt(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
