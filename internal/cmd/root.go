package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/rishabh/codex-auth-tui/internal/authpaths"
	"github.com/rishabh/codex-auth-tui/internal/doctor"
	"github.com/rishabh/codex-auth-tui/internal/model"
	"github.com/rishabh/codex-auth-tui/internal/provider"
	"github.com/rishabh/codex-auth-tui/internal/store"
	"github.com/rishabh/codex-auth-tui/internal/switcher"
	"github.com/rishabh/codex-auth-tui/internal/tui"
	"github.com/rishabh/codex-auth-tui/internal/usage"
	"github.com/spf13/cobra"
)

var (
	codexHome    string
	authPath     string
	jsonOut      bool
	providerFlag string
)

func Execute() error {
	return rootCmd().Execute()
}

func rootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "codex-auth-tui",
		Short: "Manage and switch AI provider auth profiles",
		Long: `Manage multiple accounts across AI coding providers (Codex, Claude, OpenAI, etc.).

Each profile stores a named snapshot of a provider's auth file (e.g.,
~/.codex/auth.json). Switching restores that snapshot to the provider's
auth path and creates a timestamped backup of the previous auth.

Supported providers: codex, claude, openai, cursor, copilot, gemini,
windsurf, grok, perplexity, deepseek

Usage:
  codauth save work --provider codex     save current Codex auth as "work"
  codauth save personal --provider claude save current Claude auth
  codauth list                           list all profiles
  codauth list --provider claude         list Claude profiles only
  codauth use work                       switch to "work" profile
  codauth current                        show active Codex profile
  codauth current --provider claude      show active Claude profile
  codauth providers                      list supported providers`,
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := newStore()
			if err != nil {
				return err
			}
			return tui.Run(st)
		},
	}
	cmd.PersistentFlags().StringVar(&codexHome, "codex-home", "", "override CODEX_HOME")
	cmd.PersistentFlags().StringVar(&authPath, "auth-path", "", "override active auth.json path")
	cmd.AddCommand(listCmd(), saveCmd(), useCmd(), currentCmd(), importCmd(), exportCmd(), removeCmd(), renameCmd(), usageCmd(), refreshCmd(), configCmd(), doctorCmd(), providersCmd())
	return cmd
}

func newStore() (store.Store, error) {
	paths, err := authpaths.Resolve(codexHome, authPath)
	if err != nil {
		return store.Store{}, err
	}
	return store.New(paths), nil
}

func listCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List saved profiles",
		Long: `List all saved auth profiles with their provider, account email, usage bars, and freshness state.

The active profile for each provider is marked with *. Usage data requires
a prior refresh (run "codauth refresh <alias>" or "codauth refresh --all").`,
		Example: `  codauth list
  codauth list --provider codex
  codauth list --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := newStore()
			if err != nil {
				return err
			}
			var profiles []model.Profile
			if providerFlag != "" {
				profiles, err = st.ProfilesByProvider(providerFlag)
			} else {
				reg, regErr := st.Registry()
				if regErr != nil {
					return regErr
				}
				profiles = reg.Profiles
			}
			if err != nil {
				return err
			}
			reg, _ := st.Registry()
			if jsonOut {
				return printJSON(profiles)
			}
			if len(profiles) == 0 {
				if providerFlag != "" {
					fmt.Printf("no profiles for provider %q\n", providerFlag)
				} else {
					fmt.Println("no profiles")
				}
				return nil
			}
			fmt.Printf("%-2s %-14s %-20s %-28s %-16s %-16s %s\n", "", "Provider", "Profile", "Account", "5h usage", "Week usage", "State")
			for _, p := range profiles {
				active := " "
				activeAlias := reg.ActiveForProvider(model.ProfileProvider(p))
				if p.Alias == activeAlias {
					active = "*"
				}
				email := p.Metadata.Email
				if email == "" {
					email = "-"
				}
				snapshot := usage.VisibleSnapshot(p, activeAlias)
				fmt.Printf("%-2s %-14s %-20s %-28s %-16s %-16s %s\n", active, model.ProfileProvider(p), p.Alias, email, usage.Bar(primary(p, activeAlias)), usage.Bar(secondary(p, activeAlias)), usage.Freshness(snapshot))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "print JSON")
	cmd.Flags().StringVar(&providerFlag, "provider", "", "filter by provider")
	return cmd
}

func saveCmd() *cobra.Command {
	var overwrite bool
	cmd := &cobra.Command{
		Use:   "save <alias>",
		Short: "Save current auth as a profile",
		Long: `Save the currently active auth for a provider as a named profile.

