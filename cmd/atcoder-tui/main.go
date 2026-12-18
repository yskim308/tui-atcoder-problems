package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/young/tui-atcoder-problems/internal/api"
	"github.com/young/tui-atcoder-problems/internal/cache"
	"github.com/young/tui-atcoder-problems/internal/config"
	"github.com/young/tui-atcoder-problems/internal/tui"
	"github.com/young/tui-atcoder-problems/internal/tui/user"
)

func main() {
	userFlag := flag.String("user", "", "AtCoder handle to load")
	refreshFlag := flag.Bool("refresh", false, "Force refresh static resources from kenkoooo")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not load config: %v\n", err)
	}
	if *userFlag != "" {
		cfg.User = *userFlag
	}

	store, err := cache.NewDefaultStore()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: could not initialize cache: %v\n", err)
		os.Exit(1)
	}

	client := api.NewClient()
	app := tui.NewApp(client, store, cfg, user.New(), *refreshFlag)

	p := tea.NewProgram(app, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error running TUI: %v\n", err)
		os.Exit(1)
	}
}
