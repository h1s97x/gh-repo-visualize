package errors

import (
	stderrors "errors"
	"strings"
	"testing"
)

func TestVisualizeErrorFormatting(t *testing.T) {
	cause := stderrors.New("exit status 1")
	e := NewErrorWithDetail(ErrCodeGitFailed, "git command failed", "log --all", cause)
	if !strings.Contains(e.Error(), "GIT_FAILED") || !strings.Contains(e.Error(), "log --all") {
		t.Errorf("Error() = %q", e.Error())
	}
	if !strings.Contains(e.Error(), "caused by") {
		t.Errorf("Error() should mention the cause: %q", e.Error())
	}
	if stderrors.Unwrap(e) != cause {
		t.Error("Unwrap did not return the original cause")
	}

	plain := NewError(ErrCodeNoCommits, "no commits", nil)
	if strings.Contains(plain.Error(), "caused by") || strings.Contains(plain.Error(), "(") {
		t.Errorf("plain Error() = %q", plain.Error())
	}
	detailed := NewErrorWithDetail(ErrCodeNoCommits, "no commits", "branch: main", nil)
	if !strings.Contains(detailed.Error(), "branch: main") {
		t.Errorf("detailed Error() = %q", detailed.Error())
	}
}

func TestErrorConstructors(t *testing.T) {
	cases := []struct {
		err  *VisualizeError
		code ErrorCode
	}{
		{GitError("log", "fatal", stderrors.New("boom")), ErrCodeGitFailed},
		{NotGitRepo("/tmp/x"), ErrCodeNotGitRepo},
		{NoCommits(""), ErrCodeNoCommits},
		{NoCommits("main"), ErrCodeNoCommits},
		{InvalidBranch("main"), ErrCodeInvalidBranch},
		{InvalidInput("limit", "-1"), ErrCodeInvalidInput},
	}
	for _, tc := range cases {
		if tc.err.Code != tc.code {
			t.Errorf("code = %q, want %q", tc.err.Code, tc.code)
		}
		if tc.err.Error() == "" {
			t.Errorf("empty error message for %q", tc.code)
		}
	}
	if !strings.Contains(NoCommits("main").Error(), "branch: main") {
		t.Error("NoCommits should include the branch detail")
	}
	if ErrNoAuthor.Code != ErrCodeNoAuthor || ErrRenderFailed.Code != ErrCodeRenderFailed {
		t.Error("sentinel errors are not initialized with their codes")
	}
}

func TestIsHelpers(t *testing.T) {
	if !IsGitError(ErrGitFailed) || !IsNotGitRepo(ErrNotGitRepo) {
		t.Error("helpers should recognize their own error codes")
	}
	if IsGitError(ErrNotGitRepo) || IsNotGitRepo(ErrGitFailed) {
		t.Error("helpers should reject other error codes")
	}
	if IsGitError(stderrors.New("plain")) || IsNotGitRepo(nil) {
		t.Error("helpers should reject unrelated errors")
	}
}
