package app

import (
	"strings"
	"testing"
)

func TestNormaliseHiveLayout(t *testing.T) {
	base := func(id, x, y int) HiveItem { return HiveItem{Kind: "member", MemberID: intp(id), X: x, Y: y} }
	cases := []struct {
		name string
		l    HiveLayout
		want string // "" = accepted, else part of the message
	}{
		{"touching bases fit", HiveLayout{Name: "A", Items: []HiveItem{base(1, 0, 0), base(2, 3, 0)}}, ""},
		{"overlap", HiveLayout{Name: "A", Items: []HiveItem{base(1, 0, 0), base(2, 2, 2)}}, "overlap"},
		{"member twice", HiveLayout{Name: "A", Items: []HiveItem{base(1, 0, 0), base(1, 9, 0)}}, "only once"},
		{"no member", HiveLayout{Name: "A", Items: []HiveItem{{Kind: "member"}}}, "needs a member"},
		{"even size", HiveLayout{Name: "A", Items: []HiveItem{{Kind: "building", Size: 2}}}, "size"},
		{"too far", HiveLayout{Name: "A", Items: []HiveItem{base(1, 61, 0)}}, "too far"},
		{"one coordinate", HiveLayout{Name: "A", CenterX: intp(5)}, "both"},
		{"no name", HiveLayout{Name: "  "}, "name"},
	}
	for _, c := range cases {
		msg := normaliseHiveLayout(&c.l)
		if (c.want == "") != (msg == "") || !strings.Contains(msg, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, msg, c.want)
		}
	}
	l := HiveLayout{Name: "A", Items: []HiveItem{{Kind: "member", MemberID: intp(1), Size: 9, Label: "x"}}}
	normaliseHiveLayout(&l)
	if l.Items[0].Size != hiveBaseSize || l.Items[0].Label != "" {
		t.Errorf("a base must always be %d tiles without a label, got %+v", hiveBaseSize, l.Items[0])
	}
}

func TestHiveChanges(t *testing.T) {
	old := HiveLayout{Name: "A", Items: []HiveItem{{MemberID: intp(1)}, {MemberID: intp(2), X: 3}}}
	cur := HiveLayout{Name: "B", Items: []HiveItem{{MemberID: intp(1), X: 6}, {MemberID: intp(3)}, {Kind: "building"}}}
	got := hiveChanges(old, cur)
	want := "name: A → B; 1 placed; 1 moved; 1 taken off; buildings and reserved spots: 0 → 1"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
