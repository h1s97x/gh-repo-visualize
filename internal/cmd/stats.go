package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/urfave/cli/v2"

	"github.com/h1s97x/gh-repo-visualize/internal/flags"
	"github.com/h1s97x/gh-repo-visualize/internal/git"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
	"github.com/h1s97x/gh-repo-visualize/internal/visualize"
)

// Stats handles the stats command
func Stats(c *cli.Context) error {
	if err := rejectUnexpectedArgs(c); err != nil {
		return err
	}
	limit := c.Int("limit")
	if err := validateLimit(limit); err != nil {
		return err
	}
	format := c.String("format")
	if err := validateFormat(format, "ascii", "json", "csv", "markdown", "md", "html"); err != nil {
		return err
	}
	staleDays := c.Int("stale-days")
	if staleDays < 0 {
		return NewCLIError(ExitInvalidArgs, fmt.Errorf("invalid --stale-days %d: must be >= 0", staleDays))
	}

	opts := &git.LogOptions{
		Limit:    limit,
		Branch:   c.String("branch"),
		Refs:     parseRefs(c.String("refs")),
		Baseline: c.String("baseline"),
		Author:   c.String("author"),
		Since:    c.String("since"),
		Until:    c.String("until"),
	}

	client := git.NewClient("")
	if !client.IsGitRepo() {
		return NewCLIError(ExitNotGitRepo,
			fmt.Errorf("not a git repository; run this command inside a Git repository"))
	}

	commits, err := client.GetCommits(opts)
	if err != nil {
		return WrapGitError(fmt.Errorf("failed to get commits: %w", err))
	}
	if len(commits) == 0 {
		return noData("No commits found matching the criteria")
	}

	stats := models.NewStats()
	stats.Calculate(commits)

	if staleDays > 0 {
		branches, err := client.GetStaleBranches(staleDays, time.Now())
		if err != nil {
			return WrapGitError(fmt.Errorf("failed to get stale branches: %w", err))
		}
		stats.Insights.StaleBranches = branches
	}
	if c.Bool("churn") {
		churn, err := client.GetChurn(opts)
		if err != nil {
			return WrapGitError(fmt.Errorf("failed to get churn: %w", err))
		}
		stats.Insights.Churn = churn
	}

	showByAuthor := c.Bool("by-author")
	showByDay := c.Bool("by-day")
	renderer := visualize.NewStatsRendererWithColor(flags.ColorEnabled())

	var output string
	var renderErr error
	switch format {
	case "json":
		output, renderErr = renderer.RenderJSON(stats)
	case "csv":
		output, renderErr = renderer.RenderCSV(stats)
	case "markdown", "md":
		output = renderer.RenderMarkdown(stats)
	case "html":
		output, renderErr = renderer.RenderHTML(stats)
	default:
		parts := []string{}
		if verdict := renderer.RenderVerdict(stats); verdict != "" {
			parts = append(parts, verdict)
		}
		parts = append(parts, renderer.Render(stats), renderer.RenderInsights(stats))
		if showByAuthor || (!showByAuthor && !showByDay) {
			parts = append(parts, renderer.RenderByAuthor(stats))
		}
		if showByDay || (!showByAuthor && !showByDay) {
			parts = append(parts, renderer.RenderByDay(stats))
		}
		output = strings.Join(parts, "\n")
	}
	if renderErr != nil {
		return NewCLIError(ExitGenericError, fmt.Errorf("render output: %w", renderErr))
	}
	return writeOutput(c, output)
}
