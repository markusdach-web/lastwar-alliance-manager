package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gorilla/mux"
)

// Import keys let a helper without a browser session save VS points and donations, and
// nothing else. The limit is the route list (registerImportKeyRoutes) plus the category
// check in importKeyCommit, never the permissions of the administrator behind the key: a
// route added here is open to every key already handed out.

const (
	importKeyPrefix    = "amk_"
	importKeyMaxName   = 60
	importKeyMaxCount  = 10
	importKeyBodyLimit = 1 << 20
)

// importKeyCategories is all a key may write, a subset of mobileCategories.
var importKeyCategories = map[string]bool{
	"monday": true, "tuesday": true, "wednesday": true, "thursday": true, "friday": true,
	"saturday": true, "weekly": true, "donation_daily": true, "donation_weekly": true,
}

func hashImportKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// importKeyMiddleware signs the request in as the key's administrator, loaded live, so a
// deactivated or demoted account takes its keys with it.
func importKeyMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || !strings.HasPrefix(key, importKeyPrefix) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		var id, userID int
		err := db.QueryRow(`SELECT id, user_id FROM import_keys WHERE key_hash = ?`, hashImportKey(key)).Scan(&id, &userID)
		if err != nil {
			if err != sql.ErrNoRows {
				slog.Error("import key lookup failed", "error", err)
			}
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		user := loadUserFromDB(userID)
		if user == nil || !user.IsAdmin {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		if !updateGateActive() {
			if _, err := db.Exec(`UPDATE import_keys SET last_used_at = CURRENT_TIMESTAMP WHERE id = ?`, id); err != nil {
				slog.Error("import key last_used_at failed", "error", err)
			}
		}
		// The shared handlers read the mobile claims' user id and name.
		ctx := context.WithValue(r.Context(), mobileContextKey{}, &MobileTokenClaims{UserID: user.ID, Username: user.Username})
		ctx = context.WithValue(ctx, authUserKey, user)
		next(w, r.WithContext(ctx))
	}
}

type importKeyMember struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// importKeyMembers answers the active members' ids and names, which a reading is filed under.
func importKeyMembers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT id, name FROM members WHERE rank != 'EX' ORDER BY name`)
	if err != nil {
		slog.Error("import key members failed", "error", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	out := []importKeyMember{}
	for rows.Next() {
		var m importKeyMember
		if err := rows.Scan(&m.ID, &m.Name); err != nil {
			slog.Error("import key members scan failed", "error", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		out = append(out, m)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// importKeyCommit is the mobile commit, refused whole when it holds anything but VS points
// and donations.
func importKeyCommit(w http.ResponseWriter, r *http.Request) {
	var req MobileCommitRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, importKeyBodyLimit)).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if len(req.SaveAliases) > 0 {
		http.Error(w, "This key can't save aliases", http.StatusForbidden)
		return
	}
	for _, rec := range req.Records {
		if !importKeyCategories[rec.Category] {
			http.Error(w, "This key can only save VS points and donations", http.StatusForbidden)
			return
		}
	}
	// Re-encoded from what was checked, so the commit can't read the body differently.
	body, err := json.Marshal(req)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	r2 := r.Clone(r.Context())
	r2.Body = io.NopCloser(bytes.NewReader(body))
	r2.ContentLength = int64(len(body))
	mobileCommit(w, r2)
}

type importKeyInfo struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	CreatedBy  string  `json:"created_by"`
	CreatedAt  string  `json:"created_at"`
	LastUsedAt *string `json:"last_used_at"`
}

func getImportKeys(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT k.id, k.name, COALESCE(u.username, ''), k.created_at, k.last_used_at
		FROM import_keys k LEFT JOIN users u ON u.id = k.user_id ORDER BY k.id`)
	if err != nil {
		slog.Error("import keys query failed", "error", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	out := []importKeyInfo{}
	for rows.Next() {
		var k importKeyInfo
		if err := rows.Scan(&k.ID, &k.Name, &k.CreatedBy, &k.CreatedAt, &k.LastUsedAt); err != nil {
			slog.Error("import keys scan failed", "error", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		out = append(out, k)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// createImportKey answers the key once; afterwards only its hash exists.
func createImportKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > importKeyMaxName {
		http.Error(w, "Enter a name of up to 60 characters", http.StatusBadRequest)
		return
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM import_keys`).Scan(&n); err != nil {
		slog.Error("import key count failed", "error", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if n >= importKeyMaxCount {
		http.Error(w, "There are already 10 access keys. Delete one first.", http.StatusConflict)
		return
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		slog.Error("import key generation failed", "error", err)
		http.Error(w, "Could not create the key", http.StatusInternalServerError)
		return
	}
	key := importKeyPrefix + hex.EncodeToString(raw)
	user := getAuthUser(r)
	if _, err := db.Exec(`INSERT INTO import_keys (name, key_hash, user_id) VALUES (?, ?, ?)`, name, hashImportKey(key), user.ID); err != nil {
		slog.Error("import key insert failed", "error", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	logActivity(user.ID, user.Username, "created", "import_key", name, true)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"key": key})
}

func deleteImportKey(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, "Invalid key ID", http.StatusBadRequest)
		return
	}
	var name string
	err = db.QueryRow(`DELETE FROM import_keys WHERE id = ? RETURNING name`, id).Scan(&name)
	if err == sql.ErrNoRows {
		http.Error(w, "Access key not found", http.StatusNotFound)
		return
	}
	if err != nil {
		slog.Error("import key delete failed", "error", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "deleted", "import_key", name, true)
	w.WriteHeader(http.StatusNoContent)
}

// registerImportKeyRoutes registers the admin's key list and everything a key opens.
func registerImportKeyRoutes(router *mux.Router) {
	router.HandleFunc("/api/admin/import-keys", authMiddleware(adminMiddleware(getImportKeys))).Methods("GET")
	router.HandleFunc("/api/admin/import-keys", demoBlock(authMiddleware(adminMiddleware(createImportKey)))).Methods("POST")
	router.HandleFunc("/api/admin/import-keys/{id}", demoBlock(authMiddleware(adminMiddleware(deleteImportKey)))).Methods("DELETE")

	router.HandleFunc("/api/import-key/members", importKeyMiddleware(importKeyMembers)).Methods("GET")
	router.HandleFunc("/api/import-key/vs-points", importKeyMiddleware(getVSPoints)).Methods("GET")
	router.HandleFunc("/api/import-key/donations", importKeyMiddleware(getDonations)).Methods("GET")
	router.HandleFunc("/api/import-key/commit", demoBlock(importKeyMiddleware(importKeyCommit))).Methods("POST")
}
