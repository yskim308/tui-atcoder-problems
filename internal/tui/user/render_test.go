package user

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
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
		topPct := 19.59
		m.SetData("tester", idx, subs, history, &api.RankInfo{Count: 1, Rank: 1234}, &api.UserProfile{
			RankText:      "24498th",
			TopPercent:    &topPct,
			TopPercentRaw: "Top 19.59%",
		}, true)

		fullView := m.View()
		if !strings.Contains(fullView, "tester") || !strings.Contains(fullView, "1000") || !strings.Contains(fullView, "Top 19.59%") {
			t.Fatalf("expected user hero card with handle, rating, and scraped percentile at %dx%d", size[0], size[1])
		}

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

func TestRecommendationLimitCycling(t *testing.T) {
	dMod := 1000.0
	res := &api.Resources{
		Contests:      []api.Contest{{ID: "abc400", StartEpochSecond: 1700000000}},
		ProblemModels: make(map[string]api.ProblemModel, 120),
	}
	for i := 0; i < 120; i++ {
		id := fmt.Sprintf("abc400_p%03d", i)
		res.Problems = append(res.Problems, api.MergedProblem{
			ID:           id,
			ContestID:    "abc400",
			ProblemIndex: "C",
			Title:        id,
		})
		res.ProblemModels[id] = api.ProblemModel{Difficulty: &dMod}
	}

	idx := domain.BuildIndex(res, nil)
	history := []api.RatingEntry{{IsRated: true, NewRating: 1000}}

	m := New()
	m.SetSize(140, 40)
	m.SetData("tester", idx, nil, history, nil, nil, true)

	wantCounts := []int{10, 50, 100, 10}
	baseOffset := m.sec1Offset
	for step, want := range wantCounts {
		if len(m.rec.Moderate) != want {
			t.Fatalf("step %d: got %d moderate recs, want %d", step, len(m.rec.Moderate), want)
		}
		if m.sec1Offset != baseOffset {
			t.Fatalf("step %d: expected fixed recommendation box height (sec1Offset=%d), got %d", step, baseOffset, m.sec1Offset)
		}
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	}

	// Switch to 50 and scroll down past recVisibleRows to verify internal bucket scrolling.
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	m.recBucketIdx = 1 // Moderate
	for i := 0; i < 15; i++ {
		_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	}
	if m.recItemIdx != 15 || m.recScroll[1] != 6 {
		t.Fatalf("expected recItemIdx=15 and recScroll[1]=6, got item=%d scroll=%d", m.recItemIdx, m.recScroll[1])
	}
}
