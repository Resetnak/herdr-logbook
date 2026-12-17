package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Resetnak/herdr-logbook/internal/app"
	"github.com/Resetnak/herdr-logbook/internal/nowfile"
	"github.com/Resetnak/herdr-logbook/internal/project"
	"github.com/Resetnak/herdr-logbook/internal/storage"
)

func TestRunCompatibilityPrintsRedactedJSON(t *testing.T) {
	env := map[string]string{
		"HERDR_PLUGIN_ROOT":         "/tmp/plugin",
		"HERDR_PLUGIN_CONTEXT_JSON": `{"focused_pane_cwd":"/tmp/project","selected_text":"do not print me"}`,
	}
	var stdout, stderr bytes.Buffer

	code := run([]string{"compatibility"}, func(key string) string { return env[key] }, strings.NewReader(""), &stdout, &stderr)

	if code != 0 {
		t.Fatalf("run() code = %d, stderr = %q", code, stderr.String())
	}
	if strings.Contains(stdout.String(), "do not print me") {
		t.Fatalf("run() leaked selected text: %s", stdout.String())
	}
	for _, want := range []string{`"focused_pane_cwd": "/tmp/project"`, `"selected_text_present": true`, `"working_directory": "/tmp/project"`} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("run() output = %s, want %s", stdout.String(), want)
		}
	}
}

func TestRunCompatibilityRejectsMalformedContext(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"compatibility"}, func(key string) string {
		if key == "HERDR_PLUGIN_CONTEXT_JSON" {
			return "{broken"
		}
		return ""
	}, strings.NewReader(""), &stdout, &stderr)

	if code != 5 || !strings.Contains(stderr.String(), "HERDR_PLUGIN_CONTEXT_JSON") {
		t.Fatalf("run() code = %d, stderr = %q", code, stderr.String())
	}
}

func TestRunVersionAndInvalidCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"version"}, func(string) string { return "" }, strings.NewReader(""), &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "herdr-logbook dev") {
		t.Fatalf("version code = %d, stdout = %q", code, stdout.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"unknown"}, func(string) string { return "" }, strings.NewReader(""), &stdout, &stderr); code != 2 {
		t.Fatalf("invalid command code = %d, want 2", code)
	}
}

