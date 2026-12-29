package visualize

import (
	"encoding/json"
	"strings"
	"testing"
)

func decodeSchemaObject(t *testing.T, s string) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal([]byte(s), &doc); err != nil {
		t.Fatalf("invalid JSON document: %v\n%s", err, s)
	}
	return doc
}

func requireFields(t *testing.T, doc map[string]any, fields ...string) {
	t.Helper()
	for _, field := range fields {
		if _, ok := doc[field]; !ok {
			t.Errorf("schema v1 field %q is missing", field)
		}
	}
}

// These tests pin the schema v1 contract: fields may be added but never
// removed or renamed without a major schema version bump.
func TestCommitSchemaV1Fields(t *testing.T) {
	raw, err := NewGraphRenderer(RenderOptions{}).RenderJSON(sampleCommits())
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	doc := decodeSchemaObject(t, raw)
	if doc["schema_version"] != SchemaVersion {
		t.Errorf("schema_version = %v", doc["schema_version"])
	}
	requireFields(t, doc, "schema_version", "commits")

	commits := doc["commits"].([]any)
	if len(commits) != 3 {
		t.Fatalf("got %d commits", len(commits))
	}
	requireFields(t, commits[0].(map[string]any),
		"hash", "short_hash", "author", "email", "date", "message", "parents")
}

func TestStatsSchemaV1Fields(t *testing.T) {
	raw, err := NewStatsRenderer().RenderJSON(sampleStats())
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	doc := decodeSchemaObject(t, raw)
	requireFields(t, doc,
		"schema_version", "total_commits", "authors", "date_range", "by_author",
		"by_date", "by_day_of_week", "by_hour", "avg_per_day",
		"most_active_day", "most_active_hour")
	requireFields(t, doc["authors"].([]any)[0].(map[string]any),
		"name", "email", "commits", "percent", "first", "latest")
}

func TestBranchSchemaV1Fields(t *testing.T) {
	raw, err := NewBranchGraphRenderer(RenderOptions{}).RenderJSON(sampleBranchGraph())
	if err != nil {
		t.Fatalf("RenderJSON: %v", err)
	}
	doc := decodeSchemaObject(t, raw)
	requireFields(t, doc, "schema_version", "current_branch", "branches")
	requireFields(t, doc["branches"].([]any)[0].(map[string]any),
		"name", "is_current", "is_remote", "hash", "upstream")
}

func TestSchemaVersionIsStable(t *testing.T) {
	if SchemaVersion != "1" {
		t.Errorf("SchemaVersion changed to %q; bump the major contract version", SchemaVersion)
	}
}

func TestMarshalJSONIsExportableAndEscapesCorrectly(t *testing.T) {
	type payload struct {
		Text string `json:"text"`
	}
	raw, err := MarshalJSON(payload{Text: `C:\path <script> "q" 中文`})
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	var got payload
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("MarshalJSON produced invalid JSON: %v", err)
	}
	if got.Text != `C:\path <script> "q" 中文` {
		t.Errorf("round trip = %q", got.Text)
	}
	if !strings.Contains(raw, "<script>") {
		t.Error("MarshalJSON should not HTML-escape text content")
	}
}
