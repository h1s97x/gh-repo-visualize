package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/urfave/cli/v2"
)

// writeOutput sends data to stdout or to --output, and keeps stdout clean of
// diagnostics. Errors are always reported by main on stderr.
func writeOutput(c *cli.Context, s string) error {
	path := c.String("output")
	if path == "" {
		printOutput(s)
		return nil
	}

	content := strings.TrimRight(s, "\n") + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return NewCLIError(ExitIOError, fmt.Errorf("write %s: %w", path, err))
	}
	return nil
}

// validateFormat rejects unknown output formats instead of silently falling
// back to ASCII, so scripts never receive an unexpected shape.
func validateFormat(format string, allowed ...string) error {
	for _, candidate := range allowed {
		if format == candidate {
			return nil
		}
	}
	return NewCLIError(ExitInvalidArgs,
		fmt.Errorf("invalid --format %q (allowed: %s)", format, strings.Join(allowed, ", ")))
}