func TestRunResolveCWDUsesFocusedPane(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"resolve-cwd"}, func(key string) string {
		if key == "HERDR_PLUGIN_CONTEXT_JSON" {
			return `{"workspace_cwd":"/tmp/workspace","focused_pane_cwd":"/tmp/focused"}`
		}
		return ""
	}, strings.NewReader(""), &stdout, &stderr)

	if code != 0 || stdout.String() != "/tmp/focused\n" {
		t.Fatalf("resolve-cwd code = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}

func TestRunInitCentralIsIdempotentAndDoesNotWriteRepository(t *testing.T) {
	repo := t.TempDir()
	stateDir := t.TempDir()
	configDir := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": stateDir, "HERDR_PLUGIN_CONFIG_DIR": configDir}
	getenv := func(key string) string { return env[key] }
	var stdout, stderr bytes.Buffer

	code := run([]string{"init", "--storage", "central", "--project-root", repo}, getenv, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("init code = %d, stderr = %q", code, stderr.String())
	}
	projects, err := os.ReadDir(filepath.Join(stateDir, "store", "projects"))
	if err != nil || len(projects) != 1 {
		t.Fatalf("central projects = %#v, %v", projects, err)
	}
	store := filepath.Join(stateDir, "store", "projects", projects[0].Name())
	nowPath := filepath.Join(store, "now.md")
	if _, err := os.Stat(filepath.Join(store, "project.toml")); err != nil {
		t.Fatalf("project.toml missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(repo, ".herdr")); !os.IsNotExist(err) {
		t.Fatalf("central init wrote repository: %v", err)
	}
	if err := os.WriteFile(nowPath, []byte("# Keep me\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"init", "--storage", "central", "--project-root", repo}, getenv, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("second init code = %d, stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(nowPath)
	if err != nil || string(data) != "# Keep me\n" {
		t.Fatalf("second init now.md = %q, %v", data, err)
	}
}

func TestRunInitRepoPrintsIgnoreGuidance(t *testing.T) {
	repo := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	var stdout, stderr bytes.Buffer
	code := run([]string{"init", "--storage", "repo", "--project-root", repo}, func(key string) string { return env[key] }, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("init repo code = %d, stderr = %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(repo, ".herdr", "logbook", "now.md")); err != nil {
		t.Fatalf("repo now.md missing: %v", err)
	}
	if !strings.Contains(stdout.String(), ".herdr/logbook/") || !strings.Contains(stdout.String(), "may be committed") {
		t.Fatalf("repo init output = %q", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(repo, ".gitignore")); !os.IsNotExist(err) {
		t.Fatalf("repo init modified .gitignore: %v", err)
	}
}

func TestRunInitRepoGuidanceUsesConfiguredDirectory(t *testing.T) {
	repo := t.TempDir()
	configDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(configDir, "config.toml"), []byte("[storage]\nrepo_directory = \"private-memory\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": configDir}
	var stdout, stderr bytes.Buffer
	code := run([]string{"init", "--storage", "repo", "--project-root", repo}, func(key string) string { return env[key] }, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("init repo code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "private-memory/") || strings.Contains(stdout.String(), ".herdr/logbook/") {
		t.Fatalf("repo init output = %q", stdout.String())
	}
}

func TestRunPathsJSONReportsResolvedStore(t *testing.T) {
	repo := t.TempDir()
	stateDir := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": stateDir, "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	var stdout, stderr bytes.Buffer
	code := run([]string{"paths", "--json", "--project-root", repo}, func(key string) string { return env[key] }, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("paths code = %d, stderr = %q", code, stderr.String())
	}
	var result map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("paths JSON = %q: %v", stdout.String(), err)
	}
	if result["state_dir"] != stateDir || !strings.Contains(result["project_store"].(string), filepath.Join("store", "projects", "p_")) {
		t.Fatalf("paths result = %#v", result)
	}
}

func TestRunDoctorJSONRedactsSelectionAndRemoteCredentials(t *testing.T) {
	repo := t.TempDir()
	gitCommand(t, repo, "init")
	gitCommand(t, repo, "remote", "add", "origin", "https://user:secret@GitHub.COM/Org/Repo.git?token=secret")
	contextJSON, err := json.Marshal(map[string]string{
		"focused_pane_cwd": repo,
		"selected_text":    "private terminal output",
	})
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"HERDR_PLUGIN_STATE_DIR":    t.TempDir(),
		"HERDR_PLUGIN_CONFIG_DIR":   t.TempDir(),
		"HERDR_BIN_PATH":            filepath.Join(t.TempDir(), "missing-herdr"),
		"HERDR_PLUGIN_CONTEXT_JSON": string(contextJSON),
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"doctor", "--json", "--project-root", repo}, func(key string) string { return env[key] }, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("doctor code = %d, stderr = %q", code, stderr.String())
	}
	for _, secret := range []string{"private terminal output", "user:secret", "token=secret"} {
		if strings.Contains(stdout.String(), secret) || strings.Contains(stderr.String(), secret) {
			t.Fatalf("doctor leaked %q: stdout=%s stderr=%s", secret, stdout.String(), stderr.String())
		}
	}
	var result map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("doctor JSON = %q: %v", stdout.String(), err)
	}
	project := result["project"].(map[string]any)
	if project["remote_fingerprint"] != "github.com/Org/Repo" {
		t.Fatalf("doctor project = %#v", project)
	}
}

func gitCommand(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

func TestWaitForCloseKeepsPaneAliveWhenStdinIsEOF(t *testing.T) {
	started := time.Now()
	waitForClose(strings.NewReader(""), 20*time.Millisecond, time.Second)
	if elapsed := time.Since(started); elapsed < 15*time.Millisecond {
		t.Fatalf("waitForClose() returned after %s on EOF", elapsed)
	}
}

func TestWaitForCloseHonorsMinimumWhenInputArrivesImmediately(t *testing.T) {
	started := time.Now()
	waitForClose(strings.NewReader("\n"), 20*time.Millisecond, time.Second)
	if elapsed := time.Since(started); elapsed < 15*time.Millisecond {
		t.Fatalf("waitForClose() returned after %s on early input", elapsed)
	}
}

func TestRunCaptureProjectTextWritesMonthlyInbox(t *testing.T) {
	repo := t.TempDir()
	stateDir := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": stateDir, "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	var stdout, stderr bytes.Buffer
	code := run([]string{"capture", "--scope", "project", "--text", "remember this", "--project-root", repo, "--branch", "feature/login", "--source-cwd", "/workspace/api"}, func(key string) string { return env[key] }, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("capture code = %d, stderr = %q", code, stderr.String())
	}
	path := strings.TrimSpace(stdout.String())
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"remember this", "feature/login", "/workspace/api"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("capture data = %q, want %q", data, want)
		}
	}
}

func TestRunNowSetsTaskAndArchivesThePreviousOne(t *testing.T) {
	repo := t.TempDir()
	stateDir := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": stateDir, "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }
	logbook := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := run(args, getenv, strings.NewReader(""), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}

	// A successful query answers on stdout; scripts capturing it should not
	// have to look at stderr for the answer.
	code, out, stderr := logbook("now", "--project-root", repo)
	if code != 0 || !strings.Contains(out, "no current task set") {
		t.Fatalf("empty now code = %d, stdout = %q, stderr = %q", code, out, stderr)
	}

	code, stdout, stderr := logbook("now", "--project-root", repo, "Rotate the signing tokens")
	if code != 0 {
		t.Fatalf("set now code = %d, stderr = %q", code, stderr)
	}
	if strings.Contains(stdout, "archived:") {
		t.Fatalf("first task should not archive anything: %q", stdout)
	}
	nowPath := strings.TrimSpace(stdout)

	code, stdout, stderr = logbook("now", "--project-root", repo)
	if code != 0 || strings.TrimSpace(stdout) != "Rotate the signing tokens" {
		t.Fatalf("read now code = %d, stdout = %q, stderr = %q", code, stdout, stderr)
	}

	code, stdout, stderr = logbook("now", "--project-root", repo, "Write the release notes")
	if code != 0 || !strings.Contains(stdout, "archived: Rotate the signing tokens") {
		t.Fatalf("switch now code = %d, stdout = %q, stderr = %q", code, stdout, stderr)
	}

	data, err := os.ReadFile(nowPath)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	if !strings.Contains(content, "Write the release notes") || strings.Contains(content, "Rotate the signing tokens") {
		t.Fatalf("now.md = %q", content)
	}
	for _, want := range []string{"## Next steps", "## Blockers", "## Context"} {
		if !strings.Contains(content, want) {
			t.Fatalf("now.md dropped %q:\n%s", want, content)
		}
	}

	inbox := filepath.Join(filepath.Dir(nowPath), "inbox", time.Now().Format("2006-01")+".md")
	journal, err := os.ReadFile(inbox)
	if err != nil {
		t.Fatalf("read work journal: %v", err)
	}
	if !strings.Contains(string(journal), "Task done: Rotate the signing tokens") {
		t.Fatalf("work journal = %q", journal)
	}
}

func TestRunNowRecordsTaskDuration(t *testing.T) {
	repo := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }
	logbook := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := run(args, getenv, strings.NewReader(""), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}

	code, stdout, stderr := logbook("now", "--project-root", repo, "Rotate the signing tokens")
	if code != 0 {
		t.Fatalf("set now code = %d, stderr = %q", code, stderr)
	}
	nowPath := strings.TrimSpace(stdout)

	// Backdate the started-at marker so the switch records a real duration.
	content, err := os.ReadFile(nowPath)
	if err != nil {
		t.Fatalf("read now.md: %v", err)
	}
	started, ok := nowfile.StartedAt(string(content))
	if !ok {
		t.Fatalf("now.md is missing the started-at marker:\n%s", content)
	}
	backdated := strings.Replace(string(content),
		started.Format(time.RFC3339),
		started.Add(-135*time.Minute).Format(time.RFC3339), 1)
	if err := os.WriteFile(nowPath, []byte(backdated), 0o600); err != nil {
		t.Fatalf("backdate now.md: %v", err)
	}

	if code, _, stderr := logbook("now", "--project-root", repo, "Write the release notes"); code != 0 {
		t.Fatalf("switch now code = %d, stderr = %q", code, stderr)
	}

	inbox := filepath.Join(filepath.Dir(nowPath), "inbox", time.Now().Format("2006-01")+".md")
	journal, err := os.ReadFile(inbox)
	if err != nil {
		t.Fatalf("read work journal: %v", err)
	}
	if !strings.Contains(string(journal), " — Took: 2h15m") {
		t.Fatalf("work journal is missing the duration:\n%s", journal)
	}

	code, stdout, stderr = logbook("digest", "--project-root", repo)
	if code != 0 {
		t.Fatalf("digest code = %d, stderr = %q", code, stderr)
	}
	if !strings.Contains(stdout, "Task done: Rotate the signing tokens — 2h 15m") {
		t.Fatalf("digest is missing the per-task duration:\n%s", stdout)
	}
	if !strings.Contains(stdout, "⏱ Tracked: 2h 15m") {
		t.Fatalf("digest is missing the tracked total:\n%s", stdout)
	}
}

func TestRunDigestAllSpansProjects(t *testing.T) {
	root := t.TempDir()
	api, web := filepath.Join(root, "api"), filepath.Join(root, "web")
	for _, dir := range []string{api, web} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }
	logbook := func(stdin string, args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := run(args, getenv, strings.NewReader(stdin), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}

	if code, _, stderr := logbook("Postgres pool exhausted\n", "capture", "--stdin", "--project-root", api); code != 0 {
		t.Fatalf("capture api code = %d, stderr = %q", code, stderr)
	}
	if code, _, stderr := logbook("", "now", "--project-root", web, "Ship the docs"); code != 0 {
		t.Fatalf("now web code = %d, stderr = %q", code, stderr)
	}

	// Without --all the digest still covers one project.
	_, stdout, _ := logbook("", "digest", "--project-root", api)
	if strings.Contains(stdout, "Ship the docs") {
		t.Fatalf("digest without --all leaked another project:\n%s", stdout)
	}

	code, stdout, stderr := logbook("", "digest", "--all", "--project-root", api)
	if code != 0 {
		t.Fatalf("digest --all code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{"### api\n", "### web\n", "Postgres pool exhausted", "Ship the docs"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("digest --all missing %q:\n%s", want, stdout)
		}
	}

	code, stdout, stderr = logbook("", "digest", "--all", "--sort", "time", "--project-root", api)
	if code != 0 || strings.Contains(stdout, "### api\n") || !strings.Contains(stdout, "(api)") {
		t.Fatalf("digest --all --sort time code = %d, stderr = %q:\n%s", code, stderr, stdout)
	}

	code, stdout, stderr = logbook("", "digest", "--all", "--json", "--project-root", api)
	if code != 0 {
		t.Fatalf("digest --all --json code = %d, stderr = %q", code, stderr)
	}
	var multi struct {
		Projects []struct{ Project string } `json:"Projects"`
		Combined struct {
			Project string
			Heatmap []struct{ Count int }
		} `json:"Combined"`
	}
	if err := json.Unmarshal([]byte(stdout), &multi); err != nil {
		t.Fatalf("digest --all JSON = %q: %v", stdout, err)
	}
	if len(multi.Projects) != 2 || multi.Projects[0].Project != "api" || multi.Combined.Project != "All projects" || len(multi.Combined.Heatmap) != 28 {
		t.Fatalf("digest --all JSON = %+v", multi)
	}
}

func TestDigestStoresPutsTheCurrentProjectFirstAndSkipsGlobal(t *testing.T) {
	root := t.TempDir()
	dirs := map[string]string{}
	for _, name := range []string{"api", "web", "docs"} {
		dirs[name] = filepath.Join(root, name)
		if err := os.MkdirAll(dirs[name], 0o755); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }
	logbook := func(stdin string, args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := run(args, getenv, strings.NewReader(stdin), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}

	// web and docs are registered, in that order; api has never been written to.
	for _, name := range []string{"web", "docs"} {
		if code, _, stderr := logbook(name+" capture\n", "capture", "--stdin", "--project-root", dirs[name]); code != 0 {
			t.Fatalf("capture %s code = %d, stderr = %q", name, code, stderr)
		}
	}
	if code, _, stderr := logbook("Journal-only thought\n", "capture", "--stdin", "--scope", "global", "--project-root", dirs["web"]); code != 0 {
		t.Fatalf("global capture code = %d, stderr = %q", code, stderr)
	}

	state, failure := loadCore(dirs["api"], "", "", getenv)
	if failure != nil {
		t.Fatal(failure.err)
	}
	stores, err := digestStores(state)
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, store := range stores {
		names = append(names, store.Name)
		if strings.HasSuffix(store.Root, filepath.Join("store", "global")) {
			t.Errorf("the global journal is listed as a project: %+v", store)
		}
	}
	if len(stores) != 3 || names[0] != "api" || !stores[0].Keep || stores[0].Root != state.Layout.Root {
		t.Fatalf("stores = %v, want the unregistered current project first and kept", names)
	}
	for _, store := range stores[1:] {
		if store.Keep {
			t.Errorf("only the current project should be kept when quiet: %+v", store)
		}
	}
	if !slices.Contains(names, "web") || !slices.Contains(names, "docs") {
		t.Fatalf("stores = %v, want web and docs after api", names)
	}

	// The current project is not listed twice once it is registered too.
	if code, _, stderr := logbook("api capture\n", "capture", "--stdin", "--project-root", dirs["api"]); code != 0 {
		t.Fatalf("capture api code = %d, stderr = %q", code, stderr)
	}
	stores, err = digestStores(state)
	if err != nil {
		t.Fatal(err)
	}
	if len(stores) != 3 || stores[0].Name != "api" {
		t.Fatalf("stores after registering the current project = %+v, want 3 with api first", stores)
	}

	// And the global capture stays out of the cross-project standup.
	code, stdout, stderr := logbook("", "digest", "--all", "--project-root", dirs["api"])
	if code != 0 {
		t.Fatalf("digest --all code = %d, stderr = %q", code, stderr)
	}
	if strings.Contains(stdout, "Journal-only thought") {
		t.Fatalf("digest --all included the global journal:\n%s", stdout)
	}
	if strings.Index(stdout, "### api") > strings.Index(stdout, "### web") || !strings.Contains(stdout, "### docs") {
		t.Fatalf("digest --all headings are out of order or missing:\n%s", stdout)
	}
}

func TestRunDigestSortNeedsAll(t *testing.T) {
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }
	repo := t.TempDir()
	for _, args := range [][]string{
		{"digest", "--sort", "time", "--project-root", repo},
		{"digest", "--all", "--sort", "bogus", "--project-root", repo},
	} {
		var stdout, stderr bytes.Buffer
		if code := run(args, getenv, strings.NewReader(""), &stdout, &stderr); code != 2 || stderr.Len() == 0 {
			t.Fatalf("%v code = %d, stderr = %q", args, code, stderr.String())
		}
	}
}

func TestRunDigestReportsTodaysActivity(t *testing.T) {
	repo := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }
	logbook := func(stdin string, args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := run(args, getenv, strings.NewReader(stdin), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}

	if code, _, stderr := logbook("Postgres pool exhausted under load\n", "capture", "--stdin", "--project-root", repo); code != 0 {
		t.Fatalf("capture code = %d, stderr = %q", code, stderr)
	}
	if code, _, stderr := logbook("", "now", "--project-root", repo, "Rotate the signing tokens"); code != 0 {
		t.Fatalf("now code = %d, stderr = %q", code, stderr)
	}

	code, stdout, stderr := logbook("", "digest", "--project-root", repo)
	if code != 0 {
		t.Fatalf("digest code = %d, stderr = %q", code, stderr)
	}
	for _, want := range []string{"## Standup —", "Postgres pool exhausted under load", "Rotate the signing tokens"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("digest markdown missing %q:\n%s", want, stdout)
		}
	}

	code, stdout, stderr = logbook("", "digest", "--project-root", repo, "--days", "7", "--json")
	if code != 0 {
		t.Fatalf("digest --json code = %d, stderr = %q", code, stderr)
	}
	var report struct {
		Days    int `json:"Days"`
		Streak  int `json:"Streak"`
		Heatmap []struct {
			Date  string `json:"Date"`
			Count int    `json:"Count"`
		} `json:"Heatmap"`
	}
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("digest JSON = %q: %v", stdout, err)
	}
	if report.Days != 7 || report.Streak != 1 || len(report.Heatmap) != 28 {
		t.Fatalf("digest report = %+v", report)
	}
	if last := report.Heatmap[len(report.Heatmap)-1]; last.Date != time.Now().Format("2006-01-02") || last.Count == 0 {
		t.Fatalf("heatmap should end on today with activity, got %+v", last)
	}
}

