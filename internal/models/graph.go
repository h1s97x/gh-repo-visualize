package models

import "strings"

// Graph represents the commit graph structure
type Graph struct {
	Commits  []*Commit            `json:"commits"`
	Branches map[string][]*Commit `json:"branches"`
	Edges    []*Edge              `json:"edges"`
	Columns  []string             `json:"columns"` // branch names for columns
}

// Edge represents a connection between commits
type Edge struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Type   string `json:"type"`   // "parent", "merge"
	Column int    `json:"column"` // column index for visualization
}

// GraphRow represents a single row in the graph visualization
type GraphRow struct {
	Hash      string   `json:"hash"`
	ShortHash string   `json:"short_hash"`
	Author    string   `json:"author"`
	Date      string   `json:"date"`
	Message   string   `json:"message"`
	Line      string   `json:"line"` // ASCII art line
	Branches  []string `json:"branches,omitempty"`
	IsMerge   bool     `json:"is_merge"`
}

// NewGraph creates a new graph
func NewGraph() *Graph {
	return &Graph{
		Commits:  []*Commit{},
		Branches: make(map[string][]*Commit),
		Edges:    []*Edge{},
		Columns:  []string{},
	}
}

// AddCommit adds a commit to the graph
func (g *Graph) AddCommit(commit *Commit) {
	g.Commits = append(g.Commits, commit)
}

// AddEdge adds an edge to the graph
func (g *Graph) AddEdge(from, to, edgeType string, column int) {
	g.Edges = append(g.Edges, &Edge{
		From:   from,
		To:     to,
		Type:   edgeType,
		Column: column,
	})
}

// TruncateMessage truncates a commit message to a terminal display width
// (wide CJK runes count as two columns) rather than counting runes or bytes.
func TruncateMessage(msg string, maxWidth int) string {
	msg = strings.ReplaceAll(msg, "\n", " ")
	msg = strings.TrimSpace(msg)
	if maxWidth <= 0 || widthCondition.StringWidth(msg) <= maxWidth {
		return msg
	}
	suffix := ""
	budget := maxWidth
	if maxWidth > 3 {
		suffix = "..."
		budget = maxWidth - 3
	}
	var b strings.Builder
	used := 0
	for _, r := range msg {
		w := runeWidth(r)
		if used+w > budget {
			break
		}
		b.WriteRune(r)
		used += w
	}
	return b.String() + suffix
}

// FormatDate formats a commit date
func FormatDate(t string) string {
	// Return short date format
	if len(t) >= 10 {
		return t[:10]
	}
	return t
}
