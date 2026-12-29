package visualize

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

func sampleCommits() []*models.Commit {
	base := time.Date(2026, 4, 14, 14, 0, 0, 0, time.UTC)
	return []*models.Commit{
		{
			Hash:      "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			ShortHash: "aaaaaaa",
			Author:    "Zoe | 张三",
			Email:     "zoe|test@example.com",
			Date:      base,
			Message:   `feat: pipe | C:\path "q" <script>alert(1)</script> 中文`,
			Parents:   []string{"p1111111", "p2222222"},
		},
		{
			Hash:      "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
			ShortHash: "bbbbbbb",
			Author:    "Alice, A",
			Email:     "alice@example.com",
			Date:      base.Add(-24 * time.Hour),
			Message:   "fix: second",
			Parents:   []string{"p1111111"},
		},
		{
			Hash:      "cccccccccccccccccccccccccccccccccccccccc",
			ShortHash: "ccccccc",
			Author:    "Zoe | 张三",
			Email:     "zoe|test@example.com",
			Date:      base.Add(-48 * time.Hour),
			Message:   "chore: third",
			Parents:   []string{},
		},
	}
}

func sampleStats() *models.Stats {
	s := models.NewStats()
	s.Calculate(sampleCommits())
	return s
}

func sampleBranchGraph() *models.BranchGraph {
	return &models.BranchGraph{
		CurrentBranch: "main",
		Branches: []*models.Branch{
			{Name: "main", IsCurrent: true, PointsTo: "aaaaaaaaaaaaaaaaaaaa", Upstream: "origin/main"},
			{Name: "feature/中文", PointsTo: "bbb"},
			{Name: "origin/main", IsRemote: true, PointsTo: "cccccccccccccccccccc"},
		},
	}
}

func mustRender(t *testing.T, name, out string, err error) string {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return out
}

func TestGraphRendererAllFormats(t *testing.T) {
	r := NewGraphRenderer(RenderOptions{Color: false})
	commits := sampleCommits()

	jsonOut, err := r.RenderJSON(commits)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	csvOut, err := r.RenderCSV(commits)
	if err != nil {
		t.Fatalf("RenderCSV: %v", err)
	}
	htmlOut, err := r.RenderHTML(commits)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	outputs := map[string]string{
		"ascii":    r.Render(commits),
		"compact":  r.RenderCompact(commits),
		"json":     jsonOut,
		"csv":      csvOut,
		"markdown": r.RenderMarkdown(commits),
		"html":     htmlOut,
	}
	for name, got := range outputs {
		if got == "" {
			t.Errorf("%s output is empty", name)
		}
		if strings.HasSuffix(got, "\n\n") {
			t.Errorf("%s ends with an extra blank line", name)
		}
	}

	var doc map[string]any
	if err := json.Unmarshal([]byte(outputs["json"]), &doc); err != nil {
		t.Fatalf("RenderJSON produced invalid JSON: %v", err)
	}
	if doc["schema_version"] != SchemaVersion {
		t.Errorf("schema_version = %v", doc["schema_version"])
	}
	records := doc["commits"].([]any)
	if len(records) != 3 {
		t.Errorf("got %d commit records", len(records))
	}
	first := records[0].(map[string]any)
	if first["email"] != "zoe|test@example.com" || len(first["parents"].([]any)) != 2 {
		t.Errorf("email/parents missing from JSON: %v", first)
	}
	if !strings.Contains(outputs["json"], `C:\\path`) {
		t.Error("backslashes were not escaped correctly in JSON")
	}

	rows, err := csv.NewReader(strings.NewReader(outputs["csv"])).ReadAll()
	if err != nil {
		t.Fatalf("RenderCSV produced invalid CSV: %v", err)
	}
	if len(rows) != 4 {
		t.Errorf("got %d CSV rows, want 4", len(rows))
	}
	if rows[1][3] != "zoe|test@example.com" {
		t.Errorf("CSV author column = %q", rows[1][3])
	}
	if strings.Contains(outputs["html"], "<script>alert(1)</script>") {
		t.Error("HTML output did not escape the commit message")
	}
	if !strings.Contains(outputs["html"], "title=") {
		t.Error("HTML output is missing the message tooltip")
	}
}