func TestRunNowRejectsHeadingsAndEmptyInput(t *testing.T) {
	repo := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	var stdout, stderr bytes.Buffer
	code := run([]string{"now", "--project-root", repo, "## Blockers"}, func(key string) string { return env[key] }, strings.NewReader(""), &stdout, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "headings") {
		t.Fatalf("heading task code = %d, stderr = %q", code, stderr.String())
	}
}

func TestRunCaptureGlobalReadsStdin(t *testing.T) {
	stateDir := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": stateDir, "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	var stdout, stderr bytes.Buffer
	code := run([]string{"capture", "--scope", "global", "--stdin", "--project-root", t.TempDir()}, func(key string) string { return env[key] }, strings.NewReader("global note"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("capture code = %d, stderr = %q", code, stderr.String())
	}
	path := strings.TrimSpace(stdout.String())
	if !strings.Contains(path, filepath.Join("store", "global", "inbox")) {
		t.Fatalf("global capture path = %q", path)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "global note") {
		t.Fatalf("global capture data = %q, %v", data, err)
	}
}

func TestRunCaptureSelectedUsesRedactedContextOnlyForCapture(t *testing.T) {
	repo := t.TempDir()
	stateDir := t.TempDir()
	contextJSON, err := json.Marshal(map[string]string{
		"focused_pane_cwd": repo,
		"selected_text":    "line one\n```\nline two",
	})
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"HERDR_PLUGIN_STATE_DIR": stateDir, "HERDR_PLUGIN_CONFIG_DIR": t.TempDir(),
		"HERDR_PLUGIN_CONTEXT_JSON": string(contextJSON),
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"capture", "--selected", "--project-root", repo}, func(key string) string { return env[key] }, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("capture code = %d, stderr = %q", code, stderr.String())
	}
	data, err := os.ReadFile(strings.TrimSpace(stdout.String()))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Terminal capture") || !strings.Contains(string(data), "````text") {
		t.Fatalf("selected capture data = %q", data)
	}
}

