package git

import (
	"bufio"
	"strconv"
	"strings"
	"time"

	"github.com/h1s97x/gh-repo-visualize/internal/errors"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

// logFormat uses NUL as a field separator so commit subjects, author names and
// e-mail addresses may safely contain '|', quotes, backslashes or CR.
const logFormat = "%H%x00%h%x00%an%x00%ae%x00%at%x00%s%x00%P"

// LogOptions represents options for git log
type LogOptions struct {
	Limit    int
	Branch   string
	Refs     []string
	Baseline string
	Author   string
	Since    string
	Until    string
}

// parseCommits parses NUL-separated git log records into Commit structs.
func parseCommits(output string) ([]*models.Commit, error) {
	commits := []*models.Commit{}

	scanner := bufio.NewScanner(strings.NewReader(output))
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		record := scanner.Text()
		if record == "" {
			continue
		}
		commit, err := parseCommitRecord(record)
		if err != nil {
			return nil, err
		}
		commits = append(commits, commit)
	}
	if err := scanner.Err(); err != nil {
		return nil, errors.GitError("log output", err.Error(), err)
	}

	return commits, nil
}

// parseCommitRecord parses a single NUL-separated record.
func parseCommitRecord(record string) (*models.Commit, error) {
	parts := strings.Split(record, "\x00")
	if len(parts) < 6 {
		return nil, errors.InvalidInput("git log record", record)
	}

	timestamp, err := strconv.ParseInt(parts[4], 10, 64)
	if err != nil {
		return nil, errors.InvalidInput("commit timestamp", parts[4])
	}

	commit := &models.Commit{
		Hash:      parts[0],
		ShortHash: parts[1],
		Author:    parts[2],
		Email:     parts[3],
		Date:      time.Unix(timestamp, 0),
		Message:   parts[5],
		Parents:   []string{},
	}

	if len(parts) > 6 && parts[6] != "" {
		commit.Parents = strings.Fields(parts[6])
	}

	return commit, nil
}

// GetCommitGraph returns a graph representation of commits
func (c *Client) GetCommitGraph(opts *LogOptions) (*models.Graph, error) {
	commits, err := c.GetCommits(opts)
	if err != nil {
		return nil, err
	}

	graph := models.NewGraph()

	for _, commit := range commits {
		graph.AddCommit(commit)
	}

	for _, commit := range commits {
		for i, parent := range commit.Parents {
			edgeType := "parent"
			if i > 0 {
				edgeType = "merge"
			}
			graph.AddEdge(commit.Hash, parent, edgeType, 0)
		}
	}

	return graph, nil
}
