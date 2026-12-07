package proofchain

import (
	"context"
	"net/url"
	"strconv"
)

// FanScoreTier is one badge (rung) of a tier ladder.
type FanScoreTier struct {
	// Key is the badge's stable identifier, unique within its ladder. Drive
	// badge visuals from Key: Name is display text and may be renamed.
	Key   string `json:"key"`
	Name  string `json:"name"`
	Order int    `json:"order"` // 0-based, ascending
	// Cutoff is an absolute score in band mode or a percentile (0..100) in
	// percentile mode.
	Cutoff float64 `json:"cutoff"`
	Color  *string `json:"color,omitempty"`
	// Metadata is the tenant's free-form, display-only badge config; nil when unset.
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// FanScoreTierSet is a tier ladder as returned by GET /fanscore/tiers.
type FanScoreTierSet struct {
	ID       string         `json:"id"`
	TenantID string         `json:"tenant_id"`
	Scope    string         `json:"scope"` // global | cohort
	CohortID *string        `json:"cohort_id"`
	Mode     string         `json:"mode"` // band | percentile
	Name     *string        `json:"name"`
	Tiers    []FanScoreTier `json:"tiers"`
	IsActive bool           `json:"is_active"`
	// ComputedCutoffs maps a tier's Order (as a string) to its absolute
	// cutoff in percentile mode. Nil until the rollup has computed them.
	ComputedCutoffs    map[string]float64 `json:"computed_cutoffs"`
	CutoffsRefreshedAt *string            `json:"cutoffs_refreshed_at"`
	CreatedAt          string             `json:"created_at"`
	UpdatedAt          string             `json:"updated_at"`
}

// FanScoreNextTier is the badge a fan reaches next.
type FanScoreNextTier struct {
	Key      string                 `json:"key"`
	Name     string                 `json:"name"`
	Order    int                    `json:"order"`
	Color    *string                `json:"color"`
	Metadata map[string]interface{} `json:"metadata"`
	// MinScore is the absolute score where the badge starts; nil while a
	// percentile ladder's cutoffs are not computed yet.
	MinScore *float64 `json:"min_score"`
	// PointsNeeded is max(0, MinScore - score); nil when either is unknown.
	PointsNeeded *float64 `json:"points_needed"`
}

// FanScoreLadderStep is one badge of a fan's ladder in absolute score bands.
type FanScoreLadderStep struct {
	Key      string                 `json:"key"`
	Name     string                 `json:"name"`
	Order    int                    `json:"order"`
	Color    *string                `json:"color"`
	Metadata map[string]interface{} `json:"metadata"`
	MinScore *float64               `json:"min_score"`
	// MaxScore is the next step's MinScore (exclusive); nil for the top badge.
	MaxScore *float64 `json:"max_score"`
}

// FanScoreTierStanding is a fan's standing on one ladder. The current-badge
// fields (Key, Name, Order, Color, Metadata, Cutoff) are nil when the fan is
// below the lowest badge.
type FanScoreTierStanding struct {
	TierSetID   string                 `json:"tier_set_id"`
	TierSetName *string                `json:"tier_set_name"`
	Scope       string                 `json:"scope"` // global | cohort
	CohortID    *string                `json:"cohort_id"`
	CohortName  *string                `json:"cohort_name"`
	Mode        string                 `json:"mode"` // band | percentile
	Key         *string                `json:"key"`
	Name        *string                `json:"name"`
	Order       *int                   `json:"order"`
	Color       *string                `json:"color"`
	Metadata    map[string]interface{} `json:"metadata"`
	// Cutoff is the absolute score where the current badge starts, in both
	// modes; nil when it cannot be resolved.
	Cutoff       *float64 `json:"cutoff"`
	Score        *float64 `json:"score"`
	Materialized bool     `json:"materialized"`
	UpdatedAt    *string  `json:"updated_at"`
	// Next is nil when the fan holds the top badge.
	Next *FanScoreNextTier `json:"next"`
	// Progress runs 0..1 from the current badge's start (0 below the lowest
	// badge) to Next.MinScore; nil at the top badge or when unresolvable.
	Progress *float64             `json:"progress"`
	Ladder   []FanScoreLadderStep `json:"ladder"`
}

// FanScoreTierBlock is the profile envelope's "tier" block; read it with
// FanScoreProfile.Tier.
type FanScoreTierBlock struct {
	Tiers   []FanScoreTierStanding `json:"tiers"`
	TopTier *string                `json:"top_tier"`
}

// ListTiersOptions configures ListTiers.
type ListTiersOptions struct {
	// IncludeInactive is sent as include_inactive when non-nil; nil leaves
	// the server default (active ladders only).
	IncludeInactive *bool
}

// FanScoreTiersClient reads the tenant's FanScore tier (badge) ladders.
type FanScoreTiersClient struct {
	http *HTTPClient
}

func NewFanScoreTiersClient(http *HTTPClient) *FanScoreTiersClient {
	return &FanScoreTiersClient{http: http}
}

// ListTiers returns the tenant's ladders: the global one and one per cohort.
func (f *FanScoreTiersClient) ListTiers(ctx context.Context, opts *ListTiersOptions) ([]FanScoreTierSet, error) {
	params := url.Values{}
	if opts != nil && opts.IncludeInactive != nil {
		params.Set("include_inactive", strconv.FormatBool(*opts.IncludeInactive))
	}
	var out []FanScoreTierSet
	if err := f.http.Get(ctx, "/fanscore/tiers", params, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetTierSet returns one ladder by ID. A ladder another tenant owns is a 404.
func (f *FanScoreTiersClient) GetTierSet(ctx context.Context, tierSetID string) (*FanScoreTierSet, error) {
	var out FanScoreTierSet
	if err := f.http.Get(ctx, "/fanscore/tiers/"+seg(tierSetID), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
