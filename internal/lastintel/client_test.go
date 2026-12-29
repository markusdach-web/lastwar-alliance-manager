package lastintel

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/time/rate"
)

func serve(t *testing.T, status int, body string) *map[string]any {
	t.Helper()
	got := &map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		json.Unmarshal(b, got)
		(*got)["authorization"] = r.Header.Get("Authorization")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	oldURL, oldLimit := endpoint, limiter
	endpoint, limiter = srv.URL, rate.NewLimiter(rate.Inf, 1)
	t.Cleanup(func() { srv.Close(); endpoint, limiter = oldURL, oldLimit })
	return got
}

func TestSearchAlliancesKeepsAlliancesOnly(t *testing.T) {
	got := serve(t, 200, `{"result":{"structuredContent":{"items":[
		{"type":"alliance","id":"x1","url":"https://lastintel.io/alliances/x1","name":"Alpha","tag":"ALP","serverId":7,"power":5000000000,"kills":12},
		{"type":"commander","id":"p1","name":"Alpha Player","serverId":7}]}}}`)
	t.Setenv("LASTINTEL_TOKEN", " tok ")
	server := 7
	hits, err := SearchAlliances(context.Background(), "alp", &server, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Tag != "ALP" || hits[0].ServerID != 7 || hits[0].Power == nil || *hits[0].Power != 5000000000 {
		t.Errorf("hits = %+v", hits)
	}
	params := (*got)["params"].(map[string]any)
	args := params["arguments"].(map[string]any)
	if (*got)["authorization"] != "Bearer tok" {
		t.Errorf("authorization = %v", (*got)["authorization"])
	}
	if params["name"] != "search_commanders_and_alliances" || args["query"] != "alp" || args["warzones"].([]any)[0] != float64(7) {
		t.Errorf("request params = %v", params)
	}
}

func TestFailuresWrapErrUpstream(t *testing.T) {
	for name, c := range map[string]struct {
		status int
		body   string
	}{
		"status":   {429, ``},
		"protocol": {200, `{"error":{"code":-32000,"message":"allowance spent"}}`},
		"refused":  {200, `{"result":{"isError":true,"structuredContent":{"code":"bad_argument"}}}`},
		"not json": {200, `<html>`},
	} {
		t.Run(name, func(t *testing.T) {
			serve(t, c.status, c.body)
			if _, err := SearchAlliances(context.Background(), "a", nil, 5); !errors.Is(err, ErrUpstream) {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestGetHistory(t *testing.T) {
	got := serve(t, 200, `{"result":{"structuredContent":{"series":[{"stat":"power","points":[{"observedAt":"2026-12-25T12:00:00Z","value":7}]}]}}}`)
	s, err := GetHistory(context.Background(), "c1", 720)
	if err != nil || len(s) != 1 || s[0].Stat != "power" || s[0].Points[0].Value != 7 || s[0].Points[0].At.Hour() != 12 {
		t.Fatalf("series = %+v, %v", s, err)
	}
	if a := (*got)["params"].(map[string]any)["arguments"].(map[string]any); a["commanderId"] != "c1" || a["hours"] != float64(720) {
		t.Errorf("arguments = %v", a)
	}
}

func TestGetRoster(t *testing.T) {
	got := serve(t, 200, `{"result":{"structuredContent":{"tag":"ALP","serverId":7,"rosterDay":"2026-12-28","roster":[
		{"name":"One","rank":3,"power":10,"kills":2,"hqLevel":35,"metrics":{"heroPower":6}},
		{"name":"Two","rank":1,"power":9,"kills":0,"hqLevel":30,"heroPowerEst":5}]}}}`)
	r, err := GetRoster(context.Background(), "x1")
	if err != nil {
		t.Fatal(err)
	}
	if r.Day != "2026-12-28" || len(r.Members) != 2 || *r.Members[0].Metrics.HeroPower != 6 ||
		r.Members[1].Metrics.HeroPower != nil || *r.Members[1].HeroPowerEst != 5 {
		t.Errorf("roster = %+v", r)
	}
	if a := (*got)["params"].(map[string]any)["arguments"].(map[string]any); a["allianceId"] != "x1" {
		t.Errorf("arguments = %v", a)
	}
}
