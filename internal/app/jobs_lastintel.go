package app

// jobs_lastintel.go — bring in what lastintel recorded of our members before we first asked.
//
// One call per member, so it runs as a background job. An account's token reaches 30 days
// back. It adds days only: a day that already has a reading is left alone.

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"lastwar-alliance/internal/lastintel"
)

// lastIntelHistory is swapped by tests.
var lastIntelHistory = lastintel.GetHistory

const lastIntelHistoryHours = 30 * 24

func init() {
	registerJobKind(JobLastIntelHistory, jobKind{
		Label: "The lastintel history import",
		Allow: lastIntelPageFor,
		New:   func(a jobActor) jobRunner { return &lastIntelHistoryJob{actor: a} },
	})
}

type lastIntelHistoryJob struct {
	actor jobActor
	uids  map[int]string // job item Seq → lastintel's commander id
}

func (j *lastIntelHistoryJob) Plan(ctx context.Context) ([]jobItem, error) {
	roster, err := loadOwnLastIntelRoster(ctx)
	if err != nil {
		return nil, err
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	idx, err := buildFoldedNameIndex(tx, j.actor.UserID)
	if err != nil {
		return nil, err
	}
	j.uids = map[int]string{}
	var items []jobItem
	for _, m := range roster.Members {
		member, _, err := resolveMemberAliasWithIndex(tx, m.Name, j.actor.UserID, idx)
		if err != nil || member == nil || m.UID == "" {
			continue
		}
		j.uids[len(items)] = m.UID
		items = append(items, jobItem{Seq: len(items), Label: member.Name, RefID: member.ID})
	}
	return items, nil
}

func (j *lastIntelHistoryJob) Step(ctx context.Context, it jobItem) (jobStep, error) {
	fetchCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	series, err := lastIntelHistory(fetchCtx, j.uids[it.Seq], lastIntelHistoryHours)
	if err != nil {
		return jobStep{}, err
	}
	days := lastIntelDays(series, time.Now())
	if len(days) == 0 {
		return jobStep{State: "skip", Detail: "nothing recorded"}, nil
	}
	added, err := saveLastIntelDays(it.RefID, days, lastIntelShared())
	if err != nil {
		return jobStep{}, err
	}
	return jobStep{State: "done", Detail: fmt.Sprintf("✓ %d days, from %s", added, days[0].day),
		Counters: map[string]int{"days": added}}, nil
}

func (j *lastIntelHistoryJob) Finish(ctx context.Context, counters map[string]int, processed int) {
	logActivity(j.actor.UserID, j.actor.Username, "imported", "lastintel_readings", "history", true,
		fmt.Sprintf("%d members, %d days added", processed, counters["days"]))
}

// lastIntelDay is one member's figures of one UTC day; nil where nothing was recorded.
type lastIntelDay struct {
	day                    string
	at                     time.Time
	power, kills, hq, hero *int64
}

// lastIntelDays reduces a member's series to one reading per finished UTC day, oldest first:
// each figure's last point of the day. The oldest day takes its first point instead, so the
// reading reaches as far back as the record does. Today is the import's.
func lastIntelDays(series []lastintel.Series, now time.Time) []lastIntelDay {
	oldest, today := "", now.UTC().Format("2006-01-02")
	for _, s := range series {
		for _, p := range s.Points {
			if d := p.At.UTC().Format("2006-01-02"); oldest == "" || d < oldest {
				oldest = d
			}
		}
	}
	byDay := map[string]*lastIntelDay{}
	for _, s := range series {
		points := append([]lastintel.Point(nil), s.Points...)
		sort.Slice(points, func(i, k int) bool { return points[i].At.Before(points[k].At) })
		for _, p := range points {
			at := p.At.UTC()
			day := at.Format("2006-01-02")
			if day >= today {
				continue
			}
			d := byDay[day]
			if d == nil {
				d = &lastIntelDay{day: day, at: at}
				byDay[day] = d
			}
			var field **int64
			switch s.Stat {
			case "power":
				field = &d.power
			case "kills":
				field = &d.kills
			case "hq":
				field = &d.hq
			case "heroPower":
				field = &d.hero
			default:
				continue
			}
			if day == oldest {
				if *field != nil {
					continue
				}
				if at.Before(d.at) {
					d.at = at
				}
			} else if at.After(d.at) {
				d.at = at
			}
			v := p.Value
			*field = &v
		}
	}
	out := make([]lastIntelDay, 0, len(byDay))
	for _, d := range byDay {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, k int) bool { return out[i].day < out[k].day })
	return out
}

// saveLastIntelDays adds the days a member has no reading of. read_at is when the figures were
// recorded, which is what dates them in the histories.
func saveLastIntelDays(memberID int, days []lastIntelDay, share bool) (int, error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	added := 0
	for _, d := range days {
		res, err := tx.Exec(`INSERT INTO lastintel_readings (member_id, day, power, kills, hq_level, hero_power, read_at)
			VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT(member_id, day) DO NOTHING`,
			memberID, d.day, d.power, d.kills, d.hq, d.hero, d.at.Format(sqliteTimeLayout))
		if err != nil {
			return 0, err
		}
		n, _ := res.RowsAffected()
		added += int(n)
	}
	if share {
		if err := shareLastIntelReadings(tx, memberID); err != nil {
			return 0, err
		}
	}
	return added, tx.Commit()
}

// loadOwnLastIntelRoster reads our roster from lastintel by the tag and server in the settings.
func loadOwnLastIntelRoster(ctx context.Context) (*lastintel.Roster, error) {
	var tag string
	var server int
	if err := db.QueryRow(`SELECT COALESCE(alliance_tag, ''), COALESCE(our_server_id, 0) FROM settings WHERE id = 1`).
		Scan(&tag, &server); err != nil {
		return nil, err
	}
	tag = strings.TrimSpace(tag)
	if tag == "" || server == 0 {
		return nil, errLastIntelNoIdentity
	}
	roster, err := lastIntelRoster(ctx, tag, server)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errLastIntelUnreachable, err)
	}
	if roster == nil {
		return nil, errLastIntelNotListed
	}
	return roster, nil
}
