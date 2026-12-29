package app

import "testing"

func TestLastIntelEnabledFor(t *testing.T) {
	t.Setenv("LASTINTEL_TOKEN", "tok")
	admin := &AuthUser{ID: 1, IsAdmin: true}
	officer := &AuthUser{ID: 2, Rank: "R4"}
	previewing := &AuthUser{ID: 1, Rank: "R4", RealIsAdmin: true}
	for _, c := range []struct {
		value string
		user  *AuthUser
		want  bool
	}{
		{"", admin, false},
		{"off", admin, false},
		{"admins", admin, true},
		{"admins", officer, false},
		{"admins", previewing, false},
		{"admins", nil, false},
		{"on", officer, true},
	} {
		t.Setenv("LASTINTEL", c.value)
		if got := lastIntelEnabledFor(c.user); got != c.want {
			t.Errorf("LASTINTEL=%q user=%+v: got %v, want %v", c.value, c.user, got, c.want)
		}
	}
}
