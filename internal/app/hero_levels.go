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
	heroWeaponLimit = 100 // only against typing errors
)

// heroLevel is how far one of a member's heroes is; 0 = not entered.
type heroLevel struct {
	Weapon int    `json:"weapon"` // the exclusive weapon
	Skills [4]int `json:"skills"` // in the game's order; heroSkillMax = "Max"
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
	return "weapon " + show(l.Weapon) + ", skills " + strings.Join(skills, "/")
}

// heroLevels holds a member's heroes by hero id.
type heroLevels map[int]heroLevel

// memberHeroLevels returns every member's hero levels.
func memberHeroLevels() (map[int]heroLevels, error) {
	rows, err := db.Query(`SELECT member_id, hero_id, weapon, skill1, skill2, skill3, skill4 FROM member_hero_levels`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]heroLevels{}
	for rows.Next() {
		var member, hero int
		var l heroLevel
		if err := rows.Scan(&member, &hero, &l.Weapon, &l.Skills[0], &l.Skills[1], &l.Skills[2], &l.Skills[3]); err != nil {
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
			_, err = tx.Exec(`INSERT OR REPLACE INTO member_hero_levels (member_id, hero_id, weapon, skill1, skill2, skill3, skill4)
				VALUES (?, ?, ?, ?, ?, ?, ?)`, memberID, id, l.Weapon, l.Skills[0], l.Skills[1], l.Skills[2], l.Skills[3])
		}
		if err != nil {
			return nil, err
		}
		changes = append(changes, names[id]+": "+l.String())
	}
	return changes, nil
}
