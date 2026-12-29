package main

import (
	"errors"
	"io"
	"testing"

	"github.com/urfave/cli/v2"

	internal_cmd "github.com/h1s97x/gh-repo-visualize/internal/cmd"
)

func runApp(args ...string) error {
	app := newApp()
	app.Writer = io.Discard
	app.ErrWriter = io.Discard
	return app.Run(append([]string{"gh-repo-visualize"}, args...))
}

func TestUsageErrorsExitInvalidArgs(t *testing.T) {
	cases := [][]string{
		{"--definitely-unknown-flag"},
		{"stats", "--definitely-unknown-flag"},
		{"branch", "--definitely-unknown-flag"},
		{"unknown-subcommand"},
		{"stats", "extra-arg"},
		{"branch", "extra-arg"},
		{"--check", "-f", "ascii"},
		{"--check", "--format", "csv"},
		{"stats", "-f", "yaml"},
		{"branch", "-f", "csv"},
	}
	for _, args := range cases {
		err := runApp(args...)
		if err == nil {
			t.Errorf("%v: expected an error", args)
			continue
		}
		if code := exitCodeForError(err); code != internal_cmd.ExitInvalidArgs {
			t.Errorf("%v: exit code = %d, want %d (err: %v)", args, code, internal_cmd.ExitInvalidArgs, err)
		}
	}
}

func TestHelpAndVersionReturnOK(t *testing.T) {
	for _, args := range [][]string{
		{"--help"},
		{"--version"},
		{"stats", "--help"},
		{"branch", "--help"},
	} {
		if err := runApp(args...); err != nil {
			t.Errorf("%v: unexpected error: %v", args, err)
			continue
		}
		if code := exitCodeForError(nil); code != internal_cmd.ExitOK {
			t.Errorf("%v: exit code = %d, want 0", args, code)
		}
	}
}

func TestExitCodeForError(t *testing.T) {
	if got := exitCodeForError(nil); got != internal_cmd.ExitOK {
		t.Errorf("nil error = %d", got)
	}
	if got := exitCodeForError(internal_cmd.NewCLIError(internal_cmd.ExitCheckFailed, errors.New("x"))); got != internal_cmd.ExitCheckFailed {
		t.Errorf("CLIError = %d", got)
	}
	if got := exitCodeForError(errors.New("boom")); got != internal_cmd.ExitGenericError {
		t.Errorf("generic error = %d", got)
	}
	if got := exitCodeForError(cli.Exit("usage", 9)); got != internal_cmd.ExitInvalidArgs {
		t.Errorf("cli.ExitCoder = %d, want %d", got, internal_cmd.ExitInvalidArgs)
	}
}
