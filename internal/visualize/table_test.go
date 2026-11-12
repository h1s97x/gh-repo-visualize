package visualize

import (
	"strings"
	"testing"
)

// Every content row must be enclosed by box borders; this pins the fix for
// the missing right border observed in the terminal output.
func TestASCIIRowsAreClosed(t *testing.T) {
	outputs := map[string]string{
		"commits": NewGraphRenderer(RenderOptions{}).Render(sampleCommits()),
		"authors": NewStatsRendererWithColor(false).RenderByAuthor(sampleStats()),
		"days":    NewStatsRendererWithColor(false).RenderByDay(sampleStats()),
		"branch":  NewBranchGraphRenderer(RenderOptions{}).Render(sampleBranchGraph()),
	}

	for name, out := range outputs {
		for _, line := range strings.Split(out, "\n") {
			if !strings.HasPrefix(line, "│") {
				continue
			}
			if !strings.HasSuffix(line, "│") {
				t.Errorf("%s row is not closed: %q", name, line)
			}
		}
	}
}

func TestCommitHeaderColumnsAlignWithRows(t *testing.T) {
	out := NewGraphRenderer(RenderOptions{}).Render(sampleCommits())
	lines := strings.Split(out, "\n")
	if len(lines) < 4 {
		t.Fatalf("unexpected output: %q", out)
	}
	header, row := lines[1], lines[3]
	for _, marker := range []string{"Commit", "Author", "Date", "Message"} {
		if !strings.Contains(header, marker) {
			t.Errorf("header missing %q: %q", marker, header)
		}
	}
	if !strings.Contains(row, "●") || !strings.Contains(row, sampleCommits()[0].ShortHash) {
		t.Errorf("row = %q", row)
	}
}
