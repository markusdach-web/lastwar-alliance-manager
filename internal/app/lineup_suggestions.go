package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

const (
	maxLineupSuggestions = 10 // open suggestions per member
	maxSuggestionNote    = 500
)

type lineupSuggestion struct {
	ID        int         `json:"id"`
	Author    string      `json:"author"`
	Heroes    teamLineups `json:"heroes"`
	Note      string      `json:"note"`
	CreatedAt string      `json:"created_at"`
}

// suggestionMember is the member a request is about: the one in the path for an officer,
// the caller's own under /api/profile/me. 0 = the answer is written.
func suggestionMember(w http.ResponseWriter, r *http.Request) (int, string) {
	id := 0
	if v, ok := mux.Vars(r)["id"]; ok {
		id, _ = strconv.Atoi(v)
	} else if user := getAuthUser(r); user.MemberID != nil {
		id = *user.MemberID
	} else {
		http.Error(w, "Forbidden: No linked member profile", http.StatusForbidden)
		return 0, ""
	}
	var name string
	err := db.QueryRow(`SELECT name FROM members WHERE id = ?`, id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Member not found", http.StatusNotFound)
		return 0, ""
	}
	if err != nil {
		dbError(w, "suggestionMember: query failed", err)
		return 0, ""
	}
	return id, name
}

// getLineupSuggestions: GET /api/members/{id}/lineup-suggestions and
// GET /api/profile/me/lineup-suggestions, newest first.
func getLineupSuggestions(w http.ResponseWriter, r *http.Request) {
	member, _ := suggestionMember(w, r)
	if member == 0 {
		return
	}
	rows, err := db.Query(`SELECT id, author, heroes, note, created_at FROM lineup_suggestions WHERE member_id = ? ORDER BY id DESC`, member)
	if err != nil {
		dbError(w, "getLineupSuggestions: query failed", err)
		return
	}
	defer rows.Close()
	out := []lineupSuggestion{}
	for rows.Next() {
		var s lineupSuggestion
		var heroes string
		err := rows.Scan(&s.ID, &s.Author, &heroes, &s.Note, &s.CreatedAt)
		if err == nil {
			err = json.Unmarshal([]byte(heroes), &s.Heroes)
		}
		if err != nil {
			dbError(w, "getLineupSuggestions: scan failed", err)
			return
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		dbError(w, "getLineupSuggestions: rows failed", err)
		return
	}
	writeJSON(w, out)
}

// createLineupSuggestion: POST /api/members/{id}/lineup-suggestions {heroes, note}.
func createLineupSuggestion(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Heroes teamLineups `json:"heroes"`
		Note   string      `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "Invalid request body")
		return
	}
	req.Note = strings.TrimSpace(req.Note)
	if len([]rune(req.Note)) > maxSuggestionNote {
		badRequest(w, "The note is too long")
		return
	}
	member, name := suggestionMember(w, r)
	if member == 0 {
		return
	}
	names, err := heroNames()
	if err != nil {
		dbError(w, "createLineupSuggestion: load heroes failed", err)
		return
	}
	if msg := req.Heroes.problem(names); msg != "" {
		badRequest(w, msg)
		return
	}
	lineups, err := memberLineups()
	if err != nil {
		dbError(w, "createLineupSuggestion: load lineups failed", err)
		return
	}
	if req.Heroes == lineups[member] {
		badRequest(w, "The suggestion is the same as the current lineup")
		return
	}
	user := getAuthUser(r)
	author := user.Username
	if user.MemberID != nil {
		if err := db.QueryRow(`SELECT name FROM members WHERE id = ?`, *user.MemberID).Scan(&author); err != nil && !errors.Is(err, sql.ErrNoRows) {
			dbError(w, "createLineupSuggestion: load author failed", err)
			return
		}
	}
	heroes, _ := json.Marshal(req.Heroes)
	res, err := db.Exec(`INSERT INTO lineup_suggestions (member_id, author, heroes, note)
		SELECT ?1, ?2, ?3, ?4 WHERE (SELECT COUNT(*) FROM lineup_suggestions WHERE member_id = ?1) < ?5`,
		member, author, string(heroes), req.Note, maxLineupSuggestions)
	if err != nil {
		dbError(w, "createLineupSuggestion: insert failed", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		http.Error(w, "This member already has 10 open suggestions. Remove one first.", http.StatusConflict)
		return
	}
	logActivity(user.ID, user.Username, "created", "lineup_suggestion", name, false)
	w.WriteHeader(http.StatusCreated)
}

// deleteLineupSuggestion: DELETE /api/members/{id}/lineup-suggestions?suggestion=N and
// DELETE /api/profile/me/lineup-suggestions?suggestion=N.
func deleteLineupSuggestion(w http.ResponseWriter, r *http.Request) {
	member, name := suggestionMember(w, r)
	if member == 0 {
		return
	}
	res, err := db.Exec(`DELETE FROM lineup_suggestions WHERE id = ? AND member_id = ?`, r.URL.Query().Get("suggestion"), member)
	if err != nil {
		dbError(w, "deleteLineupSuggestion: delete failed", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		http.Error(w, "Suggestion not found", http.StatusNotFound)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "deleted", "lineup_suggestion", name, false)
	w.WriteHeader(http.StatusNoContent)
}

// acceptLineupSuggestion makes a suggestion the caller's own lineup and removes it:
// POST /api/profile/me/lineup-suggestions?suggestion=N. Only the member can.
func acceptLineupSuggestion(w http.ResponseWriter, r *http.Request) {
	member, name := suggestionMember(w, r)
	if member == 0 {
		return
	}
	names, err := heroNames()
	if err != nil {
		dbError(w, "acceptLineupSuggestion: load heroes failed", err)
		return
	}
	old, err := memberLineups()
	if err != nil {
		dbError(w, "acceptLineupSuggestion: load lineups failed", err)
		return
	}
	tx, err := db.Begin()
	if err != nil {
		dbError(w, "acceptLineupSuggestion: begin failed", err)
		return
	}
	defer tx.Rollback()
	var stored string
	err = tx.QueryRow(`DELETE FROM lineup_suggestions WHERE id = ? AND member_id = ? RETURNING heroes`,
		r.URL.Query().Get("suggestion"), member).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Suggestion not found", http.StatusNotFound)
		return
	}
	var heroes teamLineups
	if err == nil {
		err = json.Unmarshal([]byte(stored), &heroes)
	}
	var changes []string
	if err == nil {
		changes, err = writeLineups(tx, member, heroes, old[member], names)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		dbError(w, "acceptLineupSuggestion: save failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "accepted", "lineup_suggestion", name, false, strings.Join(changes, "; "))
	w.WriteHeader(http.StatusNoContent)
}
