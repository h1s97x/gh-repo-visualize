package visualize

import (
	"fmt"
	"strings"

	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

// DAGNode is a commit placed in a graph lane.
type DAGNode struct {
	Hash      string `json:"hash"`
	ShortHash string `json:"short_hash"`
	Message   string `json:"message"`
	Column    int    `json:"column"`
}

// DAGEdge is a parent (or merge-parent) link between two commits.
type DAGEdge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Type   string `json:"type"`
	Column int    `json:"column"`
}

// DAGDocument is the schema v1 graph-data document.
type DAGDocument struct {
	SchemaVersion string    `json:"schema_version"`
	Nodes         []DAGNode `json:"nodes"`
	Edges         []DAGEdge `json:"edges"`
}

// DAGRenderer renders commit history as a graph rather than a flat list.
type DAGRenderer struct {
	width int
}

func NewDAGRenderer(width int) *DAGRenderer {
	if width <= 0 {
		width = 80
	}
	return &DAGRenderer{width: width}
}

type dagLayout struct {
	columns   map[string]int
	edges     []DAGEdge
	maxColumn int
}

// layout assigns a lane to each commit. The first parent inherits its child's
// lane; additional merge parents open new lanes. This is a deliberately simple
// strategy (see the M2.1 fallback in docs/ROADMAP.md).
func (r *DAGRenderer) layout(commits []*models.Commit) dagLayout {
	layout := dagLayout{
		columns: make(map[string]int),
		edges:   []DAGEdge{},
	}
	nextColumn := 0

	for _, commit := range commits {
		column, ok := layout.columns[commit.Hash]
		if !ok {
			column = nextColumn
			nextColumn++
			layout.columns[commit.Hash] = column
		}
		if column > layout.maxColumn {
			layout.maxColumn = column
		}

		for i, parent := range commit.Parents {
			edgeType := "parent"
			if i > 0 {
				edgeType = "merge"
			}
			parentColumn, assigned := layout.columns[parent]
			if !assigned {
				if i == 0 {
					parentColumn = column
				} else {
					parentColumn = nextColumn
					nextColumn++
				}
				layout.columns[parent] = parentColumn
			}
			layout.edges = append(layout.edges, DAGEdge{
				From:   commit.Hash,
				To:     parent,
				Type:   edgeType,
				Column: parentColumn,
			})
		}
	}
	return layout
}

// RenderASCII renders a simplified lane-based DAG.
func (r *DAGRenderer) RenderASCII(commits []*models.Commit) string {
	if len(commits) == 0 {
		return "No commits to display"
	}

	layout := r.layout(commits)
	var sb strings.Builder
	sb.WriteString("Commit Graph\n")

	for _, commit := range commits {
		column := layout.columns[commit.Hash]
		var prefix strings.Builder
		for i := 0; i < column; i++ {
			prefix.WriteString("| ")
		}
		prefix.WriteString("* ")

		msgWidth := r.width - 14 - column*2
		if msgWidth < 12 {
			msgWidth = 12
		}
		line := fmt.Sprintf("%s%s %s", prefix.String(), commit.ShortHash,
			models.TruncateMessage(commit.Message, msgWidth))
		if len(commit.Parents) > 1 {
			line += " (merge)"
		}
		sb.WriteString(line + "\n")
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

func escapeDOT(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

// RenderDOT renders a Graphviz document. %q quoting keeps labels valid even
// when commit messages contain quotes, backslashes or CJK text.
func (r *DAGRenderer) RenderDOT(commits []*models.Commit) string {
	var sb strings.Builder
	sb.WriteString("digraph commits {\n  rankdir=TB;\n  node [shape=box, fontname=\"monospace\"];\n")

	for _, commit := range commits {
		fmt.Fprintf(&sb, "  %q [label=%q];\n", commit.Hash,
			escapeDOT(commit.ShortHash+": "+commit.Message))
	}
	for _, edge := range r.layout(commits).edges {
		fmt.Fprintf(&sb, "  %q -> %q [label=%q];\n", edge.From, edge.To, edge.Type)
	}
	sb.WriteString("}")
	return sb.String()
}

// RenderJSON renders graph nodes and edges as a versioned JSON document.
func (r *DAGRenderer) RenderJSON(commits []*models.Commit) (string, error) {
	layout := r.layout(commits)
	doc := DAGDocument{
		SchemaVersion: SchemaVersion,
		Nodes:         make([]DAGNode, 0, len(commits)),
		Edges:         layout.edges,
	}
	for _, commit := range commits {
		doc.Nodes = append(doc.Nodes, DAGNode{
			Hash:      commit.Hash,
			ShortHash: commit.ShortHash,
			Message:   commit.Message,
			Column:    layout.columns[commit.Hash],
		})
	}
	raw, err := marshalJSON(doc)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(raw, "\n"), nil
}
