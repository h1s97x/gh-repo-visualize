package cmd

import (
	"fmt"

	"github.com/urfave/cli/v2"

	"github.com/h1s97x/gh-repo-visualize/internal/flags"
	"github.com/h1s97x/gh-repo-visualize/internal/git"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
	"github.com/h1s97x/gh-repo-visualize/internal/visualize"
)

// Stats handles the stats command
func Stats(c *cli.Context) error {
	showByAuthor := c.Bool("by-author")
	showByDay := c.Bool("by-day")
	branch := c.String("branch")
	refs := parseRefs(c.String("refs"))
	author := c.String("author")
	since := c.String("since")
	until := c.String("until")
	format := c.String("format")
	colorEnabled := flags.ColorEnabled()

	client := git.NewClient("")
	if !client.IsGitRepo() {
		return fmt.Errorf("not a git repository. Please run this command from within a git repository")
	}

	opts := &git.LogOptions{
		Limit:  0, // No limit for stats
		Branch: branch,
		Refs:   refs,
		Author: author,
		Since:  since,
		Until:  until,
	}

	commits, err := client.GetCommits(opts)
	if err != nil {
		return fmt.Errorf("failed to get commits: %w", err)
	}

	if len(commits) == 0 {
		printOutput("No commits found matching the criteria")
		return nil
	}

	stats := models.NewStats()
	stats.Calculate(commits)

	renderer := visualize.NewStatsRendererWithColor(colorEnabled)

	if format == "json" {
		printOutput(renderer.RenderJSON(stats))
	} else if format == "csv" {
		printOutput(renderer.RenderCSV(stats))
	} else if format == "markdown" || format == "md" {
		printOutput(renderer.RenderMarkdown(stats))
	} else if format == "html" {
		printOutput(renderer.RenderHTML(stats))
	} else {
		printOutput(renderer.Render(stats))
		if showByAuthor || (!showByAuthor && !showByDay) {
			printOutput(renderer.RenderByAuthor(stats))
		}
		if showByDay || (!showByAuthor && !showByDay) {
			printOutput(renderer.RenderByDay(stats))
		}
	}

	return nil
}
