package tui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/young/tui-atcoder-problems/internal/domain"
)

// Theme colors tuned for high readability on dark and light terminals.
var (
	ColorBgSubtle   = lipgloss.Color("#1E222A")
	ColorBorder     = lipgloss.Color("#3E4451")
	ColorAccent     = lipgloss.Color("#61AFEF")
	ColorText       = lipgloss.Color("#E5E9F0")
	ColorMuted      = lipgloss.Color("#7F848E")
	ColorACBg       = lipgloss.Color("#193D28")
	ColorACFg       = lipgloss.Color("#4ADE80")
	ColorAttemptBg  = lipgloss.Color("#3D3214")
	ColorAttemptFg  = lipgloss.Color("#FBBF24")
	ColorSelectedBg = lipgloss.Color("#2C4A7A")
	ColorError      = lipgloss.Color("#F87171")
)

// TierColor returns a terminal-readable Lip Gloss color for an AtCoder difficulty tier.
func TierColor(t domain.Tier) lipgloss.Color {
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
		return ColorMuted
	}
}

var (
	StyleHeaderBar = lipgloss.NewStyle().
			Background(ColorBgSubtle).
			Foreground(ColorText).
			Padding(0, 1)

	StyleActiveTab = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#0F172A")).
			Background(ColorAccent).
			Padding(0, 2)

	StyleInactiveTab = lipgloss.NewStyle().
				Foreground(ColorMuted).
				Padding(0, 2)

	StyleStatusBar = lipgloss.NewStyle().
			Background(ColorBgSubtle).
			Foreground(ColorMuted).
			Padding(0, 1)

	StyleSectionTitle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorAccent).
				MarginBottom(0)

	StyleBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorBorder).
			Padding(0, 1)

	StyleModal = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorAccent).
			Background(ColorBgSubtle).
			Padding(1, 2)
)