Reads the provider's auth file (e.g., ~/.codex/auth.json for codex,
~/.claude/credentials.json for claude) and stores a snapshot under the
given alias. The alias must be 1-64 characters: letters, numbers, dots,
underscores, or dashes.`,
		Example: `  codauth save work              save current Codex auth as "work"
  codauth save personal --provider claude
  codauth save backup --overwrite`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := newStore()
			if err != nil {
				return err
			}
			prov := providerFlag
			if prov == "" {
				prov = model.DefaultProvider
			}
			p, err := st.SaveCurrent(args[0], prov, overwrite)
			if err != nil {
				return err
			}
			displayProv := model.ProfileProvider(p)
			fmt.Printf("saved %s as %s profile\n", p.Alias, displayProv)
			return nil
		},
	}
	cmd.Flags().BoolVar(&overwrite, "overwrite", false, "overwrite existing profile")
	cmd.Flags().StringVar(&providerFlag, "provider", "", "provider to save from (default: codex)")
	return cmd
}

func useCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "use <alias>",
		Short: "Switch to a saved profile",
		Long: `Switch the active auth for a provider to a saved profile.

Creates a timestamped backup of the current auth file before applying the
selected profile. You may need to restart or reload the provider's client
for the change to take effect.`,
		Example: `  codauth use work
  codauth use danepari72`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := newStore()
			if err != nil {
				return err
			}
			result, err := switcher.Use(st, args[0])
			if err != nil {
				return err
			}
			profile, _ := st.Profile(args[0])
			prov := model.ProfileProvider(profile)
			fmt.Printf("switched %s profile to %s\nbackup: %s\nrestart/reload %s clients if the account does not change immediately\n", prov, args[0], result.BackupPath, prov)
			return nil
		},
	}
}

func currentCmd() *cobra.Command {
	var showProvider string
	cmd := &cobra.Command{
		Use:   "current",
		Short: "Show active profile alias",
		Long: `Print the currently active profile alias for a provider.

Each provider tracks its own active profile independently. Defaults to
codex if --provider is not specified.`,
		Example: `  codauth current
  codauth current --provider claude`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := newStore()
			if err != nil {
				return err
			}
			reg, err := st.Registry()
			if err != nil {
				return err
			}
			prov := showProvider
			if prov == "" {
				prov = model.DefaultProvider
			}
			activeAlias := reg.ActiveForProvider(prov)
			if activeAlias == "" {
				fmt.Printf("no active profile for %s\n", prov)
			} else {
				fmt.Println(activeAlias)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&showProvider, "provider", "", "provider to query (default: codex)")
	return cmd
}

func importCmd() *cobra.Command {
	var alias string
	var overwrite bool
	cmd := &cobra.Command{
		Use:   "import <path>",
		Short: "Import an auth file as a profile",
		Long: `Import an auth file from a given path as a named profile.

