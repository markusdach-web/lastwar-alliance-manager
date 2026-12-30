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
	"time"

	"github.com/gorilla/mux"

	"lastwar-alliance/internal/gametime"
)

// Storm weeks: one record per Desert Storm or Canyon Storm week with both task forces'
// lineups, results and absences. The Desert Storm planner (handlers_storm.go) stays the
// place for groups, buildings and the battle mail; it holds only the current lineup.

const (
	stormWindowWeeks = 6  // the recent weeks the lineup's deployment figures cover
	powerStaleDays   = 14 // a team power older than this is flagged in the lineup
)

// stormKinds maps a storm's event short name to its name and the weekday it is fought on.
var stormKinds = map[string]struct {
	Name string
	Day  time.Weekday
}{
	"DS": {"Desert Storm", time.Friday},
	"CS": {"Canyon Storm", time.Thursday},
}

// stormPlaces is how many members a task force lines up in each role.
var stormPlaces = map[string]int{"starter": 20, "sub": 10}

// stormPosts are the positions a starter can be sent to, per storm. The Desert Storm keys are the
// ones the group planner uses (static/storm.js). static/storm-map.js draws them all.
var stormPosts = map[string]map[string]string{"DS": {
	"field_hospital_1":  "Field Hospital I",
	"field_hospital_2":  "Field Hospital II",
	"field_hospital_3":  "Field Hospital III",
	"field_hospital_4":  "Field Hospital IV",
	"oil_refinery_1":    "Oil Refinery I",
	"oil_refinery_2":    "Oil Refinery II",
	"science_hub":       "Science Hub",
	"info_center":       "Info Center",
	"nuclear_silo":      "Nuclear Silo",
	"arsenal":           "Arsenal",
	"mercenary_factory": "Mercenary Factory",
}, "CS": {
	"data_center_1":      "Data Center I",
	"data_center_2":      "Data Center II",
	"power_tower":        "Power Tower",
	"serum_factory_1":    "Serum Factory I",
	"serum_factory_2":    "Serum Factory II",
	"defense_system_1":   "Defense System I",
	"defense_system_2":   "Defense System II",
	"virus_lab":          "Virus Lab",
	"sample_warehouse_1": "Sample Warehouse I",
	"sample_warehouse_2": "Sample Warehouse II",
	"sample_warehouse_3": "Sample Warehouse III",
	"sample_warehouse_4": "Sample Warehouse IV",
	"floater_left":       "Floaters left",
	"floater_right":      "Floaters right",
}}

// stormFloaters is how many starters each floater position takes; buildings have no limit.
const stormFloaters = 3

type StormWeekSlot struct {
	TaskForce string `json:"task_force"`
	Role      string `json:"role"`
	Position  int    `json:"position"`
	MemberID  int    `json:"member_id"`
	Absent    bool   `json:"absent"`
	Post      string `json:"post"` // a stormPosts key; "" = none, always so for substitutes
}

// StormWeek is one week. The list endpoint leaves Slots nil.
type StormWeek struct {
	ID         int             `json:"id"`
	Kind       string          `json:"kind"`
	BattleDate string          `json:"battle_date"`
	Notes      string          `json:"notes"`
	ResultA    string          `json:"result_a"`
	ResultB    string          `json:"result_b"`
	Applied    bool            `json:"applied"`
	Version    int             `json:"version"`
	Slots      []StormWeekSlot `json:"slots,omitempty"`
}

// StormMember is a member as the lineup shows them. Starts and Subs cover the
// recent weeks without the one on screen, so they say what a member did elsewhere; Counted and Absent cover every week whose absences were booked.
type StormMember struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Rank     string `json:"rank"`
	T1       int64  `json:"t1"`
	T2       int64  `json:"t2"`
	T3       int64  `json:"t3"`
	Hero     int64  `json:"hero"`
	PowerAge *int   `json:"power_age"` // days since the last team power, nil = never
	Starts   int    `json:"starts"`
	Subs     int    `json:"subs"`
	Counted  int    `json:"counted"`
	Absent   int    `json:"absent"`
	Banned   bool   `json:"banned"`
}

type StormBan struct {
	ID         int    `json:"id"`
	MemberID   int    `json:"member_id"`
	MemberName string `json:"member_name"`
	From       string `json:"from"`
	To         string `json:"to"`
	Desert     bool   `json:"desert"`
	Canyon     bool   `json:"canyon"`
	Reason     string `json:"reason"`
}

