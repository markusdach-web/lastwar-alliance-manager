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

// heroSlots is how many heroes stand in one team: slots 1-2 in front, 3-5 behind.
const heroSlots = 5

// teamLineups holds hero ids per team and slot; 0 = nobody.
type teamLineups [teamCount][heroSlots]int

type hero struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Picture   string    `json:"picture"`   // "" = none uploaded
	Picture30 string    `json:"picture30"` // its look once the exclusive weapon is level 30; "" = none uploaded
	Skills    [4]string `json:"skills"`    // the skills' German names; "" = not known yet
}

func loadHeroes() ([]hero, error) {
	rows, err := db.Query(`SELECT id, name, type, CASE WHEN hash = '' THEN '' ELSE '/api/heroes/' || id || '/picture?v=' || hash END,
		CASE WHEN hash30 = '' THEN '' ELSE '/api/heroes/' || id || '/picture?look=30&v=' || hash30 END,
		skill1, skill2, skill3, skill4
		FROM heroes ORDER BY CASE type WHEN 'Tank' THEN 1 WHEN 'Aircraft' THEN 2 WHEN 'Missile' THEN 3 ELSE 4 END, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []hero{}
	for rows.Next() {
		var h hero
		if err := rows.Scan(&h.ID, &h.Name, &h.Type, &h.Picture, &h.Picture30, &h.Skills[0], &h.Skills[1], &h.Skills[2], &h.Skills[3]); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// heroNames maps every hero's id to its name.
func heroNames() (map[int]string, error) {
	heroes, err := loadHeroes()
	names := make(map[int]string, len(heroes))
	for _, h := range heroes {
		names[h.ID] = h.Name
	}
	return names, err
}

// memberLineups returns every member's heroes.
func memberLineups() (map[int]teamLineups, error) {
	rows, err := db.Query(`SELECT member_id, team, slot, hero_id FROM member_team_heroes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]teamLineups{}
	for rows.Next() {
		var member, team, slot, hero int
		if err := rows.Scan(&member, &team, &slot, &hero); err != nil {
			return nil, err
		}
		l := out[member]
		l[team-1][slot-1] = hero
		out[member] = l
	}
	return out, rows.Err()
}

// problem names what is wrong with a lineup, or "".
func (l teamLineups) problem(names map[int]string) string {
	seen := map[int]bool{}
	for _, team := range l {
		for _, id := range team {
			switch {
			case id == 0:
			case names[id] == "":
				return "Unknown hero"
			case seen[id]:
				return names[id] + " stands in the lineup twice"
			}
			seen[id] = true
		}
	}
	return ""
}

// writeLineups replaces the member's heroes and describes each team that changed.
func writeLineups(tx *sql.Tx, memberID int, l, old teamLineups, names map[int]string) ([]string, error) {
	if l == old {
		return nil, nil
	}
	if _, err := tx.Exec(`DELETE FROM member_team_heroes WHERE member_id = ?`, memberID); err != nil {
		return nil, err
	}
	var changes []string
	for t, team := range l {
		var now []string
		for s, id := range team {
			if id == 0 {
				continue
			}
			if _, err := tx.Exec(`INSERT INTO member_team_heroes (member_id, team, slot, hero_id) VALUES (?, ?, ?, ?)`, memberID, t+1, s+1, id); err != nil {
				return nil, err
			}
			now = append(now, names[id])
		}
		if team != old[t] {
			if len(now) == 0 {
				now = []string{"none"}
			}
			changes = append(changes, "T"+strconv.Itoa(t+1)+" heroes: "+strings.Join(now, ", "))
		}
	}
	return changes, nil
}

// getHeroes: GET /api/heroes. My Profile uses it too, so every signed-in user may read it.
func getHeroes(w http.ResponseWriter, r *http.Request) {
	heroes, err := loadHeroes()
	if err != nil {
		dbError(w, "getHeroes: query failed", err)
		return
	}
	writeJSON(w, heroes)
}

