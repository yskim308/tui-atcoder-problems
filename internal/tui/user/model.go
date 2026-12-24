package user

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/young/tui-atcoder-problems/internal/api"
	"github.com/young/tui-atcoder-problems/internal/domain"
	"github.com/young/tui-atcoder-problems/internal/tui"
)

var recLimits = []int{10, 50, 100}

// Model implements the User tab with:
// 1. Recommendations
// 2. Progress Charts (Heatmap + Cumulative AC)
// 3. Difficulty Pies
type Model struct {
	handle              string
	index               *domain.Index
	subs                []api.Submission
	history             []api.RatingEntry
	acRank              *api.RankInfo
	profile             *api.UserProfile
	excludeExperimental bool
	recLimitIdx         int // index into recLimits (10, 50, 100)
	recPresetIdx        int // index into domain.AllRecContestPresets()
	filtering           bool
	filterInput         textinput.Model
	filterQuery         string

	rec   domain.Recommendations
	stats domain.UserStats

	activeSection int    // 0=Recommendations, 1=Progress, 2=Pies
	recBucketIdx  int    // 0=Easy, 1=Moderate, 2=Difficult
	recItemIdx    int    // selected item index in active bucket
	recScroll     [3]int // independent scroll offsets per bucket

	sec0Offset int // line offset of Recommendations
	sec1Offset int // line offset of Progress Charts
	sec2Offset int // line offset of Difficulty Pies

	vp     viewport.Model
	width  int
	height int
}

// New creates a new User tab model.
func New() *Model {
	ti := textinput.New()
	ti.Placeholder = "e.g. abc,arc -adt"
	ti.CharLimit = 64
	ti.Width = 24
	return &Model{
		excludeExperimental: true,
		filterInput:         ti,
		vp:                  viewport.New(80, 20),
	}
}

// IsCapturingInput reports whether the recommendation filter input is focused.
func (m *Model) IsCapturingInput() bool {
	return m.filtering
}

// SetData updates all backing data and recomputes recommendations and statistics.
func (m *Model) SetData(user string, idx *domain.Index, subs []api.Submission, history []api.RatingEntry, acRank *api.RankInfo, profile *api.UserProfile, excludeExperimental bool) {
	m.handle = user
	m.index = idx
	m.subs = subs
	m.history = history
	m.acRank = acRank
	m.profile = profile
	m.excludeExperimental = excludeExperimental
	m.recompute()
	m.refreshContent()
}

// SetSize updates the viewport dimensions and re-renders content.
func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
	// Reserve 2 lines for the section pills bar + blank separator.
	m.vp.Width = max(20, w)
	m.vp.Height = max(5, h-2)
	m.refreshContent()
}

func (m *Model) recLimit() int {
	if m.recLimitIdx < 0 || m.recLimitIdx >= len(recLimits) {
		return recLimits[0]
	}
	return recLimits[m.recLimitIdx]
}

func (m *Model) recFilter() domain.RecFilter {
	presets := domain.AllRecContestPresets()
	preset := domain.RecPresetNoADT
	if m.recPresetIdx >= 0 && m.recPresetIdx < len(presets) {
		preset = presets[m.recPresetIdx]
	}
	return domain.RecFilter{
		ExcludeExperimental: m.excludeExperimental,
		Preset:              preset,
		Query:               m.filterQuery,
	}
}

func (m *Model) recompute() {
	m.rec = domain.BuildRecommendations(m.index, m.history, m.recFilter(), m.recLimit())
	m.stats = domain.ComputeStats(m.index, m.subs, time.Now())
	m.clampRecSelection()
}

func (m *Model) currentBucket() []domain.RecommendedProblem {
	switch m.recBucketIdx {
	case 0:
		return m.rec.Easy
	case 1:
		return m.rec.Moderate
	default:
		return m.rec.Difficult
	}
}

func (m *Model) clampRecSelection() {
	bk := m.currentBucket()
	if len(bk) == 0 {
		m.recItemIdx = 0
		m.recScroll[m.recBucketIdx] = 0
		return
	}
	if m.recItemIdx >= len(bk) {
		m.recItemIdx = len(bk) - 1
	}
	if m.recItemIdx < 0 {
		m.recItemIdx = 0
	}
	m.ensureRecVisible()
}

