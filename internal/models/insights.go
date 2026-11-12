package models

import (
	"fmt"
	"sort"
	"time"
)

// WeeklyActivity is a seven-day bucket of commit counts, oldest first.
type WeeklyActivity struct {
	Week    string `json:"week"`
	Commits int    `json:"commits"`
}

// StaleBranch is a branch whose last commit is older than the threshold.
type StaleBranch struct {
	Name       string `json:"name"`
	LastCommit string `json:"last_commit"`
	DaysStale  int    `json:"days_stale"`
}

// Churn holds line and file counts from git log --numstat.
type Churn struct {
	Added   int `json:"added"`
	Deleted int `json:"deleted"`
	Files   int `json:"files"`
}

// Insights holds derived, decision-oriented repository metrics.
type Insights struct {
	TopAuthorShare    float64          `json:"top_author_share"`
	Top3Share         float64          `json:"top3_share"`
	BusFactor         int              `json:"bus_factor"`
	TotalAuthors      int              `json:"total_authors"`
	MergeCount        int              `json:"merge_count"`
	MergeRatio        float64          `json:"merge_ratio"`
	ActiveDays        int              `json:"active_days"`
	LongestGapDays    int              `json:"longest_gap_days"`
	Recent30Days      int              `json:"recent_30_days"`
	Previous30Days    int              `json:"previous_30_days"`
	ActivityChangePct float64          `json:"activity_change_pct"`
	Weekly            []WeeklyActivity `json:"weekly"`
	StaleBranches     []StaleBranch    `json:"stale_branches,omitempty"`
	Churn             *Churn           `json:"churn,omitempty"`
}

func dayOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func authorKey(c *Commit) string {
	return fmt.Sprintf("%s <%s>", c.Author, c.Email)
}

// computeInsights derives all metrics that need no extra git invocations.
// It is deterministic: "recent" is relative to the newest commit, not now.
func computeInsights(commits []*Commit) *Insights {
	insights := &Insights{
		Weekly:        []WeeklyActivity{},
		StaleBranches: []StaleBranch{},
	}
	if len(commits) == 0 {
		return insights
	}

	counts := make(map[string]int)
	days := make(map[string]time.Time)
	latest := dayOf(commits[0].Date)

	for _, commit := range commits {
		counts[authorKey(commit)]++
		day := dayOf(commit.Date)
		days[day.Format("2006-01-02")] = day
		if day.After(latest) {
			latest = day
		}
		if len(commit.Parents) > 1 {
			insights.MergeCount++
		}
	}

	total := len(commits)
	authorCounts := make([]int, 0, len(counts))
	for _, count := range counts {
		authorCounts = append(authorCounts, count)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(authorCounts)))

	insights.TotalAuthors = len(authorCounts)
	if len(authorCounts) > 0 {
		insights.TopAuthorShare = percent(authorCounts[0], total)
	}
	top3 := 0
	for i := 0; i < len(authorCounts) && i < 3; i++ {
		top3 += authorCounts[i]
	}
	insights.Top3Share = percent(top3, total)

	cumulative := 0
	for _, count := range authorCounts {
		cumulative += count
		insights.BusFactor++
		if percent(cumulative, total) >= 80 {
			break
		}
	}

	insights.MergeRatio = float64(insights.MergeCount) * 100 / float64(total)
	insights.ActiveDays = len(days)

	orderedDays := make([]time.Time, 0, len(days))
	for _, day := range days {
		orderedDays = append(orderedDays, day)
	}
	sort.Slice(orderedDays, func(i, j int) bool { return orderedDays[i].Before(orderedDays[j]) })
	for i := 1; i < len(orderedDays); i++ {
		gap := int(orderedDays[i].Sub(orderedDays[i-1]).Hours() / 24)
		if gap > insights.LongestGapDays {
			insights.LongestGapDays = gap
		}
	}

	recentCutoff := latest.AddDate(0, 0, -30)
	previousCutoff := latest.AddDate(0, 0, -60)
	for _, commit := range commits {
		day := dayOf(commit.Date)
		if day.After(recentCutoff) {
			insights.Recent30Days++
		} else if day.After(previousCutoff) {
			insights.Previous30Days++
		}
	}
	switch {
	case insights.Previous30Days == 0 && insights.Recent30Days > 0:
		insights.ActivityChangePct = 100
	case insights.Previous30Days > 0:
		insights.ActivityChangePct = float64(insights.Recent30Days-insights.Previous30Days) * 100 /
			float64(insights.Previous30Days)
	}

	buckets := make(map[int]int)
	for _, commit := range commits {
		age := int(latest.Sub(dayOf(commit.Date)).Hours() / 24)
		index := age / 7
		if index < 8 {
			buckets[index]++
		}
	}
	indices := make([]int, 0, len(buckets))
	for index := range buckets {
		indices = append(indices, index)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(indices)))
	for _, index := range indices {
		start := latest.AddDate(0, 0, -7*index-6)
		insights.Weekly = append(insights.Weekly, WeeklyActivity{
			Week:    start.Format("2006-01-02"),
			Commits: buckets[index],
		})
	}

	return insights
}

func percent(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) * 100 / float64(total)
}
