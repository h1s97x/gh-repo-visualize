package git

import (
	"strings"
	"testing"
)

func TestParseCommitRecordWithSpecialCharacters(t *testing.T) {
	message := `feat: pipe | backslash \ quote " 中文`
	record := strings.Join([]string{
		"0123456789abcdef0123456789abcdef01234567",
		"0123456",
		"Zoe | 张三",
		"zoe|test@example.com",
		"1794466815",
		message,
		"parentone parenttwo",
	}, "\x00")

	commit, err := parseCommitRecord(record)
	if err != nil {
		t.Fatalf("parseCommitRecord: %v", err)
	}
	if commit.Author != "Zoe | 张三" {
		t.Errorf("author = %q", commit.Author)
	}
	if commit.Email != "zoe|test@example.com" {
		t.Errorf("email = %q", commit.Email)
	}
	if commit.Message != message {
		t.Errorf("message = %q, want %q", commit.Message, message)
	}
	if commit.Date.Unix() != 1794466815 {
		t.Errorf("date = %v", commit.Date)
	}
	if len(commit.Parents) != 2 || commit.Parents[0] != "parentone" {
		t.Errorf("parents = %v", commit.Parents)
	}
}

func TestParseCommitRecordWithoutParents(t *testing.T) {
	record := strings.Join([]string{"hash", "short", "name", "mail", "1", "msg", ""}, "\x00")
	commit, err := parseCommitRecord(record)
	if err != nil {
		t.Fatalf("parseCommitRecord: %v", err)
	}
	if len(commit.Parents) != 0 {
		t.Errorf("parents = %v, want empty", commit.Parents)
	}
}

func TestParseCommitRecordRejectsInvalidInput(t *testing.T) {
	if _, err := parseCommitRecord("too|few|fields"); err == nil {
		t.Error("expected an error for a malformed record")
	}

	badTimestamp := strings.Join([]string{"h", "s", "a", "e", "not-a-number", "m", ""}, "\x00")
	if _, err := parseCommitRecord(badTimestamp); err == nil {
		t.Error("expected an error for an invalid timestamp")
	}
}

func TestParseCommitsEmptyAndBlankLines(t *testing.T) {
	commits, err := parseCommits("")
	if err != nil {
		t.Fatalf("parseCommits: %v", err)
	}
	if len(commits) != 0 {
		t.Errorf("got %d commits, want 0", len(commits))
	}

	record := strings.Join([]string{"h", "s", "a", "e", "1", "m", ""}, "\x00")
	commits, err = parseCommits("\n" + record + "\n\n")
	if err != nil {
		t.Fatalf("parseCommits: %v", err)
	}
	if len(commits) != 1 || commits[0].Message != "m" {
		t.Errorf("commits = %+v", commits)
	}
}

func TestParseCommitsPropagatesParseError(t *testing.T) {
	bad := strings.Join([]string{"h", "s", "a", "e", "bad", "m", ""}, "\x00")
	if _, err := parseCommits(bad); err == nil {
		t.Error("expected parseCommits to propagate the parse error")
	}
}
