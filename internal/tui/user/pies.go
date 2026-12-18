package user

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/young/tui-atcoder-problems/internal/domain"
)

// Braille dot bit positions for a 2x4 subpixel cell:
// col 0: 0x01, 0x02, 0x04, 0x40
// col 1: 0x08, 0x10, 0x20, 0x80
var brailleBit = [4][2]rune{
	{0x01, 0x08},
	{0x02, 0x10},
	{0x04, 0x20},
	{0x40, 0x80},
}

func renderDifficultyPiesSection(pies []domain.DifficultyPie, width int) string {
	var b strings.Builder

	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#61AFEF")).Render("3. Difficulty Pies")
	sub := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render("  Solved / Total per AtCoder difficulty tier")
	b.WriteString(title + sub + "\n")

	if len(pies) == 0 {
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render("  No difficulty data loaded yet."))
		return b.String()
	}

	cols := 4
	if width < 92 {
		cols = 2
	}
	cardW := max(20, (width-2)/cols-1)

	var rows []string
	for start := 0; start < len(pies); start += cols {
		end := min(len(pies), start+cols)
		cards := make([]string, 0, end-start)
		for i := start; i < end; i++ {
			cards = append(cards, renderPieCard(pies[i], cardW))
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cards...))
	}

	b.WriteString(strings.Join(rows, "\n"))
	return b.String()
}

func renderPieCard(pie domain.DifficultyPie, cardW int) string {
	color := tierColor(pie.Tier)
	donut := renderBrailleDonut(pie.Percent/100.0, color)

	nameStyled := lipgloss.NewStyle().Bold(true).Foreground(color).Render(pie.Info.Name)
	rangeStyled := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E")).Render(pie.Info.Short)
	pctStyled := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E5E9F0")).Render(fmt.Sprintf("%5.1f%%", pie.Percent))
	countStyled := lipgloss.NewStyle().Foreground(lipgloss.Color("#ABB2BF")).Render(fmt.Sprintf("%d/%d", pie.Solved, pie.Total))

	infoLines := strings.Join([]string{
		nameStyled,
		rangeStyled,
		pctStyled,
		countStyled,
	}, "\n")

	body := lipgloss.JoinHorizontal(lipgloss.Center, donut, "  ", infoLines)
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#3E4451")).
		Width(cardW - 2).
		Padding(0, 1).
		MarginRight(1).
		Render(body)
}

// renderBrailleDonut draws a crisp 8x4-character (16x16 subpixel) circular donut gauge.
// ratio is in [0.0, 1.0], filled clockwise from 12 o'clock.
func renderBrailleDonut(ratio float64, fillColor lipgloss.Color) string {
	const (
		charCols = 8
		charRows = 4
		pixW     = charCols * 2 // 16
		pixH     = charRows * 4 // 16
	)

	cx := float64(pixW-1) / 2.0
	cy := float64(pixH-1) / 2.0
	rOuter := 7.4
	rInner := 4.1

	fillStyle := lipgloss.NewStyle().Foreground(fillColor)
	emptyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#3E4451"))

	var lines [charRows]string
	for cr := 0; cr < charRows; cr++ {
		var rowBuf strings.Builder
		for cc := 0; cc < charCols; cc++ {
			var mask rune
			filledDots := 0
			totalDots := 0

			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					px := float64(cc*2 + dx)
					py := float64(cr*4 + dy)
					vx := px - cx
					vy := py - cy
					dist := math.Hypot(vx, vy)
					if dist < rInner || dist > rOuter {
						continue
					}
					mask |= brailleBit[dy][dx]
					totalDots++

					// Angle clockwise from 12 o'clock (0 .. 2*Pi)
					angle := math.Atan2(vx, -vy)
					if angle < 0 {
						angle += 2 * math.Pi
					}
					if ratio > 0 && angle/(2*math.Pi) <= ratio {
						filledDots++
					}
				}
			}

			if mask == 0 {
				rowBuf.WriteRune(' ')
				continue
			}
			ch := string(rune(0x2800) + mask)
			if filledDots > 0 && (filledDots*2 >= totalDots || ratio >= 0.999) {
				rowBuf.WriteString(fillStyle.Render(ch))
			} else if filledDots > 0 && ratio > 0 && ratio < 0.08 {
				// Ensure very small non-zero percentages still show at least a sliver.
				rowBuf.WriteString(fillStyle.Render(ch))
			} else {
				rowBuf.WriteString(emptyStyle.Render(ch))
			}
		}
		lines[cr] = rowBuf.String()
	}

	return strings.Join(lines[:], "\n")
}
