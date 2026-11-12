package visualize

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

// verdictLines turns raw metrics into short, decision-oriented statements.
// It is deliberately deterministic and contains no color codes, so the same
// lines can be reused by ASCII, Markdown and HTML output.
func verdictLines(i *models.Insights) []string {
	if i == nil || i.TotalAuthors == 0 {
		return nil
	}

	lines := []string{}
	if i.BusFactor <= 1 || i.TopAuthorShare >= 80 {
		lines = append(lines, fmt.Sprintf(
			"[RISK] Single point of ownership: top author has %.1f%% of commits (bus factor %d of %d authors).",
			i.TopAuthorShare, i.BusFactor, i.TotalAuthors))
	} else {
		lines = append(lines, fmt.Sprintf(
			"[OK] Contributions are spread across %d authors (bus factor %d).",
			i.TotalAuthors, i.BusFactor))
	}

	switch {
	case i.ActivityChangePct >= 25:
		lines = append(lines, fmt.Sprintf(
			"[UP] Activity rose %.1f%% in the last 30 days (%d vs %d commits).",
			i.ActivityChangePct, i.Recent30Days, i.Previous30Days))
	case i.ActivityChangePct <= -25:
		lines = append(lines, fmt.Sprintf(
			"[DOWN] Activity fell %.1f%% in the last 30 days (%d vs %d commits).",
			-i.ActivityChangePct, i.Recent30Days, i.Previous30Days))
	default:
		lines = append(lines, fmt.Sprintf(
			"[OK] Activity is stable (%d vs %d commits in the last two 30-day windows).",
			i.Recent30Days, i.Previous30Days))
	}

	if len(i.StaleBranches) > 0 {
		oldest := i.StaleBranches[0]
		lines = append(lines, fmt.Sprintf(
			"[WATCH] %d branches are stale; oldest is %s at %d days.",
			len(i.StaleBranches), oldest.Name, oldest.DaysStale))
	}
	if i.LongestGapDays >= 30 {
		lines = append(lines, fmt.Sprintf(
			"[WATCH] Longest gap without commits: %d days.", i.LongestGapDays))
	}
	if i.Churn != nil {
		lines = append(lines, fmt.Sprintf(
			"[INFO] Churn: +%d/-%d lines across %d files.",
			i.Churn.Added, i.Churn.Deleted, i.Churn.Files))
	}
	if i.MergeRatio >= 30 {
		lines = append(lines, fmt.Sprintf(
			"[INFO] Merge-heavy history: %.1f%% of commits are merges.", i.MergeRatio))
	}
	if len(lines) == 2 {
		lines = append(lines, "[OK] No additional warnings from the available metrics.")
	}
	return lines
}

// wrapText folds a sentence at word boundaries using display width.
func wrapText(s string, width int) []string {
	if width <= 0 {
		return []string{s}
	}
	words := strings.Fields(s)
	lines := []string{}
	current := ""
	for _, word := range words {
		candidate := word
		if current != "" {
			candidate = current + " " + word
		}
		if current != "" && displayWidth(candidate) > width {
			lines = append(lines, current)
			current = word
		} else {
			current = candidate
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func verdictStyle(r *StatsRenderer, line string) lipgloss.Style {
	if !r.colors.Enabled {
		return lipgloss.NewStyle()
	}
	switch {
	case strings.HasPrefix(line, "[RISK]"), strings.HasPrefix(line, "[WATCH]"),
		strings.HasPrefix(line, "[DOWN]"):
		return r.colors.Fix
	case strings.HasPrefix(line, "[UP]"):
		return r.colors.Feat
	default:
		return r.colors.Meta
	}
}

// RenderVerdict renders the conclusion block first, so a reader gets the
// answer before the supporting tables.
func (r *StatsRenderer) RenderVerdict(stats *models.Stats) string {
	lines := verdictLines(stats.Insights)
	if len(lines) == 0 {
		return ""
	}

	width := 80
	var sb strings.Builder
	sb.WriteString(r.border(width, "╭", "─", "╮") + "\n")
	title := centered("Verdict", width-2)
	if r.colors.Enabled {
		title = r.colors.Header.Render(title)
	}
	fmt.Fprintf(&sb, "│ %s │\n", padTo(title, 76))
	sb.WriteString(r.border(width, "├", "─", "┤") + "\n")

	for _, line := range lines {
		style := verdictStyle(r, line)
		for _, part := range wrapText(line, width-6) {
			sb.WriteString(tableRow("  "+style.Render(part), width) + "\n")
		}
	}
	sb.WriteString(r.border(width, "╰", "─", "╯") + "\n")
	return sb.String()
}
