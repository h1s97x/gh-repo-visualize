package visualize

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

// assertBoxWidth verifies every emitted line is exactly width columns wide
// when measured by terminal display width, and every table row is closed.
func assertBoxWidth(t *testing.T, label, output string, width int) {
	t.Helper()
	for i, line := range strings.Split(output, "\n") {
		if line == "" {
			continue
		}
		if got := displayWidth(line); got != width {
			t.Errorf("%s line %d: display width = %d, want %d: %q", label, i+1, got, width, line)
		}
		hasLeft, hasRight := strings.HasPrefix(line, "│"), strings.HasSuffix(line, "│")
		if hasLeft != hasRight {
			t.Errorf("%s line %d: table row is not closed: %q", label, i+1, line)
		}
	}
}

func wideCommits() []*models.Commit {
	base := time.Date(2026, 4, 14, 14, 0, 0, 0, time.UTC)
	longAuthor := "张三丰李四王五赵六周七吴八郑九钱十"
	longMsg := "修复中文提交消息过宽导致表格边框溢出的问题并且确保宽字符按终端显示宽度截断而不是按字符数截断"
	return []*models.Commit{
		{
			Hash:      strings.Repeat("a", 40),
			ShortHash: "aaaaaaa",
			Author:    longAuthor,
			Email:     "zhang@example.com",
			Date:      base,
			Message:   longMsg,
			Parents:   []string{"p1111111", "p2222222"},
		},
		{
			Hash:      strings.Repeat("b", 40),
			ShortHash: "bbbbbbb",
			Author:    "李四",
			Email:     "li@example.com",
			Date:      base.Add(-time.Hour),
			Message:   "短中文消息",
		},
	}
}

func TestGraphRendererCJKWidth(t *testing.T) {
	longAuthor := wideCommits()[0].Author
	longMsg := wideCommits()[0].Message
	for _, color := range []bool{false, true} {
		out := NewGraphRenderer(RenderOptions{Color: color}).Render(wideCommits())
		assertBoxWidth(t, fmt.Sprintf("graph color=%v", color), out, 80)
		if !strings.Contains(out, "张三丰") {
			t.Errorf("color=%v: Chinese author name missing: %q", color, out)
		}
		if strings.Contains(out, longAuthor) {
			t.Errorf("color=%v: long Chinese author was not truncated", color)
		}
		if strings.Contains(out, longMsg) {
			t.Errorf("color=%v: long Chinese message was not truncated", color)
		}
		if !strings.Contains(out, "李四") {
			t.Errorf("color=%v: short Chinese author missing", color)
		}
		if !strings.Contains(out, "...") {
			t.Errorf("color=%v: expected an ellipsis after clipping wide text", color)
		}
	}
}

func TestStatsRendererCJKWidth(t *testing.T) {
	commits := wideCommits()
	stats := models.NewStats()
	stats.Calculate(commits)
	longAuthor := commits[0].Author

	longStale := "旧功能/" + strings.Repeat("中文分支名称非常长", 6)
	stats.Insights.StaleBranches = []models.StaleBranch{{Name: longStale, DaysStale: 120}}
	stats.Insights.LongestGapDays = 60

	for _, color := range []bool{false, true} {
		r := NewStatsRendererWithColor(color)
		outputs := map[string]string{
			"render":    r.Render(stats),
			"by_author": r.RenderByAuthor(stats),
			"by_day":    r.RenderByDay(stats),
			"insights":  r.RenderInsights(stats),
			"verdict":   r.RenderVerdict(stats),
		}
		for name, out := range outputs {
			assertBoxWidth(t, fmt.Sprintf("stats %s color=%v", name, color), out, 80)
		}
		if strings.Contains(outputs["by_author"], longAuthor) {
			t.Errorf("color=%v: long Chinese author was not truncated in author report", color)
		}
		if !strings.Contains(outputs["by_author"], "张三丰") {
			t.Errorf("color=%v: Chinese author name missing from author report", color)
		}
		if strings.Contains(outputs["verdict"], longStale) {
			t.Errorf("color=%v: long Chinese branch name overflowed the verdict box", color)
		}
	}
}

func TestBranchRendererCJKWidth(t *testing.T) {
	longBranch := "功能/中文宽字符分支名称非常长需要截断显示以确保盒子边框不溢出"
	longUpstream := "远程/中文上游分支名称非常长非常长非常长非常长"
	graph := &models.BranchGraph{
		CurrentBranch: longBranch,
		Branches: []*models.Branch{
			{Name: longBranch, IsCurrent: true, PointsTo: strings.Repeat("a", 40), Upstream: longUpstream},
			{Name: "远程/宽字符分支", IsRemote: true, PointsTo: "bbbbbbbbbb", Upstream: "来源/中文"},
			{Name: "短分支", PointsTo: "cccccccccc"},
		},
	}

	for _, color := range []bool{false, true} {
		out := NewBranchGraphRenderer(RenderOptions{Color: color}).Render(graph)
		assertBoxWidth(t, fmt.Sprintf("branch color=%v", color), out, 80)
		if strings.Contains(out, longBranch) {
			t.Errorf("color=%v: long Chinese branch name was not truncated", color)
		}
		if strings.Contains(out, longUpstream) {
			t.Errorf("color=%v: long Chinese upstream was not truncated", color)
		}
		if !strings.Contains(out, "远程/宽字符分支") {
			t.Errorf("color=%v: Chinese branch name missing", color)
		}
	}
}

func TestPadRightAndTableRowClipOverlongWideAndANSI(t *testing.T) {
	colored := "\x1b[31m" + strings.Repeat("中", 20) + "\x1b[0m"
	row := tableRow(colored, 80)
	assertBoxWidth(t, "tableRow ANSI", row, 80)
	if !strings.Contains(row, "\x1b[0m") {
		t.Error("clipped ANSI content should carry a reset sequence")
	}

	if got := padRight("abcdefghijklmnopqrst", 10); got != "abcdef..." {
		t.Errorf("padRight ASCII clipping = %q", got)
	}
	if got := padRight(strings.Repeat("中", 12), 20); displayWidth(got) != 19 {
		t.Errorf("padRight CJK clipping width = %d (%q)", displayWidth(got), got)
	}
	if got := tableRow(strings.Repeat("宽", 100), 80); displayWidth(got) != 80 || !strings.HasSuffix(got, "│") {
		t.Errorf("tableRow did not clip overlong content: width=%d %q", displayWidth(got), got)
	}
}
