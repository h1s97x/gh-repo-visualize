package visualize

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/h1s97x/gh-repo-visualize/internal/models"
)

func dagCommits() []*models.Commit {
	return []*models.Commit{
		{Hash: "c3", ShortHash: "c3", Message: "feat: third", Parents: []string{"c2"}},
		{Hash: "c2", ShortHash: "c2", Message: "fix: second", Parents: []string{"c1"}},
		{Hash: "c1", ShortHash: "c1", Message: "chore: first", Parents: []string{}},
	}
}

func TestDAGLinearLayout(t *testing.T) {
	layout := NewDAGRenderer(80).layout(dagCommits())
	for _, commit := range dagCommits() {
		if got := layout.columns[commit.Hash]; got != 0 {
			t.Errorf("%s assigned to column %d, want 0", commit.Hash, got)
		}
	}
	if len(layout.edges) != 2 {
		t.Fatalf("got %d edges, want 2", len(layout.edges))
	}
	for _, edge := range layout.edges {
		if edge.Type != "parent" || edge.Column != 0 {
			t.Errorf("edge = %+v", edge)
		}
	}
}

func TestDAGMergeOpensNewLane(t *testing.T) {
	commits := []*models.Commit{
		{Hash: "m", ShortHash: "m", Message: "Merge feature", Parents: []string{"a", "b"}},
		{Hash: "a", ShortHash: "a", Message: "feat: a", Parents: []string{"base"}},
		{Hash: "b", ShortHash: "b", Message: "feat: b", Parents: []string{"base"}},
	}
	layout := NewDAGRenderer(80).layout(commits)
	if layout.columns["m"] != 0 || layout.columns["a"] != 0 {
		t.Errorf("first parent should inherit lane 0: %v", layout.columns)
	}
	if layout.columns["b"] != 1 {
		t.Errorf("merge parent should open a new lane: %v", layout.columns)
	}
	mergeEdges := 0
	for _, edge := range layout.edges {
		if edge.Type == "merge" {
			mergeEdges++
			if edge.Column != 1 {
				t.Errorf("merge edge column = %d", edge.Column)
			}
		}
	}
	if mergeEdges != 1 {
		t.Errorf("got %d merge edges, want 1", mergeEdges)
	}
}

func TestDAGRenderASCII(t *testing.T) {
	r := NewDAGRenderer(80)
	out := r.RenderASCII(dagCommits())
	if !strings.HasPrefix(out, "Commit Graph\n") {
		t.Errorf("ASCII output = %q", out)
	}
	lines := strings.Split(out, "\n")
	if len(lines) != 4 {
		t.Errorf("got %d lines, want 4", len(lines))
	}
	for _, line := range lines[1:] {
		if !strings.Contains(line, "* ") || !strings.Contains(line, "c") {
			t.Errorf("commit line = %q", line)
		}
	}
	if got := r.RenderASCII(nil); got != "No commits to display" {
		t.Errorf("empty ASCII = %q", got)
	}
	mergeOut := r.RenderASCII([]*models.Commit{
		{Hash: "m", ShortHash: "m", Message: "Merge", Parents: []string{"a", "b"}},
	})
	if !strings.Contains(mergeOut, "(merge)") {
		t.Errorf("merge marker missing: %q", mergeOut)
	}
}

func TestDAGRenderJSON(t *testing.T) {
	var doc map[string]any
	raw, err := NewDAGRenderer(80).RenderJSON(dagCommits())
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatalf("DAG JSON is invalid: %v", err)
	}
	if doc["schema_version"] != SchemaVersion {
		t.Errorf("schema_version = %v", doc["schema_version"])
	}
	if len(doc["nodes"].([]any)) != 3 || len(doc["edges"].([]any)) != 2 {
		t.Errorf("nodes/edges = %v/%v", doc["nodes"], doc["edges"])
	}
	node := doc["nodes"].([]any)[0].(map[string]any)
	for _, key := range []string{"hash", "short_hash", "message", "column"} {
		if _, ok := node[key]; !ok {
			t.Errorf("node missing %q", key)
		}
	}

	var empty map[string]any
	emptyRaw, err := NewDAGRenderer(0).RenderJSON(nil)
	if err != nil {
		t.Fatalf("RenderJSON(nil): %v", err)
	}
	if err := json.Unmarshal([]byte(emptyRaw), &empty); err != nil {
		t.Fatalf("empty DAG JSON is invalid: %v", err)
	}
	if empty["nodes"] == nil || empty["edges"] == nil {
		t.Error("empty graph should contain arrays, not null")
	}
}

func TestDAGRenderDOT(t *testing.T) {
	commits := dagCommits()
	commits[0].Message = `feat: C:\path "q" <b> 中文`
	out := NewDAGRenderer(80).RenderDOT(commits)
	if !strings.HasPrefix(out, "digraph commits {") || !strings.HasSuffix(out, "}") {
		t.Errorf("DOT output = %q", out)
	}
	if !strings.Contains(out, "->") || !strings.Contains(out, `\"q\"`) {
		t.Errorf("DOT edges/quotes missing: %q", out)
	}
	if strings.Contains(out, "\nfeat") {
		t.Error("commit messages must stay inside quoted labels")
	}
}
