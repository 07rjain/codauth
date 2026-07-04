# codauth — Multi-account manager for AI coding tools

Save, switch, and manage multiple accounts across AI coding providers — without re-logging in every time.

## Features

- **Multi-provider** — Codex, Claude, OpenAI, Cursor, Copilot, Gemini, Grok, Windsurf, and more
- **Named profiles** — save each account with an alias like `work`, `personal`, `client-a`
- **Instant switching** — swap auth files with automatic backup
- **Per-provider active tracking** — independent active profiles for each provider
- **Usage visibility** — see 5-hour and weekly usage before switching (`codauth usage <alias>`)
- **CLI + TUI** — full CLI for scripting, TUI dashboard for browsing
- **Safe** — backups created before every switch, tokens redacted from output

## Install

```bash
make install
```

Binary is installed to `~/.local/bin` as both `codex-auth-tui` and `codauth`.

Make sure `~/.local/bin` is in your PATH:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

## Quick start

```bash
# Save your current Codex account
codauth save personal

# Save a Claude account
codauth save work --provider claude

# List all saved profiles
codauth list

# Switch between accounts
codauth use personal
codauth use work

# See which profile is active
codauth current
codauth current --provider claude

# Fetch usage data
codauth usage personal
codauth refresh --all

# List supported providers and their auth file locations
codauth providers

# Run diagnostics
codauth doctor

# Launch the TUI dashboard
codauth
```

## Supported providers

| Provider   | Auth file                           |
|------------|--------------------------------------|
| codex      | `~/.codex/auth.json`                |
| claude     | `~/.claude/credentials.json`        |
| openai     | `~/.openai/auth.json`               |
| cursor     | `~/.cursor/Cookie`                  |
| copilot    | `~/.config/github-copilot/hosts.json` |
| gemini     | `~/.config/gcloud/...`              |
| windsurf   | `~/.windsurf/auth.json`             |
| grok       | `~/.grok/auth.json`                 |
| perplexity | `~/.perplexity/auth.json`           |
| deepseek   | `~/.deepseek/auth.json`             |

## Commands

| Command                          | Description                                |
|----------------------------------|--------------------------------------------|
| `codauth`                        | Launch the TUI dashboard                   |
| `codauth list`                   | List all saved profiles                    |
| `codauth list --provider claude` | List profiles for a specific provider      |
| `codauth save <alias>`           | Save current Codex auth as a profile       |
| `codauth save <alias> --provider claude` | Save current Claude auth          |
| `codauth use <alias>`            | Switch to a saved profile                  |
| `codauth current`                | Show active Codex profile                  |
| `codauth current --provider claude` | Show active Claude profile              |
| `codauth import <path> --alias <alias>` | Import an auth file as a profile     |
| `codauth export <alias> --out <dir>` | Export a profile's auth file           |
| `codauth remove <alias>`         | Delete a profile                           |
| `codauth rename <old> <new>`     | Rename a profile                           |
| `codauth usage <alias>`          | Fetch and display usage data               |
| `codauth refresh <alias>`        | Refresh cached usage data                  |
| `codauth refresh --all`          | Refresh all profiles                       |
| `codauth providers`              | List supported providers                   |
| `codauth doctor`                 | Run diagnostics                            |

## Build from source

```bash
go mod tidy
go test ./...
go build -o bin/codex-auth-tui .
```

## How it works

Each profile stores a named snapshot of a provider's auth file. When you switch profiles, the tool:

1. Reads the current auth file and creates a timestamped backup
2. Writes the selected profile's saved auth into the provider's auth path
3. Updates the registry so active profile tracking is per-provider

Auth files are stored in `~/.codex/auth-manager/profiles/<alias>/auth.json` with restrictive permissions.

## Safety

- Auth files are treated as secrets — tokens redacted from output
- Active auth is backed up before every switch (stored in `~/.codex/auth-manager/backups/`)
- API usage refresh is off by default (opt-in via `codauth config usage --source api`)
- Refuses to delete the currently active profile
- Aliases validated: 1-64 chars, letters/numbers/dots/underscores/dashes

## License

MIT
