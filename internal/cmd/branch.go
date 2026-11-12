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
	limit := c.Int("limit")
	if err := validateLimit(limit); err != nil {
		return err
	}

	format := c.String("format")
	colorEnabled := flags.ColorEnabled()

	client := git.NewClient("")
	if !client.IsGitRepo() {
		return fmt.Errorf("not a git repository. Please run this command from within a git repository")
	}

	graph, err := client.GetBranchGraph(limit)
	if err != nil {
		return fmt.Errorf("failed to get branch graph: %w", err)
	}

	if len(graph.Branches) == 0 {
		printOutput("No branches found")
		return nil
	}

	renderer := visualize.NewBranchGraphRenderer(visualize.RenderOptions{
		Format: format,
		Width:  80,
		Color:  colorEnabled,
	})

	switch format {
	case "json":
		printOutput(renderer.RenderJSON(graph))
	case "tree":
		printOutput(renderer.RenderASCII(graph))
	default:
		printOutput(renderer.Render(graph))
	}

	return nil
}
