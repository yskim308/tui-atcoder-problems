package domain

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/young/tui-atcoder-problems/internal/api"
)

// Category groups AtCoder contests for the Table of Contests view.
type Category int

const (
	CategoryABC Category = iota
	CategoryARC
	CategoryAGC
	CategoryAHC
	CategoryOthers
)

var allCategories = []Category{
	CategoryABC,
	CategoryARC,
	CategoryAGC,
	CategoryAHC,
	CategoryOthers,
}

// AllCategories returns all contest categories in tab order.
func AllCategories() []Category {
	return allCategories
}

// Label returns the short tab label for a Category.
func (c Category) Label() string {
	switch c {
	case CategoryABC:
		return "ABC"
	case CategoryARC:
		return "ARC"
	case CategoryAGC:
		return "AGC"
	case CategoryAHC:
		return "AHC"
	default:
		return "Others"
	}
}

var (
	reABC = regexp.MustCompile(`^abc\d+$`)
	reARC = regexp.MustCompile(`^arc\d+$`)
	reAGC = regexp.MustCompile(`^agc\d+$`)
	reAHC = regexp.MustCompile(`^ahc\d+$`)
)

// ClassifyContest assigns a contest to ABC, ARC, AGC, AHC, or Others.
func ClassifyContest(c api.Contest) Category {
	return ClassifyContestID(c.ID)
}

// ClassifyContestID assigns a contest ID to ABC, ARC, AGC, AHC, or Others.
func ClassifyContestID(contestID string) Category {
	id := strings.ToLower(contestID)
	switch {
	case reABC.MatchString(id):
		return CategoryABC
	case reARC.MatchString(id):
		return CategoryARC
	case reAGC.MatchString(id):
		return CategoryAGC
	case reAHC.MatchString(id):
		return CategoryAHC
	default:
		return CategoryOthers
	}
}

// IsADTContest reports whether a contest ID is an AtCoder Daily Training (repeat) contest.
func IsADTContest(contestID string) bool {
	return strings.HasPrefix(strings.ToLower(contestID), "adt_")
}

