package git

import (
	"bufio"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/h1s97x/gh-repo-visualize/internal/errors"
	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

// logFormat uses NUL as a field separator so commit subjects, author names and
// e-mail addresses may safely contain '|', quotes, backslashes or CR.
const logFormat = "%H%x00%h%x00%an%x00%ae%x00%at%x00%s%x00%P"

const (
	scanInitialBuffer = 64 * 1024
	scanMaxRecord     = 4 * 1024 * 1024
)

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

// scanCommits streams NUL-separated git log records and invokes consume for
// each parsed commit. It never buffers the whole output in memory.
func scanCommits(r io.Reader, consume func(*models.Commit) error) (int, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, scanInitialBuffer), scanMaxRecord)

	count := 0
	for scanner.Scan() {
		record := scanner.Text()
		if record == "" {
			continue
		}
		commit, err := parseCommitRecord(record)
		if err != nil {
			return count, err
		}
		if err := consume(commit); err != nil {
			return count, err
		}
		count++
	}
	if err := scanner.Err(); err != nil {
		return count, errors.GitError("log output", err.Error(), err)
	}
	return count, nil
}

// parseCommits parses a buffered log output. Kept for callers that already
// hold a string (and for tests); production paths use scanCommits.
func parseCommits(output string) ([]*models.Commit, error) {
	commits := []*models.Commit{}
	_, err := scanCommits(strings.NewReader(output), func(commit *models.Commit) error {
		commits = append(commits, commit)
		return nil
	})
	if err != nil {
		return nil, err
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