func TestRunCaptureRejectsConflictingInputs(t *testing.T) {
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	var stdout, stderr bytes.Buffer
	code := run([]string{"capture", "--text", "note", "--stdin", "--project-root", t.TempDir()}, func(key string) string { return env[key] }, strings.NewReader("stdin"), &stdout, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "exactly one") {
		t.Fatalf("capture code = %d, stderr = %q", code, stderr.String())
	}
}

func TestRunCaptureWithoutSourceOpensTextareaAndSaves(t *testing.T) {
	repo := t.TempDir()
	stateDir := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": stateDir, "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	var stdout, stderr bytes.Buffer

	code := run(
		[]string{"capture", "--project-root", repo},
		func(key string) string { return env[key] },
		strings.NewReader("interactive note\x13"),
		&stdout,
		&stderr,
	)
	if code != 0 {
		t.Fatalf("interactive capture code = %d, stderr = %q", code, stderr.String())
	}

	matches, err := filepath.Glob(filepath.Join(stateDir, "store", "projects", "*", "inbox", "*.md"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("interactive capture files = %v, %v", matches, err)
	}
	data, err := os.ReadFile(matches[0])
	if err != nil || !strings.Contains(string(data), "interactive note") {
		t.Fatalf("interactive capture data = %q, %v", data, err)
	}
}

func TestRunDecisionCreatesTemplate(t *testing.T) {
	repo := t.TempDir()
	stateDir := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": stateDir, "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	var stdout, stderr bytes.Buffer
	code := run(
		[]string{"decision", "--title", "Use Redis", "--no-edit", "--project-root", repo},
		func(key string) string { return env[key] },
		strings.NewReader(""), &stdout, &stderr,
	)
	if code != 0 {
		t.Fatalf("decision code = %d, stderr = %q", code, stderr.String())
	}
	path := strings.TrimSpace(stdout.String())
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "# Decision: Use Redis") {
		t.Fatalf("decision data = %q, %v", data, err)
	}
}

func TestRunDecisionPromptsForATitleAndReportsEditorFailures(t *testing.T) {
	newEnv := func(extra map[string]string) func(string) string {
		env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
		maps.Copy(env, extra)
		return func(key string) string { return env[key] }
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"decision", "--no-edit", "--project-root", t.TempDir()},
		newEnv(nil), strings.NewReader("Use Redis\n"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("prompted decision code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Decision title: ") {
		t.Fatalf("no title prompt in stdout: %q", stdout.String())
	}
	path := strings.TrimSpace(strings.TrimPrefix(stdout.String(), "Decision title: "))
	if data, err := os.ReadFile(path); err != nil || !strings.Contains(string(data), "# Decision: Use Redis") {
		t.Fatalf("decision data = %q, %v", data, err)
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"decision", "--no-edit", "--project-root", t.TempDir()},
		newEnv(nil), strings.NewReader("   \n"), &stdout, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "decision title is required") {
		t.Fatalf("blank title code = %d, stderr = %q", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"decision", "--title", "Use Redis", "leftover"}, newEnv(nil), strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Fatalf("positional argument code = %d, want 2", code)
	}

	// Without --no-edit the resolved editor is executed; an unresolvable one is exit 6.
	stdout.Reset()
	stderr.Reset()
	code = run([]string{"decision", "--title", "Use Redis", "--project-root", t.TempDir()},
		newEnv(map[string]string{"EDITOR": "herdr-logbook-no-such-editor"}), strings.NewReader(""), &stdout, &stderr)
	if code != 6 {
		t.Fatalf("missing editor code = %d, stderr = %q", code, stderr.String())
	}
	// The decision exists by the time the editor runs; a failing editor must
	// not swallow the path the user needs to find the file.
	if data, err := os.ReadFile(strings.TrimSpace(stdout.String())); err != nil || !strings.Contains(string(data), "# Decision: Use Redis") {
		t.Fatalf("missing editor hid the decision path: stdout = %q, %v", stdout.String(), err)
	}

	if runtime.GOOS != "windows" {
		stdout.Reset()
		stderr.Reset()
		code = run([]string{"decision", "--title", "Use Redis", "--project-root", t.TempDir()},
			newEnv(map[string]string{"EDITOR": "false"}), strings.NewReader(""), &stdout, &stderr)
		if code != 6 {
			t.Fatalf("failing editor code = %d, stderr = %q", code, stderr.String())
		}
		if data, err := os.ReadFile(strings.TrimSpace(stdout.String())); err != nil || !strings.Contains(string(data), "# Decision: Use Redis") {
			t.Fatalf("failing editor hid the decision path: stdout = %q, %v", stdout.String(), err)
		}
	}

	if runtime.GOOS != "windows" {
		stdout.Reset()
		stderr.Reset()
		code = run([]string{"decision", "--title", "Use Redis", "--project-root", t.TempDir()},
			newEnv(map[string]string{"EDITOR": "true"}), strings.NewReader(""), &stdout, &stderr)
		if code != 0 {
			t.Fatalf("editor decision code = %d, stderr = %q", code, stderr.String())
		}
		if data, err := os.ReadFile(strings.TrimSpace(stdout.String())); err != nil || !strings.Contains(string(data), "# Decision: Use Redis") {
			t.Fatalf("edited decision data = %q, %v", data, err)
		}
	}
}

func TestPrintKeybindsListsEveryHubAction(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"keybinds"}, func(string) string { return "" }, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("keybinds code = %d, stderr = %q", code, stderr.String())
	}
	for _, want := range []string{"Navigation:", "Actions:", "t    set the current task", "a    cycle scope", "o    all projects: group by project / sort by time", "Ctrl+S", "e    edit in external editor", "x    delete selected note"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("keybinds output missing %q:\n%s", want, stdout.String())
		}
	}
}

func TestPathStateDistinguishesMissingAvailableAndReadOnly(t *testing.T) {
	dir := t.TempDir()
	if got := pathState(filepath.Join(dir, "gone")); got != "missing" {
		t.Fatalf("missing path = %q", got)
	}
	if got := pathState(dir); got != "available" {
		t.Fatalf("writable dir = %q", got)
	}

	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		return // directory permission bits are not enforced here
	}
	readOnly := filepath.Join(dir, "read-only")
	if err := os.Mkdir(readOnly, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(readOnly, 0o700) })
	if got := pathState(readOnly); got != "read-only" {
		t.Fatalf("read-only dir = %q", got)
	}
}

// hubState builds the coreState the Hub's action closures are given, so the n/d/t
// and e paths can be exercised without a terminal.
func hubState(t *testing.T, extraEnv map[string]string) (coreState, func(string) string) {
	t.Helper()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	maps.Copy(env, extraEnv)
	getenv := func(key string) string { return env[key] }
	state, failure := loadCore("", t.TempDir(), "", getenv)
	if failure != nil {
		t.Fatalf("loadCore: %v", failure.err)
	}
	if err := storage.WithLock(state.Layout.Lock, 2*time.Second, func() error { return storage.Initialize(state.Layout) }); err != nil {
		t.Fatal(err)
	}
	return state, getenv
}

