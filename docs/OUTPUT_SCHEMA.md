# Output Contract (schema v1)

This document is the stability contract for machine-readable output. It is
pinned by `internal/visualize/schema_test.go` and `internal/cmd/m1_test.go`.

## General rules

- Data goes to **stdout**, or to the file given by `--output/-o`. Diagnostics
  and errors go to **stderr** only.
- Every JSON document has `"schema_version": "1"`. Within major version 1,
  fields may be **added** but never removed or renamed; type changes require a
  major version bump.
- JSON is produced with `encoding/json` (`SetEscapeHTML(false)`), CSV is RFC
  4180 via `encoding/csv`, HTML is auto-escaped via `html/template`.
- All outputs end with exactly one newline.

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Unclassified error |
| 2 | Invalid arguments (unknown flag/subcommand, unknown format, negative limit, invalid ref, unsupported `--check` format) |
| 3 | Not a Git repository |
| 4 | Git command failed |
| 5 | Successful query with no data |
| 6 | Could not write `--output` |
| 7 | `--check` found Conventional Commits violations |

## `gh repo-visualize -f json`

| Field | Type | Notes |
|-------|------|-------|
| `schema_version` | string | `"1"` |
| `commits` | array | Commit records, newest first |
| `commits[].hash` | string | Full SHA |
| `commits[].short_hash` | string | Abbreviated SHA |
| `commits[].author` | string | Author name |
| `commits[].email` | string | Author e-mail |
| `commits[].date` | string | `YYYY-MM-DD` |
| `commits[].message` | string | Commit subject |
| `commits[].parents` | array of string | Omitted when empty |

## `gh repo-visualize stats -f json`

| Field | Type | Notes |
|-------|------|-------|
| `schema_version` | string | `"1"` |
| `total_commits` | integer | |
| `authors` | array | Sorted by commits desc, then name/email |
| `authors[].name` / `email` | string | |
| `authors[].commits` | integer | |
| `authors[].percent` | string | e.g. `"57.1%"` |
| `authors[].first` / `latest` | string | `YYYY-MM-DD` |
| `date_range.start` / `end` | string | RFC 3339 timestamp |
| `avg_per_day` | number | Calendar-day average |
| `most_active_day` / `most_active_hour` | string / integer | Deterministic tie-breaking |
| `by_author` | object | `"Name <email>"` → count |
| `by_date` | object | `YYYY-MM-DD` → count |
| `by_day_of_week` / `by_hour` | object | Weekday name / hour → count |

## `gh repo-visualize branch -f json`

| Field | Type | Notes |
|-------|------|-------|
| `schema_version` | string | `"1"` |
| `current_branch` | string | |
| `branches` | array | |
| `branches[].name` / `hash` / `upstream` | string | |
| `branches[].is_current` / `is_remote` | boolean | Remote is based on `refs/remotes/` |

## `--check -f json`

`--check` accepts `-f text` (the default when `--format` is omitted) and
`-f json`. Any other explicit `--format` exits with code 2.

| Field | Type | Notes |
|-------|------|-------|
| `schema_version` | string | `"1"` |
| `checked` | integer | Commits inspected |
| `passed` | boolean | |
| `violations` | array | `{hash, message, reason}` |

## Insights (`stats -f json`)

`stats.insights` is always present. These fields were added within schema v1
and follow the same "add only" rule.

| Field | Type | Notes |
|-------|------|-------|
| `top_author_share` / `top3_share` | number | Percent of commits by the top 1 / top 3 authors |
| `bus_factor` / `total_authors` | integer | Authors needed to cover 80% of commits |
| `merge_count` / `merge_ratio` | integer / number | Commits with more than one parent |
| `active_days` / `longest_gap_days` | integer | Distinct commit days and the largest gap |
| `recent_30_days` / `previous_30_days` | integer | Relative to the newest commit, not wall-clock now |
| `activity_change_pct` | number | Change between the two 30-day windows |
| `weekly` | array | Up to eight seven-day buckets (`week`, `commits`), oldest first |
| `churn` | object | `added`, `deleted`, `files`; present only with `--churn` |
| `stale_branches` | array | `name`, `last_commit`, `days_stale`; present with `--stale-days N` |

`stats -f csv` emits `insight` and `week` sections when insights are present,
`churn` with `--churn`, and `stale_branch` with `--stale-days N`.

## `--graph --graph-format json`

| Field | Type | Notes |
|-------|------|-------|
| `schema_version` | string | `"1"` |
| `nodes` | array | Commits in the selected window |
| `nodes[].hash` / `short_hash` / `message` | string | |
| `nodes[].column` | integer | Lane assigned by the DAG layout |
| `edges` | array | Parent/merge links |
| `edges[].from` / `to` | string | Commit hashes |
| `edges[].type` | string | `parent` or `merge` |
| `edges[].column` | integer | Lane of the target commit |

Edges may reference parent hashes outside the selected window (e.g. with
`--limit` or `--baseline`); use a wider window to include them as nodes.

`--graph --graph-format dot` produces a Graphviz `digraph` document with quoted
labels, and `--graph --graph-format ascii` produces a simplified lane view.
These are graph-data outputs, not additional `-f` display formats.

## CSV

- `visualize -f csv`: header `Hash,ShortHash,Author,Email,Date,Message,Parents`;
  parents are joined with `;`.
- `stats -f csv`: a single `section,key,value` table; sections are `summary`,
  `author`, `date`, `hour`, `day_of_week`, plus `insight` and `week` when
  insights are present, `churn` with `--churn`, and `stale_branch` with
  `--stale-days N`.
- `branch` has no CSV format (use `tree` or `json`).

## HTML

Both `visualize` and `stats` render complete auto-escaped HTML documents.
Commit subjects and tooltips, author names and values are escaped by
`html/template`.

`stats` Markdown and HTML reports additionally include a human-readable
Verdict section; `visualize` reports do not. The Verdict is presentation only
and not part of the machine-readable JSON/CSV contract.

## Compatibility tests

`go test ./internal/visualize ./internal/cmd` verifies the required fields,
schema version, JSON escaping and exit-code mapping. Any change that removes
or renames a field must update this document, bump `SchemaVersion`, and adjust
the tests in the same commit.
