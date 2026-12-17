# Changelog

All notable changes will be documented here. The project has not published a stable release.

## Unreleased

## v0.0.15 — 2026-12-18

Fixes from an audit of the plugin. The most important one: deleting from the Hub
could remove a different note than the one the dialog named.

- Deleting from the Hub removes the note the dialog named. A search refresh that
  reordered the list while the dialog was open made `y` delete whichever note
  then sat at the same row.
- Adding git or an `origin` remote no longer moves a project to a new, empty
  store. The project keeps the store it already has, so its notes and current
  task stay.
- In repo storage, a symlinked `inbox`, `notes` or `decisions` folder is refused
  instead of followed out of the repository.
- A hand-edited `now.md` with terminal control characters no longer blocks
  switching tasks, and `now` no longer prints the raw escapes. A very long task
  is shortened in the journal instead of blocking the switch.
- Project names taken from a folder name are cleaned of terminal escapes before
  they reach the status bar, the digest and `search`.

## v0.0.14 — 2026-12-18

Both changes come from desai10, who reported issues #24 and #26 and then fixed
them (#25, #27). This release also builds with Go 1.26.12, which carries the
standard-library security fixes govulncheck asked for.

- The open shortcut works from a second workspace. The toggle matched the pane
  label across every workspace, so with the Hub open in one workspace the
  shortcut in another only focused or closed that pane and never opened a new
  one. The toggle now looks at the current workspace only; a Hub open in
  another workspace is closed and reopened where you are. Needs
  `HERDR_WORKSPACE_ID`; without it the old behaviour applies. `open.ps1` has
  the same change but is untested.
- `digest --all` reports across every registered project, grouped by project;
  `--sort time` gives one newest-first list with each line tagged by project.
  `--json` carries each project's report plus a combined one (summed heatmap,
  streak across projects). The global journal is not included.
- In the Hub's digest view, `a` cycles scope (this project, all projects, each
  other project) with the heatmap and summary following, and `o` switches the
  all-projects summary between grouped and time-sorted. `y` copies the visible
  scope.
- Built with Go 1.26.12 (`go.mod`), for the `encoding/xml`, `net/url` and
  `net/http` fixes reported by govulncheck.

## v0.0.13 — 2026-08-27

Follow-ups from discussion #18: the list-title repro and the two smaller
polish items from the follow-up feedback.

- A heading-less note is listed by its first line instead of the filename slug,
  so editing away the `# ` heading no longer freezes the list title on the
  original slug while the preview shows the new body.
- Decision rows no longer read `Decision: … · decision`; the `Decision:` prefix
  stays in the file's H1 but is dropped in lists that already label the kind.
- Long titles are truncated to the notes pane width instead of wrapping and
  misaligning the list.

## v0.0.12 — 2026-08-26

