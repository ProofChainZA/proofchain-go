package proofchain

import (
	"context"
	"net/url"
	"strconv"
)

// FanScoreLeagueEntry is a fan's monthly league placement in one cohort.
type FanScoreLeagueEntry struct {
	CohortID    string  `json:"cohort_id"`
	CohortName  string  `json:"cohort_name"`
	Month       string  `json:"month"`
	LeagueOrder int     `json:"league_order"`
	LeagueName  *string `json:"league_name"`
	// LeagueKey is the stable league id; match league art and translations on it.
	LeagueKey         *string                `json:"league_key"`
	LeagueMetadata    map[string]interface{} `json:"league_metadata"`
	Zone              string                 `json:"zone"`
	Moved             string                 `json:"moved"`
	MonthlyPercentile float64                `json:"monthly_percentile"`
}

// FanScoreLeagueBlock is the profile envelope's "league" block; read it with
// FanScoreProfile.League.
type FanScoreLeagueBlock struct {
	Leagues []FanScoreLeagueEntry `json:"leagues"`
}

// FanScoreLeagueAssignment is the calling fan's league assignment in a cohort.
type FanScoreLeagueAssignment struct {
	CohortID          string  `json:"cohort_id"`
	FanID             string  `json:"fan_id"`
	Month             string  `json:"month"`
	LeagueOrder       int     `json:"league_order"`
	Zone              string  `json:"zone"`
	MonthlyPercentile float64 `json:"monthly_percentile"`
	Moved             string  `json:"moved"`
	ComputedAt        *string `json:"computed_at"`
}

// FanScoreLeagueStandingRow is one fan in the caller's league table.
type FanScoreLeagueStandingRow struct {
	Rank        int     `json:"rank"`
	FanID       string  `json:"fan_id"`
	DisplayName *string `json:"display_name"`
	Country     *string `json:"country"`
	AvatarURL   *string `json:"avatar_url"`
	Score       float64 `json:"score"`
	// Zone is the projected zone if the month ended now:
	// "promotion", "safe" or "relegation".
	Zone string `json:"zone"`
	IsMe bool   `json:"is_me"`
}

// FanScoreLeaguePreviousStanding is the caller's result in the last settled month.
type FanScoreLeaguePreviousStanding struct {
	Month string `json:"month"`
	// LeagueOrder is the league competed in; nil for a first placement.
	LeagueOrder *int    `json:"league_order"`
	LeagueName  *string `json:"league_name"`
	LeagueKey   *string `json:"league_key"`
	// Rank inside that league; nil for a first placement.
	Rank              *int    `json:"rank"`
	LeagueSize        *int    `json:"league_size"`
	Zone              string  `json:"zone"`
	Moved             string  `json:"moved"`
	MonthlyPercentile float64 `json:"monthly_percentile"`
	// NewLeagueOrder is the league that result placed the fan in.
	NewLeagueOrder int `json:"new_league_order"`
}

