package user

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/young/tui-atcoder-problems/internal/domain"
)

func renderFilterModal(filter domain.ContestFilter, cursor int, width, height int) string {
	groups := domain.AllContestGroups()
	muted := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E"))
	incStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#4ADE80"))
	excStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	neuStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#7F848E"))
	textStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#E5E9F0"))

	var lines []string
	lines = append(lines, lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#61AFEF")).Render("Filter Problems by Contest"))
	lines = append(lines, muted.Render("Select what to Include [+] or Exclude [-]"))
	lines = append(lines, "")

	for i, g := range groups {
		st := filter.State(g)
		var box, stateTag string
		switch st {
		case domain.FilterInclude:
			box = incStyle.Render("[+]")
			stateTag = incStyle.Render("Include")
		case domain.FilterExclude:
			box = excStyle.Render("[-]")
			stateTag = excStyle.Render("Exclude")
		default:
			box = neuStyle.Render("[ ]")
			stateTag = muted.Render("       ")
		}

		prefix := "  "
		name := textStyle.Bold(true).Render(fmt.Sprintf("%-6s", g.Label()))
		desc := muted.Render(g.Description())
		if i == cursor {
			prefix = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#61AFEF")).Render("▸ ")
			row := fmt.Sprintf("%s%s  %s  %-34s  %s", prefix, box, name, desc, stateTag)
			lines = append(lines, lipgloss.NewStyle().Background(lipgloss.Color("#2C4A7A")).Render(row))
		} else {
			lines = append(lines, fmt.Sprintf("%s%s  %s  %-34s  %s", prefix, box, name, desc, stateTag))
		}
	}

	lines = append(lines, "")
	lines = append(lines, muted.Render("Active: ")+lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E5E9F0")).Render(filter.Summary()))
	lines = append(lines, "")
	lines = append(lines, muted.Render("Space: cycle  ·  i: include  ·  e: exclude  ·  0: reset  ·  Enter/Esc: done"))

	modal := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#61AFEF")).
		Background(lipgloss.Color("#1E222A")).
		Padding(1, 2).
		Render(strings.Join(lines, "\n"))

	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
}