func TestAuthorFromHubWritesNotesDecisionsAndTheCurrentTask(t *testing.T) {
	state, _ := hubState(t, nil)

	notePath, err := authorFromHub(state, "note", "Cache Policy")
	if err != nil {
		t.Fatalf("note: %v", err)
	}
	if want := filepath.Join(state.Layout.Notes, "cache-policy.md"); notePath != want {
		t.Fatalf("note path = %q, want %q", notePath, want)
	}
	if data, err := os.ReadFile(notePath); err != nil || !strings.Contains(string(data), "# Cache Policy") {
		t.Fatalf("note = %q, %v", data, err)
	}

	decisionPath, err := authorFromHub(state, "decision", "Use Redis")
	if err != nil {
		t.Fatalf("decision: %v", err)
	}
	decisions, err := filepath.Glob(filepath.Join(state.Layout.Decisions, "*use-redis.md"))
	if err != nil || len(decisions) != 1 || decisions[0] != decisionPath {
		t.Fatalf("decisions = %v (reported %q), %v", decisions, decisionPath, err)
	}

	if _, err := authorFromHub(state, "now", "Rotate the signing tokens"); err != nil {
		t.Fatalf("now: %v", err)
	}
	// Setting the current task rewrites now.md in place, so the reported path is
	// now.md itself — that is what the Hub hands to the editor on Ctrl+E.
	nowPath, err := authorFromHub(state, "now", "Ship the release")
	if err != nil {
		t.Fatalf("second now: %v", err)
	}
	if nowPath != state.Layout.Now {
		t.Fatalf("now path = %q, want %q", nowPath, state.Layout.Now)
	}
	nowData, err := os.ReadFile(state.Layout.Now)
	if err != nil || !strings.Contains(string(nowData), "Ship the release") {
		t.Fatalf("now.md = %q, %v", nowData, err)
	}
	// Switching tasks must have filed the displaced one into the monthly inbox.
	inbox := readAll(t, mustGlob(t, filepath.Join(state.Layout.Inbox, "*.md")))
	if !strings.Contains(inbox, "Task done: Rotate the signing tokens") {
		t.Fatalf("previous task was not archived:\n%s", inbox)
	}

	if _, err := authorFromHub(state, "now", "  "); err == nil {
		t.Fatal("authorFromHub accepted an empty task")
	}
	if _, err := authorFromHub(state, "note", "###"); err == nil {
		t.Fatal("authorFromHub accepted an unusable note title")
	}
}

func TestDeleteFromHubRemovesANoteAndRefusesNow(t *testing.T) {
	state, _ := hubState(t, nil)
	notePath, err := authorFromHub(state, "note", "Scratch")
	if err != nil {
		t.Fatal(err)
	}
	if err := deleteFromHub(state, app.Note{Type: app.NoteProjectNote, Path: notePath}); err != nil {
		t.Fatalf("delete note: %v", err)
	}
	if _, err := os.Lstat(notePath); !os.IsNotExist(err) {
		t.Fatalf("note still exists: %v", err)
	}
	if err := deleteFromHub(state, app.Note{Type: app.NoteNow, Path: state.Layout.Now}); err == nil {
		t.Fatal("deleteFromHub removed now.md")
	}
	if err := deleteFromHub(state, app.Note{Type: app.NoteProjectNote, Path: state.Layout.Now}); err == nil {
		t.Fatal("deleteFromHub removed now.md when typed as a generic note")
	}
	if _, err := os.Lstat(state.Layout.Now); err != nil {
		t.Fatalf("now.md was touched: %v", err)
	}
}

func TestLockForNoteUsesTheOwningStoreLock(t *testing.T) {
	state, _ := hubState(t, nil)
	globalNote := filepath.Join(state.StateDir, "store", "global", "notes", "global.md")
	if got, want := lockForNote(state, globalNote), filepath.Join(state.StateDir, "locks", "global.lock"); got != want {
		t.Fatalf("global lock = %q, want %q", got, want)
	}

	externalStore := filepath.Join(t.TempDir(), "external-store")
	registryPath, registryLock := registryPaths(state.StateDir)
	if err := project.UpdateRegistry(registryPath, registryLock, 2*time.Second,
		project.Project{ID: "external", Name: "external", Root: externalStore},
		"central", externalStore, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	externalNote := filepath.Join(externalStore, "notes", "external.md")
	if got, want := lockForNote(state, externalNote), filepath.Join(state.StateDir, "locks", "external.lock"); got != want {
		t.Fatalf("registered store lock = %q, want %q", got, want)
	}

	if got := lockForNote(state, filepath.Join(t.TempDir(), "outside.md")); got != state.Layout.Lock {
		t.Fatalf("fallback lock = %q, want %q", got, state.Layout.Lock)
	}
}

func TestEditorCommandForGuardsThePathAndResolvesTheEditor(t *testing.T) {
	state, getenv := hubState(t, map[string]string{"EDITOR": "logbook-test-editor"})
	editorPath := fakeEditor(t, "logbook-test-editor")

	note := filepath.Join(state.Layout.Notes, "cache.md")
	if err := os.WriteFile(note, []byte("# Cache\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	command, err := editorCommandFor(state, nil, getenv, note)
	if err != nil {
		t.Fatalf("editorCommandFor: %v", err)
	}
	if command.Path != editorPath || command.Args[len(command.Args)-1] != note {
		t.Fatalf("command = %q %q", command.Path, command.Args)
	}

	// An explicit argv overrides $EDITOR and keeps its own arguments.
	command, err = editorCommandFor(state, []string{editorPath, "--wait"}, getenv, note)
	if err != nil {
		t.Fatalf("explicit argv: %v", err)
	}
	if len(command.Args) != 3 || command.Args[1] != "--wait" || command.Args[2] != note {
		t.Fatalf("explicit argv command = %q", command.Args)
	}

	if _, err := editorCommandFor(state, nil, getenv, filepath.Join(t.TempDir(), "outside.md")); err == nil {
		t.Fatal("editorCommandFor accepted a note outside every store")
	}
	if _, err := editorCommandFor(state, []string{"herdr-logbook-no-such-editor"}, getenv, note); err == nil {
		t.Fatal("editorCommandFor accepted an unresolvable editor")
	}
}

// fakeEditor puts a no-op executable named name on PATH and returns its path.
func fakeEditor(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	script := "#!/bin/sh\nexit 0\n"
	if runtime.GOOS == "windows" {
		path += ".bat"
		script = "@echo off\r\n"
	}
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	resolved, err := exec.LookPath(name)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

func mustGlob(t *testing.T, pattern string) []string {
	t.Helper()
	matches, err := filepath.Glob(pattern)
	if err != nil || len(matches) == 0 {
		t.Fatalf("glob %q = %v, %v", pattern, matches, err)
	}
	return matches
}

func readAll(t *testing.T, paths []string) string {
	t.Helper()
	var combined strings.Builder
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		combined.Write(data)
	}
	return combined.String()
}

// A pipe that never delivers a newline or EOF (a supervisor holding stdin
// open) must not park `compatibility --wait` forever after the display timer.
func TestWaitForCloseReturnsWhenStdinNeverDelivers(t *testing.T) {
	blocked, _ := io.Pipe()
	done := make(chan struct{})
	go func() {
		waitForClose(blocked, 10*time.Millisecond, 50*time.Millisecond)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("waitForClose did not return after the grace period")
	}
}

// Asking for help is not an error: the usage goes to stdout and exits 0,
// unlike a bad invocation, which reports usage on stderr and exits 2.
func TestRunHelpPrintsUsageToStdoutAndExitsZero(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"-h"}, {"help"}} {
		var stdout, stderr bytes.Buffer
		if code := run(args, func(string) string { return "" }, strings.NewReader(""), &stdout, &stderr); code != 0 {
			t.Fatalf("run(%q) = %d, want 0 (stderr %q)", args, code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "usage:") {
			t.Fatalf("run(%q) stdout does not show usage: %q", args, stdout.String())
		}
	}
}

// Exit codes are part of the contract Herdr reads: 2 usage, 3 state resolution,
// 5 Herdr context.
func TestRunRejectsBadInvocationsWithTheDocumentedExitCodes(t *testing.T) {
	stateDir := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": stateDir, "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }

	usage := [][]string{
		{},
		{"bogus"},
		{"version", "extra"},
		{"resolve-cwd", "extra"},
		{"keybinds", "extra"},
		{"index"},
		{"index", "bogus"},
		{"index", "rebuild", "--nope"},
		{"capture", "--nope"},
		{"capture", "--scope", "sideways"},
		{"capture", "--text", "   "},
		{"decision", "--nope"},
		{"init", "--nope"},
		{"paths", "extra"},
		{"doctor", "extra"},
		{"now", "--nope"},
		{"tui", "extra"},
		{"compatibility", "--bogus"},
	}
	for _, args := range usage {
		var stdout, stderr bytes.Buffer
		if code := run(args, getenv, strings.NewReader(""), &stdout, &stderr); code != 2 {
			t.Fatalf("run(%q) = %d, want 2 (stderr %q)", args, code, stderr.String())
		}
	}

	// loadCore cannot resolve a store without the state directory Herdr provides.
	for _, args := range [][]string{{"paths"}, {"doctor"}, {"now"}} {
		var stdout, stderr bytes.Buffer
		code := run(args, func(string) string { return "" }, strings.NewReader(""), &stdout, &stderr)
		if code != 3 || !strings.Contains(stderr.String(), "HERDR_PLUGIN_STATE_DIR") {
			t.Fatalf("run(%q) without a state dir = %d, stderr %q", args, code, stderr.String())
		}
	}

	brokenContext := func(key string) string {
		if key == "HERDR_PLUGIN_CONTEXT_JSON" {
			return "{broken"
		}
		return env[key]
	}
	for _, args := range [][]string{{"resolve-cwd"}, {"capture", "--selected"}} {
		var stdout, stderr bytes.Buffer
		if code := run(args, brokenContext, strings.NewReader(""), &stdout, &stderr); code != 5 {
			t.Fatalf("run(%q) with a broken context = %d, want 5 (stderr %q)", args, code, stderr.String())
		}
	}
}

func TestRunEnforcesTheConfiguredCaptureSizeLimit(t *testing.T) {
	configDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(configDir, "config.toml"), []byte("[capture]\nmax_selection_bytes = 8\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": configDir}
	getenv := func(key string) string { return env[key] }
	repo := t.TempDir()

	var stdout, stderr bytes.Buffer
	code := run([]string{"capture", "--text", "far too long to fit", "--project-root", repo}, getenv, strings.NewReader(""), &stdout, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "exceeds limit") {
		t.Fatalf("oversize capture = %d, stderr %q", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"now", "--project-root", repo, "far too long to fit"}, getenv, strings.NewReader(""), &stdout, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "exceeds limit") {
		t.Fatalf("oversize task = %d, stderr %q", code, stderr.String())
	}
}

func TestRunCaptureReadsStdinAndRunIndexRebuildsTheCache(t *testing.T) {
	stateDir := t.TempDir()
	repo := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": stateDir, "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }

	var stdout, stderr bytes.Buffer
	code := run([]string{"capture", "--stdin", "--project-root", repo}, getenv, strings.NewReader("piped from a pipeline\n"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("stdin capture = %d, stderr %q", code, stderr.String())
	}
	inbox := readAll(t, mustGlob(t, filepath.Join(stateDir, "store", "projects", "*", "inbox", "*.md")))
	if !strings.Contains(inbox, "piped from a pipeline") {
		t.Fatalf("stdin capture missing from the inbox:\n%s", inbox)
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"index", "rebuild", "--project-root", repo}, getenv, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("index rebuild = %d, stderr %q", code, stderr.String())
	}
	cache, err := os.ReadFile(filepath.Join(stateDir, "cache", "index-v1.json"))
	if err != nil || !strings.Contains(string(cache), "piped from a pipeline") {
		t.Fatalf("rebuilt cache = %v", err)
	}
}

