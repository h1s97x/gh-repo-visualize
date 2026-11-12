package visualize

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"html/template"
	"strings"

	"github.com/mattn/go-runewidth"
)

// SchemaVersion is the version of the machine-readable output contract.
// Fields may be added, but never removed or renamed, within a major version.
const SchemaVersion = "1"

type commitRecord struct {
	Hash      string   `json:"hash"`
	ShortHash string   `json:"short_hash"`
	Author    string   `json:"author"`
	Email     string   `json:"email"`
	Date      string   `json:"date"`
	Message   string   `json:"message"`
	Parents   []string `json:"parents,omitempty"`
}

type commitDocument struct {
	SchemaVersion string         `json:"schema_version"`
	Commits       []commitRecord `json:"commits"`
}

type branchRecord struct {
	Name      string `json:"name"`
	IsCurrent bool   `json:"is_current"`
	IsRemote  bool   `json:"is_remote"`
	Hash      string `json:"hash"`
	Upstream  string `json:"upstream"`
}

type branchDocument struct {
	SchemaVersion string         `json:"schema_version"`
	CurrentBranch string         `json:"current_branch"`
	Branches      []branchRecord `json:"branches"`
}

// marshalJSON produces stable, correctly escaped JSON.
func marshalJSON(v any) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "{}\n"
	}
	return buf.String()
}

// MarshalJSON exposes the shared, stable serializer to other packages.
func MarshalJSON(v any) string { return marshalJSON(v) }

// writeCSV produces RFC 4180 compliant CSV using the standard library.
func writeCSV(rows [][]string) string {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	for _, row := range rows {
		_ = w.Write(row)
	}
	w.Flush()
	return buf.String()
}

// renderHTMLTemplate executes an auto-escaping HTML template.
func renderHTMLTemplate(t *template.Template, data any) string {
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return ""
	}
	return buf.String()
}

// shortHash returns at most seven runes without panicking on short values.
func shortHash(hash string) string {
	runes := []rune(hash)
	if len(runes) <= 7 {
		return hash
	}
	return string(runes[:7])
}

func escapeMarkdown(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "`", "\\`")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

// truncate shortens a string by runes, not bytes.
func truncate(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if maxLen <= 0 || len(runes) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return string(runes[:maxLen])
	}
	return string(runes[:maxLen-3]) + "..."
}

func displayWidth(s string) int {
	return runewidth.StringWidth(stripANSI(s))
}

func padRight(s string, width int) string {
	visible := displayWidth(s)
	if visible >= width-1 {
		return s
	}
	return s + strings.Repeat(" ", width-1-visible)
}

// padTo pads a string to a fixed display width, ignoring ANSI codes.
func padTo(s string, width int) string {
	visible := displayWidth(s)
	if visible >= width {
		return s
	}
	return s + strings.Repeat(" ", width-visible)
}

// tableRow wraps content in a closed box row: "│ " + padded content + "│".
func tableRow(content string, width int) string {
	return "│ " + padRight(content, width-2) + "│"
}

func centered(s string, width int) string {
	visible := displayWidth(s)
	pad := (width - visible) / 2
	if pad < 0 {
		pad = 0
	}
	right := width - pad - visible
	if right < 0 {
		right = 0
	}
	return strings.Repeat(" ", pad) + s + strings.Repeat(" ", right)
}

// stripANSI removes ANSI escape codes from a string.
func stripANSI(s string) string {
	var result strings.Builder
	inANSI := false
	for _, r := range s {
		if r == '\x1b' {
			inANSI = true
			continue
		}
		if inANSI && r == 'm' {
			inANSI = false
			continue
		}
		if !inANSI {
			result.WriteRune(r)
		}
	}
	return result.String()
}
