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

### Known Issues
- Author filtering ([#1](https://github.com/h1s97x/gh-repo-visualize/issues/1)) is still case-sensitive: the current `--author=(?i)<name>` expression is not a valid Git ERE and matches nothing.
- `--branch` / `--limit` are ignored when used together; see the issue tracker for details.

### Planned
- [#8](https://github.com/h1s97x/gh-repo-visualize/issues/8) - Contributor leaderboard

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