The file is validated, fingerprinted, and stored in the profiles directory.
Useful for restoring from backup or setting up profiles on a new machine.`,
		Example: `  codauth import ~/Downloads/auth.json --alias personal --provider codex
  codauth import ./claude-creds.json --alias work --provider claude`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if alias == "" {
				return fmt.Errorf("--alias is required")
			}
			st, err := newStore()
			if err != nil {
				return err
			}
			prov := providerFlag
			if prov == "" {
				prov = model.DefaultProvider
			}
			p, err := st.Import(alias, prov, args[0], overwrite)
			if err != nil {
				return err
			}
			fmt.Printf("imported %s as %s profile\n", p.Alias, model.ProfileProvider(p))
			return nil
		},
	}
	cmd.Flags().StringVar(&alias, "alias", "", "profile alias")
	cmd.Flags().BoolVar(&overwrite, "overwrite", false, "overwrite existing profile")
	cmd.Flags().StringVar(&providerFlag, "provider", "", "provider (default: codex)")
	return cmd
}

func exportCmd() *cobra.Command {
	var outDir string
	cmd := &cobra.Command{
		Use:   "export <alias>",
		Short: "Export a profile auth file",
		Long: `Export a saved profile's auth file to a directory.

Writes the profile auth as <alias>.auth.json in the output directory.`,
		Example: `  codauth export work --out ~/backups
  codauth export danepari72 --out .`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if outDir == "" {
				return fmt.Errorf("--out is required")
			}
			st, err := newStore()
			if err != nil {
				return err
			}
			out, err := switcher.Export(st, args[0], outDir)
			if err != nil {
				return err
			}
			fmt.Printf("exported %s\n", out)
			return nil
		},
	}
	cmd.Flags().StringVar(&outDir, "out", "", "output directory")
	return cmd
}

func removeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <alias>",
		Short: "Delete a saved profile",
		Long: `Delete a saved profile and its auth file.

Refuses to delete the currently active profile. Switch to another profile
first before removing it.`,
		Example: `  codauth remove old-profile
  codauth remove arser_kensi`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := newStore()
			if err != nil {
				return err
			}
			if err := st.Remove(args[0]); err != nil {
				return err
			}
			profile, _ := st.Profile(args[0])
			prov := model.ProfileProvider(profile)
			fmt.Printf("removed %s %s profile\n", args[0], prov)
			return nil
		},
	}
}

func renameCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rename <old> <new>",
		Short: "Rename a profile",
		Long: `Rename a saved profile from <old> to <new>.

The active alias is updated if the renamed profile was active.`,
		Example: `  codauth rename personal work
  codauth rename arser arser-personal`,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := newStore()
			if err != nil {
				return err
			}
			if err := st.Rename(args[0], args[1]); err != nil {
				return err
			}
			fmt.Printf("renamed %s to %s\n", args[0], args[1])
			return nil
		},
	}
}

func usageCmd() *cobra.Command {
	var all bool
	var source string
	cmd := &cobra.Command{
		Use:   "usage [alias]",
		Short: "Fetch and display usage data",
		Long: `Fetch usage data (5-hour and weekly limits) for a profile or all profiles.

Sources:
  auto   try CLI, then local logs, then API (if enabled)
  cli    query the provider CLI directly (active profile only)
  local  parse local session logs (active profile only)
  api    call the provider's usage API (requires --source api opt-in)

Usage data is cached in the profile and marked with freshness state.`,
		Example: `  codauth usage danepari72
  codauth usage --all
  codauth usage work --source cli`,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := newStore()
			if err != nil {
				return err
			}
			svc := usage.NewService()
			ctx := context.Background()
			if all {
				profiles, err := svc.RefreshAll(ctx, st, source)
				if err != nil {
					return err
				}
				reg, _ := st.Registry()
				return printUsageProfiles(profiles, reg)
			}
			if len(args) != 1 {
				return fmt.Errorf("alias required unless --all is set")
			}
			profile, err := svc.Refresh(ctx, st, args[0], source)
			if err != nil {
				return err
			}
			reg, _ := st.Registry()
			return printUsageProfiles([]model.Profile{profile}, reg)
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "refresh all profiles")
	cmd.Flags().StringVar(&source, "source", "", "usage source: auto, cli, local, api")
	return cmd
}

func refreshCmd() *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "refresh [alias]",
		Short: "Refresh cached usage data",
		Long: `Refresh cached usage data for one profile or all profiles.

