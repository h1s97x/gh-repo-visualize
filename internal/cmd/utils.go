package cmd

import (
	"fmt"
	"strings"

	"github.com/urfave/cli/v2"
)

// rejectUnexpectedArgs turns positional arguments (including unknown
// subcommands) into a stable InvalidArgs exit code instead of silently ignoring
// them. It must run before any repository access.
func rejectUnexpectedArgs(c *cli.Context) error {
	if c.NArg() > 0 {
		return NewCLIError(ExitInvalidArgs,
			fmt.Errorf("unexpected argument %q", c.Args().First()))
	}
	return nil
}

// parseRefs splits a comma-separated --refs value into revisions.
func parseRefs(value string) []string {
	var refs []string
	for _, ref := range strings.Split(value, ",") {
		ref = strings.TrimSpace(ref)
		if ref != "" {
			refs = append(refs, ref)
		}
	}
	return refs
}

// validateLimit rejects negative --limit values. Zero means "no limit".
func validateLimit(limit int) error {
	if limit < 0 {
		return NewCLIError(ExitInvalidArgs, fmt.Errorf("invalid --limit %d: must be >= 0", limit))
	}
	return nil
}

// printOutput writes exactly one trailing newline, regardless of how many
// the renderer produced.
func printOutput(s string) {
	fmt.Print(strings.TrimRight(s, "\n") + "\n")
}
