package domain

import (
	"math"

	"github.com/young/tui-atcoder-problems/internal/api"
)

// Tier represents one of AtCoder's 8 rating color tiers (plus unrated).
type Tier int

const (
	TierUnrated Tier = iota
	TierGray
	TierBrown
	TierGreen
	TierCyan
	TierBlue
	TierYellow
	TierOrange
	TierRed
)

// TierInfo describes a difficulty tier's label, range, and hex color.
type TierInfo struct {
	Tier  Tier
	Name  string
	Short string
	Min   int
	Max   int // exclusive; -1 for unbounded
	Hex   string
}

var ratedTiers = []TierInfo{
	{Tier: TierGray, Name: "Gray", Short: "0-399", Min: 0, Max: 400, Hex: "#808080"},
	{Tier: TierBrown, Name: "Brown", Short: "400-799", Min: 400, Max: 800, Hex: "#804000"},
	{Tier: TierGreen, Name: "Green", Short: "800-1199", Min: 800, Max: 1200, Hex: "#008000"},
	{Tier: TierCyan, Name: "Cyan", Short: "1200-1599", Min: 1200, Max: 1600, Hex: "#00C0C0"},
	{Tier: TierBlue, Name: "Blue", Short: "1600-1999", Min: 1600, Max: 2000, Hex: "#0000FF"},
	{Tier: TierYellow, Name: "Yellow", Short: "2000-2399", Min: 2000, Max: 2400, Hex: "#C0C000"},
	{Tier: TierOrange, Name: "Orange", Short: "2400-2799", Min: 2400, Max: 2800, Hex: "#FF8000"},
	{Tier: TierRed, Name: "Red", Short: "2800+", Min: 2800, Max: -1, Hex: "#FF0000"},
}

// AllRatedTiers returns the 8 rated difficulty tiers from Gray to Red.
func AllRatedTiers() []TierInfo {
	out := make([]TierInfo, len(ratedTiers))
	copy(out, ratedTiers)
	return out
}

// Info returns display metadata for a Tier.
func (t Tier) Info() TierInfo {
	for _, info := range ratedTiers {
		if info.Tier == t {
			return info
		}
	}
	return TierInfo{Tier: TierUnrated, Name: "Unrated", Short: "?", Hex: "#666666"}
}

// ClipDifficulty applies AtCoder Problems' standard difficulty smoothing for values < 400.
func ClipDifficulty(raw float64) int {
	if raw >= 400 {
		return int(math.Round(raw))
	}
	return int(math.Round(400.0 / math.Exp((400.0-raw)/400.0)))
}

// TierForDifficulty maps a clipped (non-negative) difficulty rating to its AtCoder color tier.
func TierForDifficulty(diff int) Tier {
	switch {
	case diff < 400:
		return TierGray
	case diff < 800:
		return TierBrown
	case diff < 1200:
		return TierGreen
	case diff < 1600:
		return TierCyan
	case diff < 2000:
		return TierBlue
	case diff < 2400:
		return TierYellow
	case diff < 2800:
		return TierOrange
	default:
		return TierRed
	}
}

// SolveProbability estimates the probability (0..1) that a user with the given AtCoder rating
// solves a problem modeled by ProblemModel using the 2PL IRT logistic curve.
func SolveProbability(userRating float64, model api.ProblemModel) (float64, bool) {
	if model.Difficulty == nil {
		return 0, false
	}
	rawDiff := *model.Difficulty
	disc := 1.0 / 400.0
	if model.Discrimination != nil && *model.Discrimination > 0 {
		disc = *model.Discrimination
	}
	// Standard 2PL IRT model used by AtCoder Problems:
	// P(solve) = 1 / (1 + exp(-discrimination * (rating - rawDifficulty)))
	x := -disc * (userRating - rawDiff)
	// Clamp exponent to avoid overflow.
	if x > 50 {
		return 0, true
	}
	if x < -50 {
		return 1, true
	}
	return 1.0 / (1.0 + math.Exp(x)), true
}

// ratingTopAnchors maps AtCoder algorithm rating thresholds to approximate "Top X%" percentiles
// based on AtCoder's active rated user distribution.
var ratingTopAnchors = [][2]float64{
	{0, 100.0},
	{200, 72.0},
	{400, 45.0},
	{800, 22.0},
	{1200, 11.0},
	{1600, 5.0},
	{2000, 2.0},
	{2400, 0.8},
	{2800, 0.3},
	{3200, 0.1},
	{3600, 0.03},
	{4200, 0.01},
}

// RatingTopPercent estimates the user's "Top X%" rating percentile among active AtCoder users.
func RatingTopPercent(rating int) float64 {
	r := float64(rating)
	if r <= ratingTopAnchors[0][0] {
		return ratingTopAnchors[0][1]
	}
	last := ratingTopAnchors[len(ratingTopAnchors)-1]
	if r >= last[0] {
		return last[1]
	}
	for i := 1; i < len(ratingTopAnchors); i++ {
		r0, p0 := ratingTopAnchors[i-1][0], ratingTopAnchors[i-1][1]
		r1, p1 := ratingTopAnchors[i][0], ratingTopAnchors[i][1]
		if r <= r1 {
			t := (r - r0) / (r1 - r0)
			// Log-linear interpolation produces a smooth exponential tail.
			return math.Exp(math.Log(p0)*(1-t) + math.Log(p1)*t)
		}
	}
	return last[1]
}
