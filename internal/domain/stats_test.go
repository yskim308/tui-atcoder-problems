package domain

import (
	"testing"
	"time"

	"github.com/young/tui-atcoder-problems/internal/api"
)

func TestComputeStatsStreaksAndPies(t *testing.T) {
	dGray := 100.0
	dBrown := 500.0
	dGreen := 900.0

	res := &api.Resources{
		Problems: []api.MergedProblem{
			{ID: "p1", ContestID: "abc1", ProblemIndex: "A"},
			{ID: "p2", ContestID: "abc1", ProblemIndex: "B"},
			{ID: "p3", ContestID: "abc1", ProblemIndex: "C"},
			{ID: "p4", ContestID: "abc1", ProblemIndex: "D"},
		},
		ProblemModels: map[string]api.ProblemModel{
			"p1": {Difficulty: &dGray},
			"p2": {Difficulty: &dGray},
			"p3": {Difficulty: &dBrown},
			"p4": {Difficulty: &dGreen},
		},
	}

	loc := time.UTC
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, loc)
	day := func(daysAgo int) int64 {
		return now.AddDate(0, 0, -daysAgo).Unix()
	}

	subs := []api.Submission{
		// 3-day historical streak (10, 9, 8 days ago)
		{ID: 1, EpochSecond: day(10), ProblemID: "p1", Result: "AC"},
		{ID: 2, EpochSecond: day(9), ProblemID: "p1", Result: "AC"}, // re-AC still counts for active day
		{ID: 3, EpochSecond: day(8), ProblemID: "p3", Result: "AC"},
		// 2-day current streak (yesterday and today)
		{ID: 4, EpochSecond: day(1), ProblemID: "p4", Result: "WA"},
		{ID: 5, EpochSecond: day(1), ProblemID: "p2", Result: "AC"},
		{ID: 6, EpochSecond: day(0), ProblemID: "p2", Result: "AC"},
	}

	idx := BuildIndex(res, subs)
	stats := ComputeStats(idx, subs, now)

	if stats.TotalUniqueAC != 3 {
		t.Fatalf("TotalUniqueAC = %d, want 3", stats.TotalUniqueAC)
	}
	if stats.LongestStreak != 3 {
		t.Fatalf("LongestStreak = %d, want 3", stats.LongestStreak)
	}
	if stats.CurrentStreak != 2 {
		t.Fatalf("CurrentStreak = %d, want 2", stats.CurrentStreak)
	}
	if len(stats.CumulativeSeries) != 3 {
		t.Fatalf("expected 3 cumulative points, got %d", len(stats.CumulativeSeries))
	}
	if stats.CumulativeSeries[len(stats.CumulativeSeries)-1].TotalAC != 3 {
		t.Fatalf("final cumulative AC = %d, want 3", stats.CumulativeSeries[len(stats.CumulativeSeries)-1].TotalAC)
	}

	// Verify Difficulty Pies: Gray 2/2 (100%), Brown 1/1 (100%), Green 0/1 (attempted=1)
	if len(stats.DifficultyPies) != 8 {
		t.Fatalf("expected 8 difficulty pies, got %d", len(stats.DifficultyPies))
	}
	gray := stats.DifficultyPies[0]
	if gray.Solved != 2 || gray.Total != 2 || gray.Percent != 100 {
		t.Fatalf("unexpected Gray pie: %+v", gray)
	}
	green := stats.DifficultyPies[2]
	if green.Solved != 0 || green.Attempted != 1 || green.Total != 1 {
		t.Fatalf("unexpected Green pie: %+v", green)
	}
}
