package git

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

func benchmarkRawLog(n int) string {
	records := make([]string, n)
	for i := range records {
		hash := fmt.Sprintf("%040x", i)
		records[i] = strings.Join([]string{
			hash, hash[:7], "Bench User", "bench@example.com", "1794466815",
			fmt.Sprintf("feat: commit %d", i), "",
		}, "\x00")
	}
	return strings.Join(records, "\n")
}

func BenchmarkParseCommits(b *testing.B) {
	raw := benchmarkRawLog(5000)
	b.SetBytes(int64(len(raw)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := parseCommits(raw); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkScanCommits(b *testing.B) {
	raw := benchmarkRawLog(5000)
	b.SetBytes(int64(len(raw)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := scanCommits(strings.NewReader(raw), func(*models.Commit) error { return nil })
		if err != nil {
			b.Fatal(err)
		}
	}
}

// benchmarkRepo builds a linear history of n commits with commit-tree, which
// avoids creating worktree files for every commit.
func benchmarkRepo(b *testing.B, n int) string {
	b.Helper()
	dir := b.TempDir()

	run := func(stdin string, args ...string) string {
		b.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.Output()
		if err != nil {
			b.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(string(out))
	}

	run("", "init", "-q", "-b", "main")
	tree := run("", "mktree")
	parent := ""
	for i := 0; i < n; i++ {
		args := []string{
			"-c", "user.name=Bench",
			"-c", "user.email=bench@example.com",
			"-c", "commit.gpgsign=false",
			"commit-tree", tree,
		}
		if parent != "" {
			args = append(args, "-p", parent)
		}
		parent = run(fmt.Sprintf("feat: commit %d\n", i), args...)
	}
	run("", "update-ref", "refs/heads/main", parent)
	return dir
}

func BenchmarkGetCommitsAll(b *testing.B) {
	client := NewClient(benchmarkRepo(b, 200))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		commits, err := client.GetCommits(nil)
		if err != nil {
			b.Fatal(err)
		}
		if len(commits) != 200 {
			b.Fatalf("got %d commits, want 200", len(commits))
		}
	}
}

func BenchmarkGetCommitsLimited(b *testing.B) {
	client := NewClient(benchmarkRepo(b, 200))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		commits, err := client.GetCommits(&LogOptions{Limit: 20})
		if err != nil {
			b.Fatal(err)
		}
		if len(commits) != 20 {
			b.Fatalf("got %d commits, want 20", len(commits))
		}
	}
}
