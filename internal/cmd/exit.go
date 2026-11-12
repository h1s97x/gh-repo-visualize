package cmd

import (
	stderrors "errors"

	vizerrors "github.com/h1s97x/gh-repo-visualize/internal/errors"
)

// Stable exit codes for scripts and CI pipelines.
const (
	ExitOK           = 0
	ExitGenericError = 1
	ExitInvalidArgs  = 2
	ExitNotGitRepo   = 3
	ExitGitFailed    = 4
	ExitNoData       = 5
	ExitIOError      = 6
	ExitCheckFailed  = 7
)

// CLIError carries a process exit code alongside the human-readable error.
type CLIError struct {
	Code int
	Err  error
}

func (e *CLIError) Error() string { return e.Err.Error() }
func (e *CLIError) Unwrap() error { return e.Err }

// NewCLIError wraps err with a stable exit code.
func NewCLIError(code int, err error) error {
	return &CLIError{Code: code, Err: err}
}

// noData represents a successful query with an empty result.
func noData(message string) error {
	return NewCLIError(ExitNoData, stderrors.New(message))
}

// WrapGitError maps structured git-layer errors to stable exit codes.
func WrapGitError(err error) error {
	if err == nil {
		return nil
	}
	var ve *vizerrors.VisualizeError
	if stderrors.As(err, &ve) {
		switch ve.Code {
		case vizerrors.ErrCodeNotGitRepo:
			return NewCLIError(ExitNotGitRepo, err)
		case vizerrors.ErrCodeInvalidBranch, vizerrors.ErrCodeInvalidInput:
			return NewCLIError(ExitInvalidArgs, err)
		}
	}
	return NewCLIError(ExitGitFailed, err)
}
