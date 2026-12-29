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
	if err := rejectUnexpectedArgs(c); err != nil {
		return err
	}
	limit := c.Int("limit")
	if err := validateLimit(limit); err != nil {
		return err
	}
	format := c.String("format")
	if c.Bool("check") {
		// --check emits text by default, but only text and json are
		// meaningful check formats; reject explicit -f ascii/csv/etc.
		if !c.IsSet("format") {
			format = "text"
		}
		if err := validateFormat(format, "text", "json"); err != nil {
			return err
		}
	} else if err := validateFormat(format, "ascii", "compact", "json", "csv", "markdown", "md", "html"); err != nil {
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
		return runCheck(c, commits, format)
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
			var err error
			output, err = dag.RenderJSON(commits)
			if err != nil {
				return NewCLIError(ExitGenericError, fmt.Errorf("render graph output: %w", err))
			}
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
	var renderErr error
	switch format {
	case "json":
		output, renderErr = renderer.RenderJSON(commits)
	case "compact":
		output = renderer.RenderCompact(commits)
	case "csv":
		output, renderErr = renderer.RenderCSV(commits)
	case "markdown", "md":
		output = renderer.RenderMarkdown(commits)
	case "html":
		output, renderErr = renderer.RenderHTML(commits)
	default:
		output = renderer.Render(commits)
	}
	if renderErr != nil {
		return NewCLIError(ExitGenericError, fmt.Errorf("render output: %w", renderErr))
	}
	return writeOutput(c, output)
}
