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

func TestFanScoreLeaguesGetMyStanding(t *testing.T) {
	var gotEscaped, gotQuery string
	client := newEndUserFanScoreClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotEscaped = r.URL.EscapedPath()
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"cohort_id":"c1","month":"2026-12-01","is_final":false,"computed_at":null,
		  "n_leagues":10,"provisional":true,"placement_cutoff_score":96.0,"league_order":3,
		  "league_name":"Contenders","league_key":"contenders","league_metadata":{"color":"#c0c0c0"},
		  "league_size":21,"scored_count":21,"rank":6,"score":94.5,
		  "zone":"safe","promotion_zone_size":3,"relegation_zone_size":3,"places_from_promotion":null,
		  "promotion_cutoff_score":null,"places_above_relegation":null,"rank_change":null,"previous":null,
		  "neighbours":[{"rank":6,"fan_id":"me","display_name":null,"country":null,"avatar_url":null,
		    "score":94.5,"zone":"safe","is_me":true}]}`))
	})

	got, err := client.FanScoreLeagues.GetMyStanding(context.Background(), "c/1", 0)
	if err != nil {
		t.Fatalf("GetMyStanding failed: %v", err)
	}
	if want := "/fanscore/leagues/c%2F1/me/standing"; gotEscaped != want {
		t.Errorf("path = %q, want %q", gotEscaped, want)
	}
	if gotQuery != "around=0" {
		t.Errorf("query = %q, want around=0 sent even when zero", gotQuery)
	}
	if !got.Provisional || got.PlacementCutoffScore == nil || *got.PlacementCutoffScore != 96 ||
		got.LeagueOrder != 3 || got.Rank != 6 || got.PlacesFromPromotion != nil || got.Previous != nil ||
		got.LeagueKey == nil || *got.LeagueKey != "contenders" || got.LeagueMetadata["color"] != "#c0c0c0" {
		t.Errorf("standing = %+v", got)
	}
	if len(got.Neighbours) != 1 || !got.Neighbours[0].IsMe || got.Neighbours[0].DisplayName != nil {
		t.Errorf("neighbours = %+v", got.Neighbours)
	}

	if _, err := client.FanScoreLeagues.GetMyStanding(context.Background(), "c1", -1); err != nil {
		t.Fatalf("GetMyStanding default failed: %v", err)
	}
	if gotQuery != "" {
		t.Errorf("query = %q, want none for the server default", gotQuery)
	}
}

func TestFanScoreLeaguesGetLadder(t *testing.T) {
	var gotEscaped string
	client := newEndUserFanScoreClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotEscaped = r.URL.EscapedPath()
		_, _ = w.Write([]byte(`{"cohort_id":"c1","n_leagues":2,"promo_pct":15,"releg_pct":15,"leagues":[
		  {"league_order":1,"key":"superfans","name":"Superfans","metadata":{"color":"#ffd700"}},
		  {"league_order":2,"key":"league-2","name":null,"metadata":null}]}`))
	})

	got, err := client.FanScoreLeagues.GetLadder(context.Background(), "c/1")
	if err != nil {
		t.Fatalf("GetLadder failed: %v", err)
	}
	if want := "/fanscore/leagues/c%2F1/ladder"; gotEscaped != want {
		t.Errorf("path = %q, want %q", gotEscaped, want)
	}
	if len(got.Leagues) != 2 || *got.Leagues[0].Key != "superfans" || got.Leagues[0].Metadata["color"] != "#ffd700" ||
		got.Leagues[1].Name != nil || got.Leagues[1].Metadata != nil {
		t.Errorf("ladder = %+v", got)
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