func (m *Model) ensureRecVisible() {
	bi := m.recBucketIdx
	total := len(m.currentBucket())
	if total <= recVisibleRows {
		m.recScroll[bi] = 0
		return
	}
	if m.recItemIdx < m.recScroll[bi] {
		m.recScroll[bi] = m.recItemIdx
	}
	if m.recItemIdx >= m.recScroll[bi]+recVisibleRows {
		m.recScroll[bi] = m.recItemIdx - recVisibleRows + 1
	}
	maxOff := max(0, total-recVisibleRows)
	if m.recScroll[bi] > maxOff {
		m.recScroll[bi] = maxOff
	}
	if m.recScroll[bi] < 0 {
		m.recScroll[bi] = 0
	}
}

func (m *Model) refreshContent() {
	if m.width <= 0 {
		return
	}
	if strings.TrimSpace(m.handle) == "" {
		m.vp.SetContent(
			lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7F848E")).
				Padding(2, 2).
				Render("No AtCoder user selected.\n\nPress 'u' to enter your AtCoder handle to view Recommendations, Progress Charts, and Difficulty Pies."),
		)
		return
	}

	hero := renderUserHeroCard(m.handle, m.history, m.acRank, m.profile, m.stats, m.width)
	sec0 := renderRecommendationsSection(
		m.rec,
		m.recBucketIdx,
		m.recItemIdx,
		m.recScroll,
		m.activeSection == 0,
		m.recFilter(),
		m.filtering,
		m.filterInput.View(),
		m.recLimit(),
		m.width,
	)
	sec1 := renderProgressSection(m.stats, time.Now(), m.width)
	sec2 := renderDifficultyPiesSection(m.stats.DifficultyPies, m.width)

	m.sec0Offset = strings.Count(hero, "\n") + 2
	m.sec1Offset = m.sec0Offset + strings.Count(sec0, "\n") + 2
	m.sec2Offset = m.sec1Offset + strings.Count(sec1, "\n") + 2

	full := hero + "\n\n" + sec0 + "\n\n" + sec1 + "\n\n" + sec2
	m.vp.SetContent(full)
}

