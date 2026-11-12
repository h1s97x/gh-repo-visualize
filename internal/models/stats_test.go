package models

import (
	"reflect"
	"testing"
	"time"
)

func statCommit(author, email string, when time.Time) *Commit {
	return &Commit{
		Hash:      "abcdef",
		ShortHash: "abcdef",
		Author:    author,
		Email:     email,
		Date:      when,
		Message:   "chore: sample",
		Parents:   []string{},
	}
}

func TestCalculateEmpty(t *testing.T) {
	s := NewStats()
	s.Calculate(nil)
	if s.TotalCommits != 0 || s.DateRange != nil || len(s.Authors) != 0 {
		t.Errorf("empty stats = %+v", s)
	}
	if s.AvgPerDay != 0 || s.MostActiveDay != "" || s.MostActiveHour != 0 {
		t.Errorf("empty aggregates = %+v", s)
	}
}

func TestCalculateSingleDayAverage(t *testing.T) {
	day := time.Date(2026, 4, 14, 9, 0, 0, 0, time.UTC)
	commits := []*Commit{
		statCommit("A", "a@example.com", day),
		statCommit("A", "a@example.com", day.Add(time.Hour)),
	}
	s := NewStats()
	s.Calculate(commits)
	if s.AvgPerDay != 2 {
		t.Errorf("AvgPerDay = %v, want 2", s.AvgPerDay)
	}
	if s.MostActiveDay != "Tuesday" {
		t.Errorf("MostActiveDay = %q", s.MostActiveDay)
	}
}

func TestCalculateSameNameDifferentEmails(t *testing.T) {
	day := time.Date(2026, 4, 14, 9, 0, 0, 0, time.UTC)
	commits := []*Commit{
		statCommit("Same Name", "one@example.com", day),
		statCommit("Same Name", "two@example.com", day.Add(time.Hour)),
	}
	s := NewStats()
	s.Calculate(commits)
	if len(s.Authors) != 2 {
		t.Fatalf("got %d authors, want 2", len(s.Authors))
	}
	if len(s.ByAuthor) != 2 {
		t.Errorf("ByAuthor = %v", s.ByAuthor)
	}
	for _, a := range s.Authors {
		if a.Commits != 1 || a.Email == "" {
			t.Errorf("author = %+v", a)
		}
	}
}

func TestCalculateIsIdempotentAndSorted(t *testing.T) {
	day := time.Date(2026, 4, 14, 9, 0, 0, 0, time.UTC)
	commits := []*Commit{
		statCommit("Zoe", "z@example.com", day),
		statCommit("Alice", "a@example.com", day),
		statCommit("Zoe", "z@example.com", day.Add(-24*time.Hour)),
	}
	s := NewStats()
	s.Calculate(commits)
	first := *s
	s.Calculate(commits)
	if !reflect.DeepEqual(first, *s) {
		t.Error("Calculate is not idempotent")
	}
	if s.Authors[0].Name != "Zoe" || s.Authors[0].Commits != 2 {
		t.Errorf("authors are not sorted by commits: %+v", s.Authors[0])
	}
	if s.Authors[0].First == "" || s.Authors[0].Latest == "" {
		t.Error("First/Latest dates were not populated")
	}
}

func TestCalculateTieBreaking(t *testing.T) {
	sunday := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)
	monday := time.Date(2026, 4, 13, 17, 0, 0, 0, time.UTC)
	s := NewStats()
	s.Calculate([]*Commit{
		statCommit("A", "a@example.com", sunday),
		statCommit("A", "a@example.com", monday),
	})
	if s.MostActiveDay != "Sunday" {
		t.Errorf("MostActiveDay = %q, want Sunday", s.MostActiveDay)
	}
	if s.MostActiveHour != 9 {
		t.Errorf("MostActiveHour = %d, want 9", s.MostActiveHour)
	}
}
