package domain

import (
	"math"
	"testing"

	"github.com/young/tui-atcoder-problems/internal/api"
)

func TestClipDifficulty(t *testing.T) {
	tests := []struct {
		raw  float64
		want int
	}{
		{400, 400},
		{1234.6, 1235},
		{0, 147},    // round(400 / e^1) = 147
		{-400, 54},  // round(400 / e^2) = 54
		{-1000, 12}, // round(400 / e^3.5) = 12
	}
	for _, tc := range tests {
		got := ClipDifficulty(tc.raw)
		if got != tc.want {
			t.Errorf("ClipDifficulty(%v) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}

func TestTierForDifficulty(t *testing.T) {
	cases := []struct {
		diff int
		want Tier
	}{
		{0, TierGray},
		{399, TierGray},
		{400, TierBrown},
		{800, TierGreen},
		{1200, TierCyan},
		{1600, TierBlue},
		{2000, TierYellow},
		{2400, TierOrange},
		{2800, TierRed},
		{3500, TierRed},
	}
	for _, tc := range cases {
		if got := TierForDifficulty(tc.diff); got != tc.want {
			t.Errorf("TierForDifficulty(%d) = %v, want %v", tc.diff, got, tc.want)
		}
	}
}

func TestSolveProbability(t *testing.T) {
	diff := 1200.0
	disc := 0.005
	model := api.ProblemModel{
		Difficulty:     &diff,
		Discrimination: &disc,
	}

	// When user rating == raw difficulty, probability must be 0.5.
	p, ok := SolveProbability(1200, model)
	if !ok || math.Abs(p-0.5) > 1e-9 {
		t.Fatalf("expected 0.5 at equal rating, got %v (ok=%v)", p, ok)
	}

	// Higher user rating => higher solve probability.
	pHigh, _ := SolveProbability(1600, model)
	pLow, _ := SolveProbability(800, model)
	if !(pHigh > 0.5 && pLow < 0.5) {
		t.Fatalf("expected monotonic probabilities, got low=%v high=%v", pLow, pHigh)
	}
}

func TestRatingTopPercentMonotonic(t *testing.T) {
	prev := 101.0
	for _, r := range []int{0, 200, 400, 800, 1200, 1600, 2000, 2400, 2800, 3200} {
		pct := RatingTopPercent(r)
		if pct <= 0 || pct >= prev {
			t.Fatalf("expected strictly decreasing Top%% at rating %d: prev=%v cur=%v", r, prev, pct)
		}
		prev = pct
	}
}
