package visualize

import (
	"strings"
	"testing"

	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

func verdictStats() *models.Stats {
	return &models.Stats{
		TotalCommits: 10,
		Authors: []*models.AuthorStats{
			{Name: "A", Email: "a@example.com", Commits: 10, Percent: "100.0%"},
		},
		ByAuthor:    map[string]int{"A": 10},
		ByDate:      map[string]int{"2026-11-12": 10},
		ByDayOfWeek: map[string]int{"Thursday": 10},
		ByHour:      map[int]int{10: 10},
		Insights: &models.Insights{
			TopAuthorShare:    100,
			Top3Share:         100,
			BusFactor:         1,
			TotalAuthors:      1,
			Recent30Days:      10,
			ActivityChangePct: 100,
			Weekly: []models.WeeklyActivity{
				{Week: "2026-11-07", Commits: 4},
				{Week: "2026-11-14", Commits: 6},
			},
			StaleBranches: []models.StaleBranch{
				{Name: "old/x", LastCommit: "2026-01-01", DaysStale: 100},
			},
			Churn:          &models.Churn{Added: 20, Deleted: 3, Files: 2},
			LongestGapDays: 45,
			MergeCount:     4,
			MergeRatio:     40,
		},
	}
}

func TestVerdictLines(t *testing.T) {
	lines := verdictLines(verdictStats().Insights)
	joined := strings.Join(lines, "\n")
	for _, marker := range []string{"[RISK]", "[UP]", "[WATCH]", "[INFO]"} {
		if !strings.Contains(joined, marker) {
			t.Errorf("verdict missing %q: %s", marker, joined)
		}
	}
	if !strings.Contains(joined, "old/x") || !strings.Contains(joined, "20") {
		t.Errorf("verdict missing stale/churn details: %s", joined)
	}

	healthy := &models.Insights{
		TotalAuthors: 4, BusFactor: 3, TopAuthorShare: 30,
		Recent30Days: 5, Previous30Days: 5, Weekly: []models.WeeklyActivity{},
	}
	healthyLines := strings.Join(verdictLines(healthy), "\n")
	if strings.Contains(healthyLines, "[RISK]") || !strings.Contains(healthyLines, "[OK]") {
		t.Errorf("healthy verdict = %s", healthyLines)
	}
	if verdictLines(nil) != nil || verdictLines(&models.Insights{}) != nil {
		t.Error("empty insights should not produce a verdict")
	}
}

func TestWrapText(t *testing.T) {
	parts := wrapText("one two three four five six seven eight nine ten", 12)
	if len(parts) < 2 {
		t.Fatalf("expected wrapping, got %v", parts)
	}
	for _, part := range parts {
		if displayWidth(part) > 12 {
			t.Errorf("line too wide: %q", part)
		}
	}
	if got := wrapText("short", 0); len(got) != 1 {
		t.Errorf("zero width should not split: %v", got)
	}
}

func TestRenderVerdictBox(t *testing.T) {
	out := NewStatsRendererWithColor(false).RenderVerdict(verdictStats())
	if !strings.Contains(out, "Verdict") || !strings.Contains(out, "[RISK]") {
		t.Errorf("verdict output = %q", out)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "│") && !strings.HasSuffix(line, "│") {
			t.Errorf("verdict row is not closed: %q", line)
		}
	}
	if got := NewStatsRendererWithColor(false).RenderVerdict(&models.Stats{}); got != "" {
		t.Errorf("nil insights should render nothing: %q", got)
	}
}

func TestVerdictAndChartsInReports(t *testing.T) {
	r := NewStatsRendererWithColor(false)
	stats := verdictStats()

	markdown := r.RenderMarkdown(stats)
	if !strings.Contains(markdown, "## Verdict") || !strings.Contains(markdown, "[RISK]") {
		t.Error("Markdown report missing verdict")
	}

	html, err := r.RenderHTML(stats)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	for _, marker := range []string{
		"Commits by Week", "Top Contributors", "chart-bar", "width: 100%", "[RISK]",
	} {
		if !strings.Contains(html, marker) {
			t.Errorf("HTML report missing %q", marker)
		}
	}
	if strings.Contains(html, "ZgotmplZ") {
		t.Error("template filtered a value (CSS context issue)")
	}
}

func TestChartBars(t *testing.T) {
	bars := weeklyBars([]models.WeeklyActivity{
		{Week: "a", Commits: 2}, {Week: "b", Commits: 4},
	})
	if len(bars) != 2 || bars[0].Width != 50 || bars[1].Width != 100 {
		t.Errorf("weekly bars = %+v", bars)
	}
	authors := make([]*models.AuthorStats, 8)
	for i := range authors {
		authors[i] = &models.AuthorStats{Name: "author", Commits: i + 1}
	}
	if got := contributorBars(authors); len(got) != 5 || got[4].Width != 100 {
		t.Errorf("contributor bars = %+v", got)
	}
	if got := scaleBars([]chartBar{{Label: "empty"}}); got[0].Width != 0 {
		t.Errorf("zero counts should stay at zero width: %+v", got)
	}
}