func TestRunPathsAndDoctorRenderPlainTextReports(t *testing.T) {
	repo := t.TempDir()
	emptyPath := t.TempDir() // no herdr on PATH, so inspectHerdr must report it as missing
	t.Setenv("PATH", emptyPath)
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }

	var stdout, stderr bytes.Buffer
	if code := run([]string{"paths", "--project-root", repo}, getenv, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("paths = %d, stderr %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), filepath.Join("store", "projects")) {
		t.Fatalf("paths text report = %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"doctor", "--project-root", repo}, getenv, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("doctor = %d, stderr %q", code, stderr.String())
	}
	for _, want := range []string{"Herdr Logbook", "project:", "store:", "editor:", "cache:"} {
		if !strings.Contains(stdout.String(), want) {
			t.Fatalf("doctor text report missing %q:\n%s", want, stdout.String())
		}
	}
}

func TestWaitForCloseReturnsAfterTheTimeout(t *testing.T) {
	start := time.Now()
	waitForClose(strings.NewReader("\n"), 20*time.Millisecond, time.Second)
	if elapsed := time.Since(start); elapsed < 20*time.Millisecond {
		t.Fatalf("waitForClose returned after %v, want at least the full timeout", elapsed)
	}
	// A reader that never delivers a line must still be released by the timer.
	waitForClose(strings.NewReader(""), 20*time.Millisecond, time.Second)
}

// firstLine shortens a multi-line task for the "archived: …" confirmation, marking
// the elision with an ellipsis; single-line input is passed through untouched.
func TestFirstLineTruncatesAtTheFirstNewline(t *testing.T) {
	cases := map[string]string{
		"Rotate the signing tokens":        "Rotate the signing tokens",
		"Rotate the tokens\nand the certs": "Rotate the tokens …",
		"\nleading newline":                " …",
	}
	for input, want := range cases {
		if got := firstLine(input); got != want {
			t.Fatalf("firstLine(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestRunTUIRejectsInvalidView(t *testing.T) {
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	var stdout, stderr bytes.Buffer
	code := run([]string{"tui", "--view", "sideways", "--project-root", t.TempDir()}, func(key string) string { return env[key] }, strings.NewReader("q"), &stdout, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "now, project, global, or all") {
		t.Fatalf("tui code = %d, stderr = %q", code, stderr.String())
	}
}

func TestRunTUIStartsAndExitsOnQ(t *testing.T) {
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	var stdout, stderr bytes.Buffer
	code := run([]string{"tui", "--view", "now", "--project-root", t.TempDir()}, func(key string) string { return env[key] }, strings.NewReader("q"), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("tui code = %d, stderr = %q", code, stderr.String())
	}
	time.Sleep(100 * time.Millisecond)
}

func TestRunIndexRebuildScansRegisteredStores(t *testing.T) {
	repo := t.TempDir()
	stateDir := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": stateDir, "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }
	var stdout, stderr bytes.Buffer
	if code := run([]string{"init", "--project-root", repo}, getenv, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("init code = %d, stderr = %q", code, stderr.String())
	}
	projects, err := os.ReadDir(filepath.Join(stateDir, "store", "projects"))
	if err != nil || len(projects) != 1 {
		t.Fatalf("project stores = %v, %v", projects, err)
	}
	notePath := filepath.Join(stateDir, "store", "projects", projects[0].Name(), "notes", "cache.md")
	if err := os.WriteFile(notePath, []byte("# Cache policy\nBound entries."), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"index", "rebuild", "--project-root", repo}, getenv, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("index rebuild code = %d, stderr = %q", code, stderr.String())
	}
	cachePath := filepath.Join(stateDir, "cache", "index-v1.json")
	data, err := os.ReadFile(cachePath)
	if err != nil || !strings.Contains(string(data), "Cache policy") {
		t.Fatalf("cache data = %q, %v", data, err)
	}
}

func TestValidateEditableNoteAcceptsOnlyMarkdownInsideRegisteredStores(t *testing.T) {
	stateDir := t.TempDir()
	projectRoot := filepath.Join(stateDir, "store", "projects", "api")
	globalRoot := filepath.Join(stateDir, "store", "global")
	registered := filepath.Join(t.TempDir(), "external-store")
	outside := t.TempDir()

	for _, dir := range []string{filepath.Join(projectRoot, "notes"), globalRoot, registered, outside} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	registryPath, registryLock := registryPaths(stateDir)
	err := project.UpdateRegistry(registryPath, registryLock, 2*time.Second,
		project.Project{ID: "external", Name: "external", Root: registered},
		"central", registered, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}

	state := coreState{StateDir: stateDir, Layout: storage.Layout{Root: projectRoot}}

	write := func(path string) string {
		if err := os.WriteFile(path, []byte("# Note\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}

	accepted := map[string]string{
		"project store": write(filepath.Join(projectRoot, "notes", "note.md")),
		"global store":  write(filepath.Join(globalRoot, "note.md")),
		"registered":    write(filepath.Join(registered, "note.md")),
		"uppercase ext": write(filepath.Join(projectRoot, "notes", "note.MD")),
	}
	for name, path := range accepted {
		if err := validateEditableNote(state, path); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}

	rejected := map[string]struct{ path, want string }{
		"missing":       {filepath.Join(projectRoot, "notes", "gone.md"), "open note for editing"},
		"directory":     {filepath.Join(projectRoot, "notes"), "not a regular Markdown file"},
		"not markdown":  {write(filepath.Join(projectRoot, "notes", "note.txt")), "not a regular Markdown file"},
		"outside roots": {write(filepath.Join(outside, "note.md")), "outside registered memory stores"},
		"traversal":     {filepath.Join(projectRoot, "notes", "..", "..", "..", "..", "escape.md"), "open note for editing"},
	}
	for name, test := range rejected {
		err := validateEditableNote(state, test.path)
		if err == nil {
			t.Fatalf("%s: expected an error", name)
		}
		if !strings.Contains(err.Error(), test.want) {
			t.Fatalf("%s: error = %v, want %q", name, err, test.want)
		}
	}

	if runtime.GOOS != "windows" {
		link := filepath.Join(projectRoot, "notes", "link.md")
		if err := os.Symlink(accepted["project store"], link); err != nil {
			t.Fatal(err)
		}
		if err := validateEditableNote(state, link); err == nil {
			t.Fatal("symlink was accepted for editing")
		}
	}
}

func TestAppendCaptureGuardsEmptyTextAndRoutesTheGlobalInbox(t *testing.T) {
	state, _ := hubState(t, nil)

	if _, err := appendCapture(state, "   \n\t", false, false, "", ""); err == nil ||
		!strings.Contains(err.Error(), "capture text is empty") {
		t.Fatalf("appendCapture() empty error = %v", err)
	}

	path, err := appendCapture(state, "global thought", true, false, "", "")
	if err != nil {
		t.Fatal(err)
	}
	globalInbox := filepath.Join(state.StateDir, "store", "global", "inbox")
	if filepath.Dir(path) != globalInbox {
		t.Fatalf("global capture landed in %q, want a file under %q", path, globalInbox)
	}
	if !strings.Contains(readAll(t, []string{path}), "global thought") {
		t.Fatalf("global inbox %q is missing the capture", path)
	}
}

// failingWriter stands in for a closed pipe: every diagnostic must report the
// broken stdout instead of exiting successfully.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("stdout is closed") }

func TestJSONReportsFailLoudlyWhenStdoutIsBroken(t *testing.T) {
	stateDir := t.TempDir()
	getenv := func(key string) string {
		if key == "HERDR_PLUGIN_STATE_DIR" {
			return stateDir
		}
		return ""
	}
	root := t.TempDir()

	for _, args := range [][]string{
		{"compatibility"},
		{"paths", "--json", "--project-root", root},
		{"doctor", "--json", "--project-root", root},
	} {
		var stderr bytes.Buffer
		if code := run(args, getenv, strings.NewReader(""), failingWriter{}, &stderr); code != 1 {
			t.Fatalf("%v with a broken stdout = %d, stderr = %q", args, code, stderr.String())
		}
	}

	// index rebuild must surface the missing state directory as a context failure.
	var stderr bytes.Buffer
	if code := run([]string{"index", "rebuild", "--project-root", root},
		func(string) string { return "" }, strings.NewReader(""), &bytes.Buffer{}, &stderr); code != 3 {
		t.Fatalf("index rebuild without a state directory = %d", code)
	}
}

// The usage line is the only discovery path for someone who typed the command
// wrong, so it has to name every subcommand run accepts.
func TestUsageListsEverySubcommandAndKeybindsReportsBadArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(nil, func(string) string { return "" }, strings.NewReader(""), &stdout, &stderr); code != 2 {
		t.Fatalf("empty args code = %d, want 2", code)
	}
	usage := stderr.String()
	for _, want := range []string{"tui", "capture", "decision", "now", "digest", "search", "init", "paths", "doctor", "index rebuild", "keybinds", "compatibility", "resolve-cwd", "version"} {
		if !strings.Contains(usage, want) {
			t.Fatalf("usage does not mention %q: %s", want, usage)
		}
	}

	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"keybinds", "--json"}, func(string) string { return "" }, strings.NewReader(""), &stdout, &stderr); code != 2 {
		t.Fatalf("keybinds with an argument code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage:") {
		t.Fatalf("keybinds rejected an argument without printing usage: %q", stderr.String())
	}
}

// The Hub advertises p as the project filter, so the CLI list must match.
func TestPrintKeybindsCoversTheProjectFilter(t *testing.T) {
	var out bytes.Buffer
	printKeybinds(&out)
	if !strings.Contains(out.String(), "p ") {
		t.Fatalf("keybinds do not mention the project filter:\n%s", out.String())
	}
}

// search is the read surface agents get instead of the TUI (issue #19): it must
// stay machine-readable, filterable, and free of note bodies.
func TestRunSearchJSONIsANarrowFilterableReadSurface(t *testing.T) {
	repo := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }
	logbook := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := run(args, getenv, strings.NewReader(""), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}

	for _, args := range [][]string{
		{"capture", "--project-root", repo, "--text", "token rotation is broken in staging"},
		{"capture", "--project-root", repo, "--scope", "global", "--text", "renew the domain"},
		{"decision", "--project-root", repo, "--no-edit", "--title", "Use opaque refresh tokens"},
	} {
		if code, _, stderr := logbook(args...); code != 0 {
			t.Fatalf("%v code = %d, stderr = %q", args, code, stderr)
		}
	}

	decode := func(t *testing.T, args ...string) searchReport {
		t.Helper()
		code, stdout, stderr := logbook(args...)
		if code != 0 {
			t.Fatalf("%v code = %d, stderr = %q", args, code, stderr)
		}
		var report searchReport
		if err := json.Unmarshal([]byte(stdout), &report); err != nil {
			t.Fatalf("search JSON = %q: %v", stdout, err)
		}
		if report.Count != len(report.Results) {
			t.Fatalf("count %d does not match %d results", report.Count, len(report.Results))
		}
		return report
	}

	report := decode(t, "search", "--project-root", repo, "--json", "opaque refresh tokens")
	if len(report.Results) == 0 || report.Query != "opaque refresh tokens" {
		t.Fatalf("search report = %+v", report)
	}
	first := report.Results[0]
	if first.Type != "decision" || first.Title != "Decision: Use opaque refresh tokens" || first.Score <= 0 {
		t.Fatalf("first hit = %+v", first)
	}
	if first.ProjectID == "" || first.ProjectName == "" || first.Modified.IsZero() {
		t.Fatalf("first hit is missing identity or timestamp: %+v", first)
	}
	// No note bodies: the Markdown on disk stays the way to read a note.
	var raw map[string]any
	_, stdout, _ := logbook("search", "--project-root", repo, "--json", "opaque")
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		t.Fatal(err)
	}
	hit := raw["results"].([]any)[0].(map[string]any)
	for _, forbidden := range []string{"content", "body", "tags"} {
		if _, present := hit[forbidden]; present {
			t.Fatalf("search --json leaked %q: %v", forbidden, hit)
		}
	}

	if report := decode(t, "search", "--project-root", repo, "--json", "--type", "decision", "token"); len(report.Results) != 1 {
		t.Fatalf("--type decision returned %d results: %+v", len(report.Results), report.Results)
	}
	// The global capture lives outside the project, so --project current hides it.
	if report := decode(t, "search", "--project-root", repo, "--json", "--project", "current", "domain"); len(report.Results) != 0 {
		t.Fatalf("--project current leaked a global note: %+v", report.Results)
	}
	if report := decode(t, "search", "--project-root", repo, "--json", "--project", "global", "domain"); len(report.Results) != 1 {
		t.Fatalf("--project global returned %d results", len(report.Results))
	}
	if report := decode(t, "search", "--project-root", repo, "--json", "--limit", "1", "token"); len(report.Results) != 1 {
		t.Fatalf("--limit 1 returned %d results", len(report.Results))
	}
	// An empty result set is a normal answer, not a failure.
	if report := decode(t, "search", "--project-root", repo, "--json", "nothingmatchesthis"); len(report.Results) != 0 {
		t.Fatalf("nonsense query matched: %+v", report.Results)
	}

	// Without --json a human gets one greppable line per hit, path last.
	code, stdout, stderr := logbook("search", "--project-root", repo, "opaque refresh tokens")
	if code != 0 {
		t.Fatalf("plain search code = %d, stderr = %q", code, stderr)
	}
	line := strings.SplitN(stdout, "\n", 2)[0]
	if !strings.Contains(line, "Decision: Use opaque refresh tokens") || !strings.Contains(line, "decision") ||
		!strings.HasSuffix(line, ".md") {
		t.Fatalf("plain search line = %q", line)
	}
	if _, stdout, _ := logbook("search", "--project-root", repo, "nothingmatchesthis"); !strings.Contains(stdout, "no matches") {
		t.Fatalf("empty plain search printed %q", stdout)
	}

	for _, args := range [][]string{
		{"search", "--project-root", repo},
		{"search", "--project-root", repo, "--limit", "0", "token"},
		{"search", "--project-root", repo, "--type", "invented", "token"},
	} {
		if code, _, stderr := logbook(args...); code != 2 || stderr == "" {
			t.Fatalf("%v code = %d, stderr = %q, want 2 with a message", args, code, stderr)
		}
	}
}

// Flag parsing stops at the first positional, so flags written after the text
// used to be folded into it and the project resolved from the process
// directory — a silent write into a store the user never asked for.
func TestTextCommandsRefuseFlagsWrittenAfterTheText(t *testing.T) {
	repo := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }
	logbook := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := run(args, getenv, strings.NewReader(""), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}

	for _, args := range [][]string{
		{"now", "rotate the signing tokens", "--project-root", repo},
		{"capture", "rotate the signing tokens", "--project-root", repo},
		{"search", "rotate", "--project-root", repo},
		{"decision", "rotate", "--project-root", repo},
	} {
		code, _, stderr := logbook(args...)
		if code != 2 || !strings.Contains(stderr, "flags must come before the text") {
			t.Fatalf("%v code = %d, stderr = %q", args, code, stderr)
		}
	}

	// -- still passes text that legitimately starts with a dash.
	if code, _, stderr := logbook("now", "--project-root", repo, "--", "-1 flaky test to chase"); code != 0 {
		t.Fatalf("now with -- code = %d, stderr = %q", code, stderr)
	}
	code, stdout, stderr := logbook("now", "--project-root", repo)
	if code != 0 || !strings.Contains(stdout, "-1 flaky test to chase") {
		t.Fatalf("now readback code = %d, stdout = %q, stderr = %q", code, stdout, stderr)
	}
}

