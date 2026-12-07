package proofchain

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// fanScoreTierSets has one percentile ladder: a badge with null color and
// metadata, and one carrying both.
const fanScoreTierSets = `[{"id":"ts1","tenant_id":"t1","scope":"global","cohort_id":null,"mode":"percentile","name":null,"is_active":true,
  "tiers":[{"key":"rookie","name":"Rookie","order":0,"cutoff":0,"color":null,"metadata":null},
           {"key":"legend","name":"Legend","order":1,"cutoff":90,"color":"#ffd700","metadata":{"i18n_key":"badge.legend","glow":true}}],
  "computed_cutoffs":{"0":0,"1":812.5},"cutoffs_refreshed_at":null,
  "created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-02T00:00:00Z"}]`

// newEndUserFanScoreClient starts a test server and returns a full client
// holding an end-user token, so tests also cover the client wiring.
func newEndUserFanScoreClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := NewEndUserClient("jwt-abc", "tenant-1", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatalf("NewEndUserClient: %v", err)
	}
	return c
}

func TestFanScoreTiersListTiers(t *testing.T) {
	no, yes := false, true
	tests := []struct {
		name      string
		opts      *ListTiersOptions
		wantQuery string
	}{
		{name: "nil options send no query", wantQuery: ""},
		{name: "unset flag sends no query", opts: &ListTiersOptions{}, wantQuery: ""},
		{name: "explicit false is sent", opts: &ListTiersOptions{IncludeInactive: &no}, wantQuery: "include_inactive=false"},
		{name: "true is sent", opts: &ListTiersOptions{IncludeInactive: &yes}, wantQuery: "include_inactive=true"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath, gotQuery, gotAPIKey string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath, gotQuery = r.Method, r.URL.Path, r.URL.RawQuery
				gotAPIKey = r.Header.Get("X-API-Key")
				_, _ = w.Write([]byte(fanScoreTierSets))
			}))
			t.Cleanup(srv.Close)
			client := NewFanScoreTiersClient(mustHTTPClient(t, "test-key", WithBaseURL(srv.URL)))

			sets, err := client.ListTiers(context.Background(), tt.opts)
			if err != nil {
				t.Fatalf("ListTiers failed: %v", err)
			}
			if gotMethod != http.MethodGet || gotPath != "/fanscore/tiers" {
				t.Errorf("request = %s %s, want GET /fanscore/tiers", gotMethod, gotPath)
			}
			if gotQuery != tt.wantQuery {
				t.Errorf("query = %q, want %q", gotQuery, tt.wantQuery)
			}
			if gotAPIKey != "test-key" {
				t.Errorf("X-API-Key = %q, want %q", gotAPIKey, "test-key")
			}
			if len(sets) != 1 || len(sets[0].Tiers) != 2 {
				t.Fatalf("sets = %+v, want one ladder with two badges", sets)
			}
			set := sets[0]
			if set.CohortID != nil || set.Name != nil || set.CutoffsRefreshedAt != nil {
				t.Errorf("null ladder fields decoded as set: %+v", set)
			}
			if set.ComputedCutoffs["1"] != 812.5 {
				t.Errorf("computed_cutoffs[1] = %v, want 812.5", set.ComputedCutoffs["1"])
			}
			rookie, legend := set.Tiers[0], set.Tiers[1]
			if rookie.Key != "rookie" || rookie.Color != nil || rookie.Metadata != nil {
				t.Errorf("rookie = %+v, want key rookie with nil color and metadata", rookie)
			}
			wantMeta := map[string]interface{}{"i18n_key": "badge.legend", "glow": true}
			if legend.Key != "legend" || legend.Cutoff != 90 || legend.Color == nil || *legend.Color != "#ffd700" || !reflect.DeepEqual(legend.Metadata, wantMeta) {
				t.Errorf("legend = %+v, want key/color/metadata kept", legend)
			}
		})
	}
}

func TestFanScoreTiersGetTierSetEscapesID(t *testing.T) {
	var gotEscaped string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotEscaped = r.URL.EscapedPath()
		_, _ = w.Write([]byte(fanScoreTierSets[1 : len(fanScoreTierSets)-1]))
	}))
	t.Cleanup(srv.Close)
	client := NewFanScoreTiersClient(mustHTTPClient(t, "test-key", WithBaseURL(srv.URL)))

	set, err := client.GetTierSet(context.Background(), "ts/1?x")
	if err != nil {
		t.Fatalf("GetTierSet failed: %v", err)
	}
	if want := "/fanscore/tiers/ts%2F1%3Fx"; gotEscaped != want {
		t.Errorf("path = %q, want %q", gotEscaped, want)
	}
	if set.ID != "ts1" || len(set.Tiers) != 2 || set.Tiers[1].Key != "legend" {
		t.Errorf("set = %+v, want ladder ts1", set)
	}
}

