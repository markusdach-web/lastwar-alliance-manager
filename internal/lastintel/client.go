// Package lastintel reads alliances from lastintel.io through the interface that site
// publishes for programs: tools called as JSON-RPC over HTTP at mcp.lastintel.io
// (documented at https://lastintel.io/mcp).
//
// As in internal/lastrank, the endpoint, client and limiter are unexported, so no caller can
// reach the service outside the shared pace. An account's allowance is 2,000 calls a day, and
// far less without a token; nothing here retries.
//
// Its terms ask for written permission before its data is shown inside another product. The
// app therefore calls this package only when the operator has switched it on. The conditions
// that came with ours are in docs/LASTINTEL.md.
package lastintel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

var (
	endpoint   = "https://mcp.lastintel.io"
	limiter    = rate.NewLimiter(rate.Every(time.Second), 1)
	httpClient = &http.Client{Timeout: 10 * time.Second}
)

// Token is the operator's API token (LASTINTEL_TOKEN), empty without one.
func Token() string { return strings.TrimSpace(os.Getenv("LASTINTEL_TOKEN")) }

// maxBody bounds a response; a full alliance roster is about 25 KB.
const maxBody = 4 << 20

// ErrUpstream wraps every failure: transport, status, protocol or a refused call.
var ErrUpstream = errors.New("lastintel upstream error")

// Alliance is one alliance hit of the search. ID is lastintel's own opaque id, unrelated to
// LastRank's or the game's.
type Alliance struct {
	Type     string `json:"type"`
	ID       string `json:"id"`
	URL      string `json:"url"`
	Name     string `json:"name"`
	Tag      string `json:"tag"`
	ServerID int    `json:"serverId"`
	Power    *int64 `json:"power"`
	Kills    *int64 `json:"kills"`
}

// SearchAlliances finds alliances by tag or name, on one server when server is not nil.
func SearchAlliances(ctx context.Context, query string, server *int, limit int) ([]Alliance, error) {
	args := map[string]any{"query": query, "limit": limit}
	if server != nil {
		args["warzones"] = []int{*server}
	}
	var out struct {
		Items []Alliance `json:"items"`
	}
	if err := call(ctx, "search_commanders_and_alliances", args, &out); err != nil {
		return nil, err
	}
	alliances := make([]Alliance, 0, len(out.Items))
	for _, a := range out.Items { // the search mixes players in
		if a.Type == "alliance" {
			alliances = append(alliances, a)
		}
	}
	return alliances, nil
}

