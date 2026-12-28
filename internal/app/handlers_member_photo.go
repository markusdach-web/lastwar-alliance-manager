package app

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// maxMemberPhotoSize bounds a stored photo; the browser scales one down far below it.
const maxMemberPhotoSize = 512 << 10

var memberPhotoTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// memberPhotoSQL is the photo URL of members row m: the uploaded one, else LastRank's.
const memberPhotoSQL = `COALESCE((SELECT '/api/members/' || mp.member_id || '/photo?v=' || mp.hash
	FROM member_photos mp WHERE mp.member_id = m.id), m.lastrank_photo_url, '')`

func serveMemberPhoto(w http.ResponseWriter, r *http.Request, memberID int) {
	var mime, hash string
	var data []byte
	err := db.QueryRow(`SELECT mime, hash, data FROM member_photos WHERE member_id = ?`, memberID).Scan(&mime, &hash, &data)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "No photo", http.StatusNotFound)
		return
	}
	if err != nil {
		dbError(w, "serveMemberPhoto: query failed", err)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Only the URL naming these bytes may be kept; private, since photos need a sign-in.
	if r.URL.Query().Get("v") == hash {
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.Write(data)
}

func getMemberPhoto(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	serveMemberPhoto(w, r, id)
}

// getMyPhoto is the caller's own photo, which a user limited to their profile may see too.
func getMyPhoto(w http.ResponseWriter, r *http.Request) {
	user := getAuthUser(r)
	if user.MemberID == nil {
		http.Error(w, "No photo", http.StatusNotFound)
		return
	}
	serveMemberPhoto(w, r, *user.MemberID)
}

// saveMemberPhoto stores the request body, one image, as the member's photo.
func saveMemberPhoto(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxMemberPhotoSize))
	if err != nil {
		http.Error(w, "The photo is too large", http.StatusRequestEntityTooLarge)
		return
	}
	mime := http.DetectContentType(data)
	if !memberPhotoTypes[mime] {
		badRequest(w, "The photo must be a JPEG, PNG or WebP image")
		return
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:8])

	tx, err := db.Begin()
	if err != nil {
		dbError(w, "saveMemberPhoto: begin failed", err)
		return
	}
	defer tx.Rollback()
	var name, old string
	err = tx.QueryRow(`SELECT m.name, COALESCE(p.hash, '') FROM members m LEFT JOIN member_photos p ON p.member_id = m.id WHERE m.id = ?`, id).Scan(&name, &old)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Member not found", http.StatusNotFound)
		return
	}
	if err == nil && old != hash {
		_, err = tx.Exec(`INSERT INTO member_photos (member_id, mime, data, hash) VALUES (?, ?, ?, ?)
			ON CONFLICT(member_id) DO UPDATE SET mime = excluded.mime, data = excluded.data,
				hash = excluded.hash, updated_at = CURRENT_TIMESTAMP`, id, mime, data, hash)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		dbError(w, "saveMemberPhoto: save failed", err)
		return
	}
	if old != hash {
		action := "created"
		if old != "" {
			action = "updated"
		}
		user := getAuthUser(r)
		logActivity(user.ID, user.Username, action, "member_photo", name, false)
	}
	writeJSON(w, map[string]string{"photo_url": "/api/members/" + strconv.Itoa(id) + "/photo?v=" + hash})
}

func deleteMemberPhoto(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	tx, err := db.Begin()
	if err != nil {
		dbError(w, "deleteMemberPhoto: begin failed", err)
		return
	}
	defer tx.Rollback()
	var name string
	err = tx.QueryRow(`SELECT m.name FROM members m JOIN member_photos p ON p.member_id = m.id WHERE m.id = ?`, id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "This member has no uploaded photo", http.StatusNotFound)
		return
	}
	if err == nil {
		_, err = tx.Exec(`DELETE FROM member_photos WHERE member_id = ?`, id)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		dbError(w, "deleteMemberPhoto: delete failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "deleted", "member_photo", name, false)
	w.WriteHeader(http.StatusNoContent)
}
