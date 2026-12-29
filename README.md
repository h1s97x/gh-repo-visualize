# gh-repo-visualize

<p align="center">
  <strong>A GitHub CLI extension for visualizing Git commit history</strong>
</p>

<p align="center">
  <a href="#installation">Installation</a> •
  <a href="#usage">Usage</a> •
  <a href="#examples">Examples</a> •
  <a href="#contributing">Contributing</a>
</p>

---

## Features

- 📊 **Commit List Visualization** - Display Git commit history as an ASCII table
- 📈 **Commit Statistics** - Analyze commit patterns by author, day, and time
- 🌿 **Branch Overview** - List local and remote branches with the `branch` subcommand
- 🎨 **Terminal Colors** - Conventional-Commit-based coloring with `--color` / `--no-color`
- 🔍 **Flexible Filtering** - Filter by branch, author, date range (`--since` / `--until`), or limit count
- 📤 **Multiple Export Formats** - `ascii`, `compact`, `json`, `csv`, `markdown`, `html`
- 🕸️ **Commit Graph (DAG)** - `--graph` with ASCII lanes, Graphviz DOT, and schema v1 JSON
- 🔬 **Insights & Verdict** - Churn, stale branches, contributor concentration, bus factor, activity trend, and deterministic conclusions
- ✅ **CI-friendly Checks** - `--output`, `--baseline`, `--check`, and stable exit codes
- ⚡ **Fast and Lightweight** - Pure Go implementation

## Installation

### Using gh CLI (Recommended)

```bash
gh extension install h1s97x/gh-repo-visualize
```

The extension is invoked as `gh repo-visualize` (not `gh repo visualize`).

### Manual Installation

Download the latest release for your platform:

```bash
# Linux (amd64); use linux-arm64, darwin-amd64 or darwin-arm64 for other platforms
curl -sL https://github.com/h1s97x/gh-repo-visualize/releases/latest/download/gh-repo-visualize-linux-amd64.tar.gz | tar xz
chmod +x gh-repo-visualize
sudo mv gh-repo-visualize /usr/local/bin/

# Windows: download gh-repo-visualize-windows-amd64.zip from the release page

# Or using Go
go install github.com/h1s97x/gh-repo-visualize/cmd/gh-repo-visualize@latest
```

## Usage

### Show Commit Graph

```bash
# Display commit graph for current repository
gh repo-visualize

# Limit to last 50 commits
gh repo-visualize -n 50

# Show commits from a specific branch
gh repo-visualize -b main

# Restrict the ref set explicitly (default: all refs except Git notes)
gh repo-visualize --refs main,origin/main

# Show commits by a specific author (case-insensitive)
gh repo-visualize -a "John Doe"

# Filter by date range
gh repo-visualize --since "2 weeks ago" --until yesterday

# Output in different formats
gh repo-visualize -f json       # JSON
gh repo-visualize -f compact    # Compact one-line
gh repo-visualize -f csv        # CSV
gh repo-visualize -f markdown   # Markdown table
gh repo-visualize -f html       # HTML page
gh repo-visualize -f ascii      # ASCII art (default)

# Color output (auto-detected in terminal)
gh repo-visualize --color       # Force enable colors
gh repo-visualize --no-color    # Disable colors
```

### Show Commit Statistics

```bash
# Display commit statistics
gh repo-visualize stats

# Show breakdown by author / by day
gh repo-visualize stats --by-author
gh repo-visualize stats --by-day

# Output in different formats
gh repo-visualize stats -f json
gh repo-visualize stats -f csv
gh repo-visualize stats -f markdown
gh repo-visualize stats -f html

# --color / --no-color work before or after the subcommand
gh repo-visualize stats --color
gh repo-visualize --no-color stats

# Add churn and stale-branch insights to a report
gh repo-visualize stats --churn --stale-days 90 -f markdown --output report.md
```

### Commit Graph (DAG)

```bash
# Lane-based ASCII DAG; merges are marked
gh repo-visualize --refs main --graph

# Graphviz or machine-readable graph data
gh repo-visualize --graph --graph-format dot --output graph.dot
gh repo-visualize --graph --graph-format json --output graph.json
```

### Show Branches

```bash
gh repo-visualize branch
gh repo-visualize branch -n 10
gh repo-visualize branch -f tree
gh repo-visualize branch -f json
```

## Flags

`--color` / `--no-color` are global options and work before or after a subcommand (`NO_COLOR`, `CLICOLOR_FORCE` and `TERM=dumb` are respected). `--output/-o` is shared by all three commands; data goes to that file instead of stdout. See [docs/OUTPUT_SCHEMA.md](docs/OUTPUT_SCHEMA.md) for the output contract and exit codes.

