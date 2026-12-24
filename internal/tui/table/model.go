package table

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/young/tui-atcoder-problems/internal/domain"
)

// OpenURLMsg requests the root app to open a URL in the browser.
type OpenURLMsg struct{ URL string }

// CopyURLMsg requests the root app to copy a URL to the clipboard.
type CopyURLMsg struct{ URL string }

// Model implements the Table of Contests tab.
type Model struct {
	index *domain.Index

	categoryIdx int
	categories  []domain.Category

	rows []domain.ContestRow // filtered rows for current category

	cursorRow int
	cursorCol int
	rowOffset int
	colOffset int

	showDifficulty     bool
	hideSolvedContests bool
	hideADT            bool

	searching   bool
	searchInput textinput.Model
	searchQuery string

	width  int
	height int
}

// New creates a new Table of Contests model.
func New(showDifficulty, hideSolved, hideADT bool) Model {
	ti := textinput.New()
	ti.Placeholder = "Filter (e.g. abc,arc -adt)..."
	ti.CharLimit = 64
	ti.Width = 32

	return Model{
		categories:         domain.AllCategories(),
		showDifficulty:     showDifficulty,
		hideSolvedContests: hideSolved,
		hideADT:            hideADT,
		searchInput:        ti,
	}
}

// SetIndex updates the backing domain index and refreshes the filtered rows.
func (m *Model) SetIndex(idx *domain.Index) {
	m.index = idx
	m.rebuildRows()
}

// SetSize updates the available viewport dimensions.
func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
	m.ensureCursorVisible()
}

// IsCapturingInput returns true while the search bar is focused.
func (m Model) IsCapturingInput() bool {
	return m.searching
}

// ShowDifficulty returns the current difficulty display toggle.
func (m Model) ShowDifficulty() bool { return m.showDifficulty }

// HideSolvedContests returns the current hide-solved toggle.
func (m Model) HideSolvedContests() bool { return m.hideSolvedContests }

// HideADT returns the current hide-ADT toggle.
func (m Model) HideADT() bool { return m.hideADT }

func (m *Model) rebuildRows() {
	if m.index == nil {
		m.rows = nil
		return
	}
	cat := m.categories[m.categoryIdx]
	src := m.index.ByCategory[cat]
	q := strings.TrimSpace(m.searchQuery)

	filtered := make([]domain.ContestRow, 0, len(src))
	for _, r := range src {
		if m.hideADT && domain.IsADTContest(r.Contest.ID) {
			continue
		}
		if m.hideSolvedContests && r.AllAC {
			continue
		}
		if q != "" && !matchesQuery(r, q) {
			continue
		}
		filtered = append(filtered, r)
	}
	m.rows = filtered

	if m.cursorRow >= len(m.rows) {
		m.cursorRow = max(0, len(m.rows)-1)
	}
	m.clampCol()
	m.ensureCursorVisible()
}

func matchesQuery(r domain.ContestRow, q string) bool {
	fields := make([]string, 0, 2+len(r.Problems)*2)
	fields = append(fields, r.Contest.ID, r.Contest.Title)
	for _, p := range r.Problems {
		fields = append(fields, p.ID, p.Title)
	}
	return domain.MatchesFilterQuery(q, fields...)
}

func (m *Model) clampCol() {
	if len(m.rows) == 0 {
		m.cursorCol = 0
		return
	}
	maxCol := len(m.rows[m.cursorRow].Problems) - 1
	if maxCol < 0 {
		m.cursorCol = 0
		return
	}
	if m.cursorCol > maxCol {
		m.cursorCol = maxCol
	}
}

func (m Model) visibleRowCount() int {
	// Sub-tab bar (2 lines) + header row (1 line) + divider (1 line) + detail footer (3 lines)
	avail := m.height - 7
	if avail < 3 {
		return 3
	}
	return avail
}

const (
	contestColWidth = 12
	problemCellW    = 14
)

func (m Model) visibleColCount() int {
	avail := m.width - contestColWidth - 2
	cols := avail / problemCellW
	if cols < 1 {
		return 1
	}
	return cols
}

func (m *Model) ensureCursorVisible() {
	visRows := m.visibleRowCount()
	if m.cursorRow < m.rowOffset {
		m.rowOffset = m.cursorRow
	}
	if m.cursorRow >= m.rowOffset+visRows {
		m.rowOffset = m.cursorRow - visRows + 1
	}
	if m.rowOffset < 0 {
		m.rowOffset = 0
	}

	visCols := m.visibleColCount()
	if m.cursorCol < m.colOffset {
		m.colOffset = m.cursorCol
	}
	if m.cursorCol >= m.colOffset+visCols {
		m.colOffset = m.cursorCol - visCols + 1
	}
	if m.colOffset < 0 {
		m.colOffset = 0
	}
}

