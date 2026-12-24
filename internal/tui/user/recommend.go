package user

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/young/tui-atcoder-problems/internal/domain"
)

const recVisibleRows = 10

func renderRecommendationsSection(
	rec domain.Recommendations,
	bucketIdx int,
	itemIdx int,
	scrollOffsets [3]int,
	focused bool,
	filter domain.RecFilter,
	filtering bool,
	filterInputView string,
	limit int,
	width int,
) string {
	var b strings.Builder

	expLabel := "exp: off"
	if !filter.ExcludeExperimental {
		expLabel = "exp: on"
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

	presetPill := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#0F172A")).
		Background(lipgloss.Color("#4ADE80")).
		Padding(0, 1).
		Render(filter.Preset.Label())

	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#61AFEF")).Render("1. Recommendations")
	muted := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E"))
	meta := muted.Render("  contest: ") + presetPill +
		muted.Render(" · show: ") + strings.Join(limitPills, " ") +
		muted.Render(" · "+expLabel)

	if filtering {
		meta += muted.Render("  / ") + filterInputView
	} else if filter.Query != "" {
		meta += "  " + lipgloss.NewStyle().Foreground(lipgloss.Color("#E6D200")).Render(fmt.Sprintf("filter:%q", filter.Query))
	} else {
		meta += muted.Render("  [c: contest · /: filter · n: 10/50/100 · x: exp · Enter/o: open]")
	}
	b.WriteString(title + meta + "\n")

	buckets := []struct {
		name  string
		desc  string
		color lipgloss.Color
		items []domain.RecommendedProblem
	}{
		{"Easy", "~80%", lipgloss.Color("#4ADE80"), rec.Easy},
		{"Moderate", "~50%", lipgloss.Color("#FBBF24"), rec.Moderate},
		{"Difficult", "~20%", lipgloss.Color("#F87171"), rec.Difficult},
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

		offset := scrollOffsets[bi]
		total := len(bk.items)
		if offset > max(0, total-recVisibleRows) {
			offset = max(0, total-recVisibleRows)
		}
		end := min(total, offset+recVisibleRows)

		// Bucket header with scroll range & indicators.
		headerLeft := lipgloss.NewStyle().Bold(true).Foreground(bk.color).Render(bk.name) +
			lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(" ("+bk.desc+")")

		var headerRight string
		if total > 0 {
			upMark := " "
			downMark := " "
			if offset > 0 {
				upMark = "▲"
			}
			if end < total {
				downMark = "▼"
			}
			headerRight = lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(
				fmt.Sprintf("%d-%d/%d %s%s", offset+1, end, total, upMark, downMark),
			)
		}

		innerW := colWidth - 4
		gap := max(1, innerW-lipgloss.Width(headerLeft)-lipgloss.Width(headerRight))

		var cb strings.Builder
		cb.WriteString(headerLeft + strings.Repeat(" ", gap) + headerRight + "\n")

		if total == 0 {
			cb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render("  No matching unsolved problems"))
			for pad := 1; pad < recVisibleRows; pad++ {
				cb.WriteString("\n")
			}
		} else {
			for ii := offset; ii < end; ii++ {
				selected := isBucketFocused && ii == itemIdx
				cb.WriteString(renderRecRow(ii+1, bk.items[ii], selected, innerW))
				if ii < end-1 {
					cb.WriteString("\n")
				}
			}
			// Keep box height consistent across all 3 columns.
			for pad := end - offset; pad < recVisibleRows; pad++ {
				cb.WriteString("\n")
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

func renderRecRow(rank int, item domain.RecommendedProblem, selected bool, maxW int) string {
	p := item.Problem
	diffStr := "   ?"
	if p.Difficulty != nil {
		diffStr = fmt.Sprintf("%4d", *p.Difficulty)
	}
	probPct := fmt.Sprintf("%2.0f%%", item.SolveProb*100)

	diffColor := tierColor(p.Tier)
	prefix := fmt.Sprintf("%3d", rank)
	if selected {
		prefix = "▸  "
	}

	// Layout: "  1 1234 abc340_c Title... 52%"
	fixedW := 3 + 1 + 4 + 1 + 1 + 3
	titleW := max(8, maxW-fixedW)
	label := p.Title
	if label == "" {
		label = p.ID
	}
	fullLabel := fmt.Sprintf("%s %s", p.ContestID, label)
	fullLabel = truncateStr(fullLabel, titleW)

	if selected {
		rowText := fmt.Sprintf("%s %s %-*s %s", prefix, diffStr, titleW, fullLabel, probPct)
		return lipgloss.NewStyle().
			Background(lipgloss.Color("#2C4A7A")).
			Foreground(lipgloss.Color("#E5E9F0")).
			Bold(true).
			Width(maxW).
			Render(rowText)
	}

	rankStyled := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(prefix)
	diffStyled := lipgloss.NewStyle().Foreground(diffColor).Bold(true).Render(diffStr)
	labelStyled := lipgloss.NewStyle().Foreground(lipgloss.Color("#E5E9F0")).Render(fmt.Sprintf("%-*s", titleW, fullLabel))
	pctStyled := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(probPct)
	return fmt.Sprintf("%s %s %s %s", rankStyled, diffStyled, labelStyled, pctStyled)
}