### `gh repo-visualize`

| Flag | Alias | Description | Default |
|------|-------|-------------|---------|
| `--limit` | `-n` | Number of commits to display (`0` = no limit) | `20` |
| `--branch` | `-b` | Filter by branch | (all refs except notes) |
| `--refs` | | Comma-separated refs to include | (all refs except notes) |
| `--baseline` | | Only commits after this ref (`baseline..HEAD`) | (none) |
| `--author` | `-a` | Filter by author (case-insensitive regex) | (all authors) |
| `--since` | | Show commits since this date | (none) |
| `--until` | | Show commits until this date | (none) |
| `--format` | `-f` | Output format: `ascii`, `compact`, `json`, `csv`, `markdown`, `html` | `ascii` |
| `--check` | | Validate Conventional Commits (exit 7 on violations; `-f text` or `json`) | `false` |
| `--graph` | | Render the commit DAG instead of a flat list | `false` |
| `--graph-format` | | Graph output: `ascii`, `dot`, `json` | `ascii` |
| `--output` | `-o` | Write output to a file | stdout |

### `gh repo-visualize stats`

| Flag | Alias | Description | Default |
|------|-------|-------------|---------|
| `--by-author` | | Show breakdown by author | `false` |
| `--by-day` | | Show breakdown by day | `false` |
| `--limit` | `-n` | Number of commits analyzed (`0` = no limit) | `0` |
| `--branch` | `-b` | Filter by branch | (all refs except notes) |
| `--refs` | | Comma-separated refs to include | (all refs except notes) |
| `--baseline` | | Only analyze commits after this ref | (none) |
| `--stale-days` | | Report branches with no commits for at least N days (0 = disabled) | `0` |
| `--churn` | | Include added/deleted lines and touched files (`--numstat`) | `false` |
| `--author` | `-a` | Filter by author (case-insensitive regex) | (all authors) |
| `--since` | | Show stats since this date | (none) |
| `--until` | | Show stats until this date | (none) |
| `--format` | `-f` | Output format: `ascii`, `json`, `csv`, `markdown`, `html` | `ascii` |
| `--output` | `-o` | Write output to a file | stdout |

### `gh repo-visualize branch`

| Flag | Alias | Description | Default |
|------|-------|-------------|---------|
| `--limit` | `-n` | Number of branches to display | `20` |
| `--format` | `-f` | Output format: `ascii`, `tree`, `json` | `ascii` |
| `--output` | `-o` | Write output to a file | stdout |

## Examples

### Commit Graph Output

```
╭──────────────────────────────────────────────────────────────────────────────╮
│ Commit     Author                   Date         Message                   │
├──────────────────────────────────────────────────────────────────────────────┤
│ ● 53a8d8c John Doe         2024-01-15 feat: Add user authentication
│ ● c3ee2f7 Jane Smith       2024-01-14 fix: Resolve login issue
│ ● a1b2c3d John Doe         2024-01-13 docs: Update README
│   └─ Merge: feature/auth
╰──────────────────────────────────────────────────────────────────────────────╯
```

### Statistics Output

```
╭──────────────────────────────────────────────────────────────────────────────╮
│ Commit Statistics                                                            │
├──────────────────────────────────────────────────────────────────────────────┤
│ Total Commits: 156                                                           │
│ Date Range: 2023-06-01 to 2024-01-15                                         │
│ Avg Commits/Day: 0.7                                                         │
│ Most Active Day: Tuesday                                                     │
│ Most Active Hour: 14:00                                                      │
├──────────────────────────────────────────────────────────────────────────────┤

╭──────────────────────────────────────────────────────────────────────────────╮
│ Commits by Author                                                            │
├──────────────────────────────────────────────────────────────────────────────┤
│   John Doe                   89 commits (57.1%)
│   ███████████████████████████████████████████████████████░░░░░░░░░░░░░░░░░░░░
│   Jane Smith                 45 commits (28.8%)
│   ██████████████████████████████░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░
╰──────────────────────────────────────────────────────────────────────────────╯
```

### JSON Output

All JSON outputs are versioned documents produced with `encoding/json`.
Fields may be added within a major version, but never removed or renamed.

```json
{
  "schema_version": "1",
  "commits": [
    {
      "hash": "53a8d8c99b1ee274dcddc15ce0730b8bebf1ef3e",
      "short_hash": "53a8d8c",
      "author": "John Doe",
      "email": "john@example.com",
      "date": "2026-04-14",
      "message": "feat: Add user authentication",
      "parents": ["parentone", "parenttwo"]
    }
  ]
}
```

