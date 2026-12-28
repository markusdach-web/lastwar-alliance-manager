package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
)

// The hive planner: plans of where each member's base stands around a centre.

const (
	hiveBaseSize = 3   // a member's base covers 3x3 tiles
	hiveMaxSize  = 9   // the largest building an officer can draw
	hiveReach    = 60  // tiles from the centre in each direction
	hiveMaxItems = 300 // more than an alliance and its buildings ever need
)

// HiveItem is one base, building or reserved spot; X and Y are its middle tile.
type HiveItem struct {
	Kind     string `json:"kind"`
	MemberID *int   `json:"member_id"`
	Label    string `json:"label"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Size     int    `json:"size"`
}

// HiveLayout is one plan. The list endpoint leaves Items nil.
type HiveLayout struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	CenterX   *int       `json:"center_x"`
	CenterY   *int       `json:"center_y"`
	YUp       bool       `json:"y_up"`
	Version   int        `json:"version"`
	UpdatedAt string     `json:"updated_at"`
	Items     []HiveItem `json:"items,omitempty"`
}

// HiveMember is what the planner shows of a member. Former members are included, because a
// plan may still hold one; the page lists only active ones as placeable.
type HiveMember struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Rank  string `json:"rank"`
	T1    int64  `json:"t1"`
	Total int64  `json:"total"`
}

// normaliseHiveLayout trims and checks a plan from the browser. Its message is shown as is.
func normaliseHiveLayout(l *HiveLayout) string {
	l.Name = strings.TrimSpace(l.Name)
	if l.Name == "" || len([]rune(l.Name)) > 60 {
		return "Plan name must be 1–60 characters"
	}
	if (l.CenterX == nil) != (l.CenterY == nil) {
		return "Enter both centre coordinates, or neither"
	}
	if l.CenterX != nil && (*l.CenterX < 0 || *l.CenterX > 9999 || *l.CenterY < 0 || *l.CenterY > 9999) {
		return "Centre coordinates must be between 0 and 9999"
	}
	if len(l.Items) > hiveMaxItems {
		return fmt.Sprintf("A plan holds at most %d items", hiveMaxItems)
	}
	seen := map[int]bool{}
	taken := map[[2]int]bool{}
	for i := range l.Items {
		it := &l.Items[i]
		it.Label = strings.TrimSpace(it.Label)
		if len([]rune(it.Label)) > 40 {
			return "Labels must be at most 40 characters"
		}
		switch it.Kind {
		case "member":
			if it.MemberID == nil {
				return "A base needs a member"
			}
			if seen[*it.MemberID] {
				return "A member can stand on a plan only once"
			}
			seen[*it.MemberID] = true
			it.Label, it.Size = "", hiveBaseSize
		case "building", "reserved":
			it.MemberID = nil
			if it.Size < 1 || it.Size > hiveMaxSize || it.Size%2 == 0 {
				return "Building size must be 1, 3, 5, 7 or 9 tiles"
			}
		default:
			return "Unknown item type"
		}
		if it.X < -hiveReach || it.X > hiveReach || it.Y < -hiveReach || it.Y > hiveReach {
			return "An item is too far from the centre"
		}
		half := it.Size / 2
		for x := it.X - half; x <= it.X+half; x++ {
			for y := it.Y - half; y <= it.Y+half; y++ {
				if taken[[2]int{x, y}] {
					return fmt.Sprintf("Two items overlap at %d / %d", x, y)
				}
				taken[[2]int{x, y}] = true
			}
		}
	}
	return ""
}

// decodeHiveLayout reads and checks the body; false means the response is written.
func decodeHiveLayout(w http.ResponseWriter, r *http.Request, l *HiveLayout) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(l); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return false
	}
	if msg := normaliseHiveLayout(l); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return false
	}
	return true
}

var errHiveUnknownMember = errors.New("hive item names no member")

func replaceHiveItemsTx(tx *sql.Tx, layoutID int, items []HiveItem) error {
	if _, err := tx.Exec(`DELETE FROM hive_items WHERE layout_id = ?`, layoutID); err != nil {
		return err
	}
	for _, it := range items {
		if it.MemberID != nil {
			var n int
			if err := tx.QueryRow(`SELECT COUNT(*) FROM members WHERE id = ?`, *it.MemberID).Scan(&n); err != nil {
				return err
			}
			if n == 0 {
				return errHiveUnknownMember
			}
		}
		if _, err := tx.Exec(`INSERT INTO hive_items (layout_id, kind, member_id, label, x, y, size) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			layoutID, it.Kind, it.MemberID, it.Label, it.X, it.Y, it.Size); err != nil {
			return err
		}
	}
	return nil
}

