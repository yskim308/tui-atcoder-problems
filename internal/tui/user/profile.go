package user

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/young/tui-atcoder-problems/internal/api"
	"github.com/young/tui-atcoder-problems/internal/domain"
)

// renderUserHeroCard renders a prominent profile card with AtCoder's bottom-up filled
// colored rating circle, username, rating, percentile, AC rank, and streaks.
func renderUserHeroCard(
	handle string,
	history []api.RatingEntry,
	acRank *api.RankInfo,
	profile *api.UserProfile,
	stats domain.UserStats,
	width int,
) string {
	rating, isRated := domain.CurrentRating(history)
	tier := domain.TierUnrated
	fillRatio := 0.0
	if isRated {
		tier = domain.TierForDifficulty(rating)
		if rating >= 2800 {
			fillRatio = 1.0
		} else {
			fillRatio = float64(rating%400) / 400.0
		}
	}

	color := tierColor(tier)
	borderColor := color
	if !isRated {
		color = lipgloss.Color("#E5E9F0")
		borderColor = lipgloss.Color("#3E4451")
	}

	circle := renderRatingCircle(fillRatio, color, isRated)

	muted := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E"))
	text := lipgloss.NewStyle().Foreground(lipgloss.Color("#E5E9F0"))

	// Badge pill for tier name
	tierBadge := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#0F172A")).
		Background(color).
		Padding(0, 1).
		Render(strings.ToUpper(tier.Info().Name))

	// Line 1: Large-feeling bold handle + tier pill
	line1 := lipgloss.NewStyle().Bold(true).Foreground(color).Render(handle) + "  " + tierBadge

	// Line 2: Rating & Percentile (exact scraped AtCoder percentile if available, else estimate)
	var line2 string
	if isRated {
		var pctStr string
		if profile != nil && profile.TopPercentRaw != "" {
			pctStr = profile.TopPercentRaw
			if profile.RankText != "" {
				pctStr += " (" + profile.RankText + ")"
			}
		} else {
			topPct := domain.RatingTopPercent(rating)
			if topPct < 0.1 {
				pctStr = fmt.Sprintf("~Top %.2f%%", topPct)
			} else {
				pctStr = fmt.Sprintf("~Top %.1f%%", topPct)
			}
		}
		line2 = muted.Render("Rating ") +
			lipgloss.NewStyle().Bold(true).Foreground(color).Render(fmt.Sprintf("%d", rating)) +
			muted.Render("   ·   Percentile ") +
			lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E5E9F0")).Render(pctStr)
	} else {
		line2 = muted.Render("Rating ") + text.Render("Unrated") + muted.Render("   ·   Percentile —")
	}

	// Line 3: Next tier progress (or Max Tier)
	var line3 string
	if isRated {
		if rating >= 2800 {
			line3 = muted.Render("Highest color tier reached")
		} else {
			nextTier := domain.TierForDifficulty(((rating / 400) + 1) * 400)
			toNext := ((rating/400)+1)*400 - rating
			line3 = muted.Render(fmt.Sprintf("%d pts to ", toNext)) +
				lipgloss.NewStyle().Foreground(tierColor(nextTier)).Bold(true).Render(nextTier.Info().Name)
		}
	} else {
		line3 = muted.Render("Compete in a rated contest to get an AtCoder rating")
	}

	// Line 4: AC count, Global AC Rank, and Streaks
	rankStr := ""
	if acRank != nil && acRank.Rank >= 0 {
		rankStr = fmt.Sprintf(" (#%d)", acRank.Rank+1)
	}
	line4 := muted.Render("Solved ") +
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#4ADE80")).Render(fmt.Sprintf("%d AC", stats.TotalUniqueAC)) +
		muted.Render(rankStr) +
		muted.Render("   ·   Streak ") +
		text.Render(fmt.Sprintf("%dd", stats.CurrentStreak)) +
		muted.Render(fmt.Sprintf(" (max %dd)", stats.LongestStreak))

	info := strings.Join([]string{line1, line2, line3, line4}, "\n")
	body := lipgloss.JoinHorizontal(lipgloss.Center, circle, "   ", info)

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Width(max(42, width-2)).
		Padding(0, 2).
		Render(body)
}

// renderRatingCircle draws an 8x4-character (16x16 subpixel) AtCoder-style rating circle:
// a colored circular outline filled from the bottom up according to fillRatio (0..1).
func renderRatingCircle(fillRatio float64, color lipgloss.Color, isRated bool) string {
	const (
		charCols = 8
		charRows = 4
		pixW     = charCols * 2 // 16
		pixH     = charRows * 4 // 16
	)

	cx := float64(pixW-1) / 2.0
	cy := float64(pixH-1) / 2.0
	rOuter := 7.4
	rOutlineInner := 5.6

	// Bottom-up fill Y threshold inside the circle's interior.
	topY := cy - rOutlineInner
	botY := cy + rOutlineInner
	fillY := botY - fillRatio*(botY-topY)

	ringStyle := lipgloss.NewStyle().Foreground(color)
	if !isRated {
		ringStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E"))
	}

	var lines [charRows]string
	for cr := 0; cr < charRows; cr++ {
		var rowBuf strings.Builder
		for cc := 0; cc < charCols; cc++ {
			var mask rune
			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					px := float64(cc*2 + dx)
					py := float64(cr*4 + dy)
					dist := math.Hypot(px-cx, py-cy)
					if dist > rOuter {
						continue
					}
					// Always draw the circular outline; fill interior from bottom up.
					if dist >= rOutlineInner || (isRated && fillRatio > 0 && py >= fillY) {
						mask |= brailleBit[dy][dx]
					}
				}
			}
			if mask == 0 {
				rowBuf.WriteRune(' ')
				continue
			}
			rowBuf.WriteString(ringStyle.Render(string(rune(0x2800) + mask)))
		}
		lines[cr] = rowBuf.String()
	}

	return strings.Join(lines[:], "\n")
}
