package cmd

import (
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/urfave/cli/v2"

	vizerrors "github.com/h1s97x/gh-repo-visualize/internal/errors"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

func testContext(values map[string]string) *cli.Context {
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	for name, value := range values {
		set.String(name, value, "")
	}
	return cli.NewContext(cli.NewApp(), set, nil)
}

func exitCode(t *testing.T, err error) int {
	t.Helper()
	var cliErr *CLIError
	if !errors.As(err, &cliErr) {
		t.Fatalf("error %v is not a CLIError", err)
	}
	return cliErr.Code
}

func TestWrapGitError(t *testing.T) {
	if err := WrapGitError(nil); err != nil {
		t.Errorf("WrapGitError(nil) = %v", err)
	}
	cases := []struct {
		err  error
		code int
	}{
		{vizerrors.NotGitRepo("/x"), ExitNotGitRepo},
		{vizerrors.InvalidBranch("nope"), ExitInvalidArgs},
		{vizerrors.InvalidInput("limit", "-1"), ExitInvalidArgs},
		{vizerrors.GitError("log", "fatal", nil), ExitGitFailed},
		{errors.New("plain"), ExitGitFailed},
	}
	for _, tc := range cases {
		if got := exitCode(t, WrapGitError(tc.err)); got != tc.code {
			t.Errorf("WrapGitError(%v) code = %d, want %d", tc.err, got, tc.code)
		}
	}
}

func TestValidateFormat(t *testing.T) {
	if err := validateFormat("json", "ascii", "json"); err != nil {
		t.Errorf("valid format rejected: %v", err)
	}
	if got := exitCode(t, validateFormat("bogus", "ascii", "json")); got != ExitInvalidArgs {
		t.Errorf("invalid format code = %d", got)
	}
}

func TestValidateLimitAndNoData(t *testing.T) {
	if err := validateLimit(0); err != nil {
		t.Errorf("limit 0 rejected: %v", err)
	}
	if got := exitCode(t, validateLimit(-1)); got != ExitInvalidArgs {
		t.Errorf("negative limit code = %d", got)
	}
	if got := exitCode(t, noData("nothing")); got != ExitNoData {
		t.Errorf("noData code = %d", got)
	}
}

func TestWriteOutputToFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	ctx := testContext(map[string]string{"output": path})
	if err := writeOutput(ctx, "hello\n\n"); err != nil {
		t.Fatalf("writeOutput: %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "hello\n" {
		t.Errorf("file content = %q", content)
	}
}

func TestWriteOutputFailure(t *testing.T) {
	ctx := testContext(map[string]string{"output": filepath.Join(t.TempDir(), "missing", "report.json")})
	if got := exitCode(t, writeOutput(ctx, "data")); got != ExitIOError {
		t.Errorf("write failure code = %d", got)
	}
}

func checkSampleCommits() []*models.Commit {
	return []*models.Commit{
		{ShortHash: "aaaaaaa", Message: "feat: add a feature"},
		{ShortHash: "bbbbbbb", Message: "fix(api): correct a bug"},
		{ShortHash: "ccccccc", Message: "feat!: breaking change"},
		{ShortHash: "ddddddd", Message: "random message"},
	}
}

func TestCheckCommits(t *testing.T) {
	result := checkCommits(checkSampleCommits())
	if result.Checked != 4 || result.Passed || len(result.Violations) != 1 {
		t.Fatalf("result = %+v", result)
	}
	if result.Violations[0].Hash != "ddddddd" {
		t.Errorf("violation = %+v", result.Violations[0])
	}
	clean := checkCommits([]*models.Commit{{ShortHash: "aaaaaaa", Message: "chore(deps): bump go"}})
	if !clean.Passed || clean.Checked != 1 {
		t.Errorf("clean result = %+v", clean)
	}
}

func TestFormatCheckResult(t *testing.T) {
	result := checkCommits(checkSampleCommits())
	text, err := formatCheckResult(result, "text")
	if err != nil {
		t.Fatalf("formatCheckResult(text): %v", err)
	}
	if !strings.Contains(text, "1 of 4") || !strings.Contains(text, "random message") {
		t.Errorf("text result = %q", text)
	}
	empty, err := formatCheckResult(checkCommits(nil), "text")
	if err != nil {
		t.Fatalf("formatCheckResult(empty): %v", err)
	}
	if !strings.Contains(empty, "All 0") {
		t.Error("empty result should still report success")
	}

	rawJSON, err := formatCheckResult(result, "json")
	if err != nil {
		t.Fatalf("formatCheckResult(json): %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(rawJSON), &doc); err != nil {
		t.Fatalf("check JSON is invalid: %v", err)
	}
	if doc["schema_version"] != "1" || doc["passed"] != false || doc["checked"].(float64) != 4 {
		t.Errorf("check JSON = %v", doc)
	}
}
