package cmd

import (
	"fmt"

	"github.com/urfave/cli/v2"

	"github.com/h1s97x/gh-repo-visualize/internal/flags"
	"github.com/h1s97x/gh-repo-visualize/internal/git"
	"github.com/h1s97x/gh-repo-visualize/internal/visualize"
)

// Visualize handles the visualize command
func Visualize(c *cli.Context) error {
	limit := c.Int("limit")
	if err := validateLimit(limit); err != nil {
		return err
	}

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
		Limit:  limit,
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

	renderer := visualize.NewGraphRenderer(visualize.RenderOptions{
		Format: format,
		Width:  80,
		Color:  colorEnabled,
	})

	switch format {
	case "json":
		printOutput(renderer.RenderJSON(commits))
	case "compact":
		printOutput(renderer.RenderCompact(commits))
	case "csv":
		printOutput(renderer.RenderCSV(commits))
	case "markdown", "md":
		printOutput(renderer.RenderMarkdown(commits))
	case "html":
		printOutput(renderer.RenderHTML(commits))
	default:
		printOutput(renderer.Render(commits))
	}

	return nil
}