// `capture "quick thought"` is the first thing anyone types; it used to exit 2
// in total silence.
func TestRunCaptureAcceptsPositionalTextAndReportsBadArguments(t *testing.T) {
	repo := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }
	logbook := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := run(args, getenv, strings.NewReader(""), &stdout, &stderr)
		return code, stdout.String(), stderr.String()
	}

	code, stdout, stderr := logbook("capture", "--project-root", repo, "Postgres pool exhausted under load")
	if code != 0 {
		t.Fatalf("positional capture code = %d, stderr = %q", code, stderr)
	}
	written, err := os.ReadFile(strings.TrimSpace(stdout))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(written), "Postgres pool exhausted under load") {
		t.Fatalf("capture did not store the positional text:\n%s", written)
	}

	if code, _, stderr := logbook("capture", "--project-root", repo, "--text", "one", "two"); code != 2 ||
		!strings.Contains(stderr, "exactly one of") {
		t.Fatalf("conflicting capture input code = %d, stderr = %q", code, stderr)
	}

	// decision takes its title the same way, so the three text commands agree.
	code, stdout, stderr = logbook("decision", "--project-root", repo, "--no-edit", "Use opaque refresh tokens")
	if code != 0 || !strings.HasSuffix(strings.TrimSpace(stdout), "use-opaque-refresh-tokens.md") {
		t.Fatalf("positional decision code = %d, stdout = %q, stderr = %q", code, stdout, stderr)
	}
	if code, _, stderr := logbook("decision", "--project-root", repo, "--no-edit", "--title", "one", "two"); code != 2 ||
		!strings.Contains(stderr, "either as TITLE or --title") {
		t.Fatalf("conflicting decision title code = %d, stderr = %q", code, stderr)
	}

	// A subcommand that takes no positionals must say so instead of exiting mute.
	if code, _, stderr := logbook("digest", "--project-root", repo, "bogus"); code != 2 ||
		!strings.Contains(stderr, "no positional arguments") {
		t.Fatalf("digest with a stray argument code = %d, stderr = %q", code, stderr)
	}
}

