package visualize

import (
	"fmt"
	"html/template"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

// RenderOptions holds options for rendering
type RenderOptions struct {
	Format    string // "ascii", "json", "dot"
	Width     int
	ShowGraph bool
	Color     bool // Enable color output
}

// GraphRenderer renders commit graphs
type GraphRenderer struct {
	options RenderOptions
	colors  *ColorScheme
}

// NewGraphRenderer creates a new graph renderer
func NewGraphRenderer(opts RenderOptions) *GraphRenderer {
	if opts.Width == 0 {
		opts.Width = 80
	}
	colors := NewColorScheme(opts.Color)
	return &GraphRenderer{options: opts, colors: colors}
}

// Render renders a commit list as ASCII graph
func (r *GraphRenderer) Render(commits []*models.Commit) string {
	if len(commits) == 0 {
		return "No commits to display"
	}

	var sb strings.Builder
	width := r.options.Width

	border := r.colors.Border.Render("╭") + strings.Repeat("─", width-2) + r.colors.Border.Render("╮")
	sb.WriteString(border + "\n")

	header := fmt.Sprintf("%-1s %-7s %-15s %-10s %s",
		" ", "Commit", "Author", "Date", "Message")
	if r.colors.Enabled {
		header = r.colors.Header.Render(header)
	}
	sb.WriteString(tableRow(header, width) + "\n")

	borderMid := r.colors.Border.Render("├") + strings.Repeat("─", width-2) + r.colors.Border.Render("┤")
	sb.WriteString(borderMid + "\n")

	for _, commit := range commits {
		sb.WriteString(tableRow(r.renderLine(commit), width) + "\n")

		if len(commit.Parents) > 1 {
			parentShortHashes := make([]string, len(commit.Parents))
			for i, p := range commit.Parents {
				parentShortHashes[i] = shortHash(p)
			}
			mergeStyle := r.colors.Merge
			if !r.colors.Enabled {
				mergeStyle = lipgloss.NewStyle()
			}
			mergeInfo := "  " + mergeStyle.Render("└─ Merge: ") + strings.Join(parentShortHashes, ", ")
			sb.WriteString(tableRow(mergeInfo, width) + "\n")
		}
	}

	borderBottom := r.colors.Border.Render("╰") + strings.Repeat("─", width-2) + r.colors.Border.Render("╯")
	sb.WriteString(borderBottom)

	return sb.String()
}

// renderLine renders a single commit line
func (r *GraphRenderer) renderLine(commit *models.Commit) string {
	graph := "●"
	if r.colors.Enabled {
		graph = r.colors.Feat.Render("●")
	}

	msgWidth := r.options.Width - 41
	if msgWidth < 12 {
		msgWidth = 12
	}
	msg := r.colors.GetCommitStyle(commit.Message).Render(models.TruncateMessage(commit.Message, msgWidth))

	hashStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#22C55E"))
	if r.colors.Enabled {
		hashStyle = hashStyle.Bold(true)
	}

	return fmt.Sprintf("%s %s %s %s %s",
		graph,
		hashStyle.Render(commit.ShortHash),
		r.colors.Meta.Render(padTo(truncate(commit.Author, 15), 15)),
		r.colors.Meta.Render(commit.Date.Format("2006-01-02")),
		msg,
	)
}

// RenderCompact renders a compact view
func (r *GraphRenderer) RenderCompact(commits []*models.Commit) string {
	if len(commits) == 0 {
		return "No commits to display"
	}

	var sb strings.Builder
	for _, commit := range commits {
		msg := r.colors.GetCommitStyle(commit.Message).Render(models.TruncateMessage(commit.Message, 40))
		fmt.Fprintf(&sb, "%s %s %s %s\n",
			commit.ShortHash,
			commit.Date.Format("2006-01-02"),
			truncate(commit.Author, 12),
			msg,
		)
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

// RenderJSON renders commits as a versioned JSON document.
func (r *GraphRenderer) RenderJSON(commits []*models.Commit) (string, error) {
	doc := commitDocument{
		SchemaVersion: SchemaVersion,
		Commits:       make([]commitRecord, 0, len(commits)),
	}
	for _, c := range commits {
		doc.Commits = append(doc.Commits, commitRecord{
			Hash:      c.Hash,
			ShortHash: c.ShortHash,
			Author:    c.Author,
			Email:     c.Email,
			Date:      c.Date.Format("2006-01-02"),
			Message:   c.Message,
			Parents:   c.Parents,
		})
	}
	raw, err := marshalJSON(doc)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(raw, "\n"), nil
}

// RenderCSV renders commits as RFC 4180 CSV.
func (r *GraphRenderer) RenderCSV(commits []*models.Commit) (string, error) {
	rows := [][]string{{"Hash", "ShortHash", "Author", "Email", "Date", "Message", "Parents"}}
	for _, c := range commits {
		rows = append(rows, []string{
			c.Hash,
			c.ShortHash,
			c.Author,
			c.Email,
			c.Date.Format("2006-01-02 15:04:05"),
			c.Message,
			strings.Join(c.Parents, ";"),
		})
	}
	raw, err := writeCSV(rows)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(raw, "\n"), nil
}

// RenderMarkdown renders commits as a Markdown table.
func (r *GraphRenderer) RenderMarkdown(commits []*models.Commit) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Commit History\n\n**Total Commits:** %d\n\n", len(commits))
	sb.WriteString("| Commit | Author | Date | Message |\n")
	sb.WriteString("|--------|--------|------|--------|\n")

	for _, commit := range commits {
		fmt.Fprintf(&sb, "| `%s` | %s | %s | %s |\n",
			commit.ShortHash,
			escapeMarkdown(commit.Author),
			commit.Date.Format("2006-01-02"),
			escapeMarkdown(models.TruncateMessage(commit.Message, 50)),
		)
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

type commitHTMLRow struct {
	ShortHash   string
	Author      string
	Date        string
	Message     string
	FullMessage string
}

var commitHTMLTemplate = template.Must(template.New("commit-history").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Commit History</title>
<style>
body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; margin: 40px; }
table { border-collapse: collapse; width: 100%; }
th, td { border: 1px solid #ddd; padding: 8px 12px; text-align: left; }
th { background-color: #f4f4f4; }
tr:nth-child(even) { background-color: #fafafa; }
.commit { font-family: monospace; color: #0366d6; }
.message { max-width: 400px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
</head>
<body>
<h1>Commit History</h1>
<p><strong>Total Commits:</strong> {{.Total}}</p>
<table>
<thead>
<tr><th>Commit</th><th>Author</th><th>Date</th><th>Message</th></tr>
</thead>
<tbody>
{{range .Commits}}<tr>
<td class="commit">{{.ShortHash}}</td>
<td>{{.Author}}</td>
<td>{{.Date}}</td>
<td class="message" title="{{.FullMessage}}">{{.Message}}</td>
</tr>
{{end}}</tbody>
</table>
</body>
</html>
`))

// RenderHTML renders commits as an auto-escaped HTML page.
func (r *GraphRenderer) RenderHTML(commits []*models.Commit) (string, error) {
	rows := make([]commitHTMLRow, 0, len(commits))
	for _, c := range commits {
		rows = append(rows, commitHTMLRow{
			ShortHash:   c.ShortHash,
			Author:      c.Author,
			Date:        c.Date.Format("2006-01-02"),
			Message:     models.TruncateMessage(c.Message, 60),
			FullMessage: c.Message,
		})
	}
	data := struct {
		Total   int
		Commits []commitHTMLRow
	}{Total: len(commits), Commits: rows}
	raw, err := renderHTMLTemplate(commitHTMLTemplate, data)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(raw, "\n"), nil
}
