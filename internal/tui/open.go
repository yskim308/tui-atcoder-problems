package tui

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// ActionToastMsg displays a short feedback message in the status bar.
type ActionToastMsg struct {
	Text  string
	IsErr bool
}

// OpenBrowser opens a URL in the user's default browser.
func OpenBrowser(url string) tea.Cmd {
	return func() tea.Msg {
		if url == "" {
			return ActionToastMsg{Text: "No URL to open", IsErr: true}
		}
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("open", url)
		case "windows":
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		default:
			cmd = exec.Command("xdg-open", url)
		}
		if err := cmd.Start(); err != nil {
			return ActionToastMsg{Text: fmt.Sprintf("Failed to open browser: %v", err), IsErr: true}
		}
		return ActionToastMsg{Text: "Opened " + url}
	}
}

// CopyToClipboard copies text to the system clipboard.
func CopyToClipboard(text string) tea.Cmd {
	return func() tea.Msg {
		if text == "" {
			return ActionToastMsg{Text: "Nothing to copy", IsErr: true}
		}
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "darwin":
			cmd = exec.Command("pbcopy")
		default:
			if _, err := exec.LookPath("wl-copy"); err == nil {
				cmd = exec.Command("wl-copy")
			} else {
				cmd = exec.Command("xclip", "-selection", "clipboard")
			}
		}
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err != nil {
			return ActionToastMsg{Text: fmt.Sprintf("Copy failed: %v", err), IsErr: true}
		}
		return ActionToastMsg{Text: "Copied " + text}
	}
}
