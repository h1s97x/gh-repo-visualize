package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/h1s97x/gh-repo-visualize/internal/errors"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

// Client wraps git command operations
type Client struct {
	repoPath string
}

// NewClient creates a new git client
func NewClient(repoPath string) *Client {
	if repoPath == "" {
		repoPath, _ = os.Getwd()
	}
	return &Client{repoPath: repoPath}
}

// IsGitRepo checks if the path is a git repository
func (c *Client) IsGitRepo() bool {
	gitDir := filepath.Join(c.repoPath, ".git")
	if _, err := os.Stat(gitDir); err == nil {
		return true
	}
	cmd := exec.Command("git", "rev-parse", "--is-inside-work-tree")
	cmd.Dir = c.repoPath
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(output)) == "true"
}

// runGit executes a git command and returns the output. Used for short-lived
// commands whose output is small; log output goes through streamGit instead.
func (c *Client) runGit(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = c.repoPath

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", errors.GitError(strings.Join(args, " "), stderr.String(), err)
	}

	return stdout.String(), nil
}

// streamGit runs a git command and parses stdout as a commit stream. On a
// parse error the pipe is closed so the child process cannot block on write.
func (c *Client) streamGit(consume func(*models.Commit) error, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = c.repoPath

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return errors.GitError(strings.Join(args, " "), err.Error(), err)
	}
	if err := cmd.Start(); err != nil {
		return errors.GitError(strings.Join(args, " "), stderr.String(), err)
	}

	_, scanErr := scanCommits(stdout, consume)
	if scanErr != nil {
		_ = stdout.Close()
		_ = cmd.Wait()
		return scanErr
	}
	if err := cmd.Wait(); err != nil {
		return errors.GitError(strings.Join(args, " "), stderr.String(), err)
	}
	return nil
}

// GetCurrentBranch returns the current branch name
func (c *Client) GetCurrentBranch() (string, error) {
	output, err := c.runGit("branch", "--show-current")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(output), nil
}

// GetBranches returns all branch names
func (c *Client) GetBranches() ([]string, error) {
	output, err := c.runGit("branch", "--list", "--all", "--format=%(refname:short)")
	if err != nil {
		return nil, err
	}

	branches := []string{}
	for _, b := range strings.Split(output, "\n") {
		b = strings.TrimSpace(b)
		if b != "" {
			branches = append(branches, b)
		}
	}
	return branches, nil
}

// GetCommits retrieves commits with optional filters.
//
// By default all refs are searched, except Git notes refs which are metadata
// rather than project commits. Pass Branch or Refs to restrict the range.
func (c *Client) GetCommits(opts *LogOptions) ([]*models.Commit, error) {
	if !c.IsGitRepo() {
		return nil, errors.NotGitRepo(c.repoPath)
	}
	if opts == nil {
		opts = &LogOptions{}
	}
	if opts.Limit < 0 {
		return nil, errors.InvalidInput("limit", fmt.Sprintf("%d", opts.Limit))
	}

	args, err := c.buildLogArgs(opts, "--pretty=format:"+logFormat)
	if err != nil {
		return nil, err
	}

	commits := []*models.Commit{}
	if err := c.streamGit(func(commit *models.Commit) error {
		commits = append(commits, commit)
		return nil
	}, args...); err != nil {
		return nil, err
	}
	return commits, nil
}

// buildLogArgs builds the shared git log arguments for commit and churn
// queries, so both always apply exactly the same filters.
func (c *Client) buildLogArgs(opts *LogOptions, format string) ([]string, error) {
	if opts == nil {
		opts = &LogOptions{}
	}
	if opts.Limit < 0 {
		return nil, errors.InvalidInput("limit", fmt.Sprintf("%d", opts.Limit))
	}

	args := []string{"log", format}
	if opts.Limit > 0 {
		args = append(args, fmt.Sprintf("--max-count=%d", opts.Limit))
	}
	if opts.Author != "" {
		args = append(args, "--regexp-ignore-case", "--author="+opts.Author)
	}
	if opts.Since != "" {
		args = append(args, "--since="+opts.Since)
	}
	if opts.Until != "" {
		args = append(args, "--until="+opts.Until)
	}

	if opts.Baseline != "" {
		if err := c.validateBaseline(opts.Baseline); err != nil {
			return nil, err
		}
		args = append(args, opts.Baseline+"..HEAD")
	} else {
		refs, err := c.resolveRefs(opts)
		if err != nil {
			return nil, err
		}
		if len(refs) > 0 {
			args = append(args, refs...)
		} else {
			// --exclude applies to the following --all, so keep this order.
			args = append(args, "--exclude=refs/notes/*", "--all")
		}
	}
	args = append(args, "--")
	return args, nil
}

// validateBaseline verifies that a baseline ref exists before building a
// baseline..HEAD revision range.
func (c *Client) validateBaseline(ref string) error {
	if strings.HasPrefix(ref, "-") {
		return errors.InvalidInput("baseline", ref)
	}
	if _, err := c.runGit("rev-parse", "--verify", "--quiet", ref+"^{commit}"); err != nil {
		return errors.InvalidBranch(ref)
	}
	return nil
}

// resolveRefs validates user-supplied revisions before passing them to git.
func (c *Client) resolveRefs(opts *LogOptions) ([]string, error) {
	refs := append([]string(nil), opts.Refs...)
	if opts.Branch != "" {
		refs = append(refs, opts.Branch)
	}
	for _, ref := range refs {
		if strings.HasPrefix(ref, "-") {
			return nil, errors.InvalidInput("ref", ref)
		}
		if _, err := c.runGit("rev-parse", "--verify", "--quiet", ref+"^{commit}"); err != nil {
			return nil, errors.InvalidBranch(ref)
		}
	}
	return refs, nil
}

// GetCommitStats returns statistics about commits
func (c *Client) GetCommitStats(opts *LogOptions) (*models.Stats, error) {
	commits, err := c.GetCommits(opts)
	if err != nil {
		return nil, err
	}

	stats := models.NewStats()
	stats.Calculate(commits)
	return stats, nil
}