// SelectedProblem returns the currently highlighted problem, if any.
func (m Model) SelectedProblem() (domain.ProblemEntry, bool) {
	if m.cursorRow < 0 || m.cursorRow >= len(m.rows) {
		return domain.ProblemEntry{}, false
	}
	row := m.rows[m.cursorRow]
	if m.cursorCol < 0 || m.cursorCol >= len(row.Problems) {
		return domain.ProblemEntry{}, false
	}
	return row.Problems[m.cursorCol], true
}

// Update handles keyboard input for the Table of Contests view.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.searching {
			switch msg.String() {
			case "esc":
				m.searching = false
				m.searchInput.Blur()
				m.searchQuery = ""
				m.searchInput.SetValue("")
				m.rebuildRows()
				return m, nil
			case "enter":
				m.searching = false
				m.searchInput.Blur()
				m.searchQuery = m.searchInput.Value()
				m.cursorRow = 0
				m.rowOffset = 0
				m.rebuildRows()
				return m, nil
			default:
				var cmd tea.Cmd
				m.searchInput, cmd = m.searchInput.Update(msg)
				m.searchQuery = m.searchInput.Value()
				m.cursorRow = 0
				m.rowOffset = 0
				m.rebuildRows()
				return m, cmd
			}
		}

		switch msg.String() {
		case "j", "down":
			if m.cursorRow < len(m.rows)-1 {
				m.cursorRow++
				m.clampCol()
				m.ensureCursorVisible()
			}
		case "k", "up":
			if m.cursorRow > 0 {
				m.cursorRow--
				m.clampCol()
				m.ensureCursorVisible()
			}
		case "l", "right":
			if len(m.rows) > 0 && m.cursorCol < len(m.rows[m.cursorRow].Problems)-1 {
				m.cursorCol++
				m.ensureCursorVisible()
			}
		case "h", "left":
			if m.cursorCol > 0 {
				m.cursorCol--
				m.ensureCursorVisible()
			}
		case "g", "home":
			m.cursorRow = 0
			m.clampCol()
			m.ensureCursorVisible()
		case "G", "end":
			if len(m.rows) > 0 {
				m.cursorRow = len(m.rows) - 1
				m.clampCol()
				m.ensureCursorVisible()
			}
		case "ctrl+d", "pgdown":
			step := max(1, m.visibleRowCount()/2)
			m.cursorRow = min(max(0, len(m.rows)-1), m.cursorRow+step)
			m.clampCol()
			m.ensureCursorVisible()
		case "ctrl+u", "pgup":
			step := max(1, m.visibleRowCount()/2)
			m.cursorRow = max(0, m.cursorRow-step)
			m.clampCol()
			m.ensureCursorVisible()
		case "]":
			m.categoryIdx = (m.categoryIdx + 1) % len(m.categories)
			m.cursorRow, m.cursorCol, m.rowOffset, m.colOffset = 0, 0, 0, 0
			m.rebuildRows()
		case "[":
			m.categoryIdx = (m.categoryIdx - 1 + len(m.categories)) % len(m.categories)
			m.cursorRow, m.cursorCol, m.rowOffset, m.colOffset = 0, 0, 0, 0
			m.rebuildRows()
		case "1", "2", "3", "4", "5":
			idx := int(msg.String()[0] - '1')
			if idx >= 0 && idx < len(m.categories) {
				m.categoryIdx = idx
				m.cursorRow, m.cursorCol, m.rowOffset, m.colOffset = 0, 0, 0, 0
				m.rebuildRows()
			}
		case "/":
			m.searching = true
			m.searchInput.Focus()
			return m, textinput.Blink
		case "esc":
			if m.searchQuery != "" {
				m.searchQuery = ""
				m.searchInput.SetValue("")
				m.rebuildRows()
			}
		case "d":
			m.showDifficulty = !m.showDifficulty
		case "f":
			m.hideSolvedContests = !m.hideSolvedContests
			m.cursorRow, m.rowOffset = 0, 0
			m.rebuildRows()
		case "a":
			m.hideADT = !m.hideADT
			m.cursorRow, m.rowOffset = 0, 0
			m.rebuildRows()
		case "enter", "o":
			if p, ok := m.SelectedProblem(); ok {
				return m, func() tea.Msg { return OpenURLMsg{URL: p.URL} }
			}
		case "y":
			if p, ok := m.SelectedProblem(); ok {
				return m, func() tea.Msg { return CopyURLMsg{URL: p.URL} }
			}
		}
	}
	return m, nil
}