func hiveWriteError(w http.ResponseWriter, what string, err error) {
	if errors.Is(err, errHiveUnknownMember) {
		http.Error(w, "A member on this plan no longer exists. Reload the page.", http.StatusConflict)
		return
	}
	slog.Error(what, "error", err)
	http.Error(w, "Database error", http.StatusInternalServerError)
}

func getHiveLayouts(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT id, name, center_x, center_y, y_up, version, updated_at FROM hive_layouts ORDER BY id DESC`)
	if err != nil {
		hiveWriteError(w, "getHiveLayouts: query failed", err)
		return
	}
	defer rows.Close()
	list := []HiveLayout{}
	for rows.Next() {
		var l HiveLayout
		if err := rows.Scan(&l.ID, &l.Name, &l.CenterX, &l.CenterY, &l.YUp, &l.Version, &l.UpdatedAt); err != nil {
			hiveWriteError(w, "getHiveLayouts: scan failed", err)
			return
		}
		list = append(list, l)
	}
	if err := rows.Err(); err != nil {
		hiveWriteError(w, "getHiveLayouts: read failed", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func loadHiveLayout(id int) (HiveLayout, error) {
	l := HiveLayout{Items: []HiveItem{}}
	err := db.QueryRow(`SELECT id, name, center_x, center_y, y_up, version, updated_at FROM hive_layouts WHERE id = ?`, id).
		Scan(&l.ID, &l.Name, &l.CenterX, &l.CenterY, &l.YUp, &l.Version, &l.UpdatedAt)
	if err != nil {
		return l, err
	}
	rows, err := db.Query(`SELECT kind, member_id, label, x, y, size FROM hive_items WHERE layout_id = ? ORDER BY y, x`, id)
	if err != nil {
		return l, err
	}
	defer rows.Close()
	for rows.Next() {
		var it HiveItem
		if err := rows.Scan(&it.Kind, &it.MemberID, &it.Label, &it.X, &it.Y, &it.Size); err != nil {
			return l, err
		}
		l.Items = append(l.Items, it)
	}
	return l, rows.Err()
}

func getHiveLayout(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	l, err := loadHiveLayout(id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Plan not found", http.StatusNotFound)
		return
	}
	if err != nil {
		hiveWriteError(w, "getHiveLayout: load failed", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(l)
}

// getHiveMembers lists members with their latest main-team and summed team power.
func getHiveMembers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT m.id, m.name, m.rank,
			COALESCE(SUM(CASE WHEN h.team = 1 THEN h.power END), 0), COALESCE(SUM(CASE WHEN h.team <= ? THEN h.power END), 0)
		FROM members m
		LEFT JOIN team_power_history h ON h.member_id = m.id AND h.id = (
			SELECT l.id FROM team_power_history l WHERE l.member_id = h.member_id AND l.team = h.team
			ORDER BY l.recorded_at DESC, l.id DESC LIMIT 1)
		GROUP BY m.id ORDER BY m.name COLLATE NOCASE`, totalTeams)
	if err != nil {
		hiveWriteError(w, "getHiveMembers: query failed", err)
		return
	}
	defer rows.Close()
	list := []HiveMember{}
	for rows.Next() {
		var m HiveMember
		if err := rows.Scan(&m.ID, &m.Name, &m.Rank, &m.T1, &m.Total); err != nil {
			hiveWriteError(w, "getHiveMembers: scan failed", err)
			return
		}
		list = append(list, m)
	}
	if err := rows.Err(); err != nil {
		hiveWriteError(w, "getHiveMembers: read failed", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func createHiveLayout(w http.ResponseWriter, r *http.Request) {
	var l HiveLayout
	if !decodeHiveLayout(w, r, &l) {
		return
	}
	tx, err := db.Begin()
	if err != nil {
		hiveWriteError(w, "createHiveLayout: begin failed", err)
		return
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO hive_layouts (name, center_x, center_y, y_up) VALUES (?, ?, ?, ?)`, l.Name, l.CenterX, l.CenterY, l.YUp)
	if err != nil {
		hiveWriteError(w, "createHiveLayout: insert failed", err)
		return
	}
	id64, err := res.LastInsertId()
	if err == nil {
		err = replaceHiveItemsTx(tx, int(id64), l.Items)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		hiveWriteError(w, "createHiveLayout: save failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "created", "hive_layout", l.Name, false)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int{"id": int(id64), "version": 1})
}

// hiveChanges describes a save for the activity log.
func hiveChanges(old, cur HiveLayout) string {
	var changes []string
	if old.Name != cur.Name {
		changes = append(changes, "name: "+old.Name+" → "+cur.Name)
	}
	centre := func(l HiveLayout) string {
		if l.CenterX == nil {
			return "none"
		}
		return fmt.Sprintf("%d/%d", *l.CenterX, *l.CenterY)
	}
	if centre(old) != centre(cur) {
		changes = append(changes, "centre: "+centre(old)+" → "+centre(cur))
	}
	if old.YUp != cur.YUp {
		changes = append(changes, "Y direction changed")
	}
	spot := func(l HiveLayout) (map[int][2]int, int) {
		m, other := map[int][2]int{}, 0
		for _, it := range l.Items {
			if it.MemberID != nil {
				m[*it.MemberID] = [2]int{it.X, it.Y}
			} else {
				other++
			}
		}
		return m, other
	}
	was, wasOther := spot(old)
	now, nowOther := spot(cur)
	var placed, moved, removed int
	for id, p := range now {
		if q, ok := was[id]; !ok {
			placed++
		} else if p != q {
			moved++
		}
	}
	for id := range was {
		if _, ok := now[id]; !ok {
			removed++
		}
	}
	for _, c := range []struct {
		n    int
		what string
	}{{placed, "placed"}, {moved, "moved"}, {removed, "taken off"}} {
		if c.n > 0 {
			changes = append(changes, fmt.Sprintf("%d %s", c.n, c.what))
		}
	}
	if wasOther != nowOther {
		changes = append(changes, fmt.Sprintf("buildings and reserved spots: %d → %d", wasOther, nowOther))
	}
	return strings.Join(changes, "; ")
}

func updateHiveLayout(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var l HiveLayout
	if !decodeHiveLayout(w, r, &l) {
		return
	}
	old, err := loadHiveLayout(id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Plan not found", http.StatusNotFound)
		return
	}
	if err != nil {
		hiveWriteError(w, "updateHiveLayout: load failed", err)
		return
	}
	tx, err := db.Begin()
	if err != nil {
		hiveWriteError(w, "updateHiveLayout: begin failed", err)
		return
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE hive_layouts SET name = ?, center_x = ?, center_y = ?, y_up = ?,
		version = version + 1, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND version = ?`,
		l.Name, l.CenterX, l.CenterY, l.YUp, id, l.Version)
	if err != nil {
		hiveWriteError(w, "updateHiveLayout: update failed", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		http.Error(w, "Someone else saved this plan in the meantime. Save yours as a copy, or reload to see theirs.", http.StatusConflict)
		return
	}
	err = replaceHiveItemsTx(tx, id, l.Items)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		hiveWriteError(w, "updateHiveLayout: save failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "updated", "hive_layout", l.Name, false, hiveChanges(old, l))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"id": id, "version": l.Version + 1})
}

func deleteHiveLayout(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	tx, err := db.Begin()
	if err != nil {
		hiveWriteError(w, "deleteHiveLayout: begin failed", err)
		return
	}
	defer tx.Rollback()
	var name string
	err = tx.QueryRow(`SELECT name FROM hive_layouts WHERE id = ?`, id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Plan not found", http.StatusNotFound)
		return
	}
	for _, q := range []string{`DELETE FROM hive_items WHERE layout_id = ?`, `DELETE FROM hive_layouts WHERE id = ?`} {
		if err == nil {
			_, err = tx.Exec(q, id)
		}
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		hiveWriteError(w, "deleteHiveLayout: delete failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "deleted", "hive_layout", name, false)
	w.WriteHeader(http.StatusNoContent)
}
