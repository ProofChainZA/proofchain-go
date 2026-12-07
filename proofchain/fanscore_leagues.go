package proofchain

import "context"

// FanScoreLeagueEntry is a fan's monthly league placement in one cohort.
type FanScoreLeagueEntry struct {
	CohortID          string  `json:"cohort_id"`
	CohortName        string  `json:"cohort_name"`
	Month             string  `json:"month"`
	LeagueOrder       int     `json:"league_order"`
	LeagueName        *string `json:"league_name"`
	Zone              string  `json:"zone"`
	Moved             string  `json:"moved"`
	MonthlyPercentile float64 `json:"monthly_percentile"`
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
