package visualize

import "github.com/h1s97x/gh-repo-visualize/internal/models"

// chartBar is a CSS-only bar for the HTML report (no JavaScript or assets).
type chartBar struct {
	Label string
	Count int
	Width int // percentage of the largest bar
}

func scaleBars(bars []chartBar) []chartBar {
	max := 0
	for _, bar := range bars {
		if bar.Count > max {
			max = bar.Count
		}
	}
	if max == 0 {
		return bars
	}
	for i := range bars {
		bars[i].Width = bars[i].Count * 100 / max
	}
	return bars
}

func weeklyBars(weekly []models.WeeklyActivity) []chartBar {
	bars := make([]chartBar, 0, len(weekly))
	for _, week := range weekly {
		bars = append(bars, chartBar{Label: week.Week, Count: week.Commits})
	}
	return scaleBars(bars)
}

// contributorBars is the leaderboard section (issue #8) without a separate
// command: the top five authors are already sorted by Stats.Calculate.
func contributorBars(authors []*models.AuthorStats) []chartBar {
	limit := 5
	if len(authors) < limit {
		limit = len(authors)
	}
	bars := make([]chartBar, 0, limit)
	for _, author := range authors[:limit] {
		bars = append(bars, chartBar{Label: author.Name, Count: author.Commits})
	}
	return scaleBars(bars)
}
