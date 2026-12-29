package models

import (
	"testing"

	"github.com/mattn/go-runewidth"
)

func displayWidthForTest(s string) int { return runewidth.StringWidth(s) }

func TestTruncateMessageUnicode(t *testing.T) {
	if got := TruncateMessage("中文测试字符串", 6); got != "中..." {
		t.Errorf("TruncateMessage = %q", got)
	}
	for width := 1; width <= 12; width++ {
		got := TruncateMessage("中文测试字符串", width)
		if w := displayWidthForTest(got); w > width {
			t.Errorf("TruncateMessage(width=%d) display width = %d (%q)", width, w, got)
		}
	}
	if got := TruncateMessage("abcdef", 3); got != "abc" {
		t.Errorf("TruncateMessage(maxLen=3) = %q", got)
	}
	if got := TruncateMessage("abcdef", 0); got != "abcdef" {
		t.Errorf("TruncateMessage(maxLen=0) = %q", got)
	}
	if got := TruncateMessage("  feat: 中文 \n 世界 ", 0); got != "feat: 中文   世界" {
		t.Errorf("TruncateMessage with newlines = %q", got)
	}
}

func TestFormatDate(t *testing.T) {
	if got := FormatDate("2026-04-14T12:00:00Z"); got != "2026-04-14" {
		t.Errorf("FormatDate = %q", got)
	}
	if got := FormatDate("short"); got != "short" {
		t.Errorf("FormatDate(short) = %q", got)
	}
}

func TestGraphAddCommitAndEdge(t *testing.T) {
	g := NewGraph()
	if g.Commits == nil || g.Branches == nil || g.Edges == nil {
		t.Fatal("NewGraph did not initialize collections")
	}
	g.AddCommit(&Commit{Hash: "a"})
	g.AddCommit(&Commit{Hash: "b"})
	g.AddEdge("a", "b", "merge", 1)
	if len(g.Commits) != 2 || len(g.Edges) != 1 {
		t.Errorf("graph = %+v", g)
	}
	if g.Edges[0].Type != "merge" || g.Edges[0].Column != 1 {
		t.Errorf("edge = %+v", g.Edges[0])
	}
}

func TestCommitListOperations(t *testing.T) {
	cl := NewCommitList()
	cl.Add(&Commit{Hash: "a", Author: "Alice", Branch: "main"})
	cl.Add(&Commit{Hash: "b", Author: "Bob", Branch: "feature/x"})
	if cl.Count != 2 {
		t.Errorf("Count = %d", cl.Count)
	}
	if got := cl.FilterByAuthor("Alice").Count; got != 1 {
		t.Errorf("FilterByAuthor = %d", got)
	}
	if got := cl.FilterByBranch("feature/x").Count; got != 1 {
		t.Errorf("FilterByBranch = %d", got)
	}
	if got := cl.Limit(1); got.Count != 1 || got.Commits[0].Hash != "a" {
		t.Errorf("Limit = %+v", got)
	}
	if got := cl.Limit(0); got.Count != 0 {
		t.Errorf("Limit(0) = %d", got.Count)
	}
}