// Asking for help is not a usage error, whichever subcommand you ask.
func TestSubcommandHelpExitsZero(t *testing.T) {
	getenv := func(string) string { return "" }
	for _, name := range []string{"capture", "decision", "now", "digest", "search", "init", "paths", "doctor", "tui"} {
		var stdout, stderr bytes.Buffer
		if code := run([]string{name, "--help"}, getenv, strings.NewReader(""), &stdout, &stderr); code != 0 {
			t.Fatalf("%s --help code = %d, want 0", name, code)
		}
		if stdout.Len()+stderr.Len() == 0 {
			t.Fatalf("%s --help printed nothing", name)
		}
	}
}

// `git init` and then `git remote add origin` change the project's identity; the notes
// already stored under the old one must stay with the project.
func TestTheStoreFollowsTheProjectWhenItGainsGitAndAnOrigin(t *testing.T) {
	repo := t.TempDir()
	env := map[string]string{"HERDR_PLUGIN_STATE_DIR": t.TempDir(), "HERDR_PLUGIN_CONFIG_DIR": t.TempDir()}
	getenv := func(key string) string { return env[key] }
	logbook := func(args ...string) (int, string) {
		var stdout, stderr bytes.Buffer
		code := run(args, getenv, strings.NewReader(""), &stdout, &stderr)
		return code, stdout.String() + stderr.String()
	}

	if code, out := logbook("now", "--project-root", repo, "Ship the importer"); code != 0 {
		t.Fatalf("now: %d %s", code, out)
	}
	gitCommand(t, repo, "init", "-q")
	if _, out := logbook("now", "--project-root", repo); !strings.Contains(out, "Ship the importer") {
		t.Fatalf("after git init the task is gone: %s", out)
	}
	gitCommand(t, repo, "remote", "add", "origin", "git@github.com:me/repo.git")
	if _, out := logbook("now", "--project-root", repo); !strings.Contains(out, "Ship the importer") {
		t.Fatalf("after adding origin the task is gone: %s", out)
	}
}
