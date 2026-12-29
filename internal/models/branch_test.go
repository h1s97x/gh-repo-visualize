package models

import "testing"

func TestTruncateBranchNameWideCharacters(t *testing.T) {
	name := "功能/中文宽字符分支名称非常长需要截断显示"
	for width := 1; width <= 40; width++ {
		got := TruncateBranchName(name, width)
		if w := displayWidthForTest(got); w > width {
			t.Errorf("TruncateBranchName(width=%d) display width = %d (%q)", width, w, got)
		}
	}
	if got := TruncateBranchName("中文分支", 0); got != "中文分支" {
		t.Errorf("TruncateBranchName(maxWidth=0) = %q", got)
	}
	if got := TruncateBranchName("中文分支", 10); got != "中文分支" {
		t.Errorf("TruncateBranchName should keep text that fits: %q", got)
	}
	if got := TruncateBranchName("中文分支名称", 8); got != "中文..." {
		t.Errorf("TruncateBranchName(8) = %q", got)
	}
}
