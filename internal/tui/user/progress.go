package user

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/young/tui-atcoder-problems/internal/domain"
)

var heatmapPalette = []lipgloss.Color{
	lipgloss.Color("#2C313C"), // 0 AC
	lipgloss.Color("#1B4D3E"), // 1 AC
	lipgloss.Color("#2D7A56"), // 2-3 AC
	lipgloss.Color("#3EB475"), // 4-6 AC
	lipgloss.Color("#4ADE80"), // 7+ AC
}

var barBlocks = []rune{' ', '▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

func renderProgressSection(stats domain.UserStats, now time.Time, width int) string {
	var b strings.Builder

	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#61AFEF")).Render("2. Progress Charts")
	summary := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(
		fmt.Sprintf("  Total AC: %d · Current Streak: %dd · Longest Streak: %dd",
			stats.TotalUniqueAC, stats.CurrentStreak, stats.LongestStreak),
	)
	b.WriteString(title + summary + "\n")

	if width >= 96 {
		// Side-by-side: Daily AC Heatmap (left) + Cumulative AC Progress (right).
		// Give heatmap ~58% width (capped at 52 weeks = 114 cols) so cumulative chart gets generous space.
		leftBoxW := min(114, (width-3)*58/100)
		rightBoxW := width - leftBoxW - 3
		if rightBoxW < 34 {
			rightBoxW = 34
			leftBoxW = max(38, width-rightBoxW-3)
		}

		heatmap := renderHeatmap(stats.DailyAC, now, leftBoxW-4)
		climbing := renderCumulativeChart(stats.CumulativeSeries, rightBoxW-4)

		leftBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#3E4451")).
			Width(leftBoxW - 2).
			Padding(0, 1).
			Render(heatmap)

		rightBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#3E4451")).
			Width(rightBoxW - 2).
			Padding(0, 1).
			Render(climbing)

		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, leftBox, " ", rightBox))
		return b.String()
	}

	innerW := max(40, width-4)
	heatmap := renderHeatmap(stats.DailyAC, now, innerW)
	climbing := renderCumulativeChart(stats.CumulativeSeries, innerW)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#3E4451")).
		Width(max(42, width-2)).
		Padding(0, 1).
		Render(heatmap + "\n\n" + climbing)

	b.WriteString(box)
	return b.String()
}

func renderHeatmap(dailyAC map[string]int, now time.Time, maxW int) string {
	// Each week takes 2 columns ("■ "), plus 4 chars for weekday label ("Mon ").
	weeks := (maxW - 6) / 2
	if weeks > 52 {
		weeks = 52
	}
	if weeks < 12 {
		weeks = 12
	}

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	// Align end of grid to Saturday of current week; start (weeks-1) weeks before Sunday of current week.
	sundayThisWeek := today.AddDate(0, 0, -int(today.Weekday()))
	startDate := sundayThisWeek.AddDate(0, 0, -(weeks-1)*7)

	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E5E9F0")).Render("Daily AC Heatmap"))
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(fmt.Sprintf(" (last %d weeks)", weeks)))
	b.WriteString("\n")

	// Month header row
	monthLine := make([]rune, 4+weeks*2)
	for i := range monthLine {
		monthLine[i] = ' '
	}
	lastMonth := time.Month(0)
	for w := 0; w < weeks; w++ {
		d := startDate.AddDate(0, 0, w*7)
		if d.Month() != lastMonth {
			lastMonth = d.Month()
			abbr := []rune(d.Format("Jan"))
			pos := 4 + w*2
			for k, r := range abbr {
				if pos+k < len(monthLine) {
					monthLine[pos+k] = r
				}
			}
		}
	}
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(string(monthLine)))
	b.WriteString("\n")

	dayLabels := [7]string{"   ", "Mon", "   ", "Wed", "   ", "Fri", "   "}
	for dow := 0; dow < 7; dow++ {
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(dayLabels[dow] + " "))
		for w := 0; w < weeks; w++ {
			d := startDate.AddDate(0, 0, w*7+dow)
			if d.After(today) {
				b.WriteString("  ")
				continue
			}
			cnt := dailyAC[d.Format("2006-01-02")]
			lvl := heatmapLevel(cnt)
			b.WriteString(lipgloss.NewStyle().Foreground(heatmapPalette[lvl]).Render("■ "))
		}
		b.WriteString("\n")
	}

	// Legend
	var leg strings.Builder
	leg.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render("    Less "))
	for _, c := range heatmapPalette {
		leg.WriteString(lipgloss.NewStyle().Foreground(c).Render("■ "))
	}
	leg.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render("More"))
	b.WriteString(leg.String())

	return b.String()
}

