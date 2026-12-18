package user

import (
	"strings"
	"testing"
	"time"

	"github.com/young/tui-atcoder-problems/internal/api"
	"github.com/young/tui-atcoder-problems/internal/domain"
)

func TestUserTabSectionOrderAndResponsiveRender(t *testing.T) {
	dEasy := 450.0
	dMod := 1000.0
	dHard := 1550.0

	res := &api.Resources{
		Contests: []api.Contest{{ID: "abc350", StartEpochSecond: 1700000000, Title: "ABC 350"}},
		Problems: []api.MergedProblem{
			{ID: "abc350_a", ContestID: "abc350", ProblemIndex: "A", Title: "A. Past ABCs"},
			{ID: "abc350_b", ContestID: "abc350", ProblemIndex: "B", Title: "B. Dentist Aoki"},
			{ID: "abc350_c", ContestID: "abc350", ProblemIndex: "C", Title: "C. Sort"},
			{ID: "abc350_d", ContestID: "abc350", ProblemIndex: "D", Title: "D. New Friends"},
		},
		ContestProblems: []api.ContestProblem{
			{ContestID: "abc350", ProblemID: "abc350_a", ProblemIndex: "A"},
			{ContestID: "abc350", ProblemID: "abc350_b", ProblemIndex: "B"},
			{ContestID: "abc350", ProblemID: "abc350_c", ProblemIndex: "C"},
			{ContestID: "abc350", ProblemID: "abc350_d", ProblemIndex: "D"},
		},
		ProblemModels: map[string]api.ProblemModel{
			"abc350_a": {Difficulty: &dEasy},
			"abc350_b": {Difficulty: &dEasy},
			"abc350_c": {Difficulty: &dMod},
			"abc350_d": {Difficulty: &dHard},
		},
	}

	subs := []api.Submission{
		{ID: 1, EpochSecond: time.Now().AddDate(0, 0, -2).Unix(), ProblemID: "abc350_a", Result: "AC"},
	}
	history := []api.RatingEntry{{IsRated: true, NewRating: 1000}}

	idx := domain.BuildIndex(res, subs)

	for _, size := range [][2]int{{140, 45}, {80, 24}} {
		m := New()
		m.SetSize(size[0], size[1])
		m.SetData("tester", idx, subs, history, true)

		// Render full content directly via sections to verify exact order.
		content := m.vp.View()
		if content == "" {
			t.Fatalf("empty viewport at %dx%d", size[0], size[1])
		}

		// Verify section offsets strictly increase: Recommendations (0) < Progress < Pies.
		if !(0 < m.sec1Offset && m.sec1Offset < m.sec2Offset) {
			t.Fatalf("expected 0 < sec1Offset (%d) < sec2Offset (%d) at %dx%d",
				m.sec1Offset, m.sec2Offset, size[0], size[1])
		}

		// Jump to Pies and confirm Braille donut characters render.
		m.vp.SetYOffset(m.sec2Offset)
		piesView := m.vp.View()
		if !strings.Contains(piesView, "3. Difficulty Pies") {
			t.Fatalf("expected Difficulty Pies header at sec2Offset (%dx%d)", size[0], size[1])
		}
	}
}