// FanScoreLeagueStanding is the caller's live position in their league for the
// month being competed.
type FanScoreLeagueStanding struct {
	CohortID string `json:"cohort_id"`
	// Month is the first day of the month being competed.
	Month string `json:"month"`
	// IsFinal means the month has closed and settlement is pending.
	IsFinal    bool    `json:"is_final"`
	ComputedAt *string `json:"computed_at"`
	NLeagues   int     `json:"n_leagues"`
	// Provisional is true for a fan who has scored but not been placed in a
	// league yet: LeagueOrder is where they would be placed if the month ended
	// now, Zone is always "safe", and the promotion/relegation fields,
	// RankChange and Previous are nil.
	Provisional bool `json:"provisional"`
	// PlacementCutoffScore (provisional only) is the score that would place
	// the fan one league higher; nil in the top league.
	PlacementCutoffScore *float64 `json:"placement_cutoff_score"`
	// LeagueOrder: 1 is the top league, NLeagues the bottom.
	LeagueOrder int     `json:"league_order"`
	LeagueName  *string `json:"league_name"`
	// LeagueKey is the stable league id; match league art and translations
	// on it rather than the name.
	LeagueKey          *string                `json:"league_key"`
	LeagueMetadata     map[string]interface{} `json:"league_metadata"`
	LeagueSize         int                    `json:"league_size"`
	ScoredCount        int                    `json:"scored_count"`
	Rank               int                    `json:"rank"`
	Score              float64                `json:"score"`
	Zone               string                 `json:"zone"`
	PromotionZoneSize  int                    `json:"promotion_zone_size"`
	RelegationZoneSize int                    `json:"relegation_zone_size"`
	// PlacesFromPromotion: 0 inside the zone, nil in the top league or when provisional.
	PlacesFromPromotion  *int     `json:"places_from_promotion"`
	PromotionCutoffScore *float64 `json:"promotion_cutoff_score"`
	// PlacesAboveRelegation: 0 inside the zone, nil in the bottom league or before scoring.
	PlacesAboveRelegation *int `json:"places_above_relegation"`
	// RankChange is previous rank minus rank in the same league (positive = up);
	// nil after a move between leagues or for a first placement.
	RankChange *int                            `json:"rank_change"`
	Previous   *FanScoreLeaguePreviousStanding `json:"previous"`
	Neighbours []FanScoreLeagueStandingRow     `json:"neighbours"`
}

// FanScoreLeagueLadderEntry is one league on a cohort's ladder.
type FanScoreLeagueLadderEntry struct {
	// LeagueOrder: 1 is the top league.
	LeagueOrder int `json:"league_order"`
	// Key is the stable league id apps match art and translations on; it
	// survives renames.
	Key      *string                `json:"key"`
	Name     *string                `json:"name"`
	Metadata map[string]interface{} `json:"metadata"`
}

// FanScoreLeagueLadder is a cohort's leagues, top first.
type FanScoreLeagueLadder struct {
	CohortID string                      `json:"cohort_id"`
	NLeagues int                         `json:"n_leagues"`
	PromoPct int                         `json:"promo_pct"`
	RelegPct int                         `json:"releg_pct"`
	Leagues  []FanScoreLeagueLadderEntry `json:"leagues"`
}

// FanScoreLeaguesClient reads FanScore monthly leagues.
type FanScoreLeaguesClient struct {
	http *HTTPClient
}

func NewFanScoreLeaguesClient(http *HTTPClient) *FanScoreLeaguesClient {
	return &FanScoreLeaguesClient{http: http}
}

// GetMyLeague returns the calling fan's league assignment in a cohort
// (end-user JWT). A 404 means the fan has no assignment there yet.
func (f *FanScoreLeaguesClient) GetMyLeague(ctx context.Context, cohortID string) (*FanScoreLeagueAssignment, error) {
	var out FanScoreLeagueAssignment
	if err := f.http.Get(ctx, "/fanscore/leagues/"+seg(cohortID)+"/me", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetLadder returns a cohort's leagues, top first, each with its stable key,
// display name and metadata, for drawing the league path (end-user JWT or API
// key). A 404 means the cohort has no active league config.
func (f *FanScoreLeaguesClient) GetLadder(ctx context.Context, cohortID string) (*FanScoreLeagueLadder, error) {
	var out FanScoreLeagueLadder
	if err := f.http.Get(ctx, "/fanscore/leagues/"+seg(cohortID)+"/ladder", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetMyStanding returns the calling fan's live standing in a cohort's league
// (end-user JWT): rank, projected zone, places from promotion / above
// relegation, last month's result and around fans either side (0-10; a
// negative value uses the server default of 2). A fan who has scored but not
// been placed yet gets a Provisional standing; 404 means no league and no
// score this month.
func (f *FanScoreLeaguesClient) GetMyStanding(ctx context.Context, cohortID string, around int) (*FanScoreLeagueStanding, error) {
	var params url.Values
	if around >= 0 {
		params = url.Values{"around": {strconv.Itoa(around)}}
	}
	var out FanScoreLeagueStanding
	if err := f.http.Get(ctx, "/fanscore/leagues/"+seg(cohortID)+"/me/standing", params, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