// View renders the Table of Contests view.
func (m Model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}

	var b strings.Builder

	// 1. Category sub-tabs + filters/search bar.
	b.WriteString(m.renderSubBar())
	b.WriteString("\n\n")

	if m.index == nil {
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Padding(1, 2).Render("Loading contests and problems..."))
		return b.String()
	}

	if len(m.rows) == 0 {
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Padding(1, 2).Render("No contests match the current filter."))
		return b.String()
	}

	visRows := m.visibleRowCount()
	visCols := m.visibleColCount()

	// 2. Column header row.
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7F848E"))
	b.WriteString(headerStyle.Width(contestColWidth).Render("CONTEST"))
	for c := 0; c < visCols; c++ {
		colNum := m.colOffset + c
		label := fmt.Sprintf("P%d", colNum+1)
		if colNum < 8 {
			label = string(rune('A' + colNum))
		}
		b.WriteString(headerStyle.Width(problemCellW).Align(lipgloss.Center).Render(label))
	}
	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#3E4451")).Render(strings.Repeat("─", min(m.width, contestColWidth+visCols*problemCellW))))
	b.WriteString("\n")

	// 3. Contest rows.
	endRow := min(len(m.rows), m.rowOffset+visRows)
	for r := m.rowOffset; r < endRow; r++ {
		row := m.rows[r]
		contestLabel := truncate(row.Contest.ID, contestColWidth-1)
		cStyle := lipgloss.NewStyle().Width(contestColWidth)
		if row.AllAC {
			cStyle = cStyle.Foreground(lipgloss.Color("#4ADE80")).Bold(true)
		} else if r == m.cursorRow {
			cStyle = cStyle.Foreground(lipgloss.Color("#E5E9F0")).Bold(true)
		} else {
			cStyle = cStyle.Foreground(lipgloss.Color("#ABB2BF"))
		}
		b.WriteString(cStyle.Render(contestLabel))

		for c := 0; c < visCols; c++ {
			colIdx := m.colOffset + c
			if colIdx >= len(row.Problems) {
				b.WriteString(strings.Repeat(" ", problemCellW))
				continue
			}
			p := row.Problems[colIdx]
			selected := (r == m.cursorRow && colIdx == m.cursorCol)
			b.WriteString(m.renderProblemCell(p, selected))
		}
		b.WriteString("\n")
	}

	// Pad remaining lines so footer stays anchored.
	renderedRows := endRow - m.rowOffset
	for i := renderedRows; i < visRows; i++ {
		b.WriteString("\n")
	}

	// 4. Detail footer.
	b.WriteString(m.renderDetailFooter())
	return b.String()
}

func (m Model) renderSubBar() string {
	var tabs []string
	for i, cat := range m.categories {
		count := 0
		if m.index != nil {
			for _, r := range m.index.ByCategory[cat] {
				if m.hideADT && domain.IsADTContest(r.Contest.ID) {
					continue
				}
				count++
			}
		}
		label := fmt.Sprintf("%d:%s(%d)", i+1, cat.Label(), count)
		if i == m.categoryIdx {
			tabs = append(tabs, lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#0F172A")).
				Background(lipgloss.Color("#61AFEF")).
				Padding(0, 1).
				Render(label))
		} else {
			tabs = append(tabs, lipgloss.NewStyle().
				Foreground(lipgloss.Color("#7F848E")).
				Padding(0, 1).
				Render(label))
		}
	}

	left := strings.Join(tabs, " ")

	var flags []string
	if m.searching {
		flags = append(flags, "/ "+m.searchInput.View())
	} else if m.searchQuery != "" {
		flags = append(flags, lipgloss.NewStyle().Foreground(lipgloss.Color("#E6D200")).Render(fmt.Sprintf("search:%q", m.searchQuery)))
	}
	if m.hideADT {
		flags = append(flags, lipgloss.NewStyle().Foreground(lipgloss.Color("#61AFEF")).Render("[no-ADT]"))
	}
	if m.hideSolvedContests {
		flags = append(flags, lipgloss.NewStyle().Foreground(lipgloss.Color("#4ADE80")).Render("[hide-AC]"))
	}
	if !m.showDifficulty {
		flags = append(flags, lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render("[diff-off]"))
	}
	right := strings.Join(flags, " ")

	if right == "" {
		return left
	}
	return left + "  " + right
}

