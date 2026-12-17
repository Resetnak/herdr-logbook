<div align="center">

# 📓 Herdr Logbook

**Your terminal's working memory — offline, Markdown, yours.**

Active tasks, quick captures, and architectural decisions, stored as plain
`.md` files you can grep, git, and still read in 20 years.

*No cloud. No AI. No telemetry. No SQLite. On purpose.*

<br>

[![CI](https://github.com/Resetnak/herdr-logbook/actions/workflows/ci.yml/badge.svg)](https://github.com/Resetnak/herdr-logbook/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/badge/coverage-90%25-brightgreen)](https://github.com/Resetnak/herdr-logbook/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Tested on macOS, reported working on WSL 2](https://img.shields.io/badge/tested-macOS%20%C2%B7%20WSL%202-yellow)](docs/herdr-compatibility.md)
[![Herdr](https://img.shields.io/badge/Herdr-%E2%89%A50.7.0-2088FF)](herdr-plugin.toml)
[![Status](https://img.shields.io/badge/status-pre--release-orange)](CHANGELOG.md)
[![Stars this month](https://repometer.online/badge/Resetnak/herdr-logbook/stars-30d.svg)](https://repometer.online/p/Resetnak/herdr-logbook)

<br>

**English** · [Čeština](README.cs.md)

[Quick Start](#-quick-start) · [Features](#-key-features) · [Comparison](#-how-it-compares) · [Keyboard Shortcuts](#-keyboard-shortcuts) · [Installation](#-installation) · [Configuration](#-configuration) · [Privacy](#-privacy--security) · [Contributing](CONTRIBUTING.md)

</div>

<div align="center">
  <img src="assets/demo.gif" alt="Claude Code running in a Herdr pane; pressing Ctrl+B then M splits the Logbook Hub in beside it" width="820">

  <sub>Claude Code working in a repo — press <code>Ctrl+B</code> then <code>m</code> and the Logbook Hub splits in beside your agent: inbox, decisions, cross-project search. Rendered from <a href="cassette.tape">cassette.tape</a>.</sub>
</div>

> ⚠️ **Verified on macOS (arm64); reported working on WSL 2 (Windows).** The `linux/amd64` build has been run against a real Herdr host under WSL 2 by a user. Native Linux, native Windows (PowerShell), and Intel macOS binaries are cross-compiled and pass CI unit tests, but have **not** been tested against a real Herdr host. Use them at your own risk. See the [compatibility matrix](docs/herdr-compatibility.md).
>
> Running Herdr on native Linux or native Windows? A real-host report is the fastest way to get your platform verified — use the [platform compatibility report](https://github.com/Resetnak/herdr-logbook/issues/new?template=compatibility_report.md).

---

## 💡 Why Herdr Logbook?

The notes around a coding task should outlive the tool that captured them. **Herdr Logbook** keeps that context in your terminal as clean, standard Markdown — files that stay yours with or without the plugin, with or without Herdr, with or without me maintaining this repo.

```text
┌ Scopes · api-gateway ─┬ Notes ──────────────────┬ Preview ────────────────────┐
│ ● Current task        │ Rotate the signing tokens│ # Now                      │
│ Project journal       │ Collect more metrics     │ ## Current task            │
│ Project notes         │ Use opaque refresh tokens│ Rotate the signing tokens. │
│ Project decisions     │                          │                            │
│ Global journal        │                          │ ## Next steps              │
│ All notes             │                          │ - [ ] Add replay detection.│
└───────────────────────┴──────────────────────────┴────────────────────────────┘
 project api-gateway · feature/token-rotation · central store · / search · ? help
```

---

## 🚀 Quick Start

1. **Install Herdr** (the host terminal app): `brew install herdr` — see [herdr.dev](https://herdr.dev).
2. **Install this plugin**: `herdr plugin install Resetnak/herdr-logbook`
3. **Open the Hub**: run the *Open Logbook Hub* action in Herdr — or [bind a shortcut](#bind-a-shortcut-in-herdr) like `prefix+m`.
4. **Capture**: press `t` to set what you are working on, `c` for a note, `d` for a decision, `/` to search. Everything is stored as plain `.md` files you own — no lock-in.

---

## ✨ Key Features

- **📓 Markdown-First & Canonical**: Plain `.md` files in your storage. Disposable, self-healing search index.
- **🌿 Git & Repository Aware**: Automatically scopes notes by workspace, Git worktree, or current folder.
- **⚡ Responsive Terminal UI**: Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea). Adapts from 3 panes to a single pane on narrow terminals (<70 cols).
- **🎯 Active Task & Free Work Journal**: `t` (or `herdr-logbook now "…"`) sets the current task in `now.md`. Every switch files the task you just left into the monthly inbox, so your journal writes itself.
- **⏱ Zero-Effort Time Tracking**: Switching tasks records how long the finished one took (`Task done: … — Took: 2h15m`), and the digest sums the tracked time per day or week. No timers to start or stop — the journal you already keep does it.
- **⚖️ Architectural Decisions (ADR)**: Built-in templates for logging technical choices and consequences (`d`).
- **🔍 Instant Fuzzy Search**: Real-time cross-project search (`/`) or project-filtered search (`p`), and `herdr-logbook search --json` for scripts and coding agents.
- **📊 Activity Digest & Standup**: One-keystroke (`s`) activity heatmap and standup report generator — copy to clipboard with `y`.
- **📝 Bring Your Own Editor**: Delegates full editing to your preferred `$EDITOR` (`nvim`, `vim`, `nano`, `code`).
- **🔒 100% Offline & Private**: Zero telemetry, no cloud sync, no background Git operations, no AI lock-in.

---

## 🧠 What Logbook Is (and Isn't)

Logbook is working memory next to your code, not a notebook you file things into. Three objects, that's it:

- **Current task** (`now.md`) — one file per project, holding what you're on right now. Press `t` to replace it; the task you just left files itself into the journal.
- **Journal** — one Markdown file per month, per project (plus a global one). Quick captures and finished tasks land there and stay there. It's a permanent chronological record, not an inbox waiting to be triaged — there is nothing to file, promote, or archive.
- **Notes & decisions** — standalone files for the things worth keeping on purpose. These you create, edit, and delete (`x`).

If you came looking for a GTD pipeline or a long-term knowledge base, that's deliberately not here — the comparison below shows where those live.

---

## 🧭 How It Compares

Herdr Logbook doesn't replace your knowledge base — it captures the working context *around a coding task*, scoped to the project you're in.

| Tool | Great at | Where Logbook differs |
| :--- | :--- | :--- |
| **Obsidian / Logseq** | Long-term knowledge base | Logbook lives in the terminal next to your shell and scopes notes per repo/worktree automatically — no app, no vault setup |
| **zk / nb** | General CLI note-taking | Logbook is task-centric: an active `now.md`, ADR templates, and Herdr panes/actions — not a generic notebook |
| **`TODO.md` in the repo** | Zero tooling | Logbook keeps working trees clean (central store), searches across all projects, and survives branch switches |

Everything is plain Markdown, so you can migrate to — or combine with — any of these at any time.

---

## 🎮 Keyboard Shortcuts

### 🧭 Navigation & Panels
| Shortcut | Action |
| :--- | :--- |
| `Tab` / `Shift+Tab` or `h` / `l` | Switch active panel (`Scopes` → `Notes` → `Preview`) |
| `j` / `k` or `↑` / `↓` | Navigate items in list |
| `g` / `G` | Jump to top / bottom of list |
| `Enter` / `v` | Open note in Markdown preview |
| `/` | Fuzzy search notes across all projects |
| `p` | Filter search by project name |

### ⚡ Actions
| Shortcut | Action |
| :--- | :--- |
| `c` / `C` | Quick capture (project or global inbox) |
| `t` | Set the current task in `now.md` (the previous one is archived to the inbox) |
| `n` | Create new project note |
| `d` | Record architectural decision (ADR) |
| `e` | Edit selected note in `$EDITOR` (`vi` / `nvim`) |
| `x` | Delete the selected standalone note, decision, or monthly journal (asks first) |
| `2` | Toggle a 2-pane layout (wide terminals also hide the list when only one item is visible) |
| `s` | Open activity digest & standup view |
| `r` | Refresh note index |
| `?` | Toggle interactive Onboarding & Help screen |
| `q` | Quit Logbook |

### 📝 Capture & Authoring Modal
| Shortcut | Action |
| :--- | :--- |
| `Ctrl+S` | **Save note** (saves directly without leaving TUI) |
| `Ctrl+E` | **Save & edit** (saves note and launches `$EDITOR`) |
| `Esc` | Cancel capture |

> 💡 **Markdown Hint**: Notes support standard Markdown syntax (`# Heading`, `**bold**`, `- list`, `` `code` ``, `#tag`). The current-task field (`t`) is plain text — headings would split the `## Current task` section in `now.md`. List titles come from the first `#` heading; the filename stays put if you change it.

### 📊 Digest View
| Shortcut | Action |
| :--- | :--- |
| `y` | **Copy standup Markdown** to system clipboard |
| `t` | Toggle time range (today / this week) |
| `a` | Cycle scope: this project → all projects → each other project (heatmap and summary follow) |
| `o` | In the all-projects scope, group by project / sort by time |
| `j` / `k` or `↑` / `↓` | Scroll digest content |
| `Esc` | Return to Hub |

---

## 📦 Installation

Herdr Logbook requires [Herdr](https://herdr.dev) ≥ 0.7.0 — install it with `brew install herdr` (see [herdr.dev](https://herdr.dev)).

> ⚡ **No Go compiler required**: The installer downloads a SHA-256 checksum-verified precompiled binary for your platform from GitHub Releases via `scripts/install.sh` / `scripts/install.ps1`. Binaries are built for Linux, macOS, and Windows (`amd64` & `arm64`), but only macOS (arm64) is verified against a real Herdr host, with WSL 2 (`linux/amd64`) reported working — see the platform status below.

> ⚠️ **Platform status — macOS verified, WSL 2 reported**: The Herdr plugin integration (panes and actions) has been tested on **macOS (arm64)**. The `linux/amd64` build is reported working under **WSL 2 (Windows)**. Unit tests also run in CI on Linux, macOS, and Windows, but native Linux and native Windows (PowerShell) integration has **not** been tested on a real Herdr host; those builds are provided as-is. See the [compatibility matrix](docs/herdr-compatibility.md).

### Option 1: Via Herdr Plugin Manager (Recommended)

Run inside Herdr or your terminal:

```bash
herdr plugin install Resetnak/herdr-logbook
```

Herdr will fetch the repository, run the installer script, verify the release binary checksum, and register the plugin automatically.

---

### Option 2: Quick Script Installer (Standalone / Manual)

#### 🍏 macOS & 🐧 Linux / WSL
```bash
curl -fsSL https://raw.githubusercontent.com/Resetnak/herdr-logbook/main/scripts/install.sh | bash
```

#### 🪟 Windows PowerShell
```powershell
irm https://raw.githubusercontent.com/Resetnak/herdr-logbook/main/scripts/install.ps1 | iex
```

---

### Option 3: Direct Binary Download (GitHub Releases)

Download precompiled standalone binaries (with SHA-256 checksum verification) from [GitHub Releases](https://github.com/Resetnak/herdr-logbook/releases):

| OS | Architecture | Archive |
| :--- | :--- | :--- |
| **macOS** | Apple Silicon (`arm64`) / Intel (`amd64`) | `.tar.gz` |
| **Linux** | `amd64` / `arm64` | `.tar.gz` |
| **Windows** | `amd64` / `arm64` | `.zip` |

> 🐧 **On WSL 2** take the **Linux** archive (`amd64` on a typical x64 machine), not the Windows one — Herdr and the plugin run inside the WSL distro.

---

### Option 4: Build from Source (For Developers)

Building from source requires **Go ≥ 1.25**.

Just want the standalone CLI (no Herdr plugin registration)?

```bash
go install github.com/Resetnak/herdr-logbook/cmd/herdr-logbook@latest
```

To register it as a Herdr plugin, clone and link instead:

#### 1. Install Go (if not already installed)
- **macOS (via Homebrew)**: `brew install go`
- **Linux (Ubuntu/Debian)**: `sudo apt update && sudo apt install golang`
- **Windows (via Winget)**: `winget install GoLang.Go`

#### 2. Clone & Build
```bash
# macOS / Linux
git clone https://github.com/Resetnak/herdr-logbook.git
cd herdr-logbook
mkdir -p bin
go build -o bin/herdr-logbook ./cmd/herdr-logbook
herdr plugin link "$(pwd)" --enabled
```

```powershell
# Windows PowerShell
git clone https://github.com/Resetnak/herdr-logbook.git
Set-Location herdr-logbook
New-Item -ItemType Directory -Force bin | Out-Null
go build -o bin\herdr-logbook.exe .\cmd\herdr-logbook
herdr plugin link (Get-Location) --enabled
```

### Updating

Herdr has no `plugin update` command — re-running the installer *is* the update path. It re-fetches the repository and downloads the release binary matching the version in `herdr-plugin.toml`.

```bash
herdr plugin install Resetnak/herdr-logbook              # latest main
herdr plugin install Resetnak/herdr-logbook --ref v0.0.15 # a specific release
```

> ⚠️ This fails with `plugin herdr-logbook is already linked from a local path` if you installed via Option 4. A local link always wins over GitHub; run `herdr plugin unlink herdr-logbook` first, or update the checkout instead (see below).

If you used the script installer (Option 2), re-run the same `curl … | bash` or `irm … | iex` line.

If you linked a source checkout (Option 4), pull and rebuild. Herdr reads the plugin scripts straight from your working tree, but the binary is yours to rebuild:

```bash
git pull && go build -o bin/herdr-logbook ./cmd/herdr-logbook
```

---

## ⚙️ Configuration

Create or edit your config at `$(herdr plugin config-dir herdr-logbook)/config.toml` (see [config.example.toml](config.example.toml)):

```toml
version = 1

[editor]
# External editor command (e.g. ["nvim"], ["vim"], ["nano"], ["code", "--wait"])
command = ["nvim"]

[ui]
# TUI Color Theme: "auto", "dracula", "tokyo-night", "nord", or "default"
theme = "dracula"
# Markdown Preview Style: "auto", "dark", "light", or "notty"
preview_style = "dark"
# Show Git branch name in status bar
show_branch = true
# Width of Scopes pane in columns (default: 24)
scope_width = 24
# Default view tab on launch: "now", "project", "global", or "all"
default_view = "now"

[storage]
# Storage mode: "central" (state directory) or "repo" (.herdr/logbook in project)
project_mode = "central"
```

### Bind a Shortcut in Herdr

Add the action to your Herdr configuration (`~/.config/herdr/config.toml`):

```toml
[[keys.command]]
key = "prefix+m"
type = "plugin_action"
command = "herdr-logbook.open"
description = "Herdr Logbook"
```

The shortcut toggles instead of stacking panes: if the Logbook pane is open but not focused it takes you there, and pressing it again from the focused pane closes it. If the Logbook is open in a different workspace, the shortcut closes it there and opens it in the one you are in.

Reload Herdr configuration:
```bash
herdr config check
herdr server reload-config
```

---

## 🎯 Active Task (`now`)

`now.md` holds what you are working on right now. Set it from the Hub with `t`, or from the shell:

```bash
herdr-logbook now                             # print the current task
herdr-logbook now "Rotate the signing tokens" # set it
herdr-logbook now --project-root ~/src/api "Fix the flaky login test"
```

Switching tasks appends the one you just left to this month's inbox file as `Task done: …`, timestamped, tagged with the branch, and — when the task was set through Logbook — annotated with how long it took (`— Took: 2h15m`). The duration is honest wall-clock time between switches; a task left open overnight records overnight, and since the journal is plain Markdown you can always edit the entry. Nothing else in `now.md` is touched — your `## Next steps`, `## Blockers`, and `## Context` sections stay exactly as you wrote them.

> Flags must come before the task text (`now --project-root PATH "task"`), and the task itself cannot contain Markdown headings — they would cut the section short.

---

## 📊 Activity Digest (`digest`)

Generate a standup report from your logged activity — tasks (with how long each took and a tracked-time total), captures, and decisions:

```bash
herdr-logbook digest                     # today's standup (Markdown)
herdr-logbook digest --days 7            # this week
herdr-logbook digest --json              # structured JSON for scripting
herdr-logbook digest --all               # every registered project, grouped by project
herdr-logbook digest --all --sort time   # one newest-first list, each line tagged with its project
```

`--all` covers every project Logbook has seen (the global journal is not a project and is left out), skips projects with no activity, and puts the current project first. With `--json` it returns each project's report plus a `Combined` one whose heatmap and streak add the projects together. `--sort` only applies with `--all`.

Inside the TUI, press `s` to see the visual digest with a GitHub-style activity heatmap, then `y` to copy the standup Markdown to your clipboard. Press `a` to cycle between this project, all projects combined, and each other project — the heatmap, streak, and summary follow the scope, and `y` copies what is on screen.

<p align="center">
  <img src="assets/digest.gif" alt="The Logbook digest view: a four-week activity heatmap reveals a column at a time, followed by a standup summary of completed tasks and decisions" width="820">
</p>

---

## 🔎 Search from the Shell (`search`)

The Hub has `/`, but scripts and coding agents do not have a keyboard. `search` ranks the same index the TUI uses and prints it:

```bash
herdr-logbook search "refresh tokens"              # one line per hit, path last
herdr-logbook search --json "refresh tokens"       # structured output
herdr-logbook search --type decision "auth"        # now, inbox, note, or decision
herdr-logbook search --project current "flaky"     # this project only (or a name, or global)
herdr-logbook search --limit 5 "postgres"          # default is 20
```

The JSON carries `path`, `title`, `type`, `project`, `project_id`, `modified`, and `score` — no note bodies. Read the file at `path` when you want the content; it is Markdown, and it is the canonical copy. An empty result set exits 0, so a script can tell "found nothing" apart from "something broke".

```bash
herdr-logbook search --json --type decision auth | jq -r '.results[].path' | xargs cat
```

> Flags go before the query, same as `now`. `herdr-logbook search auth --json` is refused rather than searched for the literal words "auth --json".

---

## 📁 Storage Structure

By default, notes are stored centrally in your state directory (`central` mode), keeping your git working trees clean:

```text
$HERDR_PLUGIN_STATE_DIR/
├── store/projects/p_<sha256>/
│   ├── now.md
│   ├── inbox/
│   ├── notes/
│   └── decisions/
├── store/global/
├── registry/projects.toml
└── cache/index-v1.json
```

---

## 🔒 Privacy & Security

- **Zero Telemetry**: No tracking, network calls, or analytics.
- **Data Protection**: Git credentials are automatically sanitized from remote URLs.
- **Safe I/O**: All file modifications use atomic writes with file locks and fsync.

---

## 🤝 Contributing

Contributions, bug reports, and feature requests are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) for local setup and testing guidelines, and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) for community expectations.

## 👤 Author

Herdr Logbook is built and maintained by [Alexandr Rešetňak](https://resetnak.cz/en/) ([@Resetnak](https://github.com/Resetnak)), a senior PHP backend developer in Prague who wanted his working context to outlive his tools.

## 📄 License

[MIT](LICENSE) © 2026 Alexandr Rešetňak