// TestFanScoreProfileTierAtTopBadge pins that a fan holding the top badge has
// nil Next and Progress (not a zero-value badge or 0 progress) and that the
// ladder's top step has no MaxScore.
func TestFanScoreProfileTierAtTopBadge(t *testing.T) {
	client := newEndUserFanScoreClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"profile":{"slug":"app","version":3,"audience":"self","generated_at":"2026-12-01T00:00:00Z","cache_ttl_s":60},
		  "tier":{"top_tier":"legend","tiers":[{"tier_set_id":"ts1","tier_set_name":null,"scope":"global","cohort_id":null,"cohort_name":null,
		    "mode":"band","key":"legend","name":"Legend","order":1,"color":null,"metadata":{"i18n_key":"badge.legend"},"cutoff":1000,
		    "score":1500,"materialized":true,"updated_at":null,"next":null,"progress":null,
		    "ladder":[{"key":"rookie","name":"Rookie","order":0,"color":null,"metadata":null,"min_score":0,"max_score":1000},
		              {"key":"legend","name":"Legend","order":1,"color":null,"metadata":{"i18n_key":"badge.legend"},"min_score":1000,"max_score":null}]}]},
		  "league":null}`))
	})

	profile, err := client.FanScoreProfiles.GetMyProfile(context.Background(), "app")
	if err != nil {
		t.Fatalf("GetMyProfile failed: %v", err)
	}
	tier, err := profile.Tier()
	if err != nil || tier == nil || len(tier.Tiers) != 1 {
		t.Fatalf("Tier() = %+v, %v; want one standing", tier, err)
	}
	if tier.TopTier == nil || *tier.TopTier != "legend" {
		t.Errorf("top_tier = %v, want legend", tier.TopTier)
	}
	s := tier.Tiers[0]
	if s.Next != nil || s.Progress != nil {
		t.Errorf("next = %+v, progress = %v; want both nil at the top badge", s.Next, s.Progress)
	}
	if s.Key == nil || *s.Key != "legend" || s.Cutoff == nil || *s.Cutoff != 1000 || s.Metadata["i18n_key"] != "badge.legend" {
		t.Errorf("current badge = %+v, want legend from 1000", s)
	}
	if len(s.Ladder) != 2 || s.Ladder[0].MaxScore == nil || *s.Ladder[0].MaxScore != 1000 || s.Ladder[0].Metadata != nil || s.Ladder[1].MaxScore != nil {
		t.Errorf("ladder = %+v, want rookie [0,1000) and an open-ended legend", s.Ladder)
	}
	league, err := profile.League()
	if err != nil || league != nil {
		t.Errorf("League() = %+v, %v; want nil for a null block", league, err)
	}
}

// TestFanScoreProfileTierBelowLowestBadge pins that a fan below every badge
// has nil current-badge fields but a populated Next, and that a real 0 score
// and 0 progress are not mistaken for missing values.
func TestFanScoreProfileTierBelowLowestBadge(t *testing.T) {
	client := newEndUserFanScoreClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"profile":{"slug":"default","version":1,"audience":"self","generated_at":"2026-12-01T00:00:00Z","cache_ttl_s":0},
		  "tier":{"top_tier":null,"tiers":[{"tier_set_id":"ts2","tier_set_name":"Club","scope":"cohort","cohort_id":"c1","cohort_name":"Club",
		    "mode":"percentile","key":null,"name":null,"order":null,"color":null,"metadata":null,"cutoff":null,"score":0,
		    "materialized":false,"updated_at":"2026-11-30T00:00:00Z",
		    "next":{"key":"rookie","name":"Rookie","order":0,"color":"#9e9e9e","metadata":{"color":"#9e9e9e"},"min_score":250,"points_needed":250},
		    "progress":0,
		    "ladder":[{"key":"rookie","name":"Rookie","order":0,"color":"#9e9e9e","metadata":{"color":"#9e9e9e"},"min_score":250,"max_score":null}]}]}}`))
	})

	profile, err := client.FanScoreProfiles.GetMyProfile(context.Background(), "")
	if err != nil {
		t.Fatalf("GetMyProfile failed: %v", err)
	}
	tier, err := profile.Tier()
	if err != nil || tier == nil || len(tier.Tiers) != 1 {
		t.Fatalf("Tier() = %+v, %v; want one standing", tier, err)
	}
	s := tier.Tiers[0]
	if s.Key != nil || s.Name != nil || s.Order != nil || s.Cutoff != nil || s.Metadata != nil || tier.TopTier != nil {
		t.Errorf("standing = %+v, want no current badge", s)
	}
	if s.Score == nil || *s.Score != 0 || s.Progress == nil || *s.Progress != 0 {
		t.Errorf("score = %v, progress = %v; want both present and 0", s.Score, s.Progress)
	}
	n := s.Next
	if n == nil || n.Key != "rookie" || n.Order != 0 || n.MinScore == nil || *n.MinScore != 250 || n.PointsNeeded == nil || *n.PointsNeeded != 250 || n.Metadata["color"] != "#9e9e9e" {
		t.Errorf("next = %+v, want rookie at 250, 250 points away", n)
	}
	league, err := profile.League()
	if err != nil || league != nil {
		t.Errorf("League() = %+v, %v; want nil when the block is absent", league, err)
	}
}
