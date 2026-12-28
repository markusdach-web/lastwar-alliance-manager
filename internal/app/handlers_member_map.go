package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gorilla/mux"

	"lastwar-alliance/internal/postcodes"
)

// The member map: where members live, as coarse as they said. Its activity rows are
// sensitive and name no place, so the feed shows nobody what the map's permission hides.

// MapMember is one active member; the location fields are empty until someone enters them.
type MapMember struct {
	ID            int      `json:"id"`
	Name          string   `json:"name"`
	Rank          string   `json:"rank"`
	PhotoURL      string   `json:"photo_url"`
	PhotoFailover string   `json:"photo_failover"`
	Country       string   `json:"country"`
	Postcode      string   `json:"postcode"`
	Place         string   `json:"place"`
	Lat           *float64 `json:"lat"`
	Lon           *float64 `json:"lon"`
}

var reCountryCode = regexp.MustCompile(`^[A-Z]{2}$`)

func getMemberMap(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT m.id, m.name, m.rank, COALESCE(m.lastrank_photo_url, ''), COALESCE(m.lastrank_photo_failover, ''),
			COALESCE(l.country, ''), COALESCE(l.postcode, ''), COALESCE(l.place, ''), l.lat, l.lon
		FROM members m LEFT JOIN member_locations l ON l.member_id = m.id
		WHERE m.rank != 'EX' ORDER BY m.name COLLATE NOCASE`)
	if err != nil {
		dbError(w, "getMemberMap: query failed", err)
		return
	}
	defer rows.Close()
	members := []MapMember{}
	for rows.Next() {
		var m MapMember
		if err := rows.Scan(&m.ID, &m.Name, &m.Rank, &m.PhotoURL, &m.PhotoFailover,
			&m.Country, &m.Postcode, &m.Place, &m.Lat, &m.Lon); err != nil {
			dbError(w, "getMemberMap: scan failed", err)
			return
		}
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		dbError(w, "getMemberMap: read failed", err)
		return
	}
	writeJSON(w, map[string]any{"members": members, "place_countries": postcodes.Countries()})
}

func searchMapPlaces(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	places, err := postcodes.Search(q.Get("country"), q.Get("q"), 12, foldName)
	if err != nil {
		dbError(w, "searchMapPlaces: postcode directory failed", err)
		return
	}
	writeJSON(w, places)
}

// findMapPlace is the directory's own entry for what the browser picked, so the stored
// coordinates never come from the request.
func findMapPlace(country, postcode, place string) (*postcodes.Place, error) {
	q := place
	if postcode != "" {
		q = postcode
	}
	hits, err := postcodes.Search(country, q, 500, foldName)
	if err != nil {
		return nil, err
	}
	for i := range hits {
		if hits[i].Name == place && hits[i].Postcode == postcode {
			return &hits[i], nil
		}
	}
	return nil, nil
}

func saveMemberLocation(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var body struct {
		Country  string `json:"country"`
		Postcode string `json:"postcode"`
		Place    string `json:"place"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		badRequest(w, "Invalid request body")
		return
	}
	body.Place, body.Postcode = strings.TrimSpace(body.Place), strings.TrimSpace(body.Postcode)
	if !reCountryCode.MatchString(body.Country) {
		badRequest(w, "Choose a country")
		return
	}
	var lat, lon *float64
	if body.Place == "" {
		body.Postcode = ""
	} else {
		p, err := findMapPlace(body.Country, body.Postcode, body.Place)
		if err != nil {
			dbError(w, "saveMemberLocation: postcode directory failed", err)
			return
		}
		if p == nil {
			badRequest(w, "Pick a place from the list")
			return
		}
		lat, lon = &p.Lat, &p.Lon
	}

	tx, err := db.Begin()
	if err != nil {
		dbError(w, "saveMemberLocation: begin failed", err)
		return
	}
	defer tx.Rollback()
	var name string
	var had int
	err = tx.QueryRow(`SELECT name, (SELECT COUNT(*) FROM member_locations WHERE member_id = members.id) FROM members WHERE id = ?`, id).Scan(&name, &had)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Member not found", http.StatusNotFound)
		return
	}
	if err == nil {
		_, err = tx.Exec(`INSERT INTO member_locations (member_id, country, postcode, place, lat, lon) VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(member_id) DO UPDATE SET country = excluded.country, postcode = excluded.postcode,
				place = excluded.place, lat = excluded.lat, lon = excluded.lon, updated_at = CURRENT_TIMESTAMP`,
			id, body.Country, body.Postcode, body.Place, lat, lon)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		dbError(w, "saveMemberLocation: save failed", err)
		return
	}
	action := "created"
	if had > 0 {
		action = "updated"
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, action, "member_location", name, true)
	w.WriteHeader(http.StatusNoContent)
}

func deleteMemberLocation(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	tx, err := db.Begin()
	if err != nil {
		dbError(w, "deleteMemberLocation: begin failed", err)
		return
	}
	defer tx.Rollback()
	var name string
	err = tx.QueryRow(`SELECT m.name FROM members m JOIN member_locations l ON l.member_id = m.id WHERE m.id = ?`, id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "This member has no place on the map", http.StatusNotFound)
		return
	}
	if err == nil {
		_, err = tx.Exec(`DELETE FROM member_locations WHERE member_id = ?`, id)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		dbError(w, "deleteMemberLocation: delete failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "deleted", "member_location", name, true)
	w.WriteHeader(http.StatusNoContent)
}
