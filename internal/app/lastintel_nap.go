package app

import (
	"net/http"
	"strings"
	"time"

	"lastwar-alliance/internal/lastintel"
)

// The NAP tab from lastintel, in place of the LastRank ladder while lastintel is in use. The
// list is shown from memory and never stored: lastintel's permission covers only the latest
// figures of other alliances.

// lastIntelLadder is swapped by tests.
var lastIntelLadder = lastintel.GetLadder

var ladderCache lastIntelCache[lastintel.Ladder]

// lastIntelNAP answers getNAP. Every rank is the place in lastintel's list, ours included.
func lastIntelNAP(w http.ResponseWriter, r *http.Request, cfg napConfig, resp NAPResponse) {
	ladder, fetched := ladderCache.get(r.Context(), cfg.server, time.Now(), lastIntelLadder)
	if ladder == nil {
		http.Error(w, errLastIntelUnreachable.Error(), http.StatusBadGateway)
		return
	}
	_, ourTag := ourAllianceIdentity()
	for i := range ladder.Alliances {
		a := &ladder.Alliances[i]
		rank, members := i+1, a.Count
		row := NAPAlliance{Rank: &rank, InNAP: rank <= cfg.size, Tag: &a.Tag, Name: &a.Name,
			Power: a.Power, Kills: a.Kills, MemberCount: &members, AgreementTypeIDs: []int{}, rank: rank}
		row.IsUs = isOwnLadderRow(VSLeagueAllianceSearchResult{Tag: &a.Tag}, "", ourTag)
		resp.Alliances = append(resp.Alliances, row)
	}
	resp.Alliances = truncateKeepingUs(resp.Alliances, cfg.importLimit)
	if err := attachAlliesByTag(resp.Alliances, cfg.server); err != nil {
		dbError(w, "lastIntelNAP: ally links", err)
		return
	}
	resp.LastIntelAt = fetched.UTC().Format(time.RFC3339)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, resp)
}

// attachAlliesByTag marks the rows we have an agreement with, by tag on our server: these rows
// have no registry entry to link through. An active ally wins over a former one.
func attachAlliesByTag(alliances []NAPAlliance, server int) error {
	rows, err := db.Query(`SELECT id, TRIM(tag), active FROM allies
		WHERE TRIM(COALESCE(tag, '')) != '' AND CAST(server AS INTEGER) = ? ORDER BY active, id`, server)
	if err != nil {
		return err
	}
	type ally struct {
		id     int
		active bool
	}
	byTag := map[string]ally{}
	for rows.Next() {
		var a ally
		var tag string
		if err := rows.Scan(&a.id, &tag, &a.active); err != nil {
			rows.Close()
			return err
		}
		byTag[strings.ToLower(tag)] = a
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	byAllyID := map[int]*NAPAlliance{}
	for i := range alliances {
		row := &alliances[i]
		if a, ok := byTag[strings.ToLower(deref(row.Tag))]; ok && !row.IsUs {
			row.AllyID, row.AllyActive = &a.id, a.active
			byAllyID[a.id] = row
		}
	}
	return attachAgreements(byAllyID)
}
