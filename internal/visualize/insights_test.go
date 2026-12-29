package visualize

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

func insightsSample() *models.Stats {
	stats := sampleStats()
	stats.Insights.Churn = &models.Churn{Added: 10, Deleted: 2, Files: 3}
	stats.Insights.StaleBranches = []models.StaleBranch{
		{Name: "old/feature", LastCommit: "2026-01-01", DaysStale: 100},
	}
	return stats
}

func TestRenderInsightsASCII(t *testing.T) {
	out := NewStatsRendererWithColor(false).RenderInsights(insightsSample())
	for _, label := range []string{"Top author share", "Bus factor", "Merge commits", "Churn", "Stale branches"} {
		if !strings.Contains(out, label) {
			t.Errorf("insights output missing %q", label)
		}
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "│") && !strings.HasSuffix(line, "│") {
			t.Errorf("insights row is not closed: %q", line)
		}
	}
	if got := NewStatsRendererWithColor(false).RenderInsights(&models.Stats{}); got != "" {
		t.Errorf("nil insights should render nothing, got %q", got)
	}
}

func TestRenderInsightsInAllFormats(t *testing.T) {
	r := NewStatsRendererWithColor(false)
	stats := insightsSample()

	rawJSON, err := r.RenderJSON(stats)
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &doc); err != nil {
		t.Fatalf("stats JSON invalid: %v", err)
	}
	insights := doc["insights"].(map[string]any)
	for _, key := range []string{"bus_factor", "top_author_share", "weekly", "churn", "stale_branches"} {
		if _, ok := insights[key]; !ok {
			t.Errorf("JSON insights missing %q", key)
		}
	}

	rawCSV, err := r.RenderCSV(stats)
	if err != nil {
		t.Fatalf("RenderCSV: %v", err)
	}
	rows, err := csv.NewReader(strings.NewReader(rawCSV)).ReadAll()
	if err != nil {
		t.Fatalf("stats CSV invalid: %v", err)
	}
	sections := map[string]bool{}
	for _, row := range rows {
		if len(row) > 0 {
			sections[row[0]] = true
		}
	}
	for _, section := range []string{"insight", "week", "churn", "stale_branch"} {
		if !sections[section] {
			t.Errorf("CSV missing section %q", section)
		}
	}

	if !strings.Contains(r.RenderMarkdown(stats), "## Repository Insights") {
		t.Error("Markdown missing insights section")
	}
	html, err := r.RenderHTML(stats)
	if err != nil {
		t.Fatalf("RenderHTML: %v", err)
	}
	if !strings.Contains(html, "Bus Factor") {
		t.Error("HTML missing insights cards")
	}
}
