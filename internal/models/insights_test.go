package models

import (
	"testing"
	"time"
)

func insightCommit(author string, when time.Time, parentCount int) *Commit {
	parents := []string{}
	for i := 0; i < parentCount; i++ {
		parents = append(parents, string(rune('a'+i))+"parent")
	}
	return &Commit{
		Hash:      author + when.Format("20060102"),
		ShortHash: author + "1234",
		Author:    author,
		Email:     author + "@example.com",
		Date:      when,
		Message:   "feat: sample",
		Parents:   parents,
	}
}

func TestComputeInsights(t *testing.T) {
	base := time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC)
	commits := []*Commit{
		insightCommit("A", base, 1),
		insightCommit("A", base.AddDate(0, 0, -1), 1),
		insightCommit("A", base.AddDate(0, 0, -2), 2), // merge
		insightCommit("B", base.AddDate(0, 0, -40), 1),
		insightCommit("C", base.AddDate(0, 0, -70), 1),
	}

	i := computeInsights(commits)
	if i.TotalAuthors != 3 || i.TopAuthorShare != 60 || i.Top3Share != 100 {
		t.Errorf("concentration = %+v", i)
	}
	if i.BusFactor != 2 {
		t.Errorf("BusFactor = %d, want 2", i.BusFactor)
	}
	if i.MergeCount != 1 || i.MergeRatio != 20 {
		t.Errorf("merges = %d / %.1f%%", i.MergeCount, i.MergeRatio)
	}
	if i.ActiveDays != 5 || i.LongestGapDays != 38 {
		t.Errorf("active days = %d, longest gap = %d", i.ActiveDays, i.LongestGapDays)
	}
	if i.Recent30Days != 3 || i.Previous30Days != 1 || i.ActivityChangePct != 200 {
		t.Errorf("trend = %d / %d / %.1f%%", i.Recent30Days, i.Previous30Days, i.ActivityChangePct)
	}
	if len(i.Weekly) == 0 {
		t.Error("weekly buckets should not be empty")
	}
}

func TestComputeInsightsEmpty(t *testing.T) {
	i := computeInsights(nil)
	if i == nil || i.Weekly == nil || len(i.Weekly) != 0 {
		t.Errorf("empty insights = %+v", i)
	}
	if i.BusFactor != 0 || i.TopAuthorShare != 0 {
		t.Errorf("empty aggregates = %+v", i)
	}
}

func TestStatsCalculateIncludesInsights(t *testing.T) {
	base := time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC)
	stats := NewStats()
	stats.Calculate([]*Commit{insightCommit("A", base, 0)})
	if stats.Insights == nil || stats.Insights.BusFactor != 1 {
		t.Errorf("insights = %+v", stats.Insights)
	}
	stats.Calculate(nil)
	if stats.Insights == nil || stats.Insights.TotalAuthors != 0 {
		t.Errorf("recalculated insights = %+v", stats.Insights)
	}
}
