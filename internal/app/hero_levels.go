package app

import (
	"database/sql"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const (
	heroSkillMax    = -1  // the game shows "Max" instead of a number
	heroSkillLimit  = 40  // the highest cap the game shows; an exclusive weapon raises it from 30
	heroWeaponLimit = 100 // weapon, modules and equipment: only against typing errors
	heroStarLimit   = 5
)

// heroLevel is how far one of a member's heroes is; 0 = not entered.
type heroLevel struct {
	Weapon  int    `json:"weapon"`  // the exclusive weapon
	Skills  [4]int `json:"skills"`  // in the game's order; heroSkillMax = "Max"
	Modules [3]int `json:"modules"` // the exclusive weapon's three modules
	Gear    [4]int `json:"gear"`    // equipment levels: gun, armor, data chip, radar
	Stars   [4]int `json:"stars"`   // the stars of each piece
}

func (l heroLevel) String() string {
	show := func(v int) string {
		switch v {
		case 0:
			return "–"
		case heroSkillMax:
			return "Max"
		}
		return strconv.Itoa(v)
	}
	var skills []string
	for _, s := range l.Skills {
		skills = append(skills, show(s))
	}
	out := "weapon " + show(l.Weapon) + ", skills " + strings.Join(skills, "/")
	if l.Modules != [3]int{} {
		out += fmt.Sprintf(", modules %d/%d/%d", l.Modules[0], l.Modules[1], l.Modules[2])
	}
	if l.Gear != [4]int{} || l.Stars != [4]int{} {
		var gear []string
		for i, g := range l.Gear {
			gear = append(gear, fmt.Sprintf("%s★%d", show(g), l.Stars[i]))
		}
		out += ", equipment " + strings.Join(gear, "/")
	}
	return out
}

// heroLevels holds a member's heroes by hero id.
type heroLevels map[int]heroLevel

const heroLevelColumns = `weapon, skill1, skill2, skill3, skill4, module1, module2, module3,
	gear1, gear2, gear3, gear4, stars1, stars2, stars3, stars4`

// values points at every number, in the order of heroLevelColumns.
func (l *heroLevel) values() []any {
	out := []any{&l.Weapon}
	for _, group := range [][]int{l.Skills[:], l.Modules[:], l.Gear[:], l.Stars[:]} {
		for i := range group {
			out = append(out, &group[i])
		}
	}
	return out
}

// memberHeroLevels returns every member's hero levels.
func memberHeroLevels() (map[int]heroLevels, error) {
	rows, err := db.Query(`SELECT member_id, hero_id, ` + heroLevelColumns + ` FROM member_hero_levels`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]heroLevels{}
	for rows.Next() {
		var member, hero int
		var l heroLevel
		if err := rows.Scan(append([]any{&member, &hero}, l.values()...)...); err != nil {
			return nil, err
		}
		if out[member] == nil {
			out[member] = heroLevels{}
		}
		out[member][hero] = l
	}
	return out, rows.Err()
}

// problem names the first value out of range, or "".
func (levels heroLevels) problem(names map[int]string) string {
	for _, id := range slices.Sorted(maps.Keys(levels)) {
		l := levels[id]
		if names[id] == "" {
			return "Unknown hero"
		}
		if l.Weapon < 0 || l.Weapon > heroWeaponLimit {
			return fmt.Sprintf("%s: the weapon level must be 0 to %d", names[id], heroWeaponLimit)
		}
		for _, s := range l.Skills {
			if s < heroSkillMax || s > heroSkillLimit {
				return fmt.Sprintf("%s: a skill level must be 1 to %d or Max", names[id], heroSkillLimit)
			}
		}
		for _, v := range slices.Concat(l.Modules[:], l.Gear[:]) {
			if v < 0 || v > heroWeaponLimit {
				return fmt.Sprintf("%s: a level must be 0 to %d", names[id], heroWeaponLimit)
			}
		}
		for _, v := range l.Stars {
			if v < 0 || v > heroStarLimit {
				return fmt.Sprintf("%s: a piece of equipment has 0 to %d stars", names[id], heroStarLimit)
			}
		}
	}
	return ""
}

// writeHeroLevels replaces the member's hero levels and describes each hero that changed.
func writeHeroLevels(tx *sql.Tx, memberID int, levels, old heroLevels, names map[int]string) ([]string, error) {
	var changes []string
	for _, id := range slices.Sorted(maps.Keys(names)) {
		l := levels[id]
		if l == old[id] {
			continue
		}
		var err error
		if l == (heroLevel{}) {
			_, err = tx.Exec(`DELETE FROM member_hero_levels WHERE member_id = ? AND hero_id = ?`, memberID, id)
		} else {
			_, err = tx.Exec(`INSERT OR REPLACE INTO member_hero_levels (member_id, hero_id, `+heroLevelColumns+`)
				VALUES (?, ?`+strings.Repeat(", ?", len(l.values()))+`)`, append([]any{memberID, id}, l.values()...)...)
		}
		if err != nil {
			return nil, err
		}
		changes = append(changes, names[id]+": "+l.String())
	}
	return changes, nil
}
