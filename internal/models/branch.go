package models

import "strings"

// Branch represents a git branch
type Branch struct {
	Name      string
	IsCurrent bool
	IsRemote  bool
	PointsTo  string
	Upstream  string
}

// BranchGraph represents the branch visualization data
type BranchGraph struct {
	Branches      []*Branch
	CurrentBranch string
}

// TruncateBranchName truncates a branch name for display using terminal
// display width, so wide (CJK) names are never cut mid-column.
func TruncateBranchName(name string, maxWidth int) string {
	if maxWidth <= 0 || widthCondition.StringWidth(name) <= maxWidth {
		return name
	}
	suffix := ""
	budget := maxWidth
	if maxWidth > 3 {
		suffix = "..."
		budget = maxWidth - 3
	}
	var b strings.Builder
	used := 0
	for _, r := range name {
		w := runeWidth(r)
		if used+w > budget {
			break
		}
		b.WriteRune(r)
		used += w
	}
	return b.String() + suffix
}