func (b StormBan) covers(kind, battleDate string) bool {
	if kind == "DS" && !b.Desert || kind == "CS" && !b.Canyon {
		return false
	}
	d, err := time.Parse("2006-01-02", battleDate)
	if err != nil {
		return false
	}
	monday := d.AddDate(0, 0, -(int(d.Weekday())+6)%7)
	return b.From <= monday.AddDate(0, 0, 6).Format("2006-01-02") && b.To >= monday.Format("2006-01-02")
}

func stormWeekError(w http.ResponseWriter, what string, err error) {
	slog.Error(what, "error", err)
	http.Error(w, "Database error", http.StatusInternalServerError)
}

func writeStormJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// loadStormWeeks returns a storm's weeks, oldest first, with their slots.
func loadStormWeeks(q rowQueryer, kind string) ([]StormWeek, error) {
	rows, err := q.Query(`SELECT id, kind, battle_date, notes, result_a, result_b, applied, version
		FROM storm_weeks WHERE kind = ? ORDER BY battle_date`, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	weeks, at := []StormWeek{}, map[int]int{}
	for rows.Next() {
		s := StormWeek{Slots: []StormWeekSlot{}}
		if err := rows.Scan(&s.ID, &s.Kind, &s.BattleDate, &s.Notes, &s.ResultA, &s.ResultB, &s.Applied, &s.Version); err != nil {
			return nil, err
		}
		at[s.ID] = len(weeks)
		weeks = append(weeks, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	slots, err := q.Query(`SELECT s.week_id, s.task_force, s.role, s.position, s.member_id, s.absent, s.post
		FROM storm_week_slots s JOIN storm_weeks w ON w.id = s.week_id
		WHERE w.kind = ? ORDER BY s.task_force, s.role, s.position`, kind)
	if err != nil {
		return nil, err
	}
	defer slots.Close()
	for slots.Next() {
		var id int
		var s StormWeekSlot
		if err := slots.Scan(&id, &s.TaskForce, &s.Role, &s.Position, &s.MemberID, &s.Absent, &s.Post); err != nil {
			return nil, err
		}
		weeks[at[id]].Slots = append(weeks[at[id]].Slots, s)
	}
	return weeks, slots.Err()
}

func loadStormBans(q rowQueryer) ([]StormBan, error) {
	rows, err := q.Query(`SELECT b.id, b.member_id, m.name, b.from_date, b.to_date, b.desert, b.canyon, b.reason
		FROM storm_bans b JOIN members m ON m.id = b.member_id ORDER BY b.from_date DESC, b.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []StormBan{}
	for rows.Next() {
		var b StormBan
		if err := rows.Scan(&b.ID, &b.MemberID, &b.MemberName, &b.From, &b.To, &b.Desert, &b.Canyon, &b.Reason); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// loadStormRoster returns every member, former ones included: an old week may name one.
func loadStormRoster(q rowQueryer, now time.Time) ([]StormMember, error) {
	rows, err := q.Query(`
		SELECT m.id, m.name, m.rank,
			COALESCE((SELECT power FROM team_power_history WHERE member_id = m.id AND team = 1 ORDER BY recorded_at DESC, id DESC LIMIT 1), 0),
			COALESCE((SELECT power FROM team_power_history WHERE member_id = m.id AND team = 2 ORDER BY recorded_at DESC, id DESC LIMIT 1), 0),
			COALESCE((SELECT power FROM team_power_history WHERE member_id = m.id AND team = 3 ORDER BY recorded_at DESC, id DESC LIMIT 1), 0),
			COALESCE((SELECT power FROM hero_power_history WHERE member_id = m.id ORDER BY recorded_at DESC, id DESC LIMIT 1), 0),
			COALESCE((SELECT date(MAX(datetime(recorded_at))) FROM team_power_history WHERE member_id = m.id), '')
		FROM members m ORDER BY m.name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	today, _ := time.Parse("2006-01-02", gametime.DateOf(now))
	out := []StormMember{}
	for rows.Next() {
		var m StormMember
		var last string
		if err := rows.Scan(&m.ID, &m.Name, &m.Rank, &m.T1, &m.T2, &m.T3, &m.Hero, &last); err != nil {
			return nil, err
		}
		if d, err := time.Parse("2006-01-02", last); err == nil {
			age := max(0, int(today.Sub(d).Hours()/24))
			m.PowerAge = &age
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// countStormWeeks fills in each member's deployments and absences. shown is the week on
// screen, 0 for the reliability list, whose starts and subs cover every week. It returns how
// many weeks the recent window holds.
func countStormWeeks(members []StormMember, weeks []StormWeek, shown int) int {
	at := map[int]*StormMember{}
	for i := range members {
		at[members[i].ID] = &members[i]
	}
	first := 0
	if shown != 0 {
		first = max(0, len(weeks)-stormWindowWeeks)
	}
	for i, w := range weeks {
		for _, s := range w.Slots {
			m := at[s.MemberID]
			if m == nil {
				continue
			}
			if i >= first && w.ID != shown {
				if s.Role == "starter" {
					m.Starts++
				} else {
					m.Subs++
				}
			}
			if w.Applied {
				m.Counted++
				if s.Absent {
					m.Absent++
				}
			}
		}
	}
	return len(weeks) - first
}

// stormKindParam reads ?kind=; false means the response is written.
func stormKindParam(w http.ResponseWriter, r *http.Request) (string, bool) {
	kind := r.URL.Query().Get("kind")
	if _, ok := stormKinds[kind]; !ok {
		http.Error(w, "Unknown storm", http.StatusBadRequest)
		return "", false
	}
	return kind, true
}

// GET /api/storm-weeks?kind=DS
func getStormWeeks(w http.ResponseWriter, r *http.Request) {
	kind, ok := stormKindParam(w, r)
	if !ok {
		return
	}
	weeks, err := loadStormWeeks(db, kind)
	if err != nil {
		stormWeekError(w, "getStormWeeks: load failed", err)
		return
	}
	for i := range weeks {
		weeks[i].Slots = nil
	}
	writeStormJSON(w, weeks)
}

// getStormWeek returns one week and the roster around it. Someone who may only look gets the
// lineup itself: names and results, no reliability, absences or bans. The Canyon Storm map also
// shows T1 to T3, which every member with access to the alliance can look up.
func getStormWeek(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	manage := userHasPermission(getAuthUser(r), "manage_storm")
	var kind string
	err := db.QueryRow(`SELECT kind FROM storm_weeks WHERE id = ?`, id).Scan(&kind)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Week not found", http.StatusNotFound)
		return
	}
	if err != nil {
		stormWeekError(w, "getStormWeek: read failed", err)
		return
	}
	weeks, err := loadStormWeeks(db, kind)
	if err != nil {
		stormWeekError(w, "getStormWeek: load failed", err)
		return
	}
	members, err := loadStormRoster(db, time.Now())
	if err != nil {
		stormWeekError(w, "getStormWeek: roster failed", err)
		return
	}
	bans, err := loadStormBans(db)
	if err != nil {
		stormWeekError(w, "getStormWeek: bans failed", err)
		return
	}
	var week StormWeek
	for _, s := range weeks {
		if s.ID == id {
			week = s
		}
	}
	window := countStormWeeks(members, weeks, id)
	banned := map[int]bool{}
	for _, b := range bans {
		if b.covers(week.Kind, week.BattleDate) {
			banned[b.MemberID] = true
		}
	}
	placed := map[int]bool{}
	for i := range week.Slots {
		placed[week.Slots[i].MemberID] = true
		if !manage {
			week.Slots[i].Absent = false
		}
	}
	list := []StormMember{}
	for _, m := range members {
		if !placed[m.ID] && (!manage || m.Rank == "EX") {
			continue
		}
		if !manage {
			seen := StormMember{ID: m.ID, Name: m.Name, Rank: m.Rank}
			if kind == "CS" {
				seen.T1, seen.T2, seen.T3 = m.T1, m.T2, m.T3
			}
			m = seen
		}
		m.Banned = manage && banned[m.ID]
		list = append(list, m)
	}
	if !manage {
		week.Notes = ""
	}
	if week.Slots == nil {
		week.Slots = []StormWeekSlot{}
	}
	writeStormJSON(w, struct {
		Week    StormWeek     `json:"week"`
		Members []StormMember `json:"members"`
		Window  int           `json:"window"`
	}{week, list, window})
}

// GET /api/storm-weeks/reliability?kind=DS
func getStormReliability(w http.ResponseWriter, r *http.Request) {
	kind, ok := stormKindParam(w, r)
	if !ok {
		return
	}
	weeks, err := loadStormWeeks(db, kind)
	if err != nil {
		stormWeekError(w, "getStormReliability: load failed", err)
		return
	}
	members, err := loadStormRoster(db, time.Now())
	if err != nil {
		stormWeekError(w, "getStormReliability: roster failed", err)
		return
	}
	countStormWeeks(members, weeks, 0)
	list := []StormMember{}
	for _, m := range members {
		if m.Starts+m.Subs > 0 && m.Rank != "EX" {
			list = append(list, m)
		}
	}
	writeStormJSON(w, list)
}

// POST /api/storm-weeks {kind, battle_date, notes}
func createStormWeek(w http.ResponseWriter, r *http.Request) {
	var in StormWeek
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	storm, ok := stormKinds[in.Kind]
	if !ok {
		http.Error(w, "Unknown storm", http.StatusBadRequest)
		return
	}
	d, err := time.Parse("2006-01-02", in.BattleDate)
	if err != nil || d.Weekday() != storm.Day {
		http.Error(w, storm.Name+" is fought on a "+storm.Day.String(), http.StatusBadRequest)
		return
	}
	in.Notes = strings.TrimSpace(in.Notes)
	if len([]rune(in.Notes)) > 2000 {
		http.Error(w, "Notes must be at most 2000 characters", http.StatusBadRequest)
		return
	}
	res, err := db.Exec(`INSERT INTO storm_weeks (kind, battle_date, notes) VALUES (?, ?, ?)`, in.Kind, in.BattleDate, in.Notes)
	if isUniqueViolation(err) {
		http.Error(w, "This week already exists", http.StatusConflict)
		return
	}
	if err != nil {
		stormWeekError(w, "createStormWeek: insert failed", err)
		return
	}
	id, err := res.LastInsertId()
	if err != nil {
		stormWeekError(w, "createStormWeek: no id", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "created", "storm_week", storm.Name+" "+in.BattleDate, false)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int64{"id": id})
}

// checkStormWeek checks a week from the browser. Its message is shown as is.
func checkStormWeek(s *StormWeek) string {
	s.Notes = strings.TrimSpace(s.Notes)
	if len([]rune(s.Notes)) > 2000 {
		return "Notes must be at most 2000 characters"
	}
	for _, res := range []string{s.ResultA, s.ResultB} {
		if res != "" && res != "win" && res != "loss" {
			return "Unknown result"
		}
	}
	places, seen := map[string]bool{}, map[int]bool{}
	for _, sl := range s.Slots {
		if sl.TaskForce != "A" && sl.TaskForce != "B" || sl.Position < 1 || sl.Position > stormPlaces[sl.Role] {
			return "Unknown place in the lineup"
		}
		key := stormPlaceName(sl)
		if sl.Post != "" && sl.Role != "starter" {
			return "Unknown position on the map"
		}
		if places[key] {
			return "A place in the lineup can hold only one member"
		}
		if seen[sl.MemberID] {
			return "A member can be placed only once a week"
		}
		places[key], seen[sl.MemberID] = true, true
	}
	return ""
}

func stormPlaceName(s StormWeekSlot) string {
	return fmt.Sprintf("%s %s %d", s.TaskForce, s.Role, s.Position)
}

// stormWeekChanges describes a save for the activity log.
func stormWeekChanges(old, cur StormWeek, names map[int]string) string {
	var changes []string
	or := func(s, empty string) string {
		if s == "" {
			return empty
		}
		return s
	}
	for _, c := range [][3]string{{"result A", old.ResultA, cur.ResultA}, {"result B", old.ResultB, cur.ResultB}} {
		if c[1] != c[2] {
			changes = append(changes, c[0]+": "+or(c[1], "open")+" → "+or(c[2], "open"))
		}
	}
	if old.Notes != cur.Notes {
		changes = append(changes, "notes changed")
	}
	was := map[string]StormWeekSlot{}
	for _, s := range old.Slots {
		was[stormPlaceName(s)] = s
	}
	absent := func(s StormWeekSlot) {
		if s.Absent {
			changes = append(changes, names[s.MemberID]+": absent")
		} else {
			changes = append(changes, names[s.MemberID]+": no longer absent")
		}
	}
	posts, postOf := stormPosts[old.Kind], map[int]string{}
	for _, s := range old.Slots {
		postOf[s.MemberID] = s.Post
	}
	for _, s := range cur.Slots {
		if was := postOf[s.MemberID]; was != s.Post {
			changes = append(changes, names[s.MemberID]+": "+or(posts[was], "no position")+" → "+or(posts[s.Post], "no position"))
		}
		key := stormPlaceName(s)
		o, ok := was[key]
		delete(was, key)
		if !ok || o.MemberID != s.MemberID {
			from := "empty"
			if ok {
				from = names[o.MemberID]
			}
			changes = append(changes, key+": "+from+" → "+names[s.MemberID])
			if s.Absent {
				absent(s)
			}
		} else if o.Absent != s.Absent {
			absent(s)
		}
	}
	for _, s := range old.Slots {
		if _, gone := was[stormPlaceName(s)]; gone {
			changes = append(changes, stormPlaceName(s)+": "+names[s.MemberID]+" → empty")
		}
	}
	return strings.Join(changes, "; ")
}

// PUT /api/storm-weeks/{id}: notes, results and the whole lineup, against the version the
// page loaded.
func updateStormWeek(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var in StormWeek
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<18)).Decode(&in); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if msg := checkStormWeek(&in); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	tx, err := db.Begin()
	if err != nil {
		stormWeekError(w, "updateStormWeek: begin failed", err)
		return
	}
	defer tx.Rollback()

	var kind string
	err = tx.QueryRow(`SELECT kind FROM storm_weeks WHERE id = ?`, id).Scan(&kind)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Week not found", http.StatusNotFound)
		return
	}
	if err != nil {
		stormWeekError(w, "updateStormWeek: read failed", err)
		return
	}
	weeks, err := loadStormWeeks(tx, kind)
	if err != nil {
		stormWeekError(w, "updateStormWeek: load failed", err)
		return
	}
	members, err := loadStormRoster(tx, time.Now())
	if err != nil {
		stormWeekError(w, "updateStormWeek: roster failed", err)
		return
	}
	var old StormWeek
	for _, s := range weeks {
		if s.ID == id {
			old = s
		}
	}
	if old.Version != in.Version {
		http.Error(w, "Somebody else changed this week in the meantime. Reload the page.", http.StatusConflict)
		return
	}
	names := map[int]string{}
	for _, m := range members {
		names[m.ID] = m.Name
	}
	floaters := map[string]int{}
	for _, s := range in.Slots {
		if s.Post != "" && stormPosts[kind][s.Post] == "" {
			http.Error(w, "Unknown position on the map", http.StatusBadRequest)
			return
		}
		if strings.HasPrefix(s.Post, "floater_") {
			if floaters[s.TaskForce+s.Post]++; floaters[s.TaskForce+s.Post] > stormFloaters {
				http.Error(w, "All places there are taken.", http.StatusBadRequest)
				return
			}
		}
		if _, ok := names[s.MemberID]; !ok {
			http.Error(w, "A member in this lineup no longer exists. Reload the page.", http.StatusConflict)
			return
		}
	}
	changes := stormWeekChanges(old, in, names)
	if changes == "" {
		writeStormJSON(w, map[string]int{"version": old.Version})
		return
	}
	_, err = tx.Exec(`UPDATE storm_weeks SET notes = ?, result_a = ?, result_b = ?, version = version + 1 WHERE id = ?`,
		in.Notes, in.ResultA, in.ResultB, id)
	if err == nil {
		_, err = tx.Exec(`DELETE FROM storm_week_slots WHERE week_id = ?`, id)
	}
	for _, s := range in.Slots {
		if err != nil {
			break
		}
		_, err = tx.Exec(`INSERT INTO storm_week_slots (week_id, task_force, role, position, member_id, absent, post) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			id, s.TaskForce, s.Role, s.Position, s.MemberID, s.Absent, s.Post)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		stormWeekError(w, "updateStormWeek: save failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "updated", "storm_week", stormKinds[kind].Name+" "+old.BattleDate, false, changes)
	writeStormJSON(w, map[string]int{"version": old.Version + 1})
}

// POST /api/storm-weeks/{id}/apply {applied}: books the week's absences, or takes that back.
func applyStormWeek(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var in struct {
		Applied bool `json:"applied"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&in); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	var kind, date string
	var was bool
	var absent int
	err := db.QueryRow(`SELECT kind, battle_date, applied, (SELECT COUNT(*) FROM storm_week_slots WHERE week_id = storm_weeks.id AND absent = 1)
		FROM storm_weeks WHERE id = ?`, id).Scan(&kind, &date, &was, &absent)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Week not found", http.StatusNotFound)
		return
	}
	if err == nil && was != in.Applied {
		_, err = db.Exec(`UPDATE storm_weeks SET applied = ? WHERE id = ?`, in.Applied, id)
	}
	if err != nil {
		stormWeekError(w, "applyStormWeek: failed", err)
		return
	}
	if was != in.Applied {
		details := "booking taken back"
		if in.Applied {
			details = fmt.Sprintf("absences booked: %d", absent)
		}
		user := getAuthUser(r)
		logActivity(user.ID, user.Username, "updated", "storm_week", stormKinds[kind].Name+" "+date, false, details)
	}
	w.WriteHeader(http.StatusNoContent)
}

func deleteStormWeek(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	tx, err := db.Begin()
	if err != nil {
		stormWeekError(w, "deleteStormWeek: begin failed", err)
		return
	}
	defer tx.Rollback()
	var kind, date string
	err = tx.QueryRow(`SELECT kind, battle_date FROM storm_weeks WHERE id = ?`, id).Scan(&kind, &date)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Week not found", http.StatusNotFound)
		return
	}
	if err == nil {
		_, err = tx.Exec(`DELETE FROM storm_week_slots WHERE week_id = ?`, id)
	}
	if err == nil {
		_, err = tx.Exec(`DELETE FROM storm_weeks WHERE id = ?`, id)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		stormWeekError(w, "deleteStormWeek: failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "deleted", "storm_week", stormKinds[kind].Name+" "+date, false)
	w.WriteHeader(http.StatusNoContent)
}

func getStormBans(w http.ResponseWriter, r *http.Request) {
	bans, err := loadStormBans(db)
	if err != nil {
		stormWeekError(w, "getStormBans: load failed", err)
		return
	}
	writeStormJSON(w, bans)
}

func createStormBan(w http.ResponseWriter, r *http.Request) {
	var b StormBan
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&b); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	from, err1 := time.Parse("2006-01-02", b.From)
	to, err2 := time.Parse("2006-01-02", b.To)
	b.Reason = strings.TrimSpace(b.Reason)
	switch {
	case err1 != nil || err2 != nil || to.Before(from):
		http.Error(w, "Enter a start date and an end date after it", http.StatusBadRequest)
		return
	case !b.Desert && !b.Canyon:
		http.Error(w, "Choose at least one storm", http.StatusBadRequest)
		return
	case len([]rune(b.Reason)) > 300:
		http.Error(w, "Reason must be at most 300 characters", http.StatusBadRequest)
		return
	}
	err := db.QueryRow(`SELECT name FROM members WHERE id = ?`, b.MemberID).Scan(&b.MemberName)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Member not found", http.StatusBadRequest)
		return
	}
	if err == nil {
		_, err = db.Exec(`INSERT INTO storm_bans (member_id, from_date, to_date, desert, canyon, reason) VALUES (?, ?, ?, ?, ?, ?)`,
			b.MemberID, b.From, b.To, b.Desert, b.Canyon, b.Reason)
	}
	if err != nil {
		stormWeekError(w, "createStormBan: failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "created", "storm_ban", b.MemberName, true, b.From+" – "+b.To)
	w.WriteHeader(http.StatusCreated)
}

func deleteStormBan(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var name string
	err := db.QueryRow(`SELECT m.name FROM storm_bans b JOIN members m ON m.id = b.member_id WHERE b.id = ?`, id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Ban not found", http.StatusNotFound)
		return
	}
	if err == nil {
		_, err = db.Exec(`DELETE FROM storm_bans WHERE id = ?`, id)
	}
	if err != nil {
		stormWeekError(w, "deleteStormBan: failed", err)
		return
	}
	user := getAuthUser(r)
	logActivity(user.ID, user.Username, "deleted", "storm_ban", name, true)
	w.WriteHeader(http.StatusNoContent)
}

// stormWeekRoles returns the lineup of the week a battle belongs to as participation roles,
// empty when that week has none.
func stormWeekRoles(q rowQueryer, kind, date, taskForce string) ([]ptRole, error) {
	rows, err := q.Query(`SELECT s.member_id, m.name, s.role, s.task_force
		FROM storm_week_slots s JOIN storm_weeks w ON w.id = s.week_id JOIN members m ON m.id = s.member_id
		WHERE w.kind = ? AND w.battle_date = ? AND (? = '' OR s.task_force = ?)
		ORDER BY m.name COLLATE NOCASE`, kind, date, taskForce, taskForce)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ptRole{}
	for rows.Next() {
		var p ptRole
		if err := rows.Scan(&p.MemberID, &p.MemberName, &p.Role, &p.TaskForce); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