// Update handles navigation, section jumps, and opening recommended problems.
func (m *Model) Update(msg tea.Msg) (tui.UserView, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.filtering {
			switch msg.String() {
			case "esc":
				m.filtering = false
				m.filterInput.Blur()
				m.filterQuery = ""
				m.filterInput.SetValue("")
				m.recScroll = [3]int{}
				m.recItemIdx = 0
				m.recompute()
				m.refreshContent()
				return m, nil
			case "enter":
				m.filtering = false
				m.filterInput.Blur()
				m.filterQuery = m.filterInput.Value()
				m.recScroll = [3]int{}
				m.recItemIdx = 0
				m.recompute()
				m.refreshContent()
				return m, nil
			default:
				var cmd tea.Cmd
				m.filterInput, cmd = m.filterInput.Update(msg)
				m.filterQuery = m.filterInput.Value()
				m.recScroll = [3]int{}
				m.recItemIdx = 0
				m.recompute()
				m.refreshContent()
				return m, cmd
			}
		}

		switch msg.String() {
		case "1":
			m.activeSection = 0
			m.vp.SetYOffset(0)
			m.refreshContent()
			return m, nil
		case "2":
			m.activeSection = 1
			m.vp.SetYOffset(m.sec1Offset)
			m.refreshContent()
			return m, nil
		case "3":
			m.activeSection = 2
			m.vp.SetYOffset(m.sec2Offset)
			m.refreshContent()
			return m, nil
		case "x":
			m.excludeExperimental = !m.excludeExperimental
			m.recompute()
			m.refreshContent()
			return m, nil
		case "c":
			presets := domain.AllRecContestPresets()
			m.recPresetIdx = (m.recPresetIdx + 1) % len(presets)
			m.recScroll = [3]int{}
			m.recItemIdx = 0
			m.recompute()
			m.refreshContent()
			return m, nil
		case "/":
			m.activeSection = 0
			m.filtering = true
			m.filterInput.Focus()
			m.refreshContent()
			return m, textinput.Blink
		case "esc":
			if m.filterQuery != "" {
				m.filterQuery = ""
				m.filterInput.SetValue("")
				m.recScroll = [3]int{}
				m.recItemIdx = 0
				m.recompute()
				m.refreshContent()
				return m, nil
			}
		case "n":
			m.recLimitIdx = (m.recLimitIdx + 1) % len(recLimits)
			m.recompute()
			m.refreshContent()
			return m, nil
		case "h", "left":
			if m.activeSection == 0 {
				m.recBucketIdx = (m.recBucketIdx + 2) % 3
				m.recItemIdx = m.recScroll[m.recBucketIdx]
				m.clampRecSelection()
				m.refreshContent()
				return m, nil
			}
		case "l", "right":
			if m.activeSection == 0 {
				m.recBucketIdx = (m.recBucketIdx + 1) % 3
				m.recItemIdx = m.recScroll[m.recBucketIdx]
				m.clampRecSelection()
				m.refreshContent()
				return m, nil
			}
		case "j", "down":
			if m.activeSection == 0 {
				bk := m.currentBucket()
				if m.recItemIdx < len(bk)-1 {
					m.recItemIdx++
					m.ensureRecVisible()
					m.refreshContent()
					return m, nil
				}
			}
			m.vp.LineDown(2)
			return m, nil
		case "k", "up":
			if m.activeSection == 0 && m.recItemIdx > 0 {
				m.recItemIdx--
				m.ensureRecVisible()
				m.refreshContent()
				return m, nil
			}
			m.vp.LineUp(2)
			return m, nil
		case "ctrl+d", "pgdown":
			m.vp.HalfViewDown()
			return m, nil
		case "ctrl+u", "pgup":
			m.vp.HalfViewUp()
			return m, nil
		case "g", "home":
			m.vp.GotoTop()
			return m, nil
		case "G", "end":
			m.vp.GotoBottom()
			return m, nil
		case "enter", "o":
			if m.activeSection == 0 {
				bk := m.currentBucket()
				if m.recItemIdx >= 0 && m.recItemIdx < len(bk) {
					url := bk[m.recItemIdx].Problem.URL
					return m, tui.OpenBrowser(url)
				}
			}
		case "y":
			if m.activeSection == 0 {
				bk := m.currentBucket()
				if m.recItemIdx >= 0 && m.recItemIdx < len(bk) {
					url := bk[m.recItemIdx].Problem.URL
					return m, tui.CopyToClipboard(url)
				}
			}
		}
	}

	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}

// View renders the User tab header + scrollable body (Hero Profile -> Recommendations -> Progress -> Pies).
func (m *Model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	return m.renderHeader() + "\n\n" + m.vp.View()
}

func (m *Model) renderHeader() string {
	sections := []string{"1:Recommendations", "2:Progress Charts", "3:Difficulty Pies"}
	pills := make([]string, 0, len(sections))
	for i, s := range sections {
		if i == m.activeSection {
			pills = append(pills, lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#0F172A")).
				Background(lipgloss.Color("#61AFEF")).
				Padding(0, 1).
				Render(s))
		} else {
			pills = append(pills, lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7F848E")).
				Padding(0, 1).
				Render(s))
		}
	}

	scrollPct := fmt.Sprintf("%3.0f%%", m.vp.ScrollPercent()*100)
	right := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render("scroll " + scrollPct)
	left := strings.Join(pills, " ")
	gap := max(1, m.width-lipgloss.Width(left)-lipgloss.Width(right)-1)
	return left + strings.Repeat(" ", gap) + right
}

func tierColor(t domain.Tier) lipgloss.Color {
	return tui.TierColor(t)
}

func truncateStr(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	if maxLen == 1 {
		return "…"
	}
	return string(runes[:maxLen-1]) + "…"
}