func TestGraphRendererEmpty(t *testing.T) {
	r := NewGraphRenderer(RenderOptions{Color: false})
	if got := r.Render(nil); got != "No commits to display" {
		t.Errorf("Render(nil) = %q", got)
	}
	if got := r.RenderCompact(nil); got != "No commits to display" {
		t.Errorf("RenderCompact(nil) = %q", got)
	}
	var doc map[string]any
	raw, err := r.RenderJSON(nil)
	if err != nil {
		t.Fatalf("RenderJSON(empty): %v", err)
	}
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatalf("empty RenderJSON is invalid: %v", err)
	}
	if len(doc["commits"].([]any)) != 0 {
		t.Error("empty RenderJSON should contain an empty commits array")
	}
	htmlOut, err := r.RenderHTML(nil)
	if err != nil {
		t.Fatalf("RenderHTML(empty): %v", err)
	}
	if !strings.Contains(htmlOut, "0") {
		t.Errorf("empty HTML = %q", htmlOut)
	}
}

func TestStatsRendererAllFormats(t *testing.T) {
	disabled := NewStatsRendererWithColor(false)
	enabled := NewStatsRenderer()
	stats := sampleStats()

	jsonOut, err := disabled.RenderJSON(stats)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	csvOut, err := disabled.RenderCSV(stats)
	if err != nil {
		t.Fatalf("RenderCSV: %v", err)
	}
	htmlOut, err := disabled.RenderHTML(stats)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	outputs := map[string]string{
		"ascii":     disabled.Render(stats),
		"by_author": disabled.RenderByAuthor(stats),
		"by_day":    disabled.RenderByDay(stats),
		"json":      jsonOut,
		"csv":       csvOut,
		"markdown":  disabled.RenderMarkdown(stats),
		"html":      htmlOut,
		"colored":   enabled.Render(stats),
	}
	for name, got := range outputs {
		if got == "" {
			t.Errorf("%s output is empty", name)
		}
	}
	if !strings.Contains(outputs["by_author"], "█") {
		t.Error("progress bars disappear when colors are disabled")
	}

	var doc map[string]any
	if err := json.Unmarshal([]byte(outputs["json"]), &doc); err != nil {
		t.Fatalf("stats RenderJSON produced invalid JSON: %v", err)
	}
	for _, key := range []string{"schema_version", "total_commits", "by_date", "by_hour", "by_day_of_week", "authors"} {
		if _, ok := doc[key]; !ok {
			t.Errorf("stats JSON missing %q", key)
		}
	}
	if doc["total_commits"].(float64) != 3 {
		t.Errorf("total_commits = %v", doc["total_commits"])
	}

	if _, err := csv.NewReader(strings.NewReader(outputs["csv"])).ReadAll(); err != nil {
		t.Fatalf("stats RenderCSV produced invalid CSV: %v", err)
	}
	if !strings.Contains(outputs["csv"], "day_of_week") {
		t.Error("stats CSV is missing weekday rows")
	}
	if strings.Contains(outputs["html"], "张三") && strings.Contains(outputs["html"], "<script>") {
		t.Error("HTML output escaped incorrectly")
	}
	if !strings.Contains(outputs["markdown"], "Zoe") {
		t.Error("Markdown output is missing authors")
	}
}

func TestStatsRendererEmpty(t *testing.T) {
	r := NewStatsRendererWithColor(false)
	stats := models.NewStats()
	jsonOut, err := r.RenderJSON(stats)
	if err != nil {
		t.Fatalf("RenderJSON(empty): %v", err)
	}
	csvOut, err := r.RenderCSV(stats)
	if err != nil {
		t.Fatalf("RenderCSV(empty): %v", err)
	}
	htmlOut, err := r.RenderHTML(stats)
	if err != nil {
		t.Fatalf("RenderHTML(empty): %v", err)
	}
	outputs := map[string]string{
		"ascii":    r.Render(stats),
		"by_day":   r.RenderByDay(stats),
		"json":     jsonOut,
		"csv":      csvOut,
		"markdown": r.RenderMarkdown(stats),
		"html":     htmlOut,
	}
	for name, got := range outputs {
		if got == "" {
			t.Errorf("%s output is empty", name)
		}
	}
	if strings.Contains(r.RenderByDay(stats), "No commits in this period") == false {
		t.Error("empty by-day section should state that no commits exist")
	}
}

