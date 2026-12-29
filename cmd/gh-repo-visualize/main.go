package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/urfave/cli/v2"

	internal_cmd "github.com/h1s97x/gh-repo-visualize/internal/cmd"
	"github.com/h1s97x/gh-repo-visualize/internal/flags"
)

// usageError maps flag parsing failures (unknown flag, bad value, ...) to the
// stable InvalidArgs exit code so scripts can distinguish them from runtime
// failures.
func usageError(_ *cli.Context, err error, _ bool) error {
	if err == nil {
		return nil
	}
	var cliErr *internal_cmd.CLIError
	if errors.As(err, &cliErr) {
		return err
	}
	return internal_cmd.NewCLIError(internal_cmd.ExitInvalidArgs, err)
}

func newApp() *cli.App {
	return &cli.App{
		Name:    "gh-repo-visualize",
		Usage:   "Visualize Git commit history as ASCII graphs",
		Version: Version,
		Description: `A GitHub CLI extension that generates text-based visualizations
   of Git commit history, including commit graphs and statistics.

Examples:
   # Show commit graph for current repo
   gh repo-visualize

   # Show last 50 commits
   gh repo-visualize -n 50

   # Show commits from a specific branch
   gh repo-visualize -b main

   # Show commits by a specific author
   gh repo-visualize -a "John Doe"

   # Output as JSON
   gh repo-visualize -f json

   # Show commit statistics
   gh repo-visualize stats

   # Show stats by author
   gh repo-visualize stats --by-author`,
		// App-level flags for the default action; color flags are shared with
		// every subcommand through flags.ColorFlags().
		Flags:        flags.VisualizeFlags(),
		Action:       internal_cmd.Visualize,
		OnUsageError: usageError,
		ExitErrHandler: func(*cli.Context, error) {
			// main maps errors (including cli.ExitCoder) to stable exit codes.
		},
		Commands: []*cli.Command{
			{
				Name:         "stats",
				Usage:        "Display commit statistics",
				Description:  "Shows statistics about commits, including breakdown by author and day.",
				Flags:        flags.StatsFlags(),
				Action:       internal_cmd.Stats,
				OnUsageError: usageError,
			},
			{
				Name:         "branch",
				Usage:        "Display branch graph",
				Description:  "Shows branch visualization including local and remote branches.",
				Flags:        flags.BranchFlags(),
				Action:       internal_cmd.Branch,
				OnUsageError: usageError,
			},
		},
	}
}

func exitCodeForError(err error) int {
	if err == nil {
		return internal_cmd.ExitOK
	}
	var cliErr *internal_cmd.CLIError
	if errors.As(err, &cliErr) {
		return cliErr.Code
	}
	var exitCoder cli.ExitCoder
	if errors.As(err, &exitCoder) {
		return internal_cmd.ExitInvalidArgs
	}
	return internal_cmd.ExitGenericError
}

func main() {
	if err := newApp().Run(os.Args); err != nil {
		code := exitCodeForError(err)
		if code == internal_cmd.ExitNoData {
			fmt.Fprintf(os.Stderr, "%v\n", err)
		} else {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		os.Exit(code)
	}
}
