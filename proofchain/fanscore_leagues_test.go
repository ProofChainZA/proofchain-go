package proofchain

import (
	"context"
	"net/http"
	"testing"
)

func TestFanScoreLeaguesGetMyLeague(t *testing.T) {
	var gotEscaped, gotAuth, gotTenant, gotAPIKey string
	client := newEndUserFanScoreClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotEscaped = r.URL.EscapedPath()
		gotAuth = r.Header.Get("Authorization")
		gotTenant = r.Header.Get("X-Tenant-ID")
		gotAPIKey = r.Header.Get("X-API-Key")
		_, _ = w.Write([]byte(`{"cohort_id":"c1","fan_id":"fan-1","month":"2026-12-01","league_order":0,"zone":"stay",
		  "monthly_percentile":0,"moved":"none","computed_at":null}`))
	})

	got, err := client.FanScoreLeagues.GetMyLeague(context.Background(), "c/1 #")
	if err != nil {
		t.Fatalf("GetMyLeague failed: %v", err)
	}
	if want := "/fanscore/leagues/c%2F1%20%23/me"; gotEscaped != want {
		t.Errorf("path = %q, want %q", gotEscaped, want)
	}
	if gotAuth != "Bearer jwt-abc" || gotTenant != "tenant-1" || gotAPIKey != "" {
		t.Errorf("auth = %q, tenant = %q, api key = %q; want end-user token only", gotAuth, gotTenant, gotAPIKey)
	}
	if got.CohortID != "c1" || got.FanID != "fan-1" || got.LeagueOrder != 0 || got.Zone != "stay" || got.ComputedAt != nil {
		t.Errorf("assignment = %+v", got)
	}
}

func TestFanScoreProfileLeagueBlock(t *testing.T) {
	client := newEndUserFanScoreClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"profile":{"slug":"default","version":1,"audience":"self","generated_at":"2026-12-01T00:00:00Z","cache_ttl_s":0},
		  "league":{"leagues":[{"cohort_id":"c1","cohort_name":"Club","month":"2026-12-01","league_order":2,"league_name":null,
		    "zone":"promotion","moved":"up","monthly_percentile":0.92}]}}`))
	})

	profile, err := client.FanScoreProfiles.GetMyProfile(context.Background(), "")
	if err != nil {
		t.Fatalf("GetMyProfile failed: %v", err)
	}
	league, err := profile.League()
	if err != nil || league == nil || len(league.Leagues) != 1 {
		t.Fatalf("League() = %+v, %v; want one entry", league, err)
	}
	e := league.Leagues[0]
	if e.CohortName != "Club" || e.LeagueOrder != 2 || e.LeagueName != nil || e.Zone != "promotion" || e.Moved != "up" || e.MonthlyPercentile != 0.92 {
		t.Errorf("entry = %+v", e)
	}
	if tier, err := profile.Tier(); err != nil || tier != nil {
		t.Errorf("Tier() = %+v, %v; want nil when the block is absent", tier, err)
	}
}
