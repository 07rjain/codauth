package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rishabh/codex-auth-tui/internal/model"
	"github.com/rishabh/codex-auth-tui/internal/store"
	"github.com/rishabh/codex-auth-tui/internal/switcher"
	"github.com/rishabh/codex-auth-tui/internal/usage"
)

type app struct {
	store    store.Store
	registry model.Registry
	cursor   int
	width    int
	height   int
	status   string
	help     bool
	filter   string
}

var (
	activeStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	warnStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	mutedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	borderStyle = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(0, 1)
)

func Run(st store.Store) error {
	if err := st.Ensure(); err != nil {
		return err
	}
	reg, err := st.Registry()
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(app{store: st, registry: reg, status: "ready"}, tea.WithAltScreen()).Run()
	return err
}

func (a app) Init() tea.Cmd {
	return nil
}

func (a app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = m.Width
		a.height = m.Height
	case tea.KeyMsg:
		switch m.String() {
		case "q", "ctrl+c":
			if a.help {
				a.help = false
				return a, nil
			}
			return a, tea.Quit
		case "esc":
			a.help = false
			a.filter = ""
		case "?":
			a.help = !a.help
		case "up", "k":
			if a.cursor > 0 {
				a.cursor--
			}
		case "down", "j":
			if a.cursor < len(a.visibleProfiles())-1 {
				a.cursor++
			}
		case "enter":
			a = a.switchSelected()
		case "r":
			a = a.refreshSelected()
		case "R":
			a = a.refreshAll()
		case "s":
			a.status = "run `codex-auth-tui save <alias> --provider <provider>` to save current auth"
		case "i":
			a.status = "run `codex-auth-tui import <path> --alias <alias> --provider <provider>` to import"
		case "e":
			a.status = "run `codex-auth-tui export <alias> --out <dir>` to export"
		case "a":
			a.status = "run `codex-auth-tui rename <old> <new>` to rename"
		case "d":
			a.status = "run `codex-auth-tui remove <alias>` to delete non-active profiles"
		case "/":
			a.status = "filter entry is not implemented yet; use CLI list for now"
		}
	}
	return a, nil
}

func (a app) View() string {
	if a.help {
		return a.helpView()
	}
	profiles := a.visibleProfiles()
	if len(profiles) == 0 {
		return borderStyle.Render("Profile Manager\n\nNo profiles found.\n\nRun `codex-auth-tui save personal --provider codex` or `codex-auth-tui import /path/to/auth.json --alias personal --provider claude`.\n\nq quit")
	}
	if a.width > 0 && a.width < 100 {
		return a.narrowView(profiles)
	}
	return a.wideView(profiles)
}

func (a app) wideView(profiles []model.Profile) string {
	var b strings.Builder
	active := a.registry.ActiveAlias
	if active == "" {
		active = "unknown"
	}
	providers, _ := a.store.ProvidersWithProfiles()
	provStr := strings.Join(providers, ", ")
	if provStr == "" {
		provStr = "none"
	}

	fmt.Fprintf(&b, "Profile Manager%64s\n", "Active: "+active)
	fmt.Fprintf(&b, "%s%44s\n\n", mutedStyle.Render("Manager: "+a.store.Paths.ManagerDir), mutedStyle.Render("Providers: "+provStr))
	fmt.Fprintf(&b, "%-2s %-12s %-18s %-28s %-16s %-16s %-10s\n", "", "Provider", "Profile", "Account", "5h usage", "Weekly", "State")
	for i, p := range profiles {
		activeAlias := a.registry.ActiveForProvider(model.ProfileProvider(p))
		marker := " "
		if p.Alias == activeAlias {
			marker = "*"
		}
		snapshot := usage.VisibleSnapshot(p, activeAlias)
		state := usage.Freshness(snapshot)
		line := fmt.Sprintf("%-2s %-12s %-18s %-28s %-16s %-16s %-10s", marker, model.ProfileProvider(p), p.Alias, displayAccount(p), usage.Bar(primary(p, activeAlias)), usage.Bar(secondary(p, activeAlias)), state)
		if i == a.cursor {
			line = activeStyle.Render("> " + line)
		} else if state == "stale" {
			line = warnStyle.Render("  " + line)
		} else if state == "unavailable" {
			line = errStyle.Render("  " + line)
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
	}
	selected := profiles[a.cursor]
	b.WriteString("\n" + detail(selected) + "\n")
	b.WriteString(mutedStyle.Render("\nEnter switch  r refresh  R refresh all  s save  i import  d delete  ? help  q quit") + "\n")
	if a.status != "" {
		b.WriteString("\n" + a.status + "\n")
	}
	return borderStyle.Render(b.String())
}

func (a app) narrowView(profiles []model.Profile) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Profile Manager  Active: %s\n\n", a.registry.ActiveAlias)
	for i, p := range profiles {
		activeAlias := a.registry.ActiveForProvider(model.ProfileProvider(p))
		marker := " "
		if p.Alias == activeAlias {
			marker = "*"
		}
		head := fmt.Sprintf("%s %s [%s]", marker, p.Alias, model.ProfileProvider(p))
		if i == a.cursor {
			head = activeStyle.Render("> " + head)
		}
		b.WriteString(head + "\n")
		b.WriteString("  " + displayAccount(p) + "\n")
		b.WriteString("  5h   " + usage.Bar(primary(p, activeAlias)) + "\n")
		b.WriteString("  week " + usage.Bar(secondary(p, activeAlias)) + "\n\n")
	}
	b.WriteString("Enter switch · r refresh · ? help · q quit\n")
	if a.status != "" {
		b.WriteString(a.status + "\n")
	}
	return b.String()
}

