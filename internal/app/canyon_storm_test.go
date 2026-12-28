package app

import (
	"net/http"
	"strings"
	"testing"
)

// Canyon Storm (095): tracked per task force like Desert Storm, with no weekday rule.
func TestCanyonStormIsTrackedPerTaskForce(t *testing.T) {
	setupSettingsTestDB(t)
	var id, sys int
	var rule, key string
	if err := db.QueryRow(`SELECT t.id, t.is_system, p.absence_rule, pt.key FROM schedule_event_types t
		JOIN participation_types p ON p.event_type_id = t.id
		JOIN participation_trackables pt ON pt.event_type_id = t.id
		WHERE t.short_name = 'CS'`).Scan(&id, &sys, &rule, &key); err != nil {
		t.Fatalf("CS type: %v", err)
	}
	if sys != 1 || rule != "role" || key != "points" {
		t.Errorf("CS = system %d, rule %q, trackable %q", sys, rule, key)
	}

	event := func(date, tf string) map[string]any {
		return map[string]any{"event_type_id": id, "event_date": date, "event_time": "12:30", "task_force": tf}
	}
	if rr := createEvent(t, event("2026-12-24", "")); rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "Canyon Storm needs a task force") {
		t.Errorf("CS without a task force = %d %q", rr.Code, rr.Body.String())
	}
	for _, tf := range []string{"A", "B"} {
		if rr := createEvent(t, event("2026-12-24", tf)); rr.Code != http.StatusCreated {
			t.Fatalf("CS TF %s on a Thursday = %d %q", tf, rr.Code, rr.Body.String())
		}
	}
	if rr := createEvent(t, event("2026-12-24", "A")); rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "Canyon Storm Task Force A is already scheduled") {
		t.Errorf("second CS TF A = %d %q", rr.Code, rr.Body.String())
	}
	// The other storm on the same date is a different battle.
	ds := map[string]any{"event_type_id": dsTypeID(t), "event_date": "2026-12-25", "event_time": "18:30", "task_force": "A"}
	cs := event("2026-12-25", "A")
	if rr := createEvent(t, ds); rr.Code != http.StatusCreated {
		t.Fatalf("DS = %d %q", rr.Code, rr.Body.String())
	}
	if rr := createEvent(t, cs); rr.Code != http.StatusCreated {
		t.Errorf("CS beside DS = %d %q", rr.Code, rr.Body.String())
	}
}
