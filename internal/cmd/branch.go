package cmd

import (
	"fmt"

	"github.com/urfave/cli/v2"

	"github.com/h1s97x/gh-repo-visualize/internal/flags"
	"github.com/h1s97x/gh-repo-visualize/internal/git"
	"github.com/h1s97x/gh-repo-visualize/internal/visualize"
)

// Branch handles the branch command
func Branch(c *cli.Context) error {
	if err := rejectUnexpectedArgs(c); err != nil {
		return err
	}
	limit := c.Int("limit")
	if err := validateLimit(limit); err != nil {
		return err
	}
	format := c.String("format")
	if err := validateFormat(format, "ascii", "tree", "json"); err != nil {
		return err
	}

	client := git.NewClient("")
	if !client.IsGitRepo() {
		return NewCLIError(ExitNotGitRepo,
			fmt.Errorf("not a git repository; run this command inside a Git repository"))
	}

	graph, err := client.GetBranchGraph(limit)
	if err != nil {
		return WrapGitError(fmt.Errorf("failed to get branch graph: %w", err))
	}
	if len(graph.Branches) == 0 {
		return noData("No branches found")
	}

	renderer := visualize.NewBranchGraphRenderer(visualize.RenderOptions{
		Format: format,
		Width:  80,
		Color:  flags.ColorEnabled(),
	})

	var output string
	var renderErr error
	switch format {
	case "json":
		output, renderErr = renderer.RenderJSON(graph)
	case "tree":
		output = renderer.RenderASCII(graph)
	default:
		output = renderer.Render(graph)
	}
	if renderErr != nil {
		return NewCLIError(ExitGenericError, fmt.Errorf("render output: %w", renderErr))
	}
	return writeOutput(c, output)
}
