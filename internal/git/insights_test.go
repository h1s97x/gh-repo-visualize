package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestGetStaleBranches(t *testing.T) {
	dir, _ := newTestRepo(t)
	client := NewClient(dir)
	now := time.Now().AddDate(0, 0, 100)

	branches, err := client.GetStaleBranches(30, now)
	if err != nil {
		t.Fatalf("GetStaleBranches: %v", err)
	}
	found := false
	for _, branch := range branches {
		if branch.Name == "main" {
			found = true
			if branch.DaysStale < 99 || branch.LastCommit == "" {
				t.Errorf("stale branch = %+v", branch)
			}
		}
	}
	if !found {
		t.Errorf("main should be stale; got %+v", branches)
	}

	none, err := client.GetStaleBranches(1000, now)
	if err != nil || len(none) != 0 {
		t.Errorf("expected no branches for 1000 days, got %+v (%v)", none, err)
	}
	disabled, err := client.GetStaleBranches(0, now)
	if err != nil || len(disabled) != 0 {
		t.Errorf("--stale-days 0 should be disabled, got %+v (%v)", disabled, err)
	}
}

func TestGetStaleBranchesSkipsSymbolicRemoteHead(t *testing.T) {
	dir, run := newTestRepo(t)
	run("update-ref", "refs/remotes/origin/main", "HEAD")
	run("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	now := time.Now().AddDate(0, 0, 100)

	branches, err := NewClient(dir).GetStaleBranches(30, now)
	if err != nil {
		t.Fatalf("GetStaleBranches: %v", err)
	}
	seen := map[string]int{}
	for _, branch := range branches {
		if branch.Name == "origin/HEAD" {
			t.Error("symbolic ref origin/HEAD must not be reported as a stale branch")
		}
		seen[branch.Name]++
	}
	if seen["main"] != 1 || seen["origin/main"] != 1 {
		t.Errorf("real branches should be counted once each: %v", seen)
	}
	if len(branches) != 2 {
		t.Errorf("got %d stale branches, want 2 (main, origin/main): %+v", len(branches), branches)
	}
}

func TestGetChurnEmptyCommits(t *testing.T) {
	dir, _ := newTestRepo(t)
	churn, err := NewClient(dir).GetChurn(nil)
	if err != nil {
		t.Fatalf("GetChurn: %v", err)
	}
	if churn.Added != 0 || churn.Deleted != 0 || churn.Files != 0 {
		t.Errorf("empty commits should have zero churn: %+v", churn)
	}
}

func TestGetChurnWithFile(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "a.txt")
	run("-c", "user.name=Churn", "-c", "user.email=churn@example.com",
		"-c", "commit.gpgsign=false", "commit", "--no-gpg-sign", "-m", "feat: add file")

	churn, err := NewClient(dir).GetChurn(nil)
	if err != nil {
		t.Fatalf("GetChurn: %v", err)
	}
	if churn.Added != 3 || churn.Files != 1 {
		t.Errorf("churn = %+v, want 3 added lines in 1 file", churn)
	}
}

func TestBuildLogArgsRejectsNegativeLimit(t *testing.T) {
	dir, _ := newTestRepo(t)
	if _, err := NewClient(dir).buildLogArgs(&LogOptions{Limit: -1}, "--pretty=format:%H"); err == nil {
		t.Error("expected an error for a negative limit")
	}
}
