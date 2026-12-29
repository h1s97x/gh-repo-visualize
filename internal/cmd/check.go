package cmd

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/urfave/cli/v2"

	"github.com/h1s97x/gh-repo-visualize/internal/models"
	"github.com/h1s97x/gh-repo-visualize/internal/visualize"
)

// conventionalCommit matches Conventional Commits subjects, optionally with a
// scope and a breaking-change marker.
var conventionalCommit = regexp.MustCompile(`^(feat|fix|docs|refactor|chore|ci|test|build|perf|style|revert)(\([A-Za-z0-9._/-]+\))?!?:\s.+$`)

type checkViolation struct {
	Hash    string `json:"hash"`
	Message string `json:"message"`
	Reason  string `json:"reason"`
}

type checkResult struct {
	SchemaVersion string           `json:"schema_version"`
	Checked       int              `json:"checked"`
	Passed        bool             `json:"passed"`
	Violations    []checkViolation `json:"violations"`
}

func checkCommits(commits []*models.Commit) checkResult {
	result := checkResult{
		SchemaVersion: visualize.SchemaVersion,
		Checked:       len(commits),
		Violations:    []checkViolation{},
	}
	for _, commit := range commits {
		if !conventionalCommit.MatchString(strings.TrimSpace(commit.Message)) {
			result.Violations = append(result.Violations, checkViolation{
				Hash:    commit.ShortHash,
				Message: commit.Message,
				Reason:  "expected a Conventional Commits subject",
			})
		}
	}
	result.Passed = len(result.Violations) == 0
	return result
}

func formatCheckResult(result checkResult, format string) (string, error) {
	if format == "json" {
		raw, err := visualize.MarshalJSON(result)
		if err != nil {
			return "", fmt.Errorf("format check result: %w", err)
		}
		return raw, nil
	}

	var sb strings.Builder
	if result.Passed {
		fmt.Fprintf(&sb, "All %d commits follow Conventional Commits\n", result.Checked)
	} else {
		fmt.Fprintf(&sb, "%d of %d commits do not follow Conventional Commits:\n",
			len(result.Violations), result.Checked)
		for _, violation := range result.Violations {
			fmt.Fprintf(&sb, "  %s  %s\n", violation.Hash, violation.Message)
		}
	}
	return strings.TrimSuffix(sb.String(), "\n"), nil
}

// runCheck writes the check result and returns a failing exit code when any
// commit message violates the convention.
func runCheck(c *cli.Context, commits []*models.Commit, format string) error {
	result := checkCommits(commits)
	output, err := formatCheckResult(result, format)
	if err != nil {
		return NewCLIError(ExitGenericError, err)
	}
	if err := writeOutput(c, output); err != nil {
		return err
	}
	if !result.Passed {
		return NewCLIError(ExitCheckFailed,
			fmt.Errorf("%d commit(s) failed the Conventional Commits check", len(result.Violations)))
	}
	return nil
}