func (a app) helpView() string {
	return borderStyle.Render(strings.Join([]string{
		"Help",
		"",
		"Navigation: up/down or j/k move, q quit",
		"Enter     switch to selected profile",
		"r         refresh usage for selected profile",
		"R         refresh usage for all profiles",
		"s         save current auth (use CLI: save <alias> --provider <name>)",
		"i / e / a import, export, rename (use CLI commands)",
		"d         delete profile via CLI",
		"?         toggle this help",
		"",
		"Supports multiple AI providers: codex, claude, openai, cursor, ...",
		"Use CLI to set provider: codauth save work --provider claude",
		"",
		"Esc/q close help",
	}, "\n"))
}

func (a app) visibleProfiles() []model.Profile {
	if a.filter == "" {
		return a.registry.Profiles
	}
	out := []model.Profile{}
	for _, p := range a.registry.Profiles {
		haystack := strings.ToLower(p.Alias + " " + p.Metadata.Email + " " + p.Metadata.Team + " " + model.ProfileProvider(p))
		if strings.Contains(haystack, strings.ToLower(a.filter)) {
			out = append(out, p)
		}
	}
	return out
}

func (a app) selected() (model.Profile, bool) {
	profiles := a.visibleProfiles()
	if a.cursor < 0 || a.cursor >= len(profiles) {
		return model.Profile{}, false
	}
	return profiles[a.cursor], true
}

func (a app) switchSelected() app {
	p, ok := a.selected()
	if !ok {
		return a
	}
	result, err := switcher.Use(a.store, p.Alias)
	if err != nil {
		a.status = errStyle.Render(err.Error())
		return a
	}
	reg, err := a.store.Registry()
	if err == nil {
		a.registry = reg
	}
	prov := model.ProfileProvider(p)
	a.status = fmt.Sprintf("switched %s to %s; backup: %s; restart/reload %s clients if needed", prov, p.Alias, result.BackupPath, prov)
	return a
}

func (a app) refreshSelected() app {
	p, ok := a.selected()
	if !ok {
		return a
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	refreshed, err := usage.NewService().Refresh(ctx, a.store, p.Alias, "")
	if err != nil {
		a.status = errStyle.Render(err.Error())
		return a
	}
	a.replaceProfile(refreshed)
	a.status = "refreshed " + refreshed.Alias
	return a
}

func (a app) refreshAll() app {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	profiles, err := usage.NewService().RefreshAll(ctx, a.store, "")
	if err != nil {
		a.status = errStyle.Render(err.Error())
		return a
	}
	a.registry.Profiles = profiles
	a.status = "refreshed all profiles"
	return a
}

func (a *app) replaceProfile(profile model.Profile) {
	for i, p := range a.registry.Profiles {
		if p.Alias == profile.Alias {
			a.registry.Profiles[i] = profile
			return
		}
	}
}

func displayAccount(p model.Profile) string {
	if p.Metadata.Email != "" {
		return p.Metadata.Email
	}
	if p.Metadata.Team != "" {
		return p.Metadata.Team
	}
	return "-"
}

func primary(p model.Profile, activeAlias string) *model.UsageWindow {
	snapshot := usage.VisibleSnapshot(p, activeAlias)
	if snapshot == nil || usage.Freshness(snapshot) == "unavailable" {
		return nil
	}
	return snapshot.Primary
}

func secondary(p model.Profile, activeAlias string) *model.UsageWindow {
	snapshot := usage.VisibleSnapshot(p, activeAlias)
	if snapshot == nil || usage.Freshness(snapshot) == "unavailable" {
		return nil
	}
	return snapshot.Secondary
}

func detail(p model.Profile) string {
	prov := model.ProfileProvider(p)
	activeAlias := ""  // detail doesn't have access to registry here
	source := "-"
	fresh := "unavailable"
	errText := ""
	snapshot := usage.VisibleSnapshot(p, activeAlias)
	if snapshot != nil {
		source = snapshot.Source
		fresh = usage.Freshness(snapshot)
		if snapshot.Error != "" {
			errText = "  Error: " + snapshot.Error
		}
	}
	return fmt.Sprintf("%s [%s]\nTeam: %s  Plan: %s  Source: %s  State: %s%s", p.Alias, prov, emptyDash(p.Metadata.Team), emptyDash(p.Metadata.Plan), source, fresh, errText)
}

func emptyDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
