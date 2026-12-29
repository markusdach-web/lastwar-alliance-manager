package app

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

const (
	maxWikiBody     = 100_000 // characters
	maxWikiImage    = 2 << 20 // the browser scales a picture down before it uploads
	wikiVersionKeep = 50
)

// WikiPage is one page, and one saved state of it in the version list.
type WikiPage struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Category  string `json:"category"`
	Body      string `json:"body"`
	Pinned    bool   `json:"pinned"`
	Version   int    `json:"version"`
	UpdatedAt string `json:"updated_at"`
	UpdatedBy string `json:"updated_by"`
}

// getWiki returns every page with its text: the page searches in the browser.
func getWiki(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT p.id, p.title, p.category, p.body, p.pinned, p.version, p.updated_at, COALESCE(u.username, '')
		FROM wiki_pages p LEFT JOIN users u ON u.id = p.updated_by ORDER BY p.title`)
	if err != nil {
		dbError(w, "getWiki: query failed", err)
		return
	}
	writeWikiPages(w, "getWiki", rows)
}

func getWikiVersions(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	rows, err := db.Query(`SELECT v.page_id, v.title, v.category, v.body, 0, v.version, v.saved_at, COALESCE(u.username, '')
		FROM wiki_versions v LEFT JOIN users u ON u.id = v.saved_by WHERE v.page_id = ? ORDER BY v.version DESC`, id)
	if err != nil {
		dbError(w, "getWikiVersions: query failed", err)
		return
	}
	writeWikiPages(w, "getWikiVersions", rows)
}

func writeWikiPages(w http.ResponseWriter, where string, rows *sql.Rows) {
	defer rows.Close()
	pages := []WikiPage{}
	for rows.Next() {
		var p WikiPage
		if err := rows.Scan(&p.ID, &p.Title, &p.Category, &p.Body, &p.Pinned, &p.Version, &p.UpdatedAt, &p.UpdatedBy); err != nil {
			dbError(w, where+": scan failed", err)
			return
		}
		pages = append(pages, p)
	}
	if err := rows.Err(); err != nil {
		dbError(w, where+": read failed", err)
		return
	}
	writeJSON(w, pages)
}

func checkWikiPage(p *WikiPage) string {
	p.Title, p.Category = strings.TrimSpace(p.Title), strings.TrimSpace(p.Category)
	p.Body = strings.TrimSpace(strings.ReplaceAll(p.Body, "\r\n", "\n"))
	switch {
	case p.Title == "":
		return "Enter a title"
	case len([]rune(p.Title)) > 120:
		return "The title must be at most 120 characters"
	case strings.ContainsAny(p.Title, "[]|\n"):
		return "The title cannot contain square brackets or a vertical bar"
	case len([]rune(p.Category)) > 60:
		return "The category must be at most 60 characters"
	case len([]rune(p.Body)) > maxWikiBody:
		return "The text is too long"
	}
	return ""
}

func createWikiPage(w http.ResponseWriter, r *http.Request) { saveWikiPage(w, r, 0) }

func updateWikiPage(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	saveWikiPage(w, r, id)
}

// saveWikiPage creates a page (id 0) or changes one, and keeps the saved state as a version.
func saveWikiPage(w http.ResponseWriter, r *http.Request, id int) {
	var p WikiPage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&p); err != nil {
		badRequest(w, "Invalid request body")
		return
	}
	if msg := checkWikiPage(&p); msg != "" {
		badRequest(w, msg)
		return
	}
	user := getAuthUser(r)
	tx, err := db.Begin()
	if err != nil {
		dbError(w, "saveWikiPage: begin failed", err)
		return
	}
	defer tx.Rollback()

	var old WikiPage
	if id != 0 {
		err = tx.QueryRow(`SELECT title, category, body, pinned, version FROM wiki_pages WHERE id = ?`, id).
			Scan(&old.Title, &old.Category, &old.Body, &old.Pinned, &old.Version)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "This page no longer exists", http.StatusNotFound)
			return
		}
		if err == nil && old.Version != p.Version {
			http.Error(w, "Somebody else changed this page in the meantime. Copy your text, then reload the page.", http.StatusConflict)
			return
		}
	}
	var taken int
	if err == nil {
		err = tx.QueryRow(`SELECT COUNT(*) FROM wiki_pages WHERE title = ? AND id != ?`, p.Title, id).Scan(&taken)
	}
	if err == nil && taken > 0 {
		http.Error(w, "There is already a page with this title", http.StatusConflict)
		return
	}
	p.Version = old.Version + 1
	action := "updated"
	if err == nil && id == 0 {
		action = "created"
		var res sql.Result
		res, err = tx.Exec(`INSERT INTO wiki_pages (title, category, body, pinned, updated_by) VALUES (?, ?, ?, ?, ?)`,
			p.Title, p.Category, p.Body, p.Pinned, user.ID)
		if err == nil {
			var n int64
			n, err = res.LastInsertId()
			id = int(n)
		}
	} else if err == nil {
		_, err = tx.Exec(`UPDATE wiki_pages SET title = ?, category = ?, body = ?, pinned = ?, version = ?, updated_by = ?,
			updated_at = CURRENT_TIMESTAMP WHERE id = ?`, p.Title, p.Category, p.Body, p.Pinned, p.Version, user.ID, id)
		if err == nil && old.Title != p.Title { // links to it keep working
			_, err = tx.Exec(`UPDATE wiki_pages SET body = REPLACE(body, ?, ?)`, "[["+old.Title+"]]", "[["+p.Title+"]]")
		}
	}
	if err == nil {
		_, err = tx.Exec(`INSERT INTO wiki_versions (page_id, version, title, category, body, saved_by) VALUES (?, ?, ?, ?, ?, ?)`,
			id, p.Version, p.Title, p.Category, p.Body, user.ID)
	}
	if err == nil {
		_, err = tx.Exec(`DELETE FROM wiki_versions WHERE page_id = ? AND version <= ?`, id, p.Version-wikiVersionKeep)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		dbError(w, "saveWikiPage: failed", err)
		return
	}

	var changes []string
	if action == "updated" {
		if old.Title != p.Title {
			changes = append(changes, "title: "+old.Title+" → "+p.Title)
		}
		if old.Category != p.Category {
			changes = append(changes, "category: "+old.Category+" → "+p.Category)
		}
		if old.Body != p.Body {
			changes = append(changes, "text")
		}
		if old.Pinned != p.Pinned {
			changes = append(changes, "pinned: "+strconv.FormatBool(p.Pinned))
		}
	}
	logActivity(user.ID, user.Username, action, "wiki_page", p.Title, false, strings.Join(changes, "; "))
	writeJSON(w, map[string]int{"id": id, "version": p.Version})
}

func deleteWikiPage(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	tx, err := db.Begin()
	if err != nil {
		dbError(w, "deleteWikiPage: begin failed", err)
		return
	}
	defer tx.Rollback()
	var title string
	err = tx.QueryRow(`SELECT title FROM wiki_pages WHERE id = ?`, id).Scan(&title)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "This page no longer exists", http.StatusNotFound)
		return
	}
	if err == nil {
		_, err = tx.Exec(`DELETE FROM wiki_versions WHERE page_id = ?`, id)
	}
	if err == nil {
		_, err = tx.Exec(`DELETE FROM wiki_pages WHERE id = ?`, id)
	}
	// Pictures no page and no version shows any more. A day's grace covers a page still
	// being written.
	if err == nil {
		_, err = tx.Exec(`DELETE FROM wiki_images WHERE created_at < datetime('now', '-1 day')
			AND NOT EXISTS (SELECT 1 FROM wiki_pages p WHERE instr(p.body, '(img:' || wiki_images.id || ')') > 0)
			AND NOT EXISTS (SELECT 1 FROM wiki_versions v WHERE instr(v.body, '(img:' || wiki_images.id || ')') > 0)`)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		dbError(w, "deleteWikiPage: failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "deleted", "wiki_page", title, false)
	w.WriteHeader(http.StatusNoContent)
}

// uploadWikiImage stores the request body, one image. It is logged with the page that shows it.
func uploadWikiImage(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWikiImage))
	if err != nil {
		http.Error(w, "The picture is too large", http.StatusRequestEntityTooLarge)
		return
	}
	mime := http.DetectContentType(data)
	if !memberPhotoTypes[mime] {
		badRequest(w, "The picture must be a JPEG, PNG or WebP image")
		return
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	var id int
	// The no-op update makes RETURNING answer for a picture that is already there.
	err = db.QueryRow(`INSERT INTO wiki_images (hash, mime, data) VALUES (?, ?, ?)
		ON CONFLICT(hash) DO UPDATE SET created_at = CURRENT_TIMESTAMP RETURNING id`, hash, mime, data).Scan(&id)
	if err != nil {
		dbError(w, "uploadWikiImage: failed", err)
		return
	}
	writeJSON(w, map[string]int{"id": id})
}

func getWikiImage(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var mime string
	var data []byte
	err := db.QueryRow(`SELECT mime, data FROM wiki_images WHERE id = ?`, id).Scan(&mime, &data)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "No picture", http.StatusNotFound)
		return
	}
	if err != nil {
		dbError(w, "getWikiImage: query failed", err)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// AUTOINCREMENT never reuses an id, so its bytes never change; private: it needs a sign-in.
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Write(data)
}
