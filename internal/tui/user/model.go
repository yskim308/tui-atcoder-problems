package user

import (
	"fmt"
	"strings"
	"time"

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
	excludeExperimental bool
	recLimitIdx         int // index into recLimits (10, 50, 100)

	rec   domain.Recommendations
	stats domain.UserStats

	activeSection int // 0=Recommendations, 1=Progress, 2=Pies
	recBucketIdx  int // 0=Easy, 1=Moderate, 2=Difficult
	recItemIdx    int

	sec1Offset int // line offset of Progress Charts
	sec2Offset int // line offset of Difficulty Pies

	vp     viewport.Model
	width  int
	height int
}

// New creates a new User tab model.
func New() *Model {
	return &Model{
		excludeExperimental: true,
		vp:                  viewport.New(80, 20),
	}
}

// SetData updates all backing data and recomputes recommendations and statistics.
func (m *Model) SetData(user string, idx *domain.Index, subs []api.Submission, history []api.RatingEntry, excludeExperimental bool) {
	m.handle = user
	m.index = idx
	m.subs = subs
	m.history = history
	m.excludeExperimental = excludeExperimental
	m.recompute()
	m.refreshContent()
}

// SetSize updates the viewport dimensions and re-renders content.
func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
	// Reserve 2 lines for the User header bar.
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

func (m *Model) recompute() {
	m.rec = domain.BuildRecommendations(m.index, m.history, m.excludeExperimental, m.recLimit())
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
		return
	}
	if m.recItemIdx >= len(bk) {
		m.recItemIdx = len(bk) - 1
	}
	if m.recItemIdx < 0 {
		m.recItemIdx = 0
	}
}

func (m *Model) ensureRecVisible() {
	if m.activeSection != 0 {
		return
	}
	// Calculate the line index of the selected recommendation row inside Section 0.
	// Header (1) + box top border (1) + bucket title (1) = 3 lines before item 0.
	line := 3 + m.recItemIdx
	if m.width < 102 {
		// Stacked vertically: add heights of preceding bucket boxes.
		buckets := [][]domain.RecommendedProblem{m.rec.Easy, m.rec.Moderate, m.rec.Difficult}
		for i := 0; i < m.recBucketIdx; i++ {
			rows := max(1, len(buckets[i]))
			line += rows + 3 // border top + title + rows + border bottom
		}
	}

	if line < m.vp.YOffset {
		m.vp.SetYOffset(max(0, line-2))
	} else if line >= m.vp.YOffset+m.vp.Height {
		m.vp.SetYOffset(line - m.vp.Height + 2)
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

	sec0 := renderRecommendationsSection(
		m.rec,
		m.recBucketIdx,
		m.recItemIdx,
		m.activeSection == 0,
		m.excludeExperimental,
		m.recLimit(),
		m.width,
	)
	sec1 := renderProgressSection(m.stats, time.Now(), m.width)
	sec2 := renderDifficultyPiesSection(m.stats.DifficultyPies, m.width)

	m.sec1Offset = strings.Count(sec0, "\n") + 2
	m.sec2Offset = m.sec1Offset + strings.Count(sec1, "\n") + 2

	full := sec0 + "\n\n" + sec1 + "\n\n" + sec2
	m.vp.SetContent(full)
}

// Update handles navigation, section jumps, and opening recommended problems.
func (m *Model) Update(msg tea.Msg) (tui.UserView, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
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
		case "n":
			m.recLimitIdx = (m.recLimitIdx + 1) % len(recLimits)
			m.recompute()
			m.refreshContent()
			m.ensureRecVisible()
			return m, nil
		case "h", "left":
			if m.activeSection == 0 {
				m.recBucketIdx = (m.recBucketIdx + 2) % 3
				m.clampRecSelection()
				m.refreshContent()
				m.ensureRecVisible()
				return m, nil
			}
		case "l", "right":
			if m.activeSection == 0 {
				m.recBucketIdx = (m.recBucketIdx + 1) % 3
				m.clampRecSelection()
				m.refreshContent()
				m.ensureRecVisible()
				return m, nil
			}
		case "j", "down":
			if m.activeSection == 0 {
				bk := m.currentBucket()
				if m.recItemIdx < len(bk)-1 {
					m.recItemIdx++
					m.refreshContent()
					m.ensureRecVisible()
					return m, nil
				}
			}
			m.vp.LineDown(2)
			return m, nil
		case "k", "up":
			if m.activeSection == 0 && m.recItemIdx > 0 {
				m.recItemIdx--
				m.refreshContent()
				m.ensureRecVisible()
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

// View renders the User tab header + scrollable body.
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
