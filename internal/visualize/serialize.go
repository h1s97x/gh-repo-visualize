package visualize

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"

	"github.com/mattn/go-runewidth"
)

// SchemaVersion is the version of the machine-readable output contract.
// Fields may be added, but never removed or renamed, within a major version.
const SchemaVersion = "1"

// widthCondition fixes character widths for layout calculations: CJK
// ideographs stay two columns wide, while East Asian ambiguous characters
// (box-drawing borders, arrows, punctuation) count as one column so table
// grids line up consistently regardless of the host locale. Using
// runewidth's global default would count box borders as two columns on CJK
// systems and make measured widths disagree with the rendered grid.
var widthCondition = &runewidth.Condition{EastAsianWidth: false}

func runeWidth(r rune) int {
	w := widthCondition.RuneWidth(r)
	if w < 0 {
		return 0
	}
	return w
}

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
func marshalJSON(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", fmt.Errorf("marshal JSON: %w", err)
	}
	return buf.String(), nil
}

// MarshalJSON exposes the shared, stable serializer to other packages.
func MarshalJSON(v any) (string, error) { return marshalJSON(v) }

// writeCSV produces RFC 4180 compliant CSV using the standard library.
func writeCSV(rows [][]string) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	for _, row := range rows {
		if err := w.Write(row); err != nil {
			return "", fmt.Errorf("write CSV row: %w", err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", fmt.Errorf("flush CSV: %w", err)
	}
	return buf.String(), nil
}

// renderHTMLTemplate executes an auto-escaping HTML template.
func renderHTMLTemplate(t *template.Template, data any) (string, error) {
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("render HTML template: %w", err)
	}
	return buf.String(), nil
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

// truncate shortens a string to a terminal display width, preserving ANSI
// escape sequences. Wide (CJK) runes count as two columns and are never split.
func truncate(s string, maxWidth int) string {
	s = strings.TrimSpace(s)
	if maxWidth <= 0 {
		return s
	}
	return truncateANSI(s, maxWidth)
}

// truncateANSI truncates s to at most maxWidth display columns. When space
// permits it appends "...". ANSI SGR sequences are copied and a reset is
// emitted if truncation cut through styled text.
func truncateANSI(s string, maxWidth int) string {
	if maxWidth <= 0 || displayWidth(s) <= maxWidth {
		return s
	}

	suffix := ""
	budget := maxWidth
	if maxWidth > 3 {
		suffix = "..."
		budget = maxWidth - 3
	}

	runes := []rune(s)
	var b strings.Builder
	used := 0
	hadANSI := false
	stopped := false
	for i := 0; i < len(runes); {
		if runes[i] == '\x1b' {
			n := ansiSeqLen(runes[i:])
			if n <= 0 {
				n = 1
			}
			if !stopped {
				b.WriteString(string(runes[i : i+n]))
				hadANSI = true
			}
			i += n
			continue
		}
		if stopped {
			i++
			continue
		}
		r := runes[i]
		w := runeWidth(r)
		if used+w > budget {
			stopped = true
			i++
			continue
		}
		b.WriteRune(r)
		used += w
		i++
	}
	if stopped && hadANSI {
		b.WriteString("\x1b[0m")
	}
	b.WriteString(suffix)
	return b.String()
}

func displayWidth(s string) int {
	return widthCondition.StringWidth(stripANSI(s))
}

// padRight pads or clips a string to width-1 display columns. Keeping the
// historical width-1 convention lets tableRow add borders without overflow.
func padRight(s string, width int) string {
	target := width - 1
	if target <= 0 {
		return ""
	}
	if displayWidth(s) > target {
		s = truncateANSI(s, target)
	}
	visible := displayWidth(s)
	if visible < target {
		s += strings.Repeat(" ", target-visible)
	}
	return s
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

// ansiSeqLen returns the length in runes of the ANSI escape sequence starting
// at r[0], or 0 if r does not start a recognised sequence.
func ansiSeqLen(r []rune) int {
	if len(r) == 0 || r[0] != '\x1b' {
		return 0
	}
	if len(r) == 1 {
		return 1
	}
	if r[1] == '[' {
		for i := 2; i < len(r); i++ {
			if r[i] >= 0x40 && r[i] <= 0x7e {
				return i + 1
			}
		}
		return len(r)
	}
	return 2
}

// stripANSI removes ANSI escape codes from a string.
func stripANSI(s string) string {
	runes := []rune(s)
	var result strings.Builder
	for i := 0; i < len(runes); {
		if runes[i] == '\x1b' {
			n := ansiSeqLen(runes[i:])
			if n > 0 {
				i += n
				continue
			}
		}
		result.WriteRune(runes[i])
		i++
	}
	return result.String()
}
