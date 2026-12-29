package visualize

import (
	"fmt"
	"html/template"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

// StatsRenderer renders commit statistics
type StatsRenderer struct {
	colors *ColorScheme
}

// NewStatsRenderer creates a new stats renderer
func NewStatsRenderer() *StatsRenderer {
	return &StatsRenderer{colors: NewColorScheme(true)}
}

// NewStatsRendererWithColor creates a new stats renderer with color setting
func NewStatsRendererWithColor(colorEnabled bool) *StatsRenderer {
	return &StatsRenderer{colors: NewColorScheme(colorEnabled)}
}

func (r *StatsRenderer) border(width int, left, middle, right string) string {
	return r.colors.Border.Render(left) + strings.Repeat("─", width-2) + r.colors.Border.Render(right)
}

// Render renders general statistics as an ASCII box
func (r *StatsRenderer) Render(stats *models.Stats) string {
	var sb strings.Builder
	width := 80

	sb.WriteString(r.border(width, "╭", "─", "╮") + "\n")
	title := centered("Commit Statistics", width-3)
	if r.colors.Enabled {
		title = r.colors.Header.Render(title)
	}
	sb.WriteString(tableRow(title, width) + "\n")
	sb.WriteString(r.border(width, "├", "─", "┤") + "\n")

	dateRange := "N/A"
	if stats.DateRange != nil {
		dateRange = fmt.Sprintf("%s to %s",
			stats.DateRange.Start.Format("2006-01-02"),
			stats.DateRange.End.Format("2006-01-02"))
	}

	rows := []struct {
		label string
		value string
	}{
		{"Total Commits", fmt.Sprintf("%d", stats.TotalCommits)},
		{"Date Range", dateRange},
		{"Avg Commits/Day", fmt.Sprintf("%.1f", stats.AvgPerDay)},
		{"Most Active Day", stats.MostActiveDay},
		{"Most Active Hour", fmt.Sprintf("%02d:00", stats.MostActiveHour)},
	}

	for _, row := range rows {
		label := r.colors.Meta.Render(row.label)
		value := r.colors.Feat.Render(row.value)
		line := padTo(label, 20) + " " + value
		sb.WriteString(tableRow(line, width) + "\n")
	}

	sb.WriteString(r.border(width, "╰", "─", "╯"))
	return sb.String()
}

// RenderByAuthor renders author statistics as an ASCII box
func (r *StatsRenderer) RenderByAuthor(stats *models.Stats) string {
	var sb strings.Builder
	width := 80

	sortedAuthors := append([]*models.AuthorStats(nil), stats.Authors...)
	sort.Slice(sortedAuthors, func(i, j int) bool {
		if sortedAuthors[i].Commits != sortedAuthors[j].Commits {
			return sortedAuthors[i].Commits > sortedAuthors[j].Commits
		}
		if sortedAuthors[i].Name != sortedAuthors[j].Name {
			return sortedAuthors[i].Name < sortedAuthors[j].Name
		}
		return sortedAuthors[i].Email < sortedAuthors[j].Email
	})

	sb.WriteString("\n" + r.border(width, "╭", "─", "╮") + "\n")
	title := centered("Commits by Author", width-3)
	if r.colors.Enabled {
		title = r.colors.Header.Render(title)
	}
	sb.WriteString(tableRow(title, width) + "\n")
	sb.WriteString(r.border(width, "├", "─", "┤") + "\n")

	for _, author := range sortedAuthors {
		nameStyle := r.colors.Meta
		if !r.colors.Enabled {
			nameStyle = lipgloss.NewStyle()
		}

		name := nameStyle.Render(truncate(author.Name, 24))
		countStyle := r.colors.Meta
		if !r.colors.Enabled {
			countStyle = lipgloss.NewStyle()
		}
		count := countStyle.Render(fmt.Sprintf("%d commits (%s)", author.Commits, author.Percent))

		sb.WriteString(tableRow(fmt.Sprintf("  %s %s", padTo(name, 24), count), width) + "\n")
		bar := r.colors.RenderBar(author.Commits, stats.TotalCommits, 50)
		if bar != "" {
			sb.WriteString(tableRow("  "+bar, width) + "\n")
		}
	}

	sb.WriteString(r.border(width, "╰", "─", "╯"))
	return sb.String()
}

// RenderByDay renders daily statistics as an ASCII box
func (r *StatsRenderer) RenderByDay(stats *models.Stats) string {
	var sb strings.Builder
	width := 80

	type dayStat struct {
		date  string
		count int
	}
	days := make([]dayStat, 0, len(stats.ByDate))
	for date, count := range stats.ByDate {
		days = append(days, dayStat{date: date, count: count})
	}
	sort.Slice(days, func(i, j int) bool { return days[i].date > days[j].date })
	maxDays := 14
	if len(days) < maxDays {
		maxDays = len(days)
	}

	sb.WriteString("\n" + r.border(width, "╭", "─", "╮") + "\n")
	title := centered("Commits by Day (Last 14 Days)", width-3)
	if r.colors.Enabled {
		title = r.colors.Header.Render(title)
	}
	sb.WriteString(tableRow(title, width) + "\n")
	sb.WriteString(r.border(width, "├", "─", "┤") + "\n")

	if maxDays == 0 {
		sb.WriteString(tableRow("  No commits in this period", width) + "\n")
	}

	for i := 0; i < maxDays; i++ {
		day := days[i]
		dateStyle := r.colors.Meta
		if !r.colors.Enabled {
			dateStyle = lipgloss.NewStyle()
		}
		line := fmt.Sprintf("  %s %s",
			dateStyle.Render(day.date),
			r.colors.RenderBar(day.count, stats.TotalCommits, 30))
		sb.WriteString(tableRow(line, width) + "\n")
	}

	sb.WriteString(r.border(width, "╰", "─", "╯"))
	return sb.String()
}

type statsDocument struct {
	SchemaVersion string `json:"schema_version"`
	*models.Stats
}

// RenderJSON renders the full statistics model as a versioned JSON document.
func (r *StatsRenderer) RenderJSON(stats *models.Stats) (string, error) {
	raw, err := marshalJSON(statsDocument{
		SchemaVersion: SchemaVersion,
		Stats:         stats,
	})
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(raw, "\n"), nil
}

// RenderCSV renders statistics as a single RFC 4180 table.
func (r *StatsRenderer) RenderCSV(stats *models.Stats) (string, error) {
	rows := [][]string{{"section", "key", "value"}}
	rows = append(rows,
		[]string{"summary", "total_commits", fmt.Sprintf("%d", stats.TotalCommits)},
		[]string{"summary", "avg_per_day", fmt.Sprintf("%.1f", stats.AvgPerDay)},
		[]string{"summary", "most_active_day", stats.MostActiveDay},
		[]string{"summary", "most_active_hour", fmt.Sprintf("%d", stats.MostActiveHour)},
	)
	if stats.DateRange != nil {
		rows = append(rows,
			[]string{"summary", "date_range_start", stats.DateRange.Start.Format("2006-01-02")},
			[]string{"summary", "date_range_end", stats.DateRange.End.Format("2006-01-02")})
	}

	for _, author := range stats.Authors {
		rows = append(rows, []string{"author", author.Name, fmt.Sprintf("%d", author.Commits)})
	}

	dates := sortedKeys(stats.ByDate)
	for _, date := range dates {
		rows = append(rows, []string{"date", date, fmt.Sprintf("%d", stats.ByDate[date])})
	}
	for hour := 0; hour < 24; hour++ {
		if count, ok := stats.ByHour[hour]; ok {
			rows = append(rows, []string{"hour", fmt.Sprintf("%02d", hour), fmt.Sprintf("%d", count)})
		}
	}
	days := sortedKeys(stats.ByDayOfWeek)
	for _, day := range days {
		rows = append(rows, []string{"day_of_week", day, fmt.Sprintf("%d", stats.ByDayOfWeek[day])})
	}

	if i := stats.Insights; i != nil {
		rows = append(rows,
			[]string{"insight", "top_author_share", fmt.Sprintf("%.1f", i.TopAuthorShare)},
			[]string{"insight", "top3_share", fmt.Sprintf("%.1f", i.Top3Share)},
			[]string{"insight", "bus_factor", fmt.Sprintf("%d", i.BusFactor)},
			[]string{"insight", "merge_count", fmt.Sprintf("%d", i.MergeCount)},
			[]string{"insight", "active_days", fmt.Sprintf("%d", i.ActiveDays)},
			[]string{"insight", "longest_gap_days", fmt.Sprintf("%d", i.LongestGapDays)},
			[]string{"insight", "recent_30_days", fmt.Sprintf("%d", i.Recent30Days)},
			[]string{"insight", "previous_30_days", fmt.Sprintf("%d", i.Previous30Days)},
			[]string{"insight", "activity_change_pct", fmt.Sprintf("%.1f", i.ActivityChangePct)},
		)
		for _, week := range i.Weekly {
			rows = append(rows, []string{"week", week.Week, fmt.Sprintf("%d", week.Commits)})
		}
		if i.Churn != nil {
			rows = append(rows,
				[]string{"churn", "added", fmt.Sprintf("%d", i.Churn.Added)},
				[]string{"churn", "deleted", fmt.Sprintf("%d", i.Churn.Deleted)},
				[]string{"churn", "files", fmt.Sprintf("%d", i.Churn.Files)})
		}
		for _, branch := range i.StaleBranches {
			rows = append(rows, []string{"stale_branch", branch.Name, fmt.Sprintf("%d", branch.DaysStale)})
		}
	}
	raw, err := writeCSV(rows)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(raw, "\n"), nil
}

func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// RenderMarkdown renders statistics as Markdown tables.
func (r *StatsRenderer) RenderMarkdown(stats *models.Stats) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Commit Statistics\n\n**Total Commits:** %d\n\n", stats.TotalCommits)
	if lines := verdictLines(stats.Insights); len(lines) > 0 {
		sb.WriteString("## Verdict\n\n")
		for _, line := range lines {
			fmt.Fprintf(&sb, "- %s\n", escapeMarkdown(line))
		}
		sb.WriteString("\n")
	}
	if stats.DateRange != nil {
		fmt.Fprintf(&sb, "**Date Range:** %s to %s\n\n",
			stats.DateRange.Start.Format("2006-01-02"), stats.DateRange.End.Format("2006-01-02"))
	}
	fmt.Fprintf(&sb, "**Avg Commits/Day:** %.1f  \n", stats.AvgPerDay)
	fmt.Fprintf(&sb, "**Most Active Day:** %s  \n", stats.MostActiveDay)
	fmt.Fprintf(&sb, "**Most Active Hour:** %02d:00\n\n", stats.MostActiveHour)

	sb.WriteString("## Commits by Author\n\n")
	sb.WriteString("| Author | Email | Commits | Percentage |\n")
	sb.WriteString("|--------|-------|---------|------------|\n")
	for _, author := range stats.Authors {
		fmt.Fprintf(&sb, "| %s | %s | %d | %s |\n",
			escapeMarkdown(author.Name), escapeMarkdown(author.Email),
			author.Commits, author.Percent)
	}

	sb.WriteString("\n## Commits by Date (Last 14 Days)\n\n")
	sb.WriteString("| Date | Commits |\n|------|--------|\n")
	dates := sortedKeys(stats.ByDate)
	for i := len(dates) - 1; i >= 0 && i >= len(dates)-14; i-- {
		fmt.Fprintf(&sb, "| %s | %d |\n", dates[i], stats.ByDate[dates[i]])
	}

	if insights := stats.Insights; insights != nil {
		sb.WriteString("\n## Repository Insights\n\n")
		sb.WriteString("| Metric | Value |\n|--------|-------|\n")
		fmt.Fprintf(&sb, "| Top author share | %.1f%% |\n", insights.TopAuthorShare)
		fmt.Fprintf(&sb, "| Bus factor (>=80%%) | %d of %d authors |\n", insights.BusFactor, insights.TotalAuthors)
		fmt.Fprintf(&sb, "| Merge commits | %d (%.1f%%) |\n", insights.MergeCount, insights.MergeRatio)
		fmt.Fprintf(&sb, "| Active days / longest gap | %d / %d days |\n", insights.ActiveDays, insights.LongestGapDays)
		fmt.Fprintf(&sb, "| Last 30d vs prior 30d | %d vs %d (%+.1f%%) |\n",
			insights.Recent30Days, insights.Previous30Days, insights.ActivityChangePct)
		if insights.Churn != nil {
			fmt.Fprintf(&sb, "| Churn | +%d/-%d lines, %d files |\n",
				insights.Churn.Added, insights.Churn.Deleted, insights.Churn.Files)
		}
		for _, branch := range insights.StaleBranches {
			fmt.Fprintf(&sb, "| Stale: %s | %s (%d days) |\n",
				escapeMarkdown(branch.Name), branch.LastCommit, branch.DaysStale)
		}
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

var statsHTMLTemplate = template.Must(template.New("commit-statistics").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Commit Statistics</title>
<style>
body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; margin: 40px; }
.stats { display: grid; grid-template-columns: repeat(2, 1fr); gap: 20px; margin-bottom: 30px; }
.stat-card { background: #f6f8fa; padding: 20px; border-radius: 6px; }
.stat-value { font-size: 24px; font-weight: bold; }
table { border-collapse: collapse; width: 100%; margin-bottom: 30px; }
th, td { border: 1px solid #ddd; padding: 8px 12px; text-align: left; }
th { background-color: #f4f4f4; }
.verdict { background: #fff8e6; border-left: 4px solid #d29922; padding: 12px 20px; margin-bottom: 30px; }
.verdict ul { margin: 0; padding-left: 20px; }
.chart { margin-bottom: 30px; }
.chart-row { display: flex; align-items: center; gap: 10px; margin-bottom: 6px; }
.chart-label { width: 180px; font-family: monospace; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.chart-bar { height: 14px; background: #2da44e; border-radius: 3px; min-width: 2px; }
.chart-bar.author { background: #0969da; }
.chart-value { width: 50px; text-align: right; }
</style>
</head>
<body>
<h1>Commit Statistics</h1>
{{if .Verdict}}<div class="verdict"><ul>
{{range .Verdict}}<li>{{.}}</li>
{{end}}</ul></div>{{end}}
<div class="stats">
{{range .Cards}}<div class="stat-card"><div>{{.Label}}</div><div class="stat-value">{{.Value}}</div></div>
{{end}}</div>
{{if .Weekly}}<h2>Commits by Week</h2>
<div class="chart">
{{range .Weekly}}<div class="chart-row"><span class="chart-label">{{.Label}}</span><div class="chart-bar" style="width: {{.Width}}%"></div><span class="chart-value">{{.Count}}</span></div>
{{end}}</div>{{end}}
{{if .Contributors}}<h2>Top Contributors</h2>
<div class="chart">
{{range .Contributors}}<div class="chart-row"><span class="chart-label">{{.Label}}</span><div class="chart-bar author" style="width: {{.Width}}%"></div><span class="chart-value">{{.Count}}</span></div>
{{end}}</div>{{end}}
<h2>Commits by Author</h2>
<table><thead><tr><th>Author</th><th>Email</th><th>Commits</th><th>Percentage</th></tr></thead>
<tbody>
{{range .Authors}}<tr><td>{{.Name}}</td><td>{{.Email}}</td><td>{{.Commits}}</td><td>{{.Percent}}</td></tr>
{{end}}</tbody></table>
</body>
</html>
`))

type statsHTMLCard struct {
	Label string
	Value string
}

// RenderHTML renders statistics as an auto-escaped HTML page.
func (r *StatsRenderer) RenderHTML(stats *models.Stats) (string, error) {
	dateRange := "N/A"
	if stats.DateRange != nil {
		dateRange = fmt.Sprintf("%s to %s",
			stats.DateRange.Start.Format("2006-01-02"), stats.DateRange.End.Format("2006-01-02"))
	}
	cards := []statsHTMLCard{
		{"Total Commits", fmt.Sprintf("%d", stats.TotalCommits)},
		{"Date Range", dateRange},
		{"Avg Commits/Day", fmt.Sprintf("%.1f", stats.AvgPerDay)},
		{"Most Active Day", stats.MostActiveDay},
		{"Most Active Hour", fmt.Sprintf("%02d:00", stats.MostActiveHour)},
	}
	if i := stats.Insights; i != nil {
		cards = append(cards,
			statsHTMLCard{"Top Author Share", fmt.Sprintf("%.1f%%", i.TopAuthorShare)},
			statsHTMLCard{"Bus Factor", fmt.Sprintf("%d of %d", i.BusFactor, i.TotalAuthors)},
			statsHTMLCard{"Merge Commits", fmt.Sprintf("%d (%.1f%%)", i.MergeCount, i.MergeRatio)},
			statsHTMLCard{"Activity Change (30d)", fmt.Sprintf("%+.1f%%", i.ActivityChangePct)},
		)
		if i.Churn != nil {
			cards = append(cards, statsHTMLCard{"Churn",
				fmt.Sprintf("+%d/-%d in %d files", i.Churn.Added, i.Churn.Deleted, i.Churn.Files)})
		}
		if len(i.StaleBranches) > 0 {
			cards = append(cards, statsHTMLCard{"Stale Branches",
				fmt.Sprintf("%d branches", len(i.StaleBranches))})
		}
	}

	var weekly []chartBar
	if stats.Insights != nil {
		weekly = weeklyBars(stats.Insights.Weekly)
	}

	data := struct {
		Cards        []statsHTMLCard
		Verdict      []string
		Weekly       []chartBar
		Contributors []chartBar
		Authors      []*models.AuthorStats
	}{
		Cards:        cards,
		Verdict:      verdictLines(stats.Insights),
		Weekly:       weekly,
		Contributors: contributorBars(stats.Authors),
		Authors:      stats.Authors,
	}
	raw, err := renderHTMLTemplate(statsHTMLTemplate, data)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(raw, "\n"), nil
}
