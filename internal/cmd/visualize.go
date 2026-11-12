package cmd

import (
	"fmt"

	"github.com/urfave/cli/v2"

	"github.com/h1s97x/gh-repo-visualize/internal/flags"
	"github.com/h1s97x/gh-repo-visualize/internal/git"
	"github.com/h1s97x/gh-repo-visualize/internal/visualize"
)

// Visualize handles the default command
func Visualize(c *cli.Context) error {
	limit := c.Int("limit")
	if err := validateLimit(limit); err != nil {
		return err
	}
	format := c.String("format")
	if err := validateFormat(format, "ascii", "compact", "json", "csv", "markdown", "md", "html"); err != nil {
		return err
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
	if c.Bool("check") {
		return runCheck(c, commits)
	}
	if c.Bool("graph") {
		graphFormat := c.String("graph-format")
		switch graphFormat {
		case "ascii", "dot", "json":
		default:
			return NewCLIError(ExitInvalidArgs,
				fmt.Errorf("invalid --graph-format %q (allowed: ascii, dot, json)", graphFormat))
		}

		dag := visualize.NewDAGRenderer(80)
		var output string
		switch graphFormat {
		case "json":
			output = dag.RenderJSON(commits)
		case "dot":
			output = dag.RenderDOT(commits)
		default:
			output = dag.RenderASCII(commits)
		}
		return writeOutput(c, output)
	}

	renderer := visualize.NewGraphRenderer(visualize.RenderOptions{
		Format: format,
		Width:  80,
		Color:  flags.ColorEnabled(),
	})

	var output string
	switch format {
	case "json":
		output = renderer.RenderJSON(commits)
	case "compact":
		output = renderer.RenderCompact(commits)
	case "csv":
		output = renderer.RenderCSV(commits)
	case "markdown", "md":
		output = renderer.RenderMarkdown(commits)
	case "html":
		output = renderer.RenderHTML(commits)
	default:
		output = renderer.Render(commits)
	}
	return writeOutput(c, output)
}
