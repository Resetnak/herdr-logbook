package digest

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	md "github.com/Resetnak/herdr-logbook/internal/markdown"
)

// heatmapDays is the window the activity grid covers: four full weeks.
const heatmapDays = 28

type ActivityItem struct {
	Time    time.Time
	Summary string
	Project string
	Kind    string
	// TookMinutes is how long a "task" item was active, parsed from the inbox
	// heading's "Took:" metadata; 0 means the duration was not recorded.
	TookMinutes int
}

// FormatTook renders minutes for display ("45m", "2h 15m"); empty when unknown.
func FormatTook(minutes int) string {
	switch {
	case minutes < 1:
		return ""
	case minutes < 60:
		return fmt.Sprintf("%dm", minutes)
	default:
		return fmt.Sprintf("%dh %dm", minutes/60, minutes%60)
	}
}

// TrackedMinutes sums the recorded durations of the report's task items.
func TrackedMinutes(items []ActivityItem) int {
	total := 0
	for _, item := range items {
		if item.Kind == "task" {
			total += item.TookMinutes
		}
	}
	return total
}

type DayActivity struct {
	Date  string
	Count int
}

type DigestReport struct {
	Generated   time.Time
	Days        int
	Items       []ActivityItem
	CurrentTask string
	Project     string
	Branch      string
	Heatmap     []DayActivity
	Streak      int
	// AllProjects marks a report merged from every registered store; each item
	// then names its project.
	AllProjects bool `json:"all_projects,omitempty"`
}

// Store is one memory store to read: its root and the project name shown for it.
type Store struct {
	Root    string
	Project string
}

// Collect reads one store (inbox, decisions, now.md) and reports the activity
// of the last `days` calendar days plus a four-week heatmap of everything.
func Collect(storeRoot, projectName, branch string, days int) (DigestReport, error) {
	return collect([]Store{{Root: storeRoot, Project: projectName}}, projectName, branch, days)
}

// CollectAll merges several stores into one standup: items from every store,
// one heatmap and streak over all of them, and each store's current task.
func CollectAll(stores []Store, days int) (DigestReport, error) {
	report, err := collect(stores, "", "", days)
	report.AllProjects = true
	return report, err
}

func collect(stores []Store, projectName, branch string, days int) (DigestReport, error) {
	if days < 1 {
		days = 1
	}
	now := time.Now()
	// Calendar days, not a rolling 24h window, so "Today" / "This week" mean
	// what the labels say.
	cutoff := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(days - 1))

	counts := make(map[string]int)
	var items []ActivityItem
	record := func(item ActivityItem) {
		counts[item.Time.Format("2006-01-02")]++
		if !item.Time.Before(cutoff) {
			items = append(items, item)
		}
	}

	var currentTasks []string
	for _, store := range stores {
		for _, path := range markdownFiles(filepath.Join(store.Root, "inbox")) {
			for _, item := range parseInboxFile(path, store.Project) {
				record(item)
			}
		}
		for _, path := range markdownFiles(filepath.Join(store.Root, "decisions")) {
			if item, ok := parseDecisionFile(path, store.Project); ok {
				record(item)
			}
		}
		task := parseNowFile(filepath.Join(store.Root, "now.md"))
		if task == "" {
			continue
		}
		if len(stores) > 1 {
			// Name the project on the task's first line; later lines are its detail.
			first, rest, hasRest := strings.Cut(task, "\n")
			task = first + " (" + store.Project + ")"
			if hasRest {
				task += "\n" + rest
			}
		}
		currentTasks = append(currentTasks, task)
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Time.After(items[j].Time) })

	report := DigestReport{
		Generated:   now,
		Days:        days,
		Items:       items,
		CurrentTask: strings.Join(currentTasks, "\n"),
		Project:     projectName,
		Branch:      branch,
		Streak:      calculateStreak(counts, now),
	}
	for i := heatmapDays - 1; i >= 0; i-- {
		date := now.AddDate(0, 0, -i).Format("2006-01-02")
		report.Heatmap = append(report.Heatmap, DayActivity{Date: date, Count: counts[date]})
	}
	return report, nil
}

