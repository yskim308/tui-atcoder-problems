package user

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/young/tui-atcoder-problems/internal/domain"
)

func renderRecommendationsSection(
	rec domain.Recommendations,
	bucketIdx int,
	itemIdx int,
	focused bool,
	excludeExp bool,
	limit int,
	width int,
) string {
	var b strings.Builder

	ratingLabel := fmt.Sprintf("Rating: %d", rec.Rating)
	if !rec.IsRated {
		ratingLabel = fmt.Sprintf("Unrated (using %d)", rec.Rating)
	}
	expLabel := "exp: hidden"
	if !excludeExp {
		expLabel = "exp: shown"
	}

	var limitPills []string
	for _, n := range recLimits {
		lbl := fmt.Sprintf("%d", n)
		if n == limit {
			limitPills = append(limitPills, lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#0F172A")).Background(lipgloss.Color("#61AFEF")).Padding(0, 1).Render(lbl))
		} else {
			limitPills = append(limitPills, lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(lbl))
		}
	}

	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#61AFEF")).Render("1. Recommendations")
	meta := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(
		fmt.Sprintf("  %s · %s · show: ", ratingLabel, expLabel),
	) + strings.Join(limitPills, " ") + lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render("  [n: 10/50/100 · x: exp · Enter/o: open]")
	b.WriteString(title + meta + "\n")

	buckets := []struct {
		name  string
		desc  string
		color lipgloss.Color
		items []domain.RecommendedProblem
	}{
		{"Easy", "~80% solve", lipgloss.Color("#4ADE80"), rec.Easy},
		{"Moderate", "~50% solve", lipgloss.Color("#FBBF24"), rec.Moderate},
		{"Difficult", "~20% solve", lipgloss.Color("#F87171"), rec.Difficult},
	}

	sideBySide := width >= 102
	colWidth := width - 2
	if sideBySide {
		colWidth = (width - 4) / 3
	}
	if colWidth < 28 {
		colWidth = 28
	}

	renderedCols := make([]string, 0, 3)
	for bi, bk := range buckets {
		isBucketFocused := focused && bi == bucketIdx
		borderColor := lipgloss.Color("#3E4451")
		if isBucketFocused {
			borderColor = bk.color
		}

		var cb strings.Builder
		header := lipgloss.NewStyle().Bold(true).Foreground(bk.color).Render(bk.name) +
			lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(" ("+bk.desc+")")
		cb.WriteString(header + "\n")

		if len(bk.items) == 0 {
			cb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render("  No matching unsolved problems"))
		} else {
			for ii, item := range bk.items {
				selected := isBucketFocused && ii == itemIdx
				cb.WriteString(renderRecRow(item, selected, colWidth-4))
				if ii < len(bk.items)-1 {
					cb.WriteString("\n")
				}
			}
		}

		box := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor).
			Width(colWidth - 2).
			Padding(0, 1).
			Render(cb.String())
		renderedCols = append(renderedCols, box)
	}

	if sideBySide {
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, renderedCols[0], " ", renderedCols[1], " ", renderedCols[2]))
	} else {
		b.WriteString(strings.Join(renderedCols, "\n"))
	}

	return b.String()
}

func renderRecRow(item domain.RecommendedProblem, selected bool, maxW int) string {
	p := item.Problem
	diffStr := "   ?"
	if p.Difficulty != nil {
		diffStr = fmt.Sprintf("%4d", *p.Difficulty)
	}
	probPct := fmt.Sprintf("%2.0f%%", item.SolveProb*100)

	diffColor := tierColor(p.Tier)
	prefix := " "
	if selected {
		prefix = "▸"
	}

	// Layout: "▸ 1234 abc340_c Title... 52%"
	fixedW := 2 + 4 + 1 + 1 + 3 + 1 // prefix + diff + spaces + pct
	titleW := max(8, maxW-fixedW)
	label := p.Title
	if label == "" {
		label = p.ID
	}
	fullLabel := fmt.Sprintf("%s %s", p.ContestID, label)
	fullLabel = truncateStr(fullLabel, titleW)

	diffStyled := lipgloss.NewStyle().Foreground(diffColor).Bold(true).Render(diffStr)
	pctStyled := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(probPct)

	if selected {
		rowText := fmt.Sprintf("%s %s %-*s %s", prefix, diffStr, titleW, fullLabel, probPct)
		return lipgloss.NewStyle().
			Background(lipgloss.Color("#2C4A7A")).
			Foreground(lipgloss.Color("#E5E9F0")).
			Bold(true).
			Width(maxW).
			Render(rowText)
	}

	labelStyled := lipgloss.NewStyle().Foreground(lipgloss.Color("#E5E9F0")).Render(fmt.Sprintf("%-*s", titleW, fullLabel))
	return fmt.Sprintf("%s %s %s %s", prefix, diffStyled, labelStyled, pctStyled)
}
