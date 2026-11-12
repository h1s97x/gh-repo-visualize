package git

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	vizerrors "github.com/h1s97x/gh-repo-visualize/internal/errors"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

func streamRecord(hash, message string) string {
	return strings.Join([]string{
		hash, hash[:7], "A", "a@example.com", "1794466815", message, "",
	}, "\x00")
}

func TestScanCommitsMatchesParseCommits(t *testing.T) {
	raw := strings.Join([]string{
		streamRecord("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", `feat: pipe | C:\path "q" 中文`),
		streamRecord("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "fix: second"),
	}, "\n")

	var streamed []*models.Commit
	count, err := scanCommits(strings.NewReader("\n"+raw+"\n"), func(c *models.Commit) error {
		streamed = append(streamed, c)
		return nil
	})
	if err != nil {
		t.Fatalf("scanCommits: %v", err)
	}
	if count != 2 {
		t.Errorf("count = %d, want 2", count)
	}

	parsed, err := parseCommits(raw)
	if err != nil {
		t.Fatalf("parseCommits: %v", err)
	}
	if !reflect.DeepEqual(streamed, parsed) {
		t.Errorf("streamed = %+v, parsed = %+v", streamed, parsed)
	}
}

func TestScanCommitsLongRecord(t *testing.T) {
	message := strings.Repeat("中", 100000)
	raw := streamRecord("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", message)

	var got string
	count, err := scanCommits(strings.NewReader(raw), func(c *models.Commit) error {
		got = c.Message
		return nil
	})
	if err != nil {
		t.Fatalf("scanCommits with a large record: %v", err)
	}
	if count != 1 || got != message {
		t.Errorf("large record was truncated: count=%d len=%d", count, len([]rune(got)))
	}
}

func TestScanCommitsPropagatesErrors(t *testing.T) {
	stop := errors.New("stop")
	count, err := scanCommits(
		strings.NewReader(streamRecord("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "feat: x")),
		func(*models.Commit) error { return stop },
	)
	if !errors.Is(err, stop) || count != 0 {
		t.Errorf("consume error not propagated: count=%d err=%v", count, err)
	}

	bad := strings.Join([]string{"h", "s", "a", "e", "bad", "m", ""}, "\x00")
	if _, err := scanCommits(strings.NewReader(bad), func(*models.Commit) error { return nil }); err == nil {
		t.Error("expected a parse error for an invalid timestamp")
	}
}

func TestStreamGitCommandFailure(t *testing.T) {
	client := NewClient(t.TempDir())
	err := client.streamGit(func(*models.Commit) error { return nil }, "log", "--definitely-not-a-git-option")
	if err == nil {
		t.Fatal("expected a git error")
	}
	var ve *vizerrors.VisualizeError
	if !errors.As(err, &ve) || ve.Code != vizerrors.ErrCodeGitFailed {
		t.Errorf("error = %v, want GIT_FAILED", err)
	}
}
