package git

import (
	"fmt"
	"strings"

	"github.com/h1s97x/gh-repo-visualize/internal/errors"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

// BranchInfo represents information about a branch
type BranchInfo struct {
	Name      string
	IsHead    bool
	IsRemote  bool
	PointsTo  string // commit hash
	Timestamp int64  // commit timestamp the branch points to
}

// GetBranchGraph retrieves branch graph information
func (c *Client) GetBranchGraph(limit int) (*models.BranchGraph, error) {
	if !c.IsGitRepo() {
		return nil, errors.NotGitRepo(c.repoPath)
	}

	currentBranch, _ := c.GetCurrentBranch()

	output, err := c.runGit(
		"for-each-ref",
		"--format=%(refname)%00%(refname:short)%00%(objectname)%00%(upstream:short)%00%(creatordate:unix)%00%(symref)",
		"--sort=-creatordate", "refs/heads/", "refs/remotes/",
	)
	if err != nil {
		return nil, err
	}

	graph := &models.BranchGraph{
		Branches:      make([]*models.Branch, 0),
		CurrentBranch: currentBranch,
	}

	seenBranches := make(map[string]bool)

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		parts := strings.Split(line, "\x00")
		if len(parts) < 3 {
			continue
		}

		refname := parts[0]
		name := parts[1]
		hash := parts[2]
		upstream := ""
		if len(parts) > 3 {
			upstream = parts[3]
		}
		symref := ""
		if len(parts) > 5 {
			symref = parts[5]
		}
		if symref != "" {
			continue // skip symbolic refs such as refs/remotes/origin/HEAD
		}
		if strings.HasPrefix(refname, "refs/remotes/") && strings.HasSuffix(refname, "/HEAD") {
			continue
		}

		if seenBranches[name] {
			continue
		}
		seenBranches[name] = true

		graph.Branches = append(graph.Branches, &models.Branch{
			Name:      name,
			IsCurrent: name == currentBranch,
			IsRemote:  strings.HasPrefix(refname, "refs/remotes/"),
			PointsTo:  hash,
			Upstream:  upstream,
		})
	}

	if limit > 0 && len(graph.Branches) > limit {
		graph.Branches = graph.Branches[:limit]
	}

	return graph, nil
}

// GetBranchCommits gets commits for a specific branch with branch tracking
func (c *Client) GetBranchCommits(branch string, limit int) ([]*models.Commit, error) {
	if strings.HasPrefix(branch, "-") {
		return nil, errors.InvalidInput("branch", branch)
	}

	args := []string{"log", "--pretty=format:" + logFormat}
	if limit > 0 {
		args = append(args, fmt.Sprintf("--max-count=%d", limit))
	}
	args = append(args, branch, "--")

	commits := []*models.Commit{}
	if err := c.streamGit(func(commit *models.Commit) error {
		commits = append(commits, commit)
		return nil
	}, args...); err != nil {
		return nil, err
	}
	return commits, nil
}
