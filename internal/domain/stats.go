package domain

import (
	"sort"
	"time"

	"github.com/young/tui-atcoder-problems/internal/api"
)

// CumulativePoint represents the user's cumulative unique AC count on a given date.
type CumulativePoint struct {
	Date    time.Time
	TotalAC int
}

// DifficultyPie holds solved/attempted/total counts for one AtCoder difficulty tier.
type DifficultyPie struct {
	Tier      Tier
	Info      TierInfo
	Solved    int
	Attempted int
	Total     int
	Percent   float64
}

// UserStats aggregates all data needed for the Progress Charts and Difficulty Pies sections.
type UserStats struct {
	TotalUniqueAC    int
	CurrentStreak    int
	LongestStreak    int
	DailyAC          map[string]int // YYYY-MM-DD (local time) -> unique newly-AC'd problems (or AC submissions)
	CumulativeSeries []CumulativePoint
	DifficultyPies   []DifficultyPie
}

// ComputeStats calculates streaks, daily AC heatmap counts, cumulative AC progression,
// and per-difficulty pie chart breakdowns.
func ComputeStats(idx *Index, subs []api.Submission, now time.Time) UserStats {
	stats := UserStats{
		DailyAC: make(map[string]int),
	}

	// Sort submissions chronologically to identify each problem's first AC date.
	sorted := make([]api.Submission, len(subs))
	copy(sorted, subs)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].EpochSecond != sorted[j].EpochSecond {
			return sorted[i].EpochSecond < sorted[j].EpochSecond
		}
		return sorted[i].ID < sorted[j].ID
	})

	loc := now.Location()
	firstACByProblem := make(map[string]time.Time)
	activeDays := make(map[string]bool)

	for _, s := range sorted {
		if s.Result != "AC" {
			continue
		}
		ts := time.Unix(s.EpochSecond, 0).In(loc)
		dayKey := ts.Format("2006-01-02")
		activeDays[dayKey] = true

		if _, seen := firstACByProblem[s.ProblemID]; !seen {
			firstACByProblem[s.ProblemID] = ts
			stats.DailyAC[dayKey]++
		}
	}

	stats.TotalUniqueAC = len(firstACByProblem)
	stats.CurrentStreak, stats.LongestStreak = computeStreaks(activeDays, now)
	stats.CumulativeSeries = buildCumulativeSeries(stats.DailyAC)
	stats.DifficultyPies = buildDifficultyPies(idx)
	return stats
}

func computeStreaks(activeDays map[string]bool, now time.Time) (current, longest int) {
	if len(activeDays) == 0 {
		return 0, 0
	}

	days := make([]time.Time, 0, len(activeDays))
	for k := range activeDays {
		t, err := time.ParseInLocation("2006-01-02", k, now.Location())
		if err == nil {
			days = append(days, t)
		}
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Before(days[j]) })

	run := 1
	longest = 1
	for i := 1; i < len(days); i++ {
		diff := int(days[i].Sub(days[i-1]).Hours() / 24)
		if diff == 1 {
			run++
			if run > longest {
				longest = run
			}
		} else if diff > 1 {
			run = 1
		}
	}

	// Current streak counts backwards from today (or yesterday if today has no AC yet).
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	cursor := today
	if !activeDays[cursor.Format("2006-01-02")] {
		cursor = cursor.AddDate(0, 0, -1)
	}
	for activeDays[cursor.Format("2006-01-02")] {
		current++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return current, longest
}

func buildCumulativeSeries(dailyAC map[string]int) []CumulativePoint {
	if len(dailyAC) == 0 {
		return nil
	}
	keys := make([]string, 0, len(dailyAC))
	for k := range dailyAC {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	series := make([]CumulativePoint, 0, len(keys))
	running := 0
	for _, k := range keys {
		t, err := time.Parse("2006-01-02", k)
		if err != nil {
			continue
		}
		running += dailyAC[k]
		series = append(series, CumulativePoint{
			Date:    t,
			TotalAC: running,
		})
	}
	return series
}

func buildDifficultyPies(idx *Index) []DifficultyPie {
	tiers := AllRatedTiers()
	pies := make([]DifficultyPie, len(tiers))
	tierIdx := make(map[Tier]int, len(tiers))
	for i, info := range tiers {
		pies[i] = DifficultyPie{
			Tier: info.Tier,
			Info: info,
		}
		tierIdx[info.Tier] = i
	}

	if idx != nil {
		for _, p := range idx.ProblemsByID {
			if p.Tier == TierUnrated {
				continue
			}
			i, ok := tierIdx[p.Tier]
			if !ok {
				continue
			}
			pies[i].Total++
			switch p.Status {
			case StatusAC:
				pies[i].Solved++
			case StatusAttempted:
				pies[i].Attempted++
			}
		}
	}

	for i := range pies {
		if pies[i].Total > 0 {
			pies[i].Percent = float64(pies[i].Solved) * 100.0 / float64(pies[i].Total)
		}
	}
	return pies
}
