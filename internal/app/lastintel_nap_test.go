package app

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"lastwar-alliance/internal/lastintel"
)

func TestNAPFromLastIntel(t *testing.T) {
	setupPreviewTestDB(t)
	mustExecT(t, `UPDATE settings SET our_server_id = 7, alliance_tag = 'US', nap_size = 2, nap_import_limit = 3 WHERE id = 1`)
	mustExecT(t, `INSERT INTO allies (tag, name, server, active) VALUES ('Aa', 'Old', '7', 0), ('AA', 'Now', '7', 1), ('BB', 'Elsewhere', '8', 1)`)
	mustExecT(t, `INSERT INTO ally_agreement_types (name) VALUES ('Test pact')`)
	mustExecT(t, `INSERT INTO ally_agreements (ally_id, agreement_type_id)
		SELECT (SELECT id FROM allies WHERE tag = 'AA'), id FROM ally_agreement_types WHERE name = 'Test pact'`)
	mustExecT(t, `INSERT INTO lastintel_readings (member_id, day, power, read_at) SELECT id, '2026-12-30', 1, '2026-12-30 08:00:00' FROM members LIMIT 1`)
	t.Setenv("LASTINTEL", "on")
	t.Setenv("LASTINTEL_TOKEN", "tok")

	calls, fail := 0, false
	old := lastIntelLadder
	lastIntelLadder = func(_ context.Context, server int) (*lastintel.Ladder, error) {
		calls++
		if fail || server != 7 {
			return nil, errors.New("down")
		}
		n := func(v int64) *int64 { return &v }
		return &lastintel.Ladder{Alliances: []lastintel.Roster{
			{Tag: "aa", Name: "First", Power: n(50), Kills: n(5), Count: 90}, {Tag: "BB", Power: n(40)},
			{Tag: "CC", Power: n(30)}, {Tag: "DD", Power: n(20)}, {Tag: "us", Name: "Ours", Power: n(10), Count: 81}}}, nil
	}
	reset := func() { ladderCache.server = -1 }
	reset()
	t.Cleanup(func() { lastIntelLadder = old; reset() })

	get := func() (res NAPResponse, code int) {
		w := serveRouter(t, "GET", "/api/allies/nap", "", sessionCookie(t, 1, ""))
		json.Unmarshal(w.Body.Bytes(), &res)
		return res, w.Code
	}
	get()
	res, code := get()
	if code != 200 || calls != 1 || res.LastIntelAt == "" || len(res.Alliances) != 3 {
		t.Fatalf("code %d, %d calls, %+v", code, calls, res)
	}
	first, second, us := res.Alliances[0], res.Alliances[1], res.Alliances[2]
	if !first.AllyActive || first.AllyID == nil || len(first.AgreementTypeIDs) != 1 || !first.InNAP || *first.MemberCount != 90 {
		t.Errorf("first = %+v", first)
	}
	if second.AllyID != nil {
		t.Error("an ally on another server was matched by its tag")
	}
	if !us.IsUs || *us.Rank != 5 || us.InNAP {
		t.Errorf("us = %+v", us)
	}
	if n := countT(t, `SELECT (SELECT COUNT(*) FROM external_alliances) + (SELECT COUNT(*) FROM alliance_stats_history)`); n != 0 {
		t.Errorf("%d rows stored, want none", n)
	}

	fail = true
	reset()
	if _, code := get(); code != 502 {
		t.Errorf("unreachable = %d, want 502", code)
	}
}