Uses the configured default source (auto by default). Same as "usage"
but does not print results.`,
		Example: `  codauth refresh danepari72
  codauth refresh --all`,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := newStore()
			if err != nil {
				return err
			}
			svc := usage.NewService()
			ctx := context.Background()
			if all {
				profiles, err := svc.RefreshAll(ctx, st, "")
				if err != nil {
					return err
				}
				reg, _ := st.Registry()
				return printUsageProfiles(profiles, reg)
			}
			if len(args) != 1 {
				return fmt.Errorf("alias required unless --all is set")
			}
			profile, err := svc.Refresh(ctx, st, args[0], "")
			if err != nil {
				return err
			}
			reg, _ := st.Registry()
			return printUsageProfiles([]model.Profile{profile}, reg)
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "refresh all profiles")
	return cmd
}

func configCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "config", Short: "Configure codex-auth-tui"}
	cmd.AddCommand(configUsageCmd())
	return cmd
}

func configUsageCmd() *cobra.Command {
	var source string
	var interval int
	cmd := &cobra.Command{
		Use:   "usage",
		Short: "Configure usage refresh",
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := newStore()
			if err != nil {
				return err
			}
			if source == "api" {
				fmt.Fprintln(os.Stderr, "warning: API usage refresh sends access tokens to provider web endpoints")
			}
			if err := st.SetUsageConfig(source, interval); err != nil {
				return err
			}
			fmt.Println("updated usage config")
			return nil
		},
	}
	cmd.Flags().StringVar(&source, "source", "", "usage source: auto, cli, local, api")
	cmd.Flags().IntVar(&interval, "interval", 0, "refresh interval in seconds")
	return cmd
}

func doctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Run system diagnostics",
		Long: `Check that the manager directory, registry, profiles, auth files, and
Codex CLI are all present and correctly configured.`,
		Example: `  codauth doctor`,
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := newStore()
			if err != nil {
				return err
			}
			checks := doctor.Run(st)
			for _, check := range checks {
				status := "ok"
				if !check.OK {
					status = "fail"
				}
				fmt.Printf("%-24s %-5s %s\n", check.Name, status, check.Detail)
			}
			return nil
		},
	}
}

func providersCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "providers",
		Short: "List supported providers and their auth file paths",
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, p := range provider.All {
				path, err := provider.AuthFilePath(p.Name)
				if err != nil {
					path = err.Error()
				}
				exists := "no"
				if _, err := os.Stat(path); err == nil {
					exists = "yes"
				}
				fmt.Printf("%-12s %-20s %s (%s)\n", p.Name, p.Label, path, exists)
			}
			return nil
		},
	}
}

func printJSON(value any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func activeAliasForProfile(reg model.Registry, p model.Profile) string {
	return reg.ActiveForProvider(model.ProfileProvider(p))
}

func printUsageProfiles(profiles []model.Profile, reg model.Registry) error {
	for _, p := range profiles {
		email := p.Metadata.Email
		if email == "" {
			email = "-"
		}
		source := "-"
		state := "unavailable"
		activeAlias := activeAliasForProfile(reg, p)
		snapshot := usage.VisibleSnapshot(p, activeAlias)
		if snapshot != nil {
			source = snapshot.Source
			state = usage.Freshness(snapshot)
		}
		detail := ""
		if snapshot != nil && snapshot.Error != "" {
			detail = " - " + snapshot.Error
		}
		fmt.Printf("%-12s %-16s %-28s %-16s %-16s source %-8s %s%s\n", model.ProfileProvider(p), p.Alias, email, usage.Bar(primary(p, activeAlias)), usage.Bar(secondary(p, activeAlias)), source, state, detail)
	}
	return nil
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
