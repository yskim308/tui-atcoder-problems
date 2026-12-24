package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/young/tui-atcoder-problems/internal/api"
	"github.com/young/tui-atcoder-problems/internal/cache"
	"github.com/young/tui-atcoder-problems/internal/config"
	"github.com/young/tui-atcoder-problems/internal/domain"
	"github.com/young/tui-atcoder-problems/internal/tui/table"
)

type activeTab int

const (
	tabTable activeTab = iota
	tabUser
)

// Async messages for data loading & syncing.
type resourcesLoadedMsg struct {
	res *api.Resources
	err error
}

type submissionsLoadedMsg struct {
	user string
	subs []api.Submission
	err  error
}

type ratingLoadedMsg struct {
	user    string
	history []api.RatingEntry
	err     error
}

type acRankLoadedMsg struct {
	user string
	rank *api.RankInfo
	err  error
}

type userProfileLoadedMsg struct {
	user    string
	profile *api.UserProfile
	err     error
}

// UserView is the interface satisfied by the User tab sub-model.
type UserView interface {
	SetData(user string, idx *domain.Index, subs []api.Submission, history []api.RatingEntry, acRank *api.RankInfo, profile *api.UserProfile, excludeExperimental bool)
	SetSize(w, h int)
	IsCapturingInput() bool
	Update(msg tea.Msg) (UserView, tea.Cmd)
	View() string
}

// AppModel is the root Bubble Tea model.
type AppModel struct {
	client *api.Client
	store  *cache.Store
	cfg    config.Config

	tab       activeTab
	tableView table.Model
	userView  UserView

	resources   *api.Resources
	submissions []api.Submission
	history     []api.RatingEntry
	acRank      *api.RankInfo
	profile     *api.UserProfile
	index       *domain.Index

	syncingResources   bool
	syncingSubmissions bool
	syncingRating      bool
	spinner            spinner.Model

	userModalOpen bool
	userInput     textinput.Model
	helpOpen      bool

	toast      string
	toastIsErr bool
	forceSync  bool

	width  int
	height int
}

// NewApp constructs the root TUI application model.
func NewApp(client *api.Client, store *cache.Store, cfg config.Config, userView UserView, forceRefresh bool) AppModel {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(ColorAccent)

	ui := textinput.New()
	ui.Placeholder = "AtCoder handle (e.g. chokudai)"
	ui.CharLimit = 40
	ui.Width = 30
	ui.SetValue(cfg.User)

	app := AppModel{
		client:    client,
		store:     store,
		cfg:       cfg,
		tab:       tabTable,
		tableView: table.New(cfg.ShowDifficulty, cfg.HideSolvedContests, cfg.HideADT),
		userView:  userView,
		spinner:   sp,
		userInput: ui,
		forceSync: forceRefresh,
	}

	// Preload cached data synchronously so frame 1 renders immediately.
	if res, stale, err := store.LoadResources(); err == nil && res != nil {
		app.resources = res
		if stale || forceRefresh {
			app.syncingResources = true
		}
	} else {
		app.syncingResources = true
	}

	if strings.TrimSpace(cfg.User) != "" {
		if subs, err := store.LoadSubmissions(cfg.User); err == nil {
			app.submissions = subs
		}
		if hist, _, err := store.LoadRatingHistory(cfg.User); err == nil {
			app.history = hist
		}
		if rank, _, err := store.LoadACRank(cfg.User); err == nil {
			app.acRank = rank
		}
		if prof, _, err := store.LoadUserProfile(cfg.User); err == nil {
			app.profile = prof
		}
		app.syncingSubmissions = true
		app.syncingRating = true
	}

	app.rebuildDerivedData()
	return app
}

// Init kicks off background sync commands and the spinner.
func (m AppModel) Init() tea.Cmd {
	var cmds []tea.Cmd
	cmds = append(cmds, m.spinner.Tick)

	if m.syncingResources {
		cmds = append(cmds, m.syncResourcesCmd(m.forceSync))
	}
	if strings.TrimSpace(m.cfg.User) != "" {
		cmds = append(cmds, m.syncSubmissionsCmd(m.cfg.User))
		cmds = append(cmds, m.syncRatingCmd(m.cfg.User))
		cmds = append(cmds, m.syncACRankCmd(m.cfg.User))
		cmds = append(cmds, m.syncUserProfileCmd(m.cfg.User))
	}

	return tea.Batch(cmds...)
}

func (m AppModel) syncResourcesCmd(force bool) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		res, err := m.store.SyncResources(ctx, m.client, force)
		return resourcesLoadedMsg{res: res, err: err}
	}
}

func (m AppModel) syncSubmissionsCmd(user string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		subs, err := m.store.SyncSubmissions(ctx, m.client, user, nil)
		return submissionsLoadedMsg{user: user, subs: subs, err: err}
	}
}