// FormatMarkdown formats the digest into standup markdown
func FormatMarkdown(report DigestReport) string {
	var sb strings.Builder
	dateStr := report.Generated.Format("2006-01-02")
	if report.AllProjects {
		sb.WriteString(fmt.Sprintf("## Standup — %s (all projects)\n\n", dateStr))
	} else {
		sb.WriteString(fmt.Sprintf("## Standup — %s\n\n", dateStr))
	}

	var completed, decisions []ActivityItem
	for _, item := range report.Items {
		if item.Kind == "task" || item.Kind == "capture" {
			completed = append(completed, item)
		} else if item.Kind == "decision" {
			decisions = append(decisions, item)
		}
	}

	if len(completed) > 0 {
		sb.WriteString("### ✅ Completed\n")
		for _, item := range completed {
			proj := ""
			if item.Project != "" && (report.AllProjects || item.Project != report.Project) {
				proj = fmt.Sprintf(" (%s)", item.Project)
			}
			if item.Kind == "task" {
				took := ""
				if label := FormatTook(item.TookMinutes); label != "" {
					took = " — " + label
				}
				sb.WriteString(fmt.Sprintf("- Task done: %s%s%s\n", item.Summary, proj, took))
			} else {
				sb.WriteString(fmt.Sprintf("- %s%s\n", item.Summary, proj))
			}
		}
		if total := TrackedMinutes(report.Items); total > 0 {
			sb.WriteString(fmt.Sprintf("\n⏱ Tracked: %s\n", FormatTook(total)))
		}
		sb.WriteString("\n")
	}

	if len(decisions) > 0 {
		sb.WriteString("### 🏗️ Decisions\n")
		for _, item := range decisions {
			proj := ""
			if item.Project != "" && (report.AllProjects || item.Project != report.Project) {
				proj = fmt.Sprintf(" (%s)", item.Project)
			}
			sb.WriteString(fmt.Sprintf("- ADR: %s%s\n", item.Summary, proj))
		}
		sb.WriteString("\n")
	}

	if report.CurrentTask != "" {
		sb.WriteString("### ⚡ Currently Working On\n")
		lines := strings.Split(report.CurrentTask, "\n")
		for _, l := range lines {
			if strings.TrimSpace(l) != "" {
				if strings.HasPrefix(l, "- ") {
					sb.WriteString(l + "\n")
				} else {
					sb.WriteString("- " + l + "\n")
				}
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString("---\n*Generated by Herdr Logbook*\n")
	return sb.String()
}

// calculateStreak counts consecutive days with activity ending today. An empty
// today does not break a streak that is still alive yesterday.
func calculateStreak(counts map[string]int, now time.Time) int {
	streak := 0
	// A streak can never be longer than the number of days that saw activity.
	for i := 0; i <= len(counts); i++ {
		if counts[now.AddDate(0, 0, -i).Format("2006-01-02")] > 0 {
			streak++
		} else if i > 0 {
			break
		}
	}
	return streak
}

func markdownFiles(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var paths []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			paths = append(paths, filepath.Join(dir, entry.Name()))
		}
	}
	return paths
}

// parseInboxFile reads a monthly inbox file written by internal/capture: each
// entry is a "## <timestamp>[ — metadata]" heading followed by the note body.
func parseInboxFile(path, projectName string) []ActivityItem {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}

	var items []ActivityItem
	var current *ActivityItem
	flush := func() {
		if current != nil {
			if current.Summary == "" {
				current.Summary = "(empty entry)"
			}
			items = append(items, *current)
			current = nil
		}
	}

	for _, line := range strings.Split(string(data), "\n") {
		if heading, ok := strings.CutPrefix(line, "## "); ok {
			flush()
			// "## 2026-07-30 14:20 — Branch: `main` — Took: 2h15m" — read the
			// duration, then drop the metadata suffix.
			took := 0
			if _, value, ok := strings.Cut(heading, " — Took: "); ok {
				if d, err := time.ParseDuration(strings.TrimSpace(value)); err == nil && d > 0 {
					took = int(d / time.Minute)
				}
			}
			if idx := strings.Index(heading, " —"); idx >= 0 {
				heading = heading[:idx]
			}
			parsed, err := time.ParseInLocation("2006-01-02 15:04", strings.TrimSpace(heading), time.Local)
			if err != nil {
				continue
			}
			current = &ActivityItem{Time: parsed, Project: projectName, Kind: "capture", TookMinutes: took}
			continue
		}
		// The summary is the first real line of the body; everything after it
		// only matters for the note itself.
		if current == nil || current.Summary != "" {
			continue
		}
		body := strings.TrimSpace(line)
		// Skip the metadata list and the fence a terminal capture opens with.
		if body == "" || strings.HasPrefix(body, "- Branch:") || strings.HasPrefix(body, "- Source:") || strings.HasPrefix(body, "``") {
			continue
		}
		// External editors bypass capture's control-character check; never let
		// a stored escape reach the terminal through the digest.
		body = md.StripTerminalControl(strings.TrimPrefix(body, "- "))
		if task, ok := strings.CutPrefix(body, "Task done: "); ok {
			current.Kind = "task"
			current.Summary = task
		} else {
			current.Summary = body
		}
	}
	flush()
	return items
}

func parseDecisionFile(path, projectName string) (ActivityItem, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ActivityItem{}, false
	}

	var title, dateStr string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "# Decision: ") {
			title = md.StripTerminalControl(strings.TrimPrefix(line, "# Decision: "))
		} else if strings.HasPrefix(line, "- Date: ") {
			dateStr = strings.TrimSpace(strings.TrimPrefix(line, "- Date: "))
		}
	}

	if title != "" && dateStr != "" {
		if t, err := time.ParseInLocation("2006-01-02", dateStr, time.Local); err == nil {
			return ActivityItem{
				Time:    t,
				Summary: title,
				Project: projectName,
				Kind:    "decision",
			}, true
		}
	}
	return ActivityItem{}, false
}

func parseNowFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	inTask := false
	var taskBody []string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "## Current task") {
			inTask = true
			continue
		} else if inTask && strings.HasPrefix(line, "## ") {
			break
		}
		if inTask {
			// Skip the invisible started-at marker nowfile stores under the task.
			if strings.HasPrefix(strings.TrimSpace(line), "<!--") {
				continue
			}
			taskBody = append(taskBody, line)
		}
	}
	return md.StripTerminalControl(strings.TrimSpace(strings.Join(taskBody, "\n")))
}
