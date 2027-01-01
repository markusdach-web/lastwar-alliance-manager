package app

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

const (
	companionLimit   = 999 // levels: only against typing errors
	gorillaStarLimit = 6
	chipStarLimit    = 10
)

// companionLevels is how far a member's gorilla and drone are; 0 = not entered.
type companionLevels struct {
	Gorilla struct {
		Level    int    `json:"level"`
		Skills   [4]int `json:"skills"`   // Brutal Roar, Overlord's Armor, Furious Hunt, Riot Shot; heroSkillMax = "Max"
		Stars    [4]int `json:"stars"`    // the stars of each skill
		Training [3]int `json:"training"` // attack, defense, survival
	} `json:"gorilla"`
	Drone struct {
		Level int       `json:"level"`
		Parts [6]int    `json:"parts"` // radar, engine, armor, thermal imager, fuel cell, missile
		Chips [4][4]int `json:"chips"` // the stars of the skill chips, by set
	} `json:"drone"`
}

func (c companionLevels) String() string {
	join := func(values []int) string {
		s := strings.Trim(fmt.Sprint(values), "[]")
		return strings.ReplaceAll(strings.ReplaceAll(s, "-1", "Max"), " ", "/")
	}
	var chips []string
	for _, set := range c.Drone.Chips {
		chips = append(chips, join(set[:]))
	}
	return fmt.Sprintf("gorilla: level %d, skills %s, skill stars %s, training %s; drone: level %d, components %s, chip stars %s",
		c.Gorilla.Level, join(c.Gorilla.Skills[:]), join(c.Gorilla.Stars[:]), join(c.Gorilla.Training[:]),
		c.Drone.Level, join(c.Drone.Parts[:]), strings.Join(chips, " "))
}

// problem names the first value out of range, or "".
func (c companionLevels) problem() string {
	outside := func(limit int) func(int) bool {
		return func(v int) bool { return v < 0 || v > limit }
	}
	levels := slices.Concat([]int{c.Gorilla.Level, c.Drone.Level}, c.Gorilla.Training[:], c.Drone.Parts[:])
	if slices.ContainsFunc(levels, outside(companionLimit)) {
		return fmt.Sprintf("Gorilla and drone: a level must be 0 to %d", companionLimit)
	}
	for _, s := range c.Gorilla.Skills {
		if s < heroSkillMax || s > heroSkillLimit {
			return fmt.Sprintf("Gorilla: a skill level must be 1 to %d or Max", heroSkillLimit)
		}
	}
	if slices.ContainsFunc(c.Gorilla.Stars[:], outside(gorillaStarLimit)) {
		return fmt.Sprintf("Gorilla: a skill has 0 to %d stars", gorillaStarLimit)
	}
	for _, set := range c.Drone.Chips {
		if slices.ContainsFunc(set[:], outside(chipStarLimit)) {
			return fmt.Sprintf("Drone: a skill chip has 0 to %d stars", chipStarLimit)
		}
	}
	return ""
}

// memberCompanions returns the gorilla and drone of every member who entered them.
func memberCompanions() (map[int]*companionLevels, error) {
	rows, err := db.Query(`SELECT member_id, levels FROM member_companions`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]*companionLevels{}
	for rows.Next() {
		var member int
		var levels []byte
		if err := rows.Scan(&member, &levels); err != nil {
			return nil, err
		}
		c := &companionLevels{}
		if err := json.Unmarshal(levels, c); err != nil {
			return nil, err
		}
		out[member] = c
	}
	return out, rows.Err()
}

// writeCompanions stores the member's gorilla and drone and describes them if they changed.
func writeCompanions(tx *sql.Tx, memberID int, c companionLevels, old *companionLevels) ([]string, error) {
	if old == nil {
		old = &companionLevels{}
	}
	if c == *old {
		return nil, nil
	}
	if c == (companionLevels{}) {
		_, err := tx.Exec(`DELETE FROM member_companions WHERE member_id = ?`, memberID)
		return []string{"gorilla and drone: cleared"}, err
	}
	levels, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(`INSERT OR REPLACE INTO member_companions (member_id, levels) VALUES (?, ?)`, memberID, string(levels))
	return []string{c.String()}, err
}
