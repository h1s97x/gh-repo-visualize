package models

import (
	"fmt"
	"sort"
	"time"
)

// AuthorStats holds commit statistics for a single author.
type AuthorStats struct {
	Name    string `json:"name"`
	Email   string `json:"email,omitempty"`
	Commits int    `json:"commits"`
	Percent string `json:"percent"`
	Latest  string `json:"latest,omitempty"`
	First   string `json:"first,omitempty"`
}

// DateRange represents the start and end of commit history
type DateRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Stats holds overall repository statistics
type Stats struct {
	TotalCommits   int            `json:"total_commits"`
	Authors        []*AuthorStats `json:"authors"`
	DateRange      *DateRange     `json:"date_range,omitempty"`
	ByAuthor       map[string]int `json:"by_author"`
	ByDate         map[string]int `json:"by_date"`
	ByDayOfWeek    map[string]int `json:"by_day_of_week"`
	ByHour         map[int]int    `json:"by_hour"`
	AvgPerDay      float64        `json:"avg_per_day"`
	MostActiveDay  string         `json:"most_active_day"`
	MostActiveHour int            `json:"most_active_hour"`
	Insights       *Insights      `json:"insights,omitempty"`
}

// NewStats creates a new Stats instance
func NewStats() *Stats {
	return &Stats{
		Authors:     []*AuthorStats{},
		ByAuthor:    make(map[string]int),
		ByDate:      make(map[string]int),
		ByDayOfWeek: make(map[string]int),
		ByHour:      make(map[int]int),
	}
}

type authorAggregate struct {
	name   string
	email  string
	count  int
	latest time.Time
	first  time.Time
}

// Calculate computes statistics from commits. It is idempotent and produces a
// deterministic result: authors are sorted, ties resolve to a fixed order.
func (s *Stats) Calculate(commits []*Commit) {
	s.TotalCommits = len(commits)
	s.Authors = []*AuthorStats{}
	s.DateRange = nil
	s.ByAuthor = make(map[string]int)
	s.ByDate = make(map[string]int)
	s.ByDayOfWeek = make(map[string]int)
	s.ByHour = make(map[int]int)
	s.AvgPerDay = 0
	s.MostActiveDay = ""
	s.MostActiveHour = 0
	s.Insights = computeInsights(commits)

	if len(commits) == 0 {
		return
	}

	firstDate := commits[0].Date
	lastDate := commits[0].Date
	authors := make(map[string]*authorAggregate)

	for _, commit := range commits {
		dateKey := commit.Date.Format("2006-01-02")
		s.ByDate[dateKey]++
		s.ByDayOfWeek[commit.Date.Weekday().String()]++
		s.ByHour[commit.Date.Hour()]++

		if commit.Date.Before(firstDate) {
			firstDate = commit.Date
		}
		if commit.Date.After(lastDate) {
			lastDate = commit.Date
		}

		key := fmt.Sprintf("%s <%s>", commit.Author, commit.Email)
		if a, ok := authors[key]; ok {
			a.count++
			if commit.Date.After(a.latest) {
				a.latest = commit.Date
			}
			if commit.Date.Before(a.first) {
				a.first = commit.Date
			}
		} else {
			authors[key] = &authorAggregate{
				name:   commit.Author,
				email:  commit.Email,
				count:  1,
				latest: commit.Date,
				first:  commit.Date,
			}
		}
	}

	s.DateRange = &DateRange{Start: firstDate, End: lastDate}
	days := int(lastDate.Sub(firstDate).Hours()/24) + 1
	if days < 1 {
		days = 1
	}
	s.AvgPerDay = float64(s.TotalCommits) / float64(days)

	// Fixed order gives deterministic tie-breaking for "most active" fields.
	weekdays := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	maxDay := 0
	for _, day := range weekdays {
		if count := s.ByDayOfWeek[day]; count > maxDay {
			maxDay = count
			s.MostActiveDay = day
		}
	}
	maxHour := 0
	for hour := 0; hour < 24; hour++ {
		if count := s.ByHour[hour]; count > maxHour {
			maxHour = count
			s.MostActiveHour = hour
		}
	}

	for key, a := range authors {
		s.ByAuthor[key] = a.count
		s.Authors = append(s.Authors, &AuthorStats{
			Name:    a.name,
			Email:   a.email,
			Commits: a.count,
			Percent: fmt.Sprintf("%.1f%%", float64(a.count)*100/float64(s.TotalCommits)),
			Latest:  a.latest.Format("2006-01-02"),
			First:   a.first.Format("2006-01-02"),
		})
	}

	sort.Slice(s.Authors, func(i, j int) bool {
		if s.Authors[i].Commits != s.Authors[j].Commits {
			return s.Authors[i].Commits > s.Authors[j].Commits
		}
		if s.Authors[i].Name != s.Authors[j].Name {
			return s.Authors[i].Name < s.Authors[j].Name
		}
		return s.Authors[i].Email < s.Authors[j].Email
	})
}
