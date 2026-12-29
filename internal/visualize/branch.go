package visualize

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

// BranchGraphRenderer renders branch information
type BranchGraphRenderer struct {
	options RenderOptions
	colors  *ColorScheme
}

// NewBranchGraphRenderer creates a new branch graph renderer
func NewBranchGraphRenderer(opts RenderOptions) *BranchGraphRenderer {
	if opts.Width == 0 {
		opts.Width = 80
	}
	return &BranchGraphRenderer{options: opts, colors: NewColorScheme(opts.Color)}
}

// Render renders branches as an ASCII table
func (r *BranchGraphRenderer) Render(graph *models.BranchGraph) string {
	if len(graph.Branches) == 0 {
		return "No branches to display"
	}

	var sb strings.Builder
	width := r.options.Width

	sb.WriteString(r.border(width, "╭", "╮") + "\n")
	title := centered("Branch Information", width-3)
	if r.colors.Enabled {
		title = r.colors.Header.Render(title)
	}
	sb.WriteString(tableRow(title, width) + "\n")
	sb.WriteString(r.border(width, "├", "┤") + "\n")

	fmt.Fprintf(&sb, "│ Current Branch: %s │\n", padTo(truncate(graph.CurrentBranch, 60), 60))
	sb.WriteString(r.border(width, "├", "┤") + "\n")

	var localBranches, remoteBranches []*models.Branch
	for _, b := range graph.Branches {
		if b.IsRemote {
			remoteBranches = append(remoteBranches, b)
		} else {
			localBranches = append(localBranches, b)
		}
	}

	sb.WriteString(r.renderBranchSection("Local Branches", localBranches, width))
	sb.WriteString(r.border(width, "├", "┤") + "\n")
	sb.WriteString(r.renderBranchSection("Remote Branches", remoteBranches, width))
	sb.WriteString(r.border(width, "╰", "╯"))

	return sb.String()
}

func (r *BranchGraphRenderer) border(width int, left, right string) string {
	return r.colors.Border.Render(left) + strings.Repeat("─", width-2) + r.colors.Border.Render(right)
}

func (r *BranchGraphRenderer) renderBranchSection(title string, branches []*models.Branch, width int) string {
	var sb strings.Builder

	sectionTitle := r.colors.Header.Render("  " + title)
	if !r.colors.Enabled {
		sectionTitle = "  " + title
	}
	sb.WriteString(tableRow(sectionTitle, width) + "\n")

	if len(branches) == 0 {
		sb.WriteString(tableRow("  (none)", width) + "\n")
		return sb.String()
	}

	for _, branch := range branches {
		marker := " "
		name := truncate(branch.Name, 30)
		if branch.IsCurrent {
			marker = "*"
			if r.colors.Enabled {
				name = r.colors.Feat.Render(name)
			}
		}

		hashStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#22C55E"))
		if !r.colors.Enabled {
			hashStyle = lipgloss.NewStyle()
		}
		hash := hashStyle.Render(shortHash(branch.PointsTo))

		upstream := ""
		if branch.Upstream != "" {
			upstream = " → " + truncate(branch.Upstream, 20)
		}
		line := fmt.Sprintf("  %s %s %s%s", marker, padTo(name, 30), hash, upstream)
		sb.WriteString(tableRow(line, width) + "\n")
	}
	return sb.String()
}

// RenderASCII renders branches as a simple tree-like list
func (r *BranchGraphRenderer) RenderASCII(graph *models.BranchGraph) string {
	if len(graph.Branches) == 0 {
		return "No branches to display"
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Current branch: %s\n\n", graph.CurrentBranch)

	for _, branch := range graph.Branches {
		prefix := "  "
		if branch.IsCurrent {
			prefix = "* "
		}
		marker := ""
		if branch.IsRemote {
			marker = " (remote)"
		}
		fmt.Fprintf(&sb, "%s%s %s%s\n", prefix, shortHash(branch.PointsTo), branch.Name, marker)
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

// RenderJSON renders branches as a versioned JSON document.
func (r *BranchGraphRenderer) RenderJSON(graph *models.BranchGraph) (string, error) {
	doc := branchDocument{
		SchemaVersion: SchemaVersion,
		CurrentBranch: graph.CurrentBranch,
		Branches:      make([]branchRecord, 0, len(graph.Branches)),
	}
	for _, b := range graph.Branches {
		doc.Branches = append(doc.Branches, branchRecord{
			Name:      b.Name,
			IsCurrent: b.IsCurrent,
			IsRemote:  b.IsRemote,
			Hash:      b.PointsTo,
			Upstream:  b.Upstream,
		})
	}
	raw, err := marshalJSON(doc)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(raw, "\n"), nil
}