`stats -f json` exposes `schema_version` plus `total_commits`, `authors`,
`date_range`, `avg_per_day`, `most_active_day/hour`, `by_author`, `by_date`,
`by_day_of_week` and `by_hour`. `branch -f json` exposes `schema_version`,
`current_branch` and `branches`. CSV output is RFC 4180 compliant (a single
`section,key,value` table for `stats`), and HTML is auto-escaped. The full
contract lives in [docs/OUTPUT_SCHEMA.md](docs/OUTPUT_SCHEMA.md).

`--graph --graph-format json` emits a separate graph-data document
(`schema_version`, `nodes`, `edges`); see [docs/OUTPUT_SCHEMA.md](docs/OUTPUT_SCHEMA.md).

## CI Integration

`--output`, `--baseline` and `--check` are designed for pipelines. Data goes to
stdout (or `--output`), diagnostics go to stderr, and exit codes are stable:
`0` success, `2` invalid arguments, `3` not a Git repo, `4` git failure,
`5` no data, `6` write failure, `7` commit-message check failed.

```bash
# Only commits introduced after the base branch
gh repo-visualize --baseline origin/main -f markdown --output report.md

# Fail the job on Conventional Commits violations
gh repo-visualize --baseline origin/main --check -f json --output check.json
```

`--check` prints text by default and accepts only `-f text` or `-f json`; any
other explicit `--format` exits with code 2.

A ready-to-copy workflow lives in [`examples/ci-report.yml`](examples/ci-report.yml);
the same two commands work in a CNB pipeline job.

## Reports

`stats` starts with a **Verdict** block that turns the metrics into short
conclusions — concentration risk, activity trend, stale branches, churn and
long gaps. The same conclusions appear at the top of `stats` Markdown and HTML
reports (`visualize` reports have no verdict). `stats -f html` also adds
CSS-only weekly-activity and top-contributor charts plus a verdict panel, with
no JavaScript or external assets.

```bash
gh repo-visualize stats --churn --stale-days 90 -f html --output report.html
```

## Performance

Commit-list and `stats` scans consume `git log` output as a stream instead of
buffering it in full; the `--churn` pass (`git log --numstat`) and branch
metadata are still read via buffered commands. Filters (`--limit`, `--since`,
`--until`, `--refs`, `--baseline`) are pushed down to Git. To reproduce the
benchmarks:

```bash
go test -run '^$' -bench . -benchmem -benchtime=100ms ./internal/git
```

On the reference machine, parsing 5,000 records runs at ~535 MB/s; reading all
200 commits of a synthetic repository takes ~4.2 ms/op, and `--limit 20`
~1.2 ms/op.

## Development

### Prerequisites

- Go 1.22 or higher
- Make (optional)

### Building from Source

```bash
# Clone the repository
git clone https://github.com/h1s97x/gh-repo-visualize.git
cd gh-repo-visualize

# Build
make build

# Run tests
make test

# Install locally
make install
```

### Project Structure

```
gh-repo-visualize/
├── cmd/gh-repo-visualize/     # CLI entry point
│   ├── main.go               
│   └── version.go            
├── internal/
│   ├── models/               # Data models
│   ├── git/                  # Git operations
│   ├── visualize/            # Rendering logic
│   ├── cmd/                  # Command handlers
│   ├── flags/                # CLI flags
│   └── errors/               # Error handling
├── .cnb.yml                  # CNB 唯一检查流水线（vet / test / build）
├── .github/workflows/        # 仅保留 release.yml：tag 触发 GoReleaser GitHub Release
├── go.mod
├── Makefile
└── README.md
```

## Roadmap / Planned Features

No new features are currently planned; follow the issue tracker for ideas.

Already delivered (see [CHANGELOG](CHANGELOG.md)):

- [#8](https://github.com/h1s97x/gh-repo-visualize/issues/8) - Contributor leaderboard (delivered through the built-in top-contributor chart and author breakdown)
- [#5](https://github.com/h1s97x/gh-repo-visualize/issues/5) - Branch overview command
- [#6](https://github.com/h1s97x/gh-repo-visualize/issues/6) - Date range filtering (`--since` / `--until`)
- [#7](https://github.com/h1s97x/gh-repo-visualize/issues/7) - Export to CSV, Markdown, HTML

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'feat: add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

MIT License © 2026 h1s97x - see [LICENSE](LICENSE) for details.

## Acknowledgments

- Built with [urfave/cli](https://github.com/urfave/cli) and [lipgloss](https://github.com/charmbracelet/lipgloss)
- Inspired by `git log --graph`
