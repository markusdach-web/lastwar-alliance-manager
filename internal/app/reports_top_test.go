package app

import "testing"

func TestTopBoards(t *testing.T) {
	setupPreviewTestDB(t)
	a, b, c := seedMember(t, "Alder", "R3"), seedMember(t, "Birch", "R1"), seedMember(t, "Cedar", "R4")
	gone := seedMember(t, "Gone", "EX")
	vs := func(id int, week string, monday, saturday int) {
		mustExec(t, `INSERT INTO vs_points (member_id, week_date, monday, saturday) VALUES (?, ?, ?, ?)`, id, week, monday, saturday)
	}
	// Three of the four weeks before Monday 28 Dec are recorded; 7 Dec is not.
	vs(a, "2026-11-30", 50, 50)
	vs(a, "2026-12-14", 100, 0)
	vs(a, "2026-12-21", 100, 0)
	vs(b, "2026-12-21", 300, 60) // one strong week, absent from the other two
	vs(c, "2026-11-30", 60, 60)
	vs(c, "2026-12-14", 0, 0)
	vs(c, "2026-12-28", 9000, 0) // the running week does not count
	vs(gone, "2026-12-21", 5000, 0)
	now := mustTime(t, "2026-12-28T12:00:00Z")

	got, err := runTopVSReport(db, now)
	if err != nil {
		t.Fatal(err)
	}
	if got.Weeks[0] != "2026-11-30" || got.Weeks[3] != "2026-12-21" || got.Recorded[1] || !got.Recorded[2] {
		t.Errorf("weeks %v recorded %v", got.Weeks, got.Recorded)
	}
	if len(got.Members) != 3 {
		t.Fatalf("%d members, want 3: %+v", len(got.Members), got.Members)
	}
	for i, want := range []struct {
		name       string
		total, avg int64
	}{{"Birch", 360, 120}, {"Alder", 300, 100}, {"Cedar", 120, 40}} {
		m := got.Members[i]
		if m.Name != want.name || m.Total != want.total || m.Average != want.avg || m.Place != i+1 {
			t.Errorf("place %d = %+v, want %+v", i+1, m, want)
		}
	}
	if p := got.Members[1].Places; p[0] != 2 || p[1] != 0 || p[2] != 1 || p[3] != 2 {
		t.Errorf("Alder's weekly places = %v", p)
	}
	if got.Members[0].Weeks[0] != nil {
		t.Error("a week without a row must stay blank, not 0")
	}

	donationDayAt(t, a, "2026-12-27", 100, 2000)
	donationDayAt(t, b, "2026-12-27", 100, 3000)
	don, err := runTopDonationsReport(db, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(don.Members) != 2 || don.Members[0].Name != "Birch" || don.Members[0].Average != 3000 {
		t.Errorf("donations: %+v", don.Members)
	}
}

// More than twenty members: the list ends at place 20, a tie on it included.
func TestTopBoardCut(t *testing.T) {
	var members []topMember
	for i := range 25 {
		v := int64(100 - min(i, 19))
		members = append(members, topMember{Weeks: []*int64{&v}, Places: make([]int, 1)})
	}
	if b := buildTopBoard([]string{"w"}, members); len(b.Members) != 25 || b.Members[24].Place != 20 {
		t.Errorf("a tie on place 20: %d members", len(b.Members))
	}
	for i := range members {
		v := int64(100 - i)
		members[i] = topMember{Weeks: []*int64{&v}, Places: make([]int, 1)}
	}
	if b := buildTopBoard([]string{"w"}, members); len(b.Members) != 20 {
		t.Errorf("%d members, want 20", len(b.Members))
	}
}
