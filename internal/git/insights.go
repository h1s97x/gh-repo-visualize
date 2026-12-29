package git

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/h1s97x/gh-repo-visualize/internal/errors"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

// GetStaleBranches lists branches whose last commit is at least days old.
// now is an argument so callers (and tests) control the reference point.
func (c *Client) GetStaleBranches(days int, now time.Time) ([]models.StaleBranch, error) {
	if !c.IsGitRepo() {
		return nil, errors.NotGitRepo(c.repoPath)
	}
	if days <= 0 {
		return []models.StaleBranch{}, nil
	}

	output, err := c.runGit(
		"for-each-ref",
		"--format=%(refname:short)%00%(committerdate:unix)%00%(symref)",
		"refs/heads/", "refs/remotes/",
	)
	if err != nil {
		return nil, err
	}

	branches := []models.StaleBranch{}
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\x00")
		if len(parts) < 2 || parts[1] == "" {
			continue
		}
		if len(parts) > 2 && parts[2] != "" {
			continue // skip symbolic refs such as origin/HEAD
		}
		if strings.HasSuffix(parts[0], "/HEAD") {
			continue
		}
		timestamp, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || timestamp <= 0 {
			continue
		}
		last := time.Unix(timestamp, 0).UTC()
		stale := int(now.Sub(last).Hours() / 24)
		if stale < days {
			continue
		}
		branches = append(branches, models.StaleBranch{
			Name:       parts[0],
			LastCommit: last.Format("2006-01-02"),
			DaysStale:  stale,
		})
	}

	sort.Slice(branches, func(i, j int) bool {
		if branches[i].DaysStale != branches[j].DaysStale {
			return branches[i].DaysStale > branches[j].DaysStale
		}
		return branches[i].Name < branches[j].Name
	})
	return branches, nil
}

// GetChurn aggregates added/deleted lines and touched files from --numstat.
func (c *Client) GetChurn(opts *LogOptions) (*models.Churn, error) {
	if !c.IsGitRepo() {
		return nil, errors.NotGitRepo(c.repoPath)
	}
	if opts == nil {
		opts = &LogOptions{}
	}

	args, err := c.buildLogArgs(opts, "--pretty=format:%H")
	if err != nil {
		return nil, err
	}
	args = append(args[:1], append([]string{"--numstat"}, args[1:]...)...)

	output, err := c.runGit(args...)
	if err != nil {
		return nil, err
	}

	churn := &models.Churn{}
	files := make(map[string]bool)
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			continue // commit hash line
		}
		added, errAdded := strconv.Atoi(parts[0])
		deleted, errDeleted := strconv.Atoi(parts[1])
		if errAdded != nil || errDeleted != nil {
			continue // binary files report "-"
		}
		churn.Added += added
		churn.Deleted += deleted
		files[strings.Join(parts[2:], "\t")] = true
	}
	churn.Files = len(files)
	return churn, nil
}