func heatmapLevel(count int) int {
	switch {
	case count <= 0:
		return 0
	case count == 1:
		return 1
	case count <= 3:
		return 2
	case count <= 6:
		return 3
	default:
		return 4
	}
}

func renderCumulativeChart(series []domain.CumulativePoint, maxW int) string {
	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E5E9F0")).Render("Cumulative AC Progress"))
	b.WriteString("\n")

	if len(series) == 0 {
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render("  No AC submissions yet."))
		b.WriteString(strings.Repeat("\n", 8))
		return b.String()
	}

	const chartH = 7
	yLabelW := 7 // e.g. " 1234 │"
	plotW := max(16, min(80, maxW-yLabelW-2))

	maxAC := series[len(series)-1].TotalAC
	if maxAC <= 0 {
		maxAC = 1
	}

	// Bucket cumulative series across plotW columns by time span.
	startTime := series[0].Date
	endTime := series[len(series)-1].Date
	span := endTime.Sub(startTime)

	cols := make([]int, plotW)
	si := 0
	lastVal := 0
	for c := 0; c < plotW; c++ {
		var target time.Time
		if span <= 0 || plotW == 1 {
			target = endTime
		} else {
			frac := float64(c) / float64(plotW-1)
			target = startTime.Add(time.Duration(frac * float64(span)))
		}
		for si < len(series) && !series[si].Date.After(target) {
			lastVal = series[si].TotalAC
			si++
		}
		cols[c] = lastVal
	}

	axisStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E"))
	barStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#61AFEF"))

	for row := chartH - 1; row >= 0; row-- {
		// Y-axis tick label on top, middle, and bottom rows.
		var yLabel string
		switch row {
		case chartH - 1:
			yLabel = fmt.Sprintf("%5d │", maxAC)
		case chartH / 2:
			yLabel = fmt.Sprintf("%5d │", maxAC/2)
		case 0:
			yLabel = fmt.Sprintf("%5d │", 0)
		default:
			yLabel = "      │"
		}
		b.WriteString(axisStyle.Render(yLabel))

		var line strings.Builder
		for c := 0; c < plotW; c++ {
			// Height in sub-blocks (chartH * 8 total resolution).
			filledUnits := float64(cols[c]) / float64(maxAC) * float64(chartH*8)
			rowBase := float64(row * 8)
			rem := filledUnits - rowBase
			switch {
			case rem >= 8:
				line.WriteRune('█')
			case rem <= 0:
				line.WriteRune(' ')
			default:
				idx := int(rem)
				if idx < 1 {
					idx = 1
				}
				if idx > 8 {
					idx = 8
				}
				line.WriteRune(barBlocks[idx])
			}
		}
		b.WriteString(barStyle.Render(line.String()))
		b.WriteString("\n")
	}

	// X-axis baseline & start/end date labels.
	b.WriteString(axisStyle.Render("      └" + strings.Repeat("─", plotW)))
	b.WriteString("\n")
	startStr := startTime.Format("2006-01-02")
	endStr := endTime.Format("2006-01-02")
	gap := max(1, plotW-len(startStr)-len(endStr))
	b.WriteString(axisStyle.Render("       " + startStr + strings.Repeat(" ", gap) + endStr))

	return b.String()
}