func (m AppModel) syncRatingCmd(user string) tea.Cmd {
	return func() tea.Msg {
		cached, stale, _ := m.store.LoadRatingHistory(user)
		if !stale && cached != nil {
			return ratingLoadedMsg{user: user, history: cached}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		hist, err := m.store.SyncRatingHistory(ctx, m.client, user)
		if err != nil && cached != nil {
			return ratingLoadedMsg{user: user, history: cached}
		}
		return ratingLoadedMsg{user: user, history: hist, err: err}
	}
}

func (m AppModel) syncACRankCmd(user string) tea.Cmd {
	return func() tea.Msg {
		cached, stale, _ := m.store.LoadACRank(user)
		if !stale && cached != nil {
			return acRankLoadedMsg{user: user, rank: cached}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		rank, err := m.store.SyncACRank(ctx, m.client, user)
		if err != nil && cached != nil {
			return acRankLoadedMsg{user: user, rank: cached}
		}
		return acRankLoadedMsg{user: user, rank: rank, err: err}
	}
}

func (m AppModel) syncUserProfileCmd(user string) tea.Cmd {
	return func() tea.Msg {
		cached, stale, _ := m.store.LoadUserProfile(user)
		if !stale && cached != nil {
			return userProfileLoadedMsg{user: user, profile: cached}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		prof, err := m.store.SyncUserProfile(ctx, m.client, user)
		if err != nil && cached != nil {
			return userProfileLoadedMsg{user: user, profile: cached}
		}
		return userProfileLoadedMsg{user: user, profile: prof, err: err}
	}
}

func (m *AppModel) rebuildDerivedData() {
	if m.resources == nil {
		return
	}
	m.index = domain.BuildIndex(m.resources, m.submissions)
	m.tableView.SetIndex(m.index)
	if m.userView != nil {
		m.userView.SetData(m.cfg.User, m.index, m.submissions, m.history, m.acRank, m.profile, m.cfg.ExcludeExperimental)
	}
}

func (m *AppModel) resizeChildren() {
	// Top bar (1 line) + bottom status bar (1 line)
	bodyH := max(5, m.height-2)
	m.tableView.SetSize(m.width, bodyH)
	if m.userView != nil {
		m.userView.SetSize(m.width, bodyH)
	}
}

// Update processes all Bubble Tea messages.
func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeChildren()
		// Populate cached data on first render if not yet built.
		if m.resources == nil {
			if res, _, err := m.store.LoadResources(); err == nil && res != nil {
				m.resources = res
				if m.cfg.User != "" {
					if subs, err := m.store.LoadSubmissions(m.cfg.User); err == nil {
						m.submissions = subs
					}
					if hist, _, err := m.store.LoadRatingHistory(m.cfg.User); err == nil {
						m.history = hist
					}
				}
				m.rebuildDerivedData()
			}
		}
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case resourcesLoadedMsg:
		m.syncingResources = false
		if msg.err != nil {
			m.toast = fmt.Sprintf("Resource sync failed: %v", msg.err)
			m.toastIsErr = true
			return m, nil
		}
		m.resources = msg.res
		m.rebuildDerivedData()
		return m, nil

	case submissionsLoadedMsg:
		if !strings.EqualFold(msg.user, m.cfg.User) {
			return m, nil
		}
		m.syncingSubmissions = false
		if msg.err != nil {
			m.toast = fmt.Sprintf("Submission sync error: %v", msg.err)
			m.toastIsErr = true
		} else {
			m.toast = fmt.Sprintf("Synced %d submissions for %s", len(msg.subs), msg.user)
			m.toastIsErr = false
		}
		if msg.subs != nil {
			m.submissions = msg.subs
			m.rebuildDerivedData()
		}
		return m, nil

	case ratingLoadedMsg:
		if !strings.EqualFold(msg.user, m.cfg.User) {
			return m, nil
		}
		m.syncingRating = false
		if msg.err == nil && msg.history != nil {
			m.history = msg.history
			m.rebuildDerivedData()
		}
		return m, nil

	case acRankLoadedMsg:
		if !strings.EqualFold(msg.user, m.cfg.User) {
			return m, nil
		}
		if msg.err == nil && msg.rank != nil {
			m.acRank = msg.rank
			m.rebuildDerivedData()
		}
		return m, nil

	case userProfileLoadedMsg:
		if !strings.EqualFold(msg.user, m.cfg.User) {
			return m, nil
		}
		if msg.err == nil && msg.profile != nil {
			m.profile = msg.profile
			m.rebuildDerivedData()
		}
		return m, nil

	case ActionToastMsg:
		m.toast = msg.Text
		m.toastIsErr = msg.IsErr
		return m, nil

	case table.OpenURLMsg:
		return m, OpenBrowser(msg.URL)

	case table.CopyURLMsg:
		return m, CopyToClipboard(msg.URL)

	case tea.KeyMsg:
		// Global quit
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		// User switcher modal captures all input when open.
		if m.userModalOpen {
			switch msg.String() {
			case "esc":
				m.userModalOpen = false
				m.userInput.Blur()
				return m, nil
			case "enter":
				newUser := strings.TrimSpace(m.userInput.Value())
				m.userModalOpen = false
				m.userInput.Blur()
				if newUser != m.cfg.User {
					m.cfg.User = newUser
					_ = config.Save(m.cfg)
					m.submissions = nil
					m.history = nil
					m.acRank = nil
					m.profile = nil
					if newUser != "" {
						if cached, err := m.store.LoadSubmissions(newUser); err == nil {
							m.submissions = cached
						}
						if hist, _, err := m.store.LoadRatingHistory(newUser); err == nil {
							m.history = hist
						}
						if rank, _, err := m.store.LoadACRank(newUser); err == nil {
							m.acRank = rank
						}
						if prof, _, err := m.store.LoadUserProfile(newUser); err == nil {
							m.profile = prof
						}
					}
					m.rebuildDerivedData()
					if newUser != "" {
						m.syncingSubmissions = true
						m.syncingRating = true
						m.toast = "Syncing user " + newUser + "..."
						m.toastIsErr = false
						return m, tea.Batch(
							m.syncSubmissionsCmd(newUser),
							m.syncRatingCmd(newUser),
							m.syncACRankCmd(newUser),
							m.syncUserProfileCmd(newUser),
						)
					}
				}
				return m, nil
			default:
				var cmd tea.Cmd
				m.userInput, cmd = m.userInput.Update(msg)
				return m, cmd
			}
		}

		// Help modal toggle
		if m.helpOpen {
			if msg.String() == "?" || msg.String() == "esc" || msg.String() == "q" {
				m.helpOpen = false
			}
			return m, nil
		}

		// Don't intercept global shortcuts while a tab's filter/search input is active.
		if m.tab == tabTable && m.tableView.IsCapturingInput() {
			var cmd tea.Cmd
			m.tableView, cmd = m.tableView.Update(msg)
			return m, cmd
		}
		if m.tab == tabUser && m.userView != nil && m.userView.IsCapturingInput() {
			var cmd tea.Cmd
			m.userView, cmd = m.userView.Update(msg)
			return m, cmd
		}

		switch msg.String() {
		case "q":
			m.cfg.ShowDifficulty = m.tableView.ShowDifficulty()
			m.cfg.HideSolvedContests = m.tableView.HideSolvedContests()
			m.cfg.HideADT = m.tableView.HideADT()
			_ = config.Save(m.cfg)
			return m, tea.Quit
		case "tab", "shift+tab":
			if m.tab == tabTable {
				m.tab = tabUser
			} else {
				m.tab = tabTable
			}
			return m, nil
		case "u":
			m.userModalOpen = true
			m.userInput.SetValue(m.cfg.User)
			m.userInput.Focus()
			m.userInput.CursorEnd()
			return m, textinput.Blink
		case "r":
			if m.cfg.User == "" {
				m.toast = "Press 'u' to set an AtCoder handle first"
				m.toastIsErr = true
				return m, nil
			}
			m.syncingSubmissions = true
			m.toast = "Refreshing submissions for " + m.cfg.User + "..."
			m.toastIsErr = false
			return m, m.syncSubmissionsCmd(m.cfg.User)
		case "R":
			m.syncingResources = true
			m.toast = "Refreshing AtCoder static resources..."
			m.toastIsErr = false
			return m, m.syncResourcesCmd(true)
		case "?":
			m.helpOpen = true
			return m, nil
		}
	}

	// Route to active tab.
	if m.tab == tabTable {
		var cmd tea.Cmd
		m.tableView, cmd = m.tableView.Update(msg)
		return m, cmd
	}
	if m.userView != nil {
		var cmd tea.Cmd
		m.userView, cmd = m.userView.Update(msg)
		return m, cmd
	}
	return m, nil
}

// View renders the entire application.
func (m AppModel) View() string {
	if m.width <= 0 || m.height <= 0 {
		return "Initializing..."
	}

	var b strings.Builder
	b.WriteString(m.renderTopBar())
	b.WriteString("\n")

	if m.userModalOpen {
		b.WriteString(m.renderUserModal())
		b.WriteString("\n")
		b.WriteString(m.renderStatusBar())
		return b.String()
	}

	if m.helpOpen {
		b.WriteString(m.renderHelpModal())
		b.WriteString("\n")
		b.WriteString(m.renderStatusBar())
		return b.String()
	}

	if m.tab == tabTable {
		b.WriteString(m.tableView.View())
	} else if m.userView != nil {
		b.WriteString(m.userView.View())
	} else {
		b.WriteString("User tab not initialized.")
	}

	b.WriteString("\n")
	b.WriteString(m.renderStatusBar())
	return b.String()
}

func (m AppModel) renderTopBar() string {
	t1 := StyleInactiveTab.Render("Table of Contests")
	t2 := StyleInactiveTab.Render("User")
	if m.tab == tabTable {
		t1 = StyleActiveTab.Render("Table of Contests")
	} else {
		t2 = StyleActiveTab.Render("User")
	}

	userBadge := lipgloss.NewStyle().Foreground(ColorMuted).Render("user: (none - press u)")
	if m.cfg.User != "" {
		acInfo := ""
		if m.index != nil {
			acInfo = fmt.Sprintf(" · %d AC", m.index.TotalUniqueAC)
		}
		userBadge = lipgloss.NewStyle().Foreground(ColorACFg).Bold(true).Render("@"+m.cfg.User) +
			lipgloss.NewStyle().Foreground(ColorText).Render(acInfo)
	}

	left := lipgloss.JoinHorizontal(lipgloss.Center, t1, " ", t2)
	right := userBadge
	hint := lipgloss.NewStyle().Foreground(ColorMuted).Render("  [Tab: switch · u: user · ?: help · q: quit]")
	if lipgloss.Width(left)+lipgloss.Width(right)+lipgloss.Width(hint)+3 <= m.width {
		right += hint
	}

	gap := max(1, m.width-lipgloss.Width(left)-lipgloss.Width(right)-2)
	return StyleHeaderBar.Width(m.width).Render(left + strings.Repeat(" ", gap) + right)
}

func (m AppModel) renderStatusBar() string {
	var parts []string
	if m.syncingResources || m.syncingSubmissions || m.syncingRating {
		parts = append(parts, m.spinner.View()+" Syncing...")
	}
	if m.toast != "" {
		style := lipgloss.NewStyle().Foreground(ColorText)
		if m.toastIsErr {
			style = lipgloss.NewStyle().Foreground(ColorError)
		}
		parts = append(parts, style.Render(m.toast))
	}
	if len(parts) == 0 {
		parts = append(parts, "Ready · r: sync submissions · R: refresh resources")
	}
	line := strings.Join(parts, "  |  ")
	if maxW := m.width - 2; maxW > 0 {
		runes := []rune(line)
		if len(runes) > maxW {
			line = string(runes[:maxW-1]) + "…"
		}
	}
	return StyleStatusBar.Width(m.width).Render(line)
}

func (m AppModel) renderUserModal() string {
	content := strings.Join([]string{
		lipgloss.NewStyle().Bold(true).Foreground(ColorAccent).Render("Switch AtCoder User"),
		"",
		m.userInput.View(),
		"",
		lipgloss.NewStyle().Foreground(ColorMuted).Render("Enter: confirm · Esc: cancel"),
	}, "\n")
	modal := StyleModal.Render(content)
	return lipgloss.Place(m.width, max(5, m.height-3), lipgloss.Center, lipgloss.Center, modal)
}

func (m AppModel) renderHelpModal() string {
	lines := []string{
		lipgloss.NewStyle().Bold(true).Foreground(ColorAccent).Render("Keyboard Shortcuts"),
		"",
		"Global:",
		"  Tab / Shift+Tab   Switch between Table of Contests and User tab",
		"  u                 Set / switch AtCoder handle",
		"  r / R             Sync user submissions / force refresh resources",
		"  ?                 Toggle this help",
		"  q / Ctrl+C        Quit",
		"",
		"Table of Contests:",
		"  h / j / k / l     Move selection across contests & problems",
		"  1-5 or [ / ]      Switch category (ABC, ARC, AGC, AHC, Others)",
		"  /                 Filter contests/problems (supports abc,arc and -adt)",
		"  a / d / f         Toggle hide-ADT / difficulty colors / hide all-AC contests",
		"  Enter / o         Open problem on atcoder.jp in browser",
		"  y                 Copy problem URL to clipboard",
		"",
		"User Tab:",
		"  1 / 2 / 3         Jump to Recommendations / Progress Charts / Difficulty Pies",
		"  j / k / PgDn/PgUp Scroll or move through recommendations",
		"  Enter / o         Open selected recommended problem",
		"  c                 Cycle contest filter (No ADT / ABC / ARC / AGC / ABC+ARC / All)",
		"  /                 Custom filter expression (e.g. abc,arc -adt)",
		"  n                 Cycle recommendation count (10 / 50 / 100)",
		"  x                 Toggle experimental problems in recommendations",
		"",
		lipgloss.NewStyle().Foreground(ColorMuted).Render("Press Esc or ? to close"),
	}
	modal := StyleModal.Render(strings.Join(lines, "\n"))
	return lipgloss.Place(m.width, max(5, m.height-3), lipgloss.Center, lipgloss.Center, modal)
}