func (m Model) renderProblemCell(p domain.ProblemEntry, selected bool) string {
	// Format compact cell: "<idx> ● <diff>" or "<idx> <title>"
	statusIcon := " "
	switch p.Status {
	case domain.StatusAC:
		statusIcon = "✓"
	case domain.StatusAttempted:
		statusIcon = "△"
	}

	diffText := "  - "
	if m.showDifficulty && p.Difficulty != nil {
		diffText = fmt.Sprintf("%4d", *p.Difficulty)
		if p.IsExperimental {
			diffText = "~" + strings.TrimSpace(diffText)
		}
	}

	cellContent := fmt.Sprintf(" %s %-2s %s", statusIcon, truncate(p.Index, 2), diffText)
	cellContent = truncate(cellContent, problemCellW-1)

	style := lipgloss.NewStyle().Width(problemCellW - 1)

	// Foreground color based on difficulty tier (when enabled).
	if m.showDifficulty && p.Tier != domain.TierUnrated {
		style = style.Foreground(tierHexColor(p.Tier))
	} else {
		style = style.Foreground(lipgloss.Color("#E5E9F0"))
	}

	// Background based on selection / AC / Attempted.
	switch {
	case selected:
		style = style.Background(lipgloss.Color("#2C4A7A")).Bold(true)
	case p.Status == domain.StatusAC:
		style = style.Background(lipgloss.Color("#193D28"))
	case p.Status == domain.StatusAttempted:
		style = style.Background(lipgloss.Color("#3D3214"))
	}

	return style.Render(cellContent) + " "
}

func (m Model) renderDetailFooter() string {
	divider := lipgloss.NewStyle().Foreground(lipgloss.Color("#3E4451")).Render(strings.Repeat("─", m.width))
	p, ok := m.SelectedProblem()
	if !ok {
		return divider + "\n"
	}

	diffStr := "Unrated"
	if p.Difficulty != nil {
		diffStr = fmt.Sprintf("%d (%s)", *p.Difficulty, p.Tier.Info().Name)
		if p.IsExperimental {
			diffStr += " [exp]"
		}
	}
	diffStyled := lipgloss.NewStyle().Foreground(tierHexColor(p.Tier)).Bold(true).Render(diffStr)

	statusStr := "Unsolved"
	statusColor := lipgloss.Color("#7F848E")
	switch p.Status {
	case domain.StatusAC:
		statusStr = "AC ✓"
		statusColor = lipgloss.Color("#4ADE80")
	case domain.StatusAttempted:
		statusStr = "Attempted △"
		statusColor = lipgloss.Color("#FBBF24")
	}
	statusStyled := lipgloss.NewStyle().Foreground(statusColor).Bold(true).Render(statusStr)

	title := p.Title
	if title == "" {
		title = p.ID
	}

	line1 := fmt.Sprintf(" %s  %s",
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#61AFEF")).Render(strings.ToUpper(p.ContestID)),
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E5E9F0")).Render(truncate(title, max(20, m.width-20))),
	)
	line2 := fmt.Sprintf(" Difficulty: %s   Solvers: %d   Status: %s   %s",
		diffStyled,
		p.SolverCount,
		statusStyled,
		lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render("[Enter/o: open · y: copy · /: filter · a: no-ADT · d: diff · f: hide-AC]"),
	)

	return divider + "\n" + line1 + "\n" + line2
}

func tierHexColor(t domain.Tier) lipgloss.Color {
	switch t {
	case domain.TierGray:
		return lipgloss.Color("#9E9E9E")
	case domain.TierBrown:
		return lipgloss.Color("#C67D3B")
	case domain.TierGreen:
		return lipgloss.Color("#2ECC71")
	case domain.TierCyan:
		return lipgloss.Color("#00D4D4")
	case domain.TierBlue:
		return lipgloss.Color("#5C9DFF")
	case domain.TierYellow:
		return lipgloss.Color("#E6D200")
	case domain.TierOrange:
		return lipgloss.Color("#FF9900")
	case domain.TierRed:
		return lipgloss.Color("#FF4D4D")
	default:
		return lipgloss.Color("#7F848E")
	}
}

func truncate(s string, maxLen int) string {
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
