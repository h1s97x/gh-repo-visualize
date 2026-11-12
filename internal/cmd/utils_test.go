package cmd

import (
	"io"
	"os"
	"testing"
)

func TestParseRefs(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"main", []string{"main"}},
		{" main , origin/main ,, feature/x ", []string{"main", "origin/main", "feature/x"}},
	}
	for _, tc := range cases {
		got := parseRefs(tc.in)
		if len(got) != len(tc.want) {
			t.Errorf("parseRefs(%q) = %v, want %v", tc.in, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("parseRefs(%q)[%d] = %q, want %q", tc.in, i, got[i], tc.want[i])
			}
		}
	}
}

func TestValidateLimit(t *testing.T) {
	if err := validateLimit(0); err != nil {
		t.Errorf("limit 0 should be valid: %v", err)
	}
	if err := validateLimit(20); err != nil {
		t.Errorf("limit 20 should be valid: %v", err)
	}
	if err := validateLimit(-1); err == nil {
		t.Error("negative limit should be rejected")
	}
}

func TestPrintOutputSingleNewline(t *testing.T) {
	original := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	printOutput("line\n\n")

	_ = w.Close()
	os.Stdout = original
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "line\n" {
		t.Errorf("printOutput wrote %q, want %q", string(out), "line\n")
	}
}
