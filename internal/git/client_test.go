package git

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// newTestRepo creates a small repository with three commits on main.
func newTestRepo(t *testing.T) (string, func(...string) string) {
	t.Helper()
	dir := t.TempDir()

	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s failed: %v\n%s", strings.Join(args, " "), err, out)
		}
		return string(out)
	}

	identity := []string{
		"-c", "user.name=Test User",
		"-c", "user.email=test@example.com",
		"-c", "commit.gpgsign=false",
	}
	commit := func(message string) {
		args := append(append([]string(nil), identity...), "commit", "--allow-empty", "--no-gpg-sign", "-m", message)
		run(args...)
	}

	run("init", "-q", "-b", "main")
	commit("feat: first")
	commit("fix: second")
	commit(`chore: third | backslash \ quote " 中文`)

	return dir, func(args ...string) string {
		if len(args) > 0 && args[0] == "commit" {
			return run(append(append([]string(nil), identity...), args...)...)
		}
		if len(args) > 0 && args[0] == "notes" {
			return run(append(append([]string(nil), identity...), args...)...)
		}
		return run(args...)
	}
}

func TestGetCommitsBranchAndLimit(t *testing.T) {
	dir, run := newTestRepo(t)
	run("checkout", "-q", "-b", "feature/x")
	run("commit", "--allow-empty", "--no-gpg-sign", "-m", "feat: feature only")

	commits, err := NewClient(dir).GetCommits(&LogOptions{Branch: "main", Limit: 2})
	if err != nil {
		t.Fatalf("GetCommits: %v", err)
	}
	if len(commits) != 2 {
		t.Fatalf("got %d commits, want 2", len(commits))
	}
	if !strings.HasPrefix(commits[0].Message, "chore: third | backslash") {
		t.Errorf("special characters were mangled: %q", commits[0].Message)
	}
	for _, c := range commits {
		if c.Message == "feat: feature only" {
			t.Error("branch filter leaked a commit from feature/x")
		}
	}
}

func TestGetCommitsAuthorCaseInsensitive(t *testing.T) {
	dir, _ := newTestRepo(t)
	client := NewClient(dir)

	for _, author := range []string{"test user", "TEST USER", "Test User"} {
		commits, err := client.GetCommits(&LogOptions{Author: author})
		if err != nil {
			t.Fatalf("GetCommits(%q): %v", author, err)
		}
		if len(commits) != 3 {
			t.Errorf("author %q matched %d commits, want 3", author, len(commits))
		}
	}
}

func TestGetCommitsSpecialCharactersRoundTrip(t *testing.T) {
	dir, _ := newTestRepo(t)
	commits, err := NewClient(dir).GetCommits(&LogOptions{Limit: 1})
	if err != nil {
		t.Fatalf("GetCommits: %v", err)
	}
	if len(commits) != 1 {
		t.Fatalf("got %d commits, want 1", len(commits))
	}
	want := `chore: third | backslash \ quote " 中文`
	if commits[0].Message != want {
		t.Errorf("message = %q, want %q", commits[0].Message, want)
	}
	if commits[0].Date.Year() < 2000 {
		t.Errorf("date was not parsed: %v", commits[0].Date)
	}
}

func TestGetCommitsExcludesNotesRefs(t *testing.T) {
	dir, run := newTestRepo(t)
	run("notes", "add", "-m", "a note", "HEAD")

	client := NewClient(dir)
	first, err := client.GetCommits(nil)
	if err != nil {
		t.Fatalf("GetCommits: %v", err)
	}
	second, err := client.GetCommits(nil)
	if err != nil {
		t.Fatalf("GetCommits: %v", err)
	}
	if len(first) != 3 {
		t.Errorf("got %d commits, want 3", len(first))
	}
	if len(first) != len(second) {
		t.Errorf("unstable result: %d then %d", len(first), len(second))
	}
	for _, c := range first {
		if strings.Contains(c.Message, "Notes added by") {
			t.Errorf("notes metadata leaked into results: %q", c.Message)
		}
	}
}

func TestGetCommitsRefsWhitelist(t *testing.T) {
	dir, run := newTestRepo(t)
	run("checkout", "-q", "-b", "feature/x")
	run("commit", "--allow-empty", "--no-gpg-sign", "-m", "feat: feature only")

	commits, err := NewClient(dir).GetCommits(&LogOptions{Refs: []string{"main"}})
	if err != nil {
		t.Fatalf("GetCommits: %v", err)
	}
	if len(commits) != 3 {
		t.Errorf("got %d commits, want 3", len(commits))
	}
	for _, c := range commits {
		if c.Message == "feat: feature only" {
			t.Error("--refs leaked a commit from another branch")
		}
	}
}

func TestGetCommitsRejectsInvalidInput(t *testing.T) {
	dir, _ := newTestRepo(t)
	client := NewClient(dir)

	if _, err := client.GetCommits(&LogOptions{Limit: -1}); err == nil {
		t.Error("expected an error for a negative limit")
	}
	if _, err := client.GetCommits(&LogOptions{Branch: "does-not-exist"}); err == nil {
		t.Error("expected an error for an unknown branch")
	}
	if _, err := client.GetCommits(&LogOptions{Refs: []string{"--all"}}); err == nil {
		t.Error("expected an error for an option-like ref")
	}
}

func TestGetBranchGraphDetectsLocalAndRemote(t *testing.T) {
	dir, run := newTestRepo(t)
	run("branch", "feature/x")
	run("update-ref", "refs/remotes/origin/main", "HEAD")
	run("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")

	graph, err := NewClient(dir).GetBranchGraph(0)
	if err != nil {
		t.Fatalf("GetBranchGraph: %v", err)
	}

	found := map[string]bool{}
	for _, b := range graph.Branches {
		found[b.Name] = b.IsRemote
	}
	if remote, ok := found["feature/x"]; !ok || remote {
		t.Errorf("local branch feature/x classified as remote=%v, present=%v", remote, ok)
	}
	if remote, ok := found["origin/main"]; !ok || !remote {
		t.Errorf("remote branch origin/main classified as remote=%v, present=%v", remote, ok)
	}
	if _, ok := found["origin/HEAD"]; ok {
		t.Error("symbolic ref origin/HEAD must be skipped")
	}
}
