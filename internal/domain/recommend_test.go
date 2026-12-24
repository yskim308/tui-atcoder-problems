package domain

import (
	"testing"

	"github.com/young/tui-atcoder-problems/internal/api"
)

func TestBuildRecommendations(t *testing.T) {
	// With user rating 1000 and default disc=1/400:
	// diff=450  => P ≈ 0.80 (Easy)
	// diff=1000 => P = 0.50 (Moderate)
	// diff=1550 => P ≈ 0.20 (Difficult)
	dEasy := 450.0
	dMod := 1000.0
	dHard := 1550.0

	res := &api.Resources{
		Contests: []api.Contest{{ID: "abc300", StartEpochSecond: 1000}},
		Problems: []api.MergedProblem{
			{ID: "p_easy", ContestID: "abc300", ProblemIndex: "A", Title: "Easy"},
			{ID: "p_easy_ac", ContestID: "abc300", ProblemIndex: "B", Title: "Easy AC"},
			{ID: "p_mod", ContestID: "abc300", ProblemIndex: "C", Title: "Moderate"},
			{ID: "p_mod_exp", ContestID: "abc300", ProblemIndex: "D", Title: "Moderate Exp"},
			{ID: "p_hard", ContestID: "abc300", ProblemIndex: "E", Title: "Hard"},
		},
		ProblemModels: map[string]api.ProblemModel{
			"p_easy":    {Difficulty: &dEasy},
			"p_easy_ac": {Difficulty: &dEasy},
			"p_mod":     {Difficulty: &dMod},
			"p_mod_exp": {Difficulty: &dMod, IsExperimental: true},
			"p_hard":    {Difficulty: &dHard},
		},
	}

	subs := []api.Submission{
		{ID: 1, EpochSecond: 10, ProblemID: "p_easy_ac", Result: "AC"},
	}
	history := []api.RatingEntry{
		{IsRated: true, NewRating: 1000},
	}

	idx := BuildIndex(res, subs)
	rec := BuildRecommendations(idx, history, RecFilter{
		ExcludeExperimental: true,
		Contests:            DefaultContestFilter(),
	}, 5)

	if rec.Rating != 1000 || !rec.IsRated {
		t.Fatalf("expected rating 1000 rated, got %d (%v)", rec.Rating, rec.IsRated)
	}
	if len(rec.Easy) != 1 || rec.Easy[0].Problem.ID != "p_easy" {
		t.Fatalf("unexpected Easy recommendations: %+v", rec.Easy)
	}
	if len(rec.Moderate) != 1 || rec.Moderate[0].Problem.ID != "p_mod" {
		t.Fatalf("unexpected Moderate recommendations (experimental should be excluded): %+v", rec.Moderate)
	}
	if len(rec.Difficult) != 1 || rec.Difficult[0].Problem.ID != "p_hard" {
		t.Fatalf("unexpected Difficult recommendations: %+v", rec.Difficult)
	}
}

func TestContestIncludeExcludeFilter(t *testing.T) {
	dMod := 1000.0
	res := &api.Resources{
		Problems: []api.MergedProblem{
			{ID: "abc350_c", ContestID: "abc350", ProblemIndex: "C", Title: "C. Sort"},
			{ID: "arc170_a", ContestID: "arc170", ProblemIndex: "A", Title: "A. Yet Another"},
			{ID: "agc065_a", ContestID: "agc065", ProblemIndex: "A", Title: "A. Shuffle"},
			{ID: "adt_all_20250101_1_c", ContestID: "adt_all_20250101_1", ProblemIndex: "C", Title: "C. Repeat"},
		},
		ProblemModels: map[string]api.ProblemModel{
			"abc350_c":             {Difficulty: &dMod},
			"arc170_a":             {Difficulty: &dMod},
			"agc065_a":             {Difficulty: &dMod},
			"adt_all_20250101_1_c": {Difficulty: &dMod},
		},
	}
	idx := BuildIndex(res, nil)
	history := []api.RatingEntry{{IsRated: true, NewRating: 1000}}

	// Default filter excludes ADT.
	defRec := BuildRecommendations(idx, history, RecFilter{Contests: DefaultContestFilter()}, 10)
	if len(defRec.Moderate) != 3 {
		t.Fatalf("default (-ADT): got %d, want 3", len(defRec.Moderate))
	}

	// Manually Include ABC + ARC.
	incFilter := ContestFilter{}
	incFilter.Set(GroupABC, FilterInclude)
	incFilter.Set(GroupARC, FilterInclude)
	incRec := BuildRecommendations(idx, history, RecFilter{Contests: incFilter}, 10)
	if len(incRec.Moderate) != 2 || incFilter.Summary() != "+ABC +ARC" {
		t.Fatalf("include ABC+ARC: got %d (%q), want 2", len(incRec.Moderate), incFilter.Summary())
	}

	// Manually Exclude ADT + AGC.
	excFilter := DefaultContestFilter()
	excFilter.Set(GroupAGC, FilterExclude)
	excRec := BuildRecommendations(idx, history, RecFilter{Contests: excFilter}, 10)
	if len(excRec.Moderate) != 2 || excFilter.Summary() != "-AGC -ADT" {
		t.Fatalf("exclude AGC+ADT: got %d (%q), want 2", len(excRec.Moderate), excFilter.Summary())
	}
}
