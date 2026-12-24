package domain

import "strings"

// ContestGroup identifies a filterable AtCoder contest family.
type ContestGroup int

const (
	GroupABC ContestGroup = iota
	GroupARC
	GroupAGC
	GroupAHC
	GroupADT
	GroupOthers
)

var allContestGroups = []ContestGroup{
	GroupABC,
	GroupARC,
	GroupAGC,
	GroupAHC,
	GroupADT,
	GroupOthers,
}

// AllContestGroups returns all filterable contest groups in display order.
func AllContestGroups() []ContestGroup {
	return allContestGroups
}

// Label returns the short badge name for a ContestGroup.
func (g ContestGroup) Label() string {
	switch g {
	case GroupABC:
		return "ABC"
	case GroupARC:
		return "ARC"
	case GroupAGC:
		return "AGC"
	case GroupAHC:
		return "AHC"
	case GroupADT:
		return "ADT"
	default:
		return "Others"
	}
}

// Description returns a human-readable description for the filter box.
func (g ContestGroup) Description() string {
	switch g {
	case GroupABC:
		return "AtCoder Beginner Contest"
	case GroupARC:
		return "AtCoder Regular Contest"
	case GroupAGC:
		return "AtCoder Grand Contest"
	case GroupAHC:
		return "AtCoder Heuristic Contest"
	case GroupADT:
		return "AtCoder Daily Training (repeats)"
	default:
		return "Sponsored, Typical90, EDPC, etc."
	}
}

// ClassifyContestGroup maps a contest ID to its ContestGroup (checking ADT before Others).
func ClassifyContestGroup(contestID string) ContestGroup {
	if IsADTContest(contestID) {
		return GroupADT
	}
	switch ClassifyContestID(contestID) {
	case CategoryABC:
		return GroupABC
	case CategoryARC:
		return GroupARC
	case CategoryAGC:
		return GroupAGC
	case CategoryAHC:
		return GroupAHC
	default:
		return GroupOthers
	}
}

// FilterState represents whether a contest group is neutral, explicitly included, or excluded.
type FilterState int

const (
	FilterNeutral FilterState = iota
	FilterInclude
	FilterExclude
)

// ContestFilter holds per-group Include / Exclude selections.
//   - Any group marked Exclude is always hidden.
//   - If at least one group is marked Include, only Included groups are shown.
//   - Otherwise, all non-Excluded groups are shown.
type ContestFilter struct {
	States map[ContestGroup]FilterState
}

// DefaultContestFilter excludes ADT repeat contests by default.
func DefaultContestFilter() ContestFilter {
	return ContestFilter{
		States: map[ContestGroup]FilterState{
			GroupADT: FilterExclude,
		},
	}
}

// State returns the current FilterState for a group.
func (f ContestFilter) State(g ContestGroup) FilterState {
	if f.States == nil {
		return FilterNeutral
	}
	return f.States[g]
}

// Set sets the FilterState for a group.
func (f *ContestFilter) Set(g ContestGroup, s FilterState) {
	if f.States == nil {
		f.States = make(map[ContestGroup]FilterState)
	}
	if s == FilterNeutral {
		delete(f.States, g)
	} else {
		f.States[g] = s
	}
}

// Cycle advances a group through Neutral -> Include -> Exclude -> Neutral.
func (f *ContestFilter) Cycle(g ContestGroup) {
	switch f.State(g) {
	case FilterNeutral:
		f.Set(g, FilterInclude)
	case FilterInclude:
		f.Set(g, FilterExclude)
	default:
		f.Set(g, FilterNeutral)
	}
}

// ToggleState toggles a group between the target state (Include or Exclude) and Neutral.
func (f *ContestFilter) ToggleState(g ContestGroup, target FilterState) {
	if f.State(g) == target {
		f.Set(g, FilterNeutral)
	} else {
		f.Set(g, target)
	}
}

// Matches reports whether a contestID passes the Include/Exclude rules.
func (f ContestFilter) Matches(contestID string) bool {
	g := ClassifyContestGroup(contestID)
	if f.State(g) == FilterExclude {
		return false
	}

	hasInclude := false
	for _, st := range f.States {
		if st == FilterInclude {
			hasInclude = true
			break
		}
	}
	if hasInclude {
		return f.State(g) == FilterInclude
	}
	return true
}

// Summary returns a compact badge string like "+ABC +ARC", "-ADT", or "All".
func (f ContestFilter) Summary() string {
	var inc, exc []string
	for _, g := range allContestGroups {
		switch f.State(g) {
		case FilterInclude:
			inc = append(inc, "+"+g.Label())
		case FilterExclude:
			exc = append(exc, "-"+g.Label())
		}
	}
	parts := append(inc, exc...)
	if len(parts) == 0 {
		return "All"
	}
	return strings.Join(parts, " ")
}