// pictureColumns is the suffix of the columns holding the picture the request is about:
// ?look=30 is the hero's look with a level 30 weapon.
func pictureColumns(r *http.Request) string {
	if r.URL.Query().Get("look") == "30" {
		return "30"
	}
	return ""
}

func getHeroPicture(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var mime, hash string
	var data []byte
	c := pictureColumns(r)
	err := db.QueryRow(`SELECT mime`+c+`, hash`+c+`, data`+c+` FROM heroes WHERE id = ? AND hash`+c+` <> ''`, id).Scan(&mime, &hash, &data)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "No picture", http.StatusNotFound)
		return
	}
	if err != nil {
		dbError(w, "getHeroPicture: query failed", err)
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

// saveHero adds a hero or changes the one of that name: POST /api/heroes?name=&type=&look= with
// the picture as the body. An empty body keeps the picture, a missing type keeps the type.
func saveHero(w http.ResponseWriter, r *http.Request) {
	name, typ := strings.TrimSpace(r.URL.Query().Get("name")), r.URL.Query().Get("type")
	if name == "" || len([]rune(name)) > 40 {
		badRequest(w, "The hero needs a name of at most 40 characters")
		return
	}
	if typ != "" && typ != "Tank" && typ != "Aircraft" && typ != "Missile" {
		badRequest(w, "The type must be Tank, Aircraft or Missile")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxMemberPhotoSize))
	if err != nil {
		http.Error(w, "The picture is too large", http.StatusRequestEntityTooLarge)
		return
	}
	var mime, hash string
	if len(data) > 0 {
		mime = http.DetectContentType(data)
		if !memberPhotoTypes[mime] {
			badRequest(w, "The picture must be a JPEG, PNG or WebP image")
			return
		}
		sum := sha256.Sum256(data)
		hash = hex.EncodeToString(sum[:8])
	}
	var known int
	if err := db.QueryRow(`SELECT COUNT(*) FROM heroes WHERE name = ?`, name).Scan(&known); err != nil {
		dbError(w, "saveHero: lookup failed", err)
		return
	}
	var id int
	c := pictureColumns(r)
	err = db.QueryRow(`INSERT INTO heroes (name, type, mime`+c+`, data`+c+`, hash`+c+`) VALUES (?1, ?2, ?3, ?4, ?5)
		ON CONFLICT(name) DO UPDATE SET type = COALESCE(NULLIF(?2, ''), type),
			mime`+c+` = CASE WHEN ?5 = '' THEN mime`+c+` ELSE ?3 END,
			data`+c+` = CASE WHEN ?5 = '' THEN data`+c+` ELSE ?4 END,
			hash`+c+` = CASE WHEN ?5 = '' THEN hash`+c+` ELSE ?5 END
		RETURNING id`, name, typ, mime, data, hash).Scan(&id)
	if err != nil {
		dbError(w, "saveHero: save failed", err)
		return
	}
	action := "updated"
	if known == 0 {
		action = "created"
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, action, "hero", name, false)
	writeJSON(w, map[string]int{"id": id})
}

// saveHeroSkills stores the names of a hero's four skills: PUT /api/heroes/{id}/skills
// with {"skills": ["…", "…", "…", "…"]}. An empty name clears it.
func saveHeroSkills(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var req struct {
		Skills [4]string `json:"skills"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "Invalid request body")
		return
	}
	for i, s := range req.Skills {
		req.Skills[i] = strings.TrimSpace(s)
		if len([]rune(req.Skills[i])) > 60 {
			badRequest(w, "A skill's name may have at most 60 characters")
			return
		}
	}
	s := req.Skills
	var name string
	err := db.QueryRow(`UPDATE heroes SET skill1 = ?, skill2 = ?, skill3 = ?, skill4 = ? WHERE id = ? RETURNING name`,
		s[0], s[1], s[2], s[3], id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Hero not found", http.StatusNotFound)
		return
	}
	if err != nil {
		dbError(w, "saveHeroSkills: save failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "updated", "hero", name, false, "skills: "+strings.Join(s[:], ", "))
	w.WriteHeader(http.StatusNoContent)
}
