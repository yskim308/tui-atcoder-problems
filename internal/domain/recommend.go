package domain

import (
	"math"
	"sort"

	"github.com/young/tui-atcoder-problems/internal/api"
)

const DefaultUnratedRating = 400

// RecContestPreset defines a quick contest filter preset for Recommendations.
type RecContestPreset int

const (
	RecPresetNoADT RecContestPreset = iota
	RecPresetABC
	RecPresetARC
	RecPresetAGC
	RecPresetABCARC
	RecPresetAll
)

var allRecPresets = []RecContestPreset{
	RecPresetNoADT,
	RecPresetABC,
	RecPresetARC,
	RecPresetAGC,
	RecPresetABCARC,
	RecPresetAll,
}

// AllRecContestPresets returns all recommendation contest filter presets in cycle order.
func AllRecContestPresets() []RecContestPreset {
	return allRecPresets
}

// Label returns a short display label for a RecContestPreset.
func (p RecContestPreset) Label() string {
	switch p {
	case RecPresetNoADT:
		return "No ADT"
	case RecPresetABC:
		return "ABC"
	case RecPresetARC:
		return "ARC"
	case RecPresetAGC:
		return "AGC"
	case RecPresetABCARC:
		return "ABC+ARC"
	default:
		return "All"
	}
}

// MatchesContest reports whether a contestID passes this preset.
func (p RecContestPreset) MatchesContest(contestID string) bool {
	switch p {
	case RecPresetNoADT:
		return !IsADTContest(contestID)
	case RecPresetABC:
		return ClassifyContestID(contestID) == CategoryABC
	case RecPresetARC:
		return ClassifyContestID(contestID) == CategoryARC
	case RecPresetAGC:
		return ClassifyContestID(contestID) == CategoryAGC
	case RecPresetABCARC:
		cat := ClassifyContestID(contestID)
		return cat == CategoryABC || cat == CategoryARC
	default:
		return true
	}
}

// RecFilter controls which unsolved problems are eligible for recommendations.
type RecFilter struct {
	ExcludeExperimental bool
	Preset              RecContestPreset
	Query               string // optional freeform query (supports "abc,arc", "-adt", etc.)
}

// RecommendedProblem pairs an unsolved problem with its estimated solve probability.
type RecommendedProblem struct {
	Problem   ProblemEntry
	SolveProb float64
}

// Recommendations holds Easy, Moderate, and Difficult problem buckets for a user.
type Recommendations struct {
	Rating    int
	IsRated   bool
	Easy      []RecommendedProblem
	Moderate  []RecommendedProblem
	Difficult []RecommendedProblem
}

// CurrentRating extracts the user's latest rated AtCoder rating from history.
// Returns (DefaultUnratedRating, false) if the user has no rated contests.
func CurrentRating(history []api.RatingEntry) (int, bool) {
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].IsRated {
			return history[i].NewRating, true
		}
	}
	return DefaultUnratedRating, false
}

// BuildRecommendations computes Easy (~80%), Moderate (~50%), and Difficult (~20%)
// problem recommendations from unsolved problems in the index.
func BuildRecommendations(idx *Index, history []api.RatingEntry, filter RecFilter, limitPerBucket int) Recommendations {
	rating, isRated := CurrentRating(history)
	rec := Recommendations{
		Rating:  rating,
		IsRated: isRated,
	}
	if idx == nil || limitPerBucket <= 0 {
		return rec
	}

	var easy, moderate, difficult []RecommendedProblem
	for _, p := range idx.ProblemsByID {
		if p.Status == StatusAC {
			continue
		}
		if filter.ExcludeExperimental && p.IsExperimental {
			continue
		}
		if !filter.Preset.MatchesContest(p.ContestID) {
			continue
		}
		if filter.Query != "" && !MatchesFilterQuery(filter.Query, p.ContestID, p.ID, p.Title) {
			continue
		}
		prob, ok := SolveProbability(float64(rating), p.Model)
		if !ok {
			continue
		}

		item := RecommendedProblem{Problem: p, SolveProb: prob}
		switch {
		case prob >= 0.65 && prob <= 0.92:
			easy = append(easy, item)
		case prob >= 0.35 && prob < 0.65:
			moderate = append(moderate, item)
		case prob >= 0.08 && prob < 0.35:
			difficult = append(difficult, item)
		}
	}

	rec.Easy = pickClosest(easy, 0.80, limitPerBucket)
	rec.Moderate = pickClosest(moderate, 0.50, limitPerBucket)
	rec.Difficult = pickClosest(difficult, 0.20, limitPerBucket)
	return rec
}

func pickClosest(items []RecommendedProblem, target float64, limit int) []RecommendedProblem {
	sort.Slice(items, func(i, j int) bool {
		di := math.Abs(items[i].SolveProb - target)
		dj := math.Abs(items[j].SolveProb - target)
		if math.Abs(di-dj) > 1e-6 {
			return di < dj
		}
		// Tie-break toward more popular (higher solver count) problems for better quality.
		if items[i].Problem.SolverCount != items[j].Problem.SolverCount {
			return items[i].Problem.SolverCount > items[j].Problem.SolverCount
		}
		return items[i].Problem.ID < items[j].Problem.ID
	})
	if len(items) > limit {
		return items[:limit]
	}
	return items
}