`search` gives scripts and agents the read surface the TUI already had (issue #19),
plus the CLI fixes found while building it.

- `herdr-logbook search QUERY` ranks the same index the Hub searches and prints
  one line per hit. `--json` emits `path`, `title`, `type`, `project`,
  `project_id`, `modified`, and `score` — no note bodies; the Markdown on disk
  stays the way to read a note. `--type`, `--project`, and `--limit` narrow the
  result set before ranking. No matches exits 0.
- Fuzzy search matched the absolute path of every note, so the state directory,
  the project hash, and your home directory turned nearly any query into a hit
  on nearly any note. Only the note's own filename and the directory holding it
  are matched now.
- Flags written after the text of `now`, `capture`, and `search` are refused.
  Flag parsing stops at the first positional, so `now "task" --project-root PATH`
  used to fold the flags into the task text and resolve the project from the
  process directory — a silent write into a store nobody asked for. Use `--` for
  text that starts with a dash.
- `capture "quick thought"` and `decision "Use opaque tokens"` work. The text no
  longer has to go through `--text` / `--title`, and a stray argument to a
  command that takes none now says which one it was instead of exiting 2 in
  silence.
- `SUBCOMMAND --help` exits 0. Asking for help was reported as a usage error.
- A project that has never been written to is included in the search index, so
  `search` finds notes in a project whose first write has not happened yet.

## v0.0.11 — 2026-08-24

Second cut of the discussion #18 feedback: All notes is now a browsable, dated list.

- All notes sorts by last modification, newest first, and each line shows the
  modification date next to the kind and project. Scoped lists keep their fixed
  order and stay date-free.
- README gained a "What Logbook Is (and Isn't)" section stating the mental model
  up front: working memory (current task, permanent journal, deliberate
  notes/decisions), not a notebook with a filing lifecycle.
- Regression test for external edits: rewriting a note's first `#` heading in
  your editor changes the list title on the next reload (`r`).

## v0.0.10 — 2026-08-15

Hub labels and note lifecycle follow the feedback in discussion #18.

- Renamed Hub scopes so the model is visible without opening files: `Current task`,
  `Project journal`, `Project notes`, `Project decisions`, `Global journal`,
  `All notes`. The current-task row uses a singleton marker instead of the
  selection chevron. The footer and scopes header name the project.
- List titles prefer the current-task body, a human journal month
  (`August 2026 journal`), or the first `#` heading, with type shown as
  secondary context in All notes.
- The current-task modal no longer advertises Markdown headings. Headings are
  still rejected because they would split `now.md`.
- `x` asks before deleting a standalone note, decision, or monthly journal
  file. `now.md` cannot be deleted — including from search results, which no
  longer arrive typed as generic notes. Press `t` to replace the task.
- `2` toggles a 2-pane layout. Wide terminals also hide the notes column when
  the current scope has only one item.

## v0.0.9 — 2026-08-09

Zero-effort time tracking: the task switches you already make now record how
long each task took, and the digest tells you where the day went. Pre-release;
the platform status in [docs/herdr-compatibility.md](docs/herdr-compatibility.md)
is unchanged.

- Added zero-effort time tracking: setting a task stores an invisible
  started-at marker in `now.md` (an HTML comment under `## Current task`), and
  the next switch records how long the task took in the inbox heading
  (`— Took: 2h15m`). The digest shows the duration next to each completed task
  and a `⏱ Tracked:` total for the period, in the TUI, the standup Markdown,
  and `digest --json` (`TookMinutes` per item). Durations are honest wall-clock
  time between switches, deliberately uncapped — the journal is plain Markdown,
  so an overnight entry can simply be edited. Tasks set before this release, or
  a `now.md` whose marker was hand-edited away, keep the old entry format.

## v0.0.8 — 2026-08-07

An audit release: one escape-sequence gap in the new digest view is closed, task switching can no longer lose a concurrent edit, the CLI honors its documented exit-code contract, and about 170 lines of dead code and two direct dependencies are gone.

- **Security:** the digest view no longer paints stored terminal escapes. Inbox
  summaries, decision titles, and the current task are stripped of control
  characters the same way the preview and note titles already were, so a note
  edited in an external editor cannot rewrite the clipboard or retitle the
  window when `s` opens the digest.
- **Security:** note and decision titles are validated like every other write
  path: a single line of valid UTF-8, no NUL bytes, no terminal control
  characters. `decision --title` with an embedded escape is now rejected
  instead of stored.
- Fixed a lost-update race when switching tasks: reading `now.md`, archiving
  the displaced task, and writing the new one now happen in one critical
  section, so a concurrent `now.md` change in another pane or editor is no
  longer overwritten from a stale read.
- The CLI keeps its exit-code and output contract: `--help`/`-h`/`help` print
  usage on stdout and exit 0; `index rebuild` registry failures exit 4 and
  broken stdin reads exit 2 instead of 1; `decision` prints the created file's
  path before launching the editor, so an editor failure no longer hides it;
  `now` answers "no current task set" on stdout; `compatibility --wait` closes
  after a grace period when stdin never delivers; a detached HEAD is recorded
  as no branch rather than the literal `HEAD`.
- The standalone installers resolve the newest published release instead of
  reading the version from `main`, so a version-bump commit landing before its
  tag no longer breaks `curl | bash` / `irm | iex` with a 404.
- The standup copy (`y` in the digest view) emits OSC 52 through the terminal
  instead of shelling out to pbcopy/xclip, which works over SSH; it requires a
  terminal that accepts OSC 52. The `atotto/clipboard` and `golang.org/x/term`
  direct dependencies are gone.
- Removed dead code the next contributor would have had to reason about:
  per-result search snippets nothing displayed, per-entry sha256 fingerprints
  nothing compared, delegating wrappers, and never-read fields. The exported
  API of `storage`, `config`, `index`, `app`, and `project` is now documented.

## v0.0.7 — 2026-07-31

A security and performance release. Three fixes close ways a cloned repository or a piped note could act on the machine reading it, and saving a note no longer re-reads every note you own. Pre-release. macOS arm64 remains the only host verified against the checklist in [docs/herdr-compatibility.md](docs/herdr-compatibility.md), with WSL 2 (`linux/amd64`) reported working; not a stable release or a v0.1.0 platform-support claim.

Breaking: `doctor --json` no longer emits `storage_override`, and `storage` in a repository's `.herdr-logbook.toml` is ignored. Neither has a replacement — the storage mode is a decision only you make.

- **Security:** a cloned repository can no longer choose where your notes are
  stored. `storage` in a repository's `.herdr-logbook.toml` is ignored, so a
  crafted repository cannot redirect captures into its own worktree and have
  them pushed to its remote. Repo-local storage stays an explicit opt-in through
  your own config or `--storage`, which are unchanged. A stale `storage` key in
  an existing checkout is ignored rather than rejected.
- **Security:** notes can no longer carry terminal escape sequences to your
  screen. Captures and `now` tasks reject terminal control characters, and note
  titles and previews strip them, so a note body holding OSC 52 can no longer
  rewrite your system clipboard when the Hub paints it. Newlines and tabs are
  unaffected, and CRLF input is normalised rather than refused.
- **Security:** `now.md` and the monthly inbox are no longer read or replaced
  through a symlink, matching the indexer and note loader, which already
  refused them. A repository-supplied `display_name` is stripped of control
  characters and bounded to 120 characters.
- Made saving a note stop re-reading every note in every registered project: the
  rescan now carries over entries whose size and modification time are unchanged
  (125 ms → 5.5 ms and 115 MB → 2.3 MB of allocations over a 1,260-note,
  20-project store). `index rebuild` still forces a full cold read.
- Removed the blocking index-cache read from Hub startup; the same rebuild was
  already scheduled as a command, and the status bar shows `indexing` until it
  lands. The cache is also no longer written with indentation.
- Made search run on a 90 ms debounce instead of on every keystroke, so typing a
  query no longer pays a full scan of every indexed note body per character.
  `Enter` still applies the query immediately.
- Documented the trust boundaries and the detail `doctor --json` prints in
  [SECURITY.md](SECURITY.md).
- Added an activity digest: `s` in the Hub shows a four-week activity heatmap,
  a day streak and a standup summary for today or the past week, with `y`
  copying the standup Markdown to the clipboard. The same report is available
  headless as `herdr-logbook digest [--days N] [--json]`.
- Removed configuration keys that never affected runtime behavior; existing
  pre-release configurations now receive unknown-key warnings for those lines.
  Invalid `ui.theme` and `ui.preview_style` values are rejected instead of
  silently falling back.
- Added one-command Bash and PowerShell build/link scripts for contributors,
  structured real-host compatibility reports, and a pinned Staticcheck version
  in CI.

## v0.0.6 — 2026-07-30

An audit-hardening release: project resolution, capture and authoring, Hub responsiveness, search, and Markdown edge cases are more robust. Pre-release. macOS arm64 remains the only host verified against the checklist in [docs/herdr-compatibility.md](docs/herdr-compatibility.md), with WSL 2 (`linux/amd64`) reported working; not a stable release or a v0.1.0 platform-support claim.

- Fixed project resolution for repositories whose `origin` is a local path, `file://` URL, or another remote without a host; these now fall back to Git-common-directory or path identity instead of making every command fail.
- Fixed `Ctrl+E` so capture and authoring open the exact file written, including an existing monthly inbox and the in-place `now.md`.
- Kept the Hub responsive by caching rendered previews, avoiding an eager terminal-style probe, and moving note reloads, captures, and authoring writes off the Bubble Tea event loop. Preview-panel `j`/`k`/`g`/`G` now scroll without also changing the selected note.
- Reduced search allocations by matching note bodies case-insensitively in place, and kept snippets valid UTF-8 at truncation boundaries.
- Stopped Markdown heading markers from becoming tags, capped generated note and decision slugs at 80 runes, restored headers in empty inbox files, and preserved titles after very long Markdown lines.
- Completed CLI usage and keybind output, including project-filter key `p`, and restored cursor blinking when the standalone capture TUI opens.

## v0.0.5 — 2026-07-29

A platform-status update: WSL 2 is no longer listed as untested. Pre-release. macOS arm64 remains the only host verified against the checklist in [docs/herdr-compatibility.md](docs/herdr-compatibility.md); not a stable release or a v0.1.0 platform-support claim.

- Recorded a WSL 2 (Windows) report: the `linux/amd64` build runs against a real Herdr host. The compatibility matrix now distinguishes `verified` (macOS, checklist run) from `reported working` (WSL 2, hands-on user report with the distro, install path, and exercised actions not recorded). Both READMEs, the badge, the GoReleaser release footer, and the release checklist were reworded to match; the bug-report template lists WSL 2 as an OS example. Native Linux and native Windows (PowerShell) remain cross-compiled and unverified.
- Documented that WSL 2 users should take the Linux archive rather than the Windows one, since Herdr and the plugin run inside the WSL distro.

## v0.0.4 — 2026-07-28

The shortcut you open the Logbook with now closes it too, and Hub search stops serving stale results. Pre-release. Still verified only on macOS arm64 (see [docs/herdr-compatibility.md](docs/herdr-compatibility.md)); not a stable release or a v0.1.0 platform-support claim.

- The `open` and `capture` actions now toggle instead of stacking panes: invoking one while its pane is open but unfocused focuses that pane, and invoking it again from there closes it. Panes are matched by the label Herdr reports (`herdr pane list`); if the listing cannot be read, the action falls back to opening a pane as before.
- Documented how to update the plugin in both READMEs. Herdr has no `plugin update` command, so re-running `herdr plugin install` (or the script installer, or a pull plus rebuild for a linked checkout) is the update path.
- Fixed Hub search staying stale after captures, new notes, editor changes, and manual reloads. Search now updates without restarting Logbook, while overlapping index rebuilds are coalesced to avoid redundant full-store scans.
- Improved empty-state guidance across Hub scopes and failed searches so the UI shows the relevant action or index failure instead of suggesting an unrelated capture or reporting no matches from stale results.
- Fixed `Ctrl+E` in the current-task modal opening a freshly created monthly inbox instead of `now.md`. The Hub picked the editor target by looking for a note path it had not seen before, but `now.md` is rewritten in place and so never appears as a new path.
- Raised test coverage from 73% to 90.9% and lifted the CI coverage floor from 70% to 90%. Both README badges now match. New tests cover the Hub's key handling, note loading and classification, the search index, capture formatting, editor resolution, project resolution and registry, config validation, storage locking and atomic writes, and every documented CLI exit code.
- Extracted the Hub's note-authoring and editor-launch logic out of the Bubble Tea closures (`authorFromHub`, `editorCommandFor`) so both are testable without a terminal. No behaviour change.

## v0.0.3 — 2026-07-26

The active task becomes a first-class command, and switching tasks writes your work journal for you. Pre-release. Still verified only on macOS arm64 (see [docs/herdr-compatibility.md](docs/herdr-compatibility.md)); not a stable release or a v0.1.0 platform-support claim.

- Added the active-task workflow: `herdr-logbook now` prints the current task, `herdr-logbook now "TASK"` sets it, and `t` in the Hub opens the same modal. Switching tasks archives the one being replaced into the monthly inbox as `Task done: …`, which turns `now.md` into a work journal without any extra bookkeeping. Only the `## Current task` section of `now.md` is rewritten; every other section is preserved.
- Documented the active task in both READMEs (feature list, keybind tables, and a dedicated section) and added it to the `?` help screen and `herdr-logbook keybinds`.
- Demo GIF now ends on the active-task flow: `t`, type a task, `Ctrl+S`, with the displaced task visible in the Project Inbox as `Task done: …`.
- Fixed the standalone script installers (`curl … | bash`, `irm … | iex`): without a plugin checkout they now read the released version from the manifest on `main` and install the binary to `~/.local/bin` instead of failing on a missing `herdr-plugin.toml`.

## v0.0.2 — 2026-07-24

Documentation, dependency-hygiene, and a capture-modal rendering fix. Pre-release. Still verified only on macOS arm64 (see [docs/herdr-compatibility.md](docs/herdr-compatibility.md)); not a stable release or a v0.1.0 platform-support claim.

- Added a "How It Compares" section (Obsidian/Logseq, zk/nb, in-repo `TODO.md`) to both READMEs.
- Added `go install` as a standalone-CLI install path and an invitation for Linux/Windows platform-verification reports to both READMEs.
- Release pages now include install instructions and a checksum/platform-status note (GoReleaser header/footer).
- Bug report template now asks for `herdr-logbook doctor --json` output (paths and status only, never note content).
- Re-recorded the demo GIF to show the real Herdr flow: Claude Code in a pane, `prefix+m` splits in the Logbook Hub. `cassette.tape` now drives a throwaway, fully isolated Herdr session and cleans up after itself.
- Fixed the capture modal rendering: the box was two columns narrower than the textarea rows, so lipgloss re-wrapped them — text containing `-` visually jumped to the next line and the cursor-line highlight left artifacts. Data on disk was never affected.
- Reworked README with a header navbar, badges, and a section index; added a Czech translation (`README.cs.md`) with a language switcher.
- Added a Quick Start section and a demo GIF (`assets/demo.gif`, rendered from `cassette.tape`) to both READMEs.
- Corrected the Herdr prerequisite link to point at the real project ([herdr.dev](https://herdr.dev)) and added a Platform status callout scoping verified support to macOS arm64.
- Corrected the documented minimum Go version to match `go.mod`.
- Bumped transitive `golang.org/x` dependencies so `govulncheck` reports zero findings.
- Guarded the CodeQL workflow so CI stays green while the repo is private (runs automatically once public).
- Added a `CODE_OF_CONDUCT.md` (Contributor Covenant 2.1) and a `.github/FUNDING.yml` sponsor button.
- Added a test-coverage badge to both READMEs backed by a CI coverage floor that fails below 70%.
- Reworded the installer callout so it no longer implies verified support on Linux/Windows; only macOS (arm64) is verified against a real Herdr host.

## v0.0.1 — 2026-07-22

First pre-release. Verified against Herdr 0.7.5 on macOS arm64 only; other platforms are cross-compiled but untested (see [docs/herdr-compatibility.md](docs/herdr-compatibility.md)). Not a stable release and not a v0.1.0 platform-support claim.

- Added project resolution, central and repository-local stores, safe scaffolding, locks, and atomic writes.
- Added project, global, selected-text, and interactive capture workflows.
- Added the responsive Logbook Hub, Glamour preview, authoring, external editor integration, and cross-project search cache.
- Added diagnostics, release packaging, checksum-verifying installers, and multi-platform CI configuration.
