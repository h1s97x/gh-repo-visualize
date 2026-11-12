package git

import "testing"

func TestGetCommitsWithBaseline(t *testing.T) {
	dir, run := newTestRepo(t)
	run("tag", "v1", "HEAD~1")
	run("commit", "--allow-empty", "--no-gpg-sign", "-m", "feat: after baseline")

	commits, err := NewClient(dir).GetCommits(&LogOptions{Baseline: "v1"})
	if err != nil {
		t.Fatalf("GetCommits: %v", err)
	}
	if len(commits) != 2 {
		t.Fatalf("got %d commits, want 2 after the baseline", len(commits))
	}
	for _, c := range commits {
		if c.Message == "feat: first" || c.Message == "fix: second" {
			t.Errorf("commit before the baseline leaked: %q", c.Message)
		}
	}
	if commits[0].Message != "feat: after baseline" {
		t.Errorf("newest commit = %q", commits[0].Message)
	}
}

func TestGetCommitsRejectsInvalidBaseline(t *testing.T) {
	dir, _ := newTestRepo(t)
	client := NewClient(dir)

	if _, err := client.GetCommits(&LogOptions{Baseline: "does-not-exist"}); err == nil {
		t.Error("expected an error for an unknown baseline")
	}
	if _, err := client.GetCommits(&LogOptions{Baseline: "--all"}); err == nil {
		t.Error("expected an error for an option-like baseline")
	}
}
