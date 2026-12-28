// reports_top.go — the Tracking page's Top 20: the members with the highest weekly average
// over the last four complete weeks, once for VS points and once for donations.

package app

import (
	"cmp"
	"slices"
	"time"
)

const (
	topWeeks = 4
	topSize  = 20
)

type topMember struct {
	MemberID int      `json:"member_id"`
	Name     string   `json:"name"`
	Rank     string   `json:"rank"`
	Weeks    []*int64 `json:"weeks"`   // per week of the board; null = nothing recorded
	Places   []int    `json:"places"`  // the place among all members that week; 0 = none
	Total    int64    `json:"total"`   // cumulated
	Average  int64    `json:"average"` // per recorded week; a week without a value counts as 0
	Place    int      `json:"place"`   // equal averages share a place
}

type topBoard struct {
	Weeks    []string    `json:"weeks"`    // the Mondays, oldest first
	Recorded []bool      `json:"recorded"` // whether anybody has a value that week
	Members  []topMember `json:"members"`
}

// buildTopBoard ranks members by their average over the board's recorded weeks. A week
// nobody has a value for is one the alliance never recorded, so it is left out of the
// average; a member missing from a recorded week scored 0 in it.
func buildTopBoard(weeks []string, members []topMember) topBoard {
	b := topBoard{Weeks: weeks, Recorded: make([]bool, len(weeks)), Members: []topMember{}}
	var recorded int64
	for i := range weeks {
		var scores []int64
		for _, m := range members {
			if v := m.Weeks[i]; v != nil {
				scores = append(scores, *v)
			}
		}
		if len(scores) == 0 {
			continue
		}
		b.Recorded[i] = true
		recorded++
		slices.SortFunc(scores, func(a, b int64) int { return cmp.Compare(b, a) })
		for k := range members {
			if v := members[k].Weeks[i]; v != nil {
				members[k].Places[i] = slices.Index(scores, *v) + 1
				members[k].Total += *v
			}
		}
	}
	for _, m := range members {
		if m.Total > 0 {
			m.Average = m.Total / recorded
			b.Members = append(b.Members, m)
		}
	}
	slices.SortStableFunc(b.Members, func(x, y topMember) int { return cmp.Compare(y.Total, x.Total) })
	for i := range b.Members {
		b.Members[i].Place = i + 1
		if i > 0 && b.Members[i].Total == b.Members[i-1].Total {
			b.Members[i].Place = b.Members[i-1].Place
		}
	}
	for i, m := range b.Members {
		if m.Place > topSize {
			b.Members = b.Members[:i]
			break
		}
	}
	return b
}

func runTopVSReport(q rowQueryer, now time.Time) (*topBoard, error) {
	scores := map[int]map[string]int64{}
	weeks, err := topWeekDates(q, now, reportWeekVS)
	if err != nil {
		return nil, err
	}
	rows, err := q.Query(`SELECT member_id, week_date, monday + tuesday + wednesday + thursday + friday + saturday
		FROM vs_points WHERE week_date BETWEEN ? AND ?`, weeks[0], weeks[len(weeks)-1])
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		var week string
		var total int64
		if err := rows.Scan(&id, &week, &total); err != nil {
			return nil, err
		}
		if len(week) > 10 {
			week = week[:10]
		}
		if scores[id] == nil {
			scores[id] = map[string]int64{}
		}
		scores[id][week] = total
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	return topBoardOf(q, weeks, scores)
}

func runTopDonationsReport(q rowQueryer, now time.Time) (*topBoard, error) {
	weeks, err := topWeekDates(q, now, reportWeekDonation)
	if err != nil {
		return nil, err
	}
	derived, err := loadDonationWeeks(q, weeks[0], weeks[len(weeks)-1], now)
	if err != nil {
		return nil, err
	}
	scores := map[int]map[string]int64{}
	for id, byWeek := range derived {
		scores[id] = map[string]int64{}
		for week, w := range byWeek {
			if w.Total.Status != "blank" {
				scores[id][week] = w.Total.Amount
			}
		}
	}
	return topBoardOf(q, weeks, scores)
}

// topWeekDates is the last topWeeks complete weeks' Mondays, oldest first.
func topWeekDates(q rowQuerier, now time.Time, kind reportWeekKind) ([]string, error) {
	rng, err := resolveReportRangeFor(q, reportRangeParams{Weeks: topWeeks}, now, kind)
	if err != nil {
		return nil, err
	}
	weeks := make([]string, topWeeks)
	for i := range weeks {
		weeks[i] = addDays(rng.From, 7*i)
	}
	return weeks, nil
}

// topBoardOf gives every active member their scores and ranks them.
func topBoardOf(q rowQueryer, weeks []string, scores map[int]map[string]int64) (*topBoard, error) {
	rows, err := q.Query(`SELECT id, name, rank FROM members WHERE rank != 'EX' ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var members []topMember
	for rows.Next() {
		m := topMember{Weeks: make([]*int64, len(weeks)), Places: make([]int, len(weeks))}
		if err := rows.Scan(&m.MemberID, &m.Name, &m.Rank); err != nil {
			return nil, err
		}
		for i, w := range weeks {
			if v, ok := scores[m.MemberID][w]; ok {
				m.Weeks[i] = &v
			}
		}
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	b := buildTopBoard(weeks, members)
	return &b, nil
}
