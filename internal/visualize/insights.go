package visualize

import (
	"fmt"
	"strings"

	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

type insightRow struct {
	label string
	value string
}

// RenderInsights renders decision-oriented metrics as a closed ASCII box.
func (r *StatsRenderer) RenderInsights(stats *models.Stats) string {
	if stats.Insights == nil {
		return ""
	}
	i := stats.Insights
	width := 80

	var sb strings.Builder
	sb.WriteString("\n" + r.border(width, "╭", "─", "╮") + "\n")
	title := centered("Repository Insights", width-2)
	if r.colors.Enabled {
		title = r.colors.Header.Render(title)
	}
	fmt.Fprintf(&sb, "│ %s │\n", padTo(title, 76))
	sb.WriteString(r.border(width, "├", "─", "┤") + "\n")

	rows := []insightRow{
		{"Top author share", fmt.Sprintf("%.1f%%", i.TopAuthorShare)},
		{"Bus factor (>=80%)", fmt.Sprintf("%d of %d authors", i.BusFactor, i.TotalAuthors)},
		{"Merge commits", fmt.Sprintf("%d (%.1f%%)", i.MergeCount, i.MergeRatio)},
		{"Active days / longest gap", fmt.Sprintf("%d / %d days", i.ActiveDays, i.LongestGapDays)},
		{"Last 30d vs prior 30d", fmt.Sprintf("%d vs %d (%+.1f%%)",
			i.Recent30Days, i.Previous30Days, i.ActivityChangePct)},
	}
	if i.Churn != nil {
		rows = append(rows, insightRow{"Churn",
			fmt.Sprintf("+%d/-%d lines, %d files", i.Churn.Added, i.Churn.Deleted, i.Churn.Files)})
	}
	if len(i.StaleBranches) > 0 {
		rows = append(rows, insightRow{"Stale branches",
			fmt.Sprintf("%d (oldest %d days)", len(i.StaleBranches), i.StaleBranches[0].DaysStale)})
	}

	for _, row := range rows {
		label := r.colors.Meta.Render(row.label)
		value := r.colors.Feat.Render(row.value)
		line := fmt.Sprintf("%-28s %s", label, value)
		sb.WriteString(tableRow(line, width) + "\n")
	}
	sb.WriteString(r.border(width, "╰", "─", "╯"))
	return sb.String()
}
