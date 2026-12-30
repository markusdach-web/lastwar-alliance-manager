package app

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
)

// getAllianceLogo answers GET /api/alliance-logo, the picture the layout's brand shows.
func getAllianceLogo(w http.ResponseWriter, r *http.Request) {
	var mime, hash string
	var data []byte
	err := db.QueryRow(`SELECT mime, hash, data FROM alliance_logo WHERE id = 1`).Scan(&mime, &hash, &data)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "No picture", http.StatusNotFound)
		return
	}
	if err != nil {
		dbError(w, "getAllianceLogo: query failed", err)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Only the URL naming these bytes may be kept.
	if r.URL.Query().Get("v") == hash {
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.Write(data)
}

// saveAllianceLogo stores the request body as the logo; an empty body removes it.
func saveAllianceLogo(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxMemberPhotoSize))
	if err != nil {
		http.Error(w, "The picture is too large", http.StatusRequestEntityTooLarge)
		return
	}
	change := "logo removed"
	if len(data) == 0 {
		_, err = db.Exec(`DELETE FROM alliance_logo`)
	} else {
		mime := http.DetectContentType(data)
		if !memberPhotoTypes[mime] {
			badRequest(w, "The picture must be a JPEG, PNG or WebP image")
			return
		}
		sum := sha256.Sum256(data)
		change = "logo changed"
		_, err = db.Exec(`INSERT INTO alliance_logo (id, mime, data, hash) VALUES (1, ?1, ?2, ?3)
			ON CONFLICT(id) DO UPDATE SET mime = ?1, data = ?2, hash = ?3`, mime, data, hex.EncodeToString(sum[:8]))
	}
	if err != nil {
		dbError(w, "saveAllianceLogo: save failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "updated", "settings", "Alliance logo", true, change)
	w.WriteHeader(http.StatusNoContent)
}
