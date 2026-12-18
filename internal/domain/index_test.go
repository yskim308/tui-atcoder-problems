package domain

import (
	"testing"

	"github.com/young/tui-atcoder-problems/internal/api"
)

func TestBuildIndexAndCategorization(t *testing.T) {
	d1 := 200.0
	d2 := 1000.0
	res := &api.Resources{
		Contests: []api.Contest{
			{ID: "abc300", StartEpochSecond: 1000, Title: "ABC 300"},
			{ID: "abc301", StartEpochSecond: 2000, Title: "ABC 301"},
			{ID: "arc160", StartEpochSecond: 1500, Title: "ARC 160"},
			{ID: "typical90", StartEpochSecond: 500, Title: "Typical 90"},
		},
		Problems: []api.MergedProblem{
			{ID: "abc300_a", ContestID: "abc300", ProblemIndex: "A", Title: "A. N-choice"},
			{ID: "abc300_b", ContestID: "abc300", ProblemIndex: "B", Title: "B. Same Map"},
			{ID: "abc301_a", ContestID: "abc301", ProblemIndex: "A", Title: "A. Overall Winner"},
			{ID: "arc160_a", ContestID: "arc160", ProblemIndex: "A", Title: "A. Reverse"},
			{ID: "typical90_a", ContestID: "typical90", ProblemIndex: "001", Title: "001. Yokan Party"},
		},
		ContestProblems: []api.ContestProblem{
			{ContestID: "abc300", ProblemID: "abc300_b", ProblemIndex: "B"},
			{ContestID: "abc300", ProblemID: "abc300_a", ProblemIndex: "A"},
			{ContestID: "abc301", ProblemID: "abc301_a", ProblemIndex: "A"},
			{ContestID: "arc160", ProblemID: "arc160_a", ProblemIndex: "A"},
			{ContestID: "typical90", ProblemID: "typical90_a", ProblemIndex: "001"},
		},
		ProblemModels: map[string]api.ProblemModel{
			"abc300_a": {Difficulty: &d1},
			"abc300_b": {Difficulty: &d2},
		},
	}

	subs := []api.Submission{
		{ID: 1, EpochSecond: 10, ProblemID: "abc300_a", Result: "WA"},
		{ID: 2, EpochSecond: 20, ProblemID: "abc300_a", Result: "AC"},
		{ID: 3, EpochSecond: 30, ProblemID: "abc300_b", Result: "TLE"},
		{ID: 4, EpochSecond: 40, ProblemID: "abc301_a", Result: "AC"},
	}

	idx := BuildIndex(res, subs)

	if idx.TotalUniqueAC != 2 {
		t.Fatalf("TotalUniqueAC = %d, want 2", idx.TotalUniqueAC)
	}

	abcs := idx.ByCategory[CategoryABC]
	if len(abcs) != 2 {
		t.Fatalf("expected 2 ABC contests, got %d", len(abcs))
	}
	// Newest first: abc301 before abc300.
	if abcs[0].Contest.ID != "abc301" || !abcs[0].AllAC {
		t.Fatalf("expected abc301 first and AllAC=true, got %+v", abcs[0])
	}
	if abcs[1].Contest.ID != "abc300" || abcs[1].AllAC {
		t.Fatalf("expected abc300 second and AllAC=false, got %+v", abcs[1])
	}
	// Problems sorted by index A then B.
	if abcs[1].Problems[0].Index != "A" || abcs[1].Problems[0].Status != StatusAC {
		t.Fatalf("unexpected abc300 problem[0]: %+v", abcs[1].Problems[0])
	}
	if abcs[1].Problems[1].Index != "B" || abcs[1].Problems[1].Status != StatusAttempted {
		t.Fatalf("unexpected abc300 problem[1]: %+v", abcs[1].Problems[1])
	}
	if len(idx.ByCategory[CategoryARC]) != 1 || len(idx.ByCategory[CategoryOthers]) != 1 {
		t.Fatalf("unexpected ARC/Others counts")
	}
}