func call(ctx context.Context, tool string, args map[string]any, out any) error {
	if err := limiter.Wait(ctx); err != nil {
		return fmt.Errorf("%w: throttle wait: %v", ErrUpstream, err)
	}
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": tool, "arguments": args},
	})
	if err != nil {
		return fmt.Errorf("%w: encode request: %v", ErrUpstream, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("%w: build request: %v", ErrUpstream, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("MCP-Protocol-Version", "2025-06-18")
	req.Header.Set("User-Agent", "alliance-manager/1.0")
	if t := Token(); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: status %d for %s", ErrUpstream, resp.StatusCode, tool)
	}
	var env struct {
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		Result struct {
			IsError bool            `json:"isError"`
			Content json.RawMessage `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&env); err != nil {
		return fmt.Errorf("%w: decode %s: %v", ErrUpstream, tool, err)
	}
	if env.Error != nil {
		return fmt.Errorf("%w: %s: %d %s", ErrUpstream, tool, env.Error.Code, env.Error.Message)
	}
	if env.Result.IsError {
		return fmt.Errorf("%w: %s refused: %.300s", ErrUpstream, tool, env.Result.Content)
	}
	if err := json.Unmarshal(env.Result.Content, out); err != nil {
		return fmt.Errorf("%w: decode %s result: %v", ErrUpstream, tool, err)
	}
	return nil
}

// RosterMember is one member of an alliance. HeroPower is measured; HeroPowerEst is the
// site's own estimate, given where it has no measured figure.
type RosterMember struct {
	UID          string `json:"uid"`
	Name         string `json:"name"`
	Rank         int    `json:"rank"`
	Power        *int64 `json:"power"`
	Kills        *int64 `json:"kills"`
	Country      string `json:"country"`
	HQLevel      *int64 `json:"hqLevel"`
	HeroPowerEst *int64 `json:"heroPowerEst"`
	Metrics      struct {
		HeroPower *int64 `json:"heroPower"`
	} `json:"metrics"`
}

// Roster is an alliance's own figures, and its members on Day (YYYY-MM-DD, UTC).
type Roster struct {
	URL       string         `json:"url"`
	Name      string         `json:"name"`
	Tag       string         `json:"tag"`
	ServerID  int            `json:"serverId"`
	Power     *int64         `json:"power"`
	Kills     *int64         `json:"armyKill"`
	Count     int            `json:"curMember"`
	MaxMember int            `json:"maxMember"`
	Day       string         `json:"rosterDay"`
	Members   []RosterMember `json:"roster"`
}

// GetRoster reads one alliance's roster by lastintel's id, as SearchAlliances returns it.
func GetRoster(ctx context.Context, allianceID string) (*Roster, error) {
	var out Roster
	if err := call(ctx, "get_alliance", map[string]any{"allianceId": allianceID}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Point is one recorded value of a series.
type Point struct {
	At    time.Time `json:"observedAt"`
	Value int64     `json:"value"`
}

// Series is one figure of a commander over time: power, kills, heroPower or hq.
type Series struct {
	Stat   string  `json:"stat"`
	Points []Point `json:"points"`
}

// GetHistory reads what lastintel recorded of one commander (RosterMember.UID) in the last
// hours. A longer window than the token allows comes back narrowed.
func GetHistory(ctx context.Context, commanderID string, hours int) ([]Series, error) {
	var out struct {
		Series []Series `json:"series"`
	}
	err := call(ctx, "get_commander_history", map[string]any{"commanderId": commanderID, "hours": hours,
		"stats": []string{"power", "kills", "heroPower", "hq"}}, &out)
	return out.Series, err
}

// Season is a server's place in the game's season calendar. Times are Unix milliseconds, 0
// when lastintel doesn't know one.
type Season struct {
	URL      string      `json:"url"`
	ServerID int         `json:"serverId"`
	SeasonID int         `json:"seasonId"`
	Open     bool        `json:"open"`
	Start    int64       `json:"startTime"`
	End      int64       `json:"endTime"`
	Group    SeasonGroup `json:"group"`
	// Upcoming is the next season, only while the game previews it.
	Upcoming *struct {
		SeasonID int         `json:"seasonId"`
		Start    int64       `json:"startTime"`
		Group    SeasonGroup `json:"group"`
	} `json:"upcoming"`
	// NextShinyDay is when the next day rich in starred secret tasks opens, or the running one
	// did. It lasts 24 hours and comes back every third day.
	NextShinyDay int64 `json:"nextShinyDay"`
}

// SeasonGroup is the servers the game puts together for a season.
type SeasonGroup struct {
	Servers []int `json:"warzones"`
}

// GetSeason reads one server's season.
func GetSeason(ctx context.Context, server int) (*Season, error) {
	var out Season
	if err := call(ctx, "get_warzone_season", map[string]any{"serverId": server}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Ladder is a server's alliances, the strongest by power first. Their rosters are empty.
type Ladder struct {
	Alliances []Roster `json:"alliances"`
}

// maxLadder is as far down a server as anyone looks; a server lists more, mostly deserted ones.
const maxLadder = 100

// GetLadder ranks one server's alliances by power.
func GetLadder(ctx context.Context, server int) (*Ladder, error) {
	var out Ladder
	err := call(ctx, "get_warzone_alliances", map[string]any{"serverId": server, "board": "power", "limit": maxLadder}, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
