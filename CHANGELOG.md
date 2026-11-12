# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Terminal color support: `--color` / `--no-color` and Conventional-Commit-based coloring ([#2](https://github.com/h1s97x/gh-repo-visualize/issues/2))
- `branch` subcommand with `ascii`, `tree` and `json` output ([#5](https://github.com/h1s97x/gh-repo-visualize/issues/5))
- `--since` / `--until` date range filtering for the default command and `stats` ([#6](https://github.com/h1s97x/gh-repo-visualize/issues/6))
- CSV, Markdown and HTML export formats ([#7](https://github.com/h1s97x/gh-repo-visualize/issues/7))
- `--refs` whitelist and Git notes exclusion for a stable ref range
- `NO_COLOR`, `CLICOLOR_FORCE` and `TERM=dumb` support
- Versioned machine-readable output (`schema_version: "1"`) for `visualize`, `stats` and `branch`
- `email` / `parents` and full `by_date` / `by_day_of_week` / `by_hour` breakdowns in JSON
- RFC 4180 CSV output and auto-escaped HTML using the standard library
- `First` / `Latest` author dates, deterministic author ordering and fixed tie-breaking
- Regression tests for parsers, renderers, models and errors, plus a 60% coverage gate in CI
- `--output/-o` for writing reports to a file with clean stdout/stderr separation
- Stable exit codes `0/1/2/3/4/5/6/7`, documented in `docs/OUTPUT_SCHEMA.md`
- `--baseline <ref>` to analyze only `baseline..HEAD` (diff window)
- `--check` Conventional Commits validation with text/JSON results and exit code 7
- `stats --limit` to bound large repositories
- `docs/OUTPUT_SCHEMA.md` (schema v1 contract) and `examples/ci-report.yml`
- Streaming `git log` parsing (`scanCommits` / `streamGit`), avoiding a full in-memory copy of command output
- Benchmarks for log parsing and real-repository reads (`go test -bench . ./internal/git`)
- `--graph` / `--graph-format ascii|dot|json`: lane-based commit DAG, Graphviz DOT output and schema v1 graph-data JSON documents
- `stats` insights: contributor concentration, bus factor, merge ratio, 30-day activity comparison with weekly buckets, active days and longest gap
- `--stale-days N` for stale branches and `--churn` (`git log --numstat`) for added/deleted lines and touched files
- Insights rendered in ASCII, CSV, Markdown, HTML and JSON outputs
- `stats` Verdict: deterministic conclusions (concentration risk, activity trend, stale branches, churn, long gaps) at the top of terminal and Markdown reports
- HTML report: CSS-only weekly-activity and top-contributor charts plus a verdict panel (no JavaScript or external assets)
- [#8](https://github.com/h1s97x/gh-repo-visualize/issues/8) leaderboard delivered as a built-in Top Contributors section rather than a separate command

### Fixed
- `--branch` and `--limit` are no longer ignored when used together
- Author filtering is now genuinely case-insensitive (`--regexp-ignore-case` instead of an invalid `(?i)` prefix) ([#1](https://github.com/h1s97x/gh-repo-visualize/issues/1))
- `stats --color`, `branch --color` and `--no-color` no longer fail with "flag provided but not defined"
- Commit records with `|`, backslashes, quotes, CR or CJK characters no longer corrupt parsing
- Default `--all` no longer counts Git notes metadata commits
- Progress bars remain visible without colors, and `--no-color` leaves no ANSI codes behind
- Unknown branches and negative `--limit` are rejected instead of silently ignored
- gh extension installer: correct archive binary name, checksum verification, Windows zip and argument forwarding on first run
- Hand-built JSON no longer breaks on backslashes, quotes, control characters or CJK text
- CSV cells containing commas, pipes or quotes are escaped correctly
- HTML commit messages and tooltips are auto-escaped
- CJK/emoji truncation and column widths no longer corrupt ASCII tables
- Single-day averages, same-name authors with different e-mails and `First`/`Latest` dates are now correct
- Renderer output no longer has a stray trailing blank line
- Unknown `--format` values are rejected instead of silently falling back to ASCII
- ASCII tables now close every row with a right border and align header columns with data; commit messages use the available width, and long branch/upstream names are truncated

### Changed
- Default range is now "all refs except `refs/notes/*`"; use `--refs` for an explicit list
- `--color` / `--no-color` are global options that work before or after a subcommand
- JSON output is now an object with `schema_version` and `commits` (breaking change)
- `stats -f csv` is now a single `section,key,value` table (breaking change)
- `by_author` keys now include the author e-mail; `Stats.Calculate` is idempotent and returns authors in a stable order
- No-data results now exit with code 5 and write the notice to stderr, keeping stdout clean
- `--check -f json` produces a versioned JSON document with violations
- `GetCommits` / `GetBranchCommits` now consume git output as a stream; output contracts are unchanged
- `git log` argument construction is shared between commit and churn queries via `buildLogArgs`

## [1.0.0] - 2026-03-25

### Added
- `gh-repo-visualize` default command to display the commit list
  - `--limit/-n` flag to limit number of commits
  - `--branch/-b` flag to filter by branch
  - `--author/-a` flag to filter by author
  - `--format/-f` flag for output format (ascii, compact, json)
- `gh-repo-visualize stats` command to display commit statistics
  - `--by-author` flag for author breakdown
  - `--by-day` flag for daily breakdown
- ASCII art visualization with box drawing characters
- JSON output format for scripting and integration
- Compact one-line output format
- Cross-platform builds (Linux, macOS, Windows)
- GitHub Actions CI/CD pipeline
- Automated releases with GoReleaser

### Technical
- Go 1.22+ support
- urfave/cli/v2 and charmbracelet/lipgloss
- Clean architecture with cmd/ and internal/ separation
- Custom error types for better error handling

[Unreleased]: https://github.com/h1s97x/gh-repo-visualize/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/h1s97x/gh-repo-visualize/releases/tag/v1.0.0