func TestBranchRendererAllFormats(t *testing.T) {
	r := NewBranchGraphRenderer(RenderOptions{Color: false})
	graph := sampleBranchGraph()

	jsonOut, err := r.RenderJSON(graph)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	outputs := map[string]string{
		"ascii": r.Render(graph),
		"tree":  r.RenderASCII(graph),
		"json":  jsonOut,
	}
	for name, got := range outputs {
		if got == "" {
			t.Errorf("%s output is empty", name)
		}
	}
	if !strings.Contains(outputs["tree"], "bbb") {
		t.Error("short hashes should be rendered without panic")
	}

	var doc map[string]any
	if err := json.Unmarshal([]byte(outputs["json"]), &doc); err != nil {
		t.Fatalf("branch RenderJSON produced invalid JSON: %v", err)
	}
	if doc["schema_version"] != SchemaVersion || doc["current_branch"] != "main" {
		t.Errorf("branch JSON = %v", doc)
	}
	if len(doc["branches"].([]any)) != 3 {
		t.Error("branch JSON is missing branches")
	}

	empty := NewBranchGraphRenderer(RenderOptions{})
	if got := empty.Render(&models.BranchGraph{}); got != "No branches to display" {
		t.Errorf("Render(empty) = %q", got)
	}
	if got := empty.RenderASCII(&models.BranchGraph{}); got != "No branches to display" {
		t.Errorf("RenderASCII(empty) = %q", got)
	}
}

func TestColorSchemeCommitStylesAndBars(t *testing.T) {
	disabled := NewColorScheme(false)
	if disabled.Enabled {
		t.Error("NewColorScheme(false) should be disabled")
	}
	enabled := NewColorScheme(true)
	if !enabled.Enabled {
		t.Error("NewColorScheme(true) should be enabled")
	}

	messages := []string{
		"feat: x", "fix: x", "docs: x", "refactor: x", "chore: x", "ci: x",
		"test: x", "build: x", "perf: x", "style: x", "Merge branch 'x'", "plain message",
	}
	for _, msg := range messages {
		if got := disabled.GetCommitStyle(msg).Render(msg); got == "" {
			t.Errorf("GetCommitStyle(%q) rendered empty", msg)
		}
		if got := enabled.RenderCommitMessage(msg); got == "" {
			t.Errorf("RenderCommitMessage(%q) rendered empty", msg)
		}
	}

	if got := disabled.RenderBar(5, 10, 20); !strings.Contains(got, "█") || !strings.Contains(got, "░") {
		t.Errorf("RenderBar without colors = %q", got)
	}
	if got := disabled.RenderBar(0, 0, 10); got != "" {
		t.Errorf("RenderBar with zero total = %q", got)
	}
	if got := disabled.RenderBar(1, 10, 0); got != "" {
		t.Errorf("RenderBar with zero width = %q", got)
	}
	if got := disabled.RenderBar(20, 10, 10); !strings.Contains(got, "█") || strings.Contains(got, "░") {
		t.Errorf("RenderBar did not clamp the filled width: %q", got)
	}
}

func TestSerializationHelpers(t *testing.T) {
	if got := truncate("中文测试字符串", 5); got != "中..." {
		t.Errorf("truncate = %q", got)
	}
	if got := truncate("abcdef", 0); got != "abcdef" {
		t.Errorf("truncate with maxLen=0 = %q", got)
	}
	if got := truncate("abcdef", 2); got != "ab" {
		t.Errorf("truncate with maxLen=2 = %q", got)
	}
	if got := displayWidth("中文"); got != 4 {
		t.Errorf("displayWidth = %d, want 4", got)
	}
	if got := shortHash("abc"); got != "abc" {
		t.Errorf("shortHash(short) = %q", got)
	}
	if got := shortHash("12345678"); got != "1234567" {
		t.Errorf("shortHash(long) = %q", got)
	}
	if got := stripANSI("\x1b[31mred\x1b[0m"); got != "red" {
		t.Errorf("stripANSI = %q", got)
	}
	if got := escapeMarkdown("a|b\\c`d"); !strings.Contains(got, `\|`) || !strings.Contains(got, `\\`) {
		t.Errorf("escapeMarkdown = %q", got)
	}
	if got := padRight("a", 10); displayWidth(got) != 9 {
		t.Errorf("padRight width = %d", displayWidth(got))
	}
	if got := padRight("中文中文中文", 10); displayWidth(got) != 9 || got != "中文中..." {
		t.Errorf("padRight should clip to width-1: %q (width %d)", got, displayWidth(got))
	}
	if got := padRight("\x1b[31m中文中文中文\x1b[0m", 10); displayWidth(got) != 9 {
		t.Errorf("padRight ANSI width = %d (%q)", displayWidth(got), got)
	}
	if got := padTo("中文", 10); displayWidth(got) != 10 {
		t.Errorf("padTo width = %d", displayWidth(got))
	}
	if got := padTo(strings.Repeat("中", 10), 4); displayWidth(got) != 20 {
		t.Errorf("padTo should not truncate: %d", displayWidth(got))
	}
	// Long titles must not produce a negative repeat count.
	if got := centered(strings.Repeat("中", 100), 3); got == "" {
		t.Error("centered returned empty for a long title")
	}
}