// MatchesFilterQuery evaluates a space-separated filter expression against contest/problem text.
//   - Tokens prefixed with '-' exclude matching items (e.g. "-adt -ahc").
//   - Tokens containing ',' or '|' match if ANY alternative matches (e.g. "abc,arc").
//   - Multiple space-separated positive tokens must all match.
func MatchesFilterQuery(query string, fields ...string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	lowerFields := make([]string, len(fields))
	for i, f := range fields {
		lowerFields[i] = strings.ToLower(f)
	}
	containsAny := func(needle string) bool {
		for _, f := range lowerFields {
			if strings.Contains(f, needle) {
				return true
			}
		}
		return false
	}

	for _, tok := range strings.Fields(q) {
		if strings.HasPrefix(tok, "-") {
			neg := strings.TrimPrefix(tok, "-")
			if neg == "" {
				continue
			}
			if containsAny(neg) {
				return false
			}
			continue
		}
		// Support comma or pipe OR alternatives, e.g. "abc,arc" or "abc|arc".
		alts := strings.FieldsFunc(tok, func(r rune) bool { return r == ',' || r == '|' })
		matched := false
		for _, alt := range alts {
			if alt != "" && containsAny(alt) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

// Status represents a user's best submission outcome for a problem.
type Status int

const (
	StatusUnsolved Status = iota
	StatusAttempted
	StatusAC
)

// ProblemEntry is the enriched view of a single problem within a contest.
type ProblemEntry struct {
	ID             string
	ContestID      string
	Index          string
	Name           string
	Title          string
	Point          *float64
	SolverCount    int
	Difficulty     *int
	RawDifficulty  *float64
	IsExperimental bool
	Tier           Tier
	Model          api.ProblemModel
	Status         Status
	URL            string
}

// ContestRow is a single row in the Table of Contests grid.
type ContestRow struct {
	Contest  api.Contest
	Category Category
	Problems []ProblemEntry
	AllAC    bool
}

// Index holds all pre-joined contest, problem, difficulty, and user status data.
type Index struct {
	ByCategory      map[Category][]ContestRow
	ProblemsByID    map[string]ProblemEntry
	StatusByProblem map[string]Status
	TotalUniqueAC   int
}

// ProblemURL returns the canonical atcoder.jp task URL.
func ProblemURL(contestID, problemID string) string {
	return fmt.Sprintf("https://atcoder.jp/contests/%s/tasks/%s", contestID, problemID)
}

// BuildIndex joins kenkoooo resources with a user's submissions into fast lookup structures.
func BuildIndex(res *api.Resources, subs []api.Submission) *Index {
	idx := &Index{
		ByCategory:      make(map[Category][]ContestRow),
		ProblemsByID:    make(map[string]ProblemEntry),
		StatusByProblem: make(map[string]Status),
	}
	if res == nil {
		return idx
	}

	// 1. Compute per-problem user status.
	for _, s := range subs {
		cur := idx.StatusByProblem[s.ProblemID]
		if s.Result == "AC" {
			if cur != StatusAC {
				idx.TotalUniqueAC++
			}
			idx.StatusByProblem[s.ProblemID] = StatusAC
		} else if cur == StatusUnsolved {
			idx.StatusByProblem[s.ProblemID] = StatusAttempted
		}
	}

	// 2. Build base problem map from merged-problems.json + problem-models.json.
	for _, p := range res.Problems {
		entry := ProblemEntry{
			ID:          p.ID,
			ContestID:   p.ContestID,
			Index:       p.ProblemIndex,
			Name:        p.Name,
			Title:       p.Title,
			Point:       p.Point,
			SolverCount: p.SolverCount,
			Tier:        TierUnrated,
			Status:      idx.StatusByProblem[p.ID],
			URL:         ProblemURL(p.ContestID, p.ID),
		}
		if model, ok := res.ProblemModels[p.ID]; ok {
			entry.Model = model
			entry.IsExperimental = model.IsExperimental
			if model.Difficulty != nil {
				raw := *model.Difficulty
				clipped := ClipDifficulty(raw)
				entry.RawDifficulty = &raw
				entry.Difficulty = &clipped
				entry.Tier = TierForDifficulty(clipped)
			}
		}
		idx.ProblemsByID[p.ID] = entry
	}

	// 3. Group problems by contest using contest-problem.json.
	byContest := make(map[string][]ProblemEntry)
	for _, cp := range res.ContestProblems {
		base, ok := idx.ProblemsByID[cp.ProblemID]
		if !ok {
			base = ProblemEntry{
				ID:        cp.ProblemID,
				ContestID: cp.ContestID,
				Index:     cp.ProblemIndex,
				Title:     cp.ProblemID,
				Tier:      TierUnrated,
				Status:    idx.StatusByProblem[cp.ProblemID],
				URL:       ProblemURL(cp.ContestID, cp.ProblemID),
			}
		} else {
			// Override contest-specific index and URL when shared across contests.
			base.ContestID = cp.ContestID
			if cp.ProblemIndex != "" {
				base.Index = cp.ProblemIndex
			}
			base.URL = ProblemURL(cp.ContestID, cp.ProblemID)
		}
		byContest[cp.ContestID] = append(byContest[cp.ContestID], base)
	}

	// 4. Build ContestRows per category, sorted newest-first.
	for _, c := range res.Contests {
		probs := byContest[c.ID]
		if len(probs) == 0 {
			continue
		}
		sort.Slice(probs, func(i, j int) bool {
			return problemIndexLess(probs[i].Index, probs[j].Index)
		})
		allAC := true
		for _, p := range probs {
			if p.Status != StatusAC {
				allAC = false
				break
			}
		}
		cat := ClassifyContest(c)
		idx.ByCategory[cat] = append(idx.ByCategory[cat], ContestRow{
			Contest:  c,
			Category: cat,
			Problems: probs,
			AllAC:    allAC,
		})
	}

	for cat, rows := range idx.ByCategory {
		sort.Slice(rows, func(i, j int) bool {
			if rows[i].Contest.StartEpochSecond != rows[j].Contest.StartEpochSecond {
				return rows[i].Contest.StartEpochSecond > rows[j].Contest.StartEpochSecond
			}
			return rows[i].Contest.ID > rows[j].Contest.ID
		})
		idx.ByCategory[cat] = rows
	}

	return idx
}

func problemIndexLess(a, b string) bool {
	// Keep "Ex" after single-letter indices like "G" and "H".
	la := strings.ToLower(a)
	lb := strings.ToLower(b)
	if la == "ex" && lb != "ex" {
		return false
	}
	if lb == "ex" && la != "ex" {
		return true
	}
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}
