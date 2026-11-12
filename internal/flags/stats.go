package flags

import "github.com/urfave/cli/v2"

// StatsFlags returns flags for the stats command
func StatsFlags() []cli.Flag {
	flags := []cli.Flag{
		&cli.BoolFlag{
			Name:  "by-author",
			Usage: "Show breakdown by author",
			Value: false,
		},
		&cli.BoolFlag{
			Name:  "by-day",
			Usage: "Show breakdown by day",
			Value: false,
		},
		&cli.IntFlag{
			Name:    "limit",
			Aliases: []string{"n"},
			Usage:   "Limit the number of commits analyzed (0 = no limit)",
			Value:   0,
		},
		&cli.StringFlag{
			Name:    "branch",
			Aliases: []string{"b"},
			Usage:   "Show stats for a specific branch",
			Value:   "",
		},
		&cli.StringFlag{
			Name:  "refs",
			Usage: "Comma-separated list of refs to include (default: all refs except notes)",
			Value: "",
		},
		&cli.StringFlag{
			Name:  "baseline",
			Usage: "Analyze only commits after this ref (baseline..HEAD)",
			Value: "",
		},
		&cli.StringFlag{
			Name:    "author",
			Aliases: []string{"a"},
			Usage:   "Show stats for a specific author (case-insensitive)",
			Value:   "",
		},
		&cli.StringFlag{
			Name:  "since",
			Usage: "Show stats since this date (ISO 8601 or relative like '2 weeks ago')",
			Value: "",
		},
		&cli.StringFlag{
			Name:  "until",
			Usage: "Show stats until this date (ISO 8601 or relative like 'yesterday')",
			Value: "",
		},
		&cli.IntFlag{
			Name:  "stale-days",
			Usage: "Report branches with no commits for at least N days (0 = disabled)",
			Value: 0,
		},
		&cli.BoolFlag{
			Name:  "churn",
			Usage: "Include added/deleted lines and touched files (--numstat)",
			Value: false,
		},
		&cli.StringFlag{
			Name:    "format",
			Aliases: []string{"f"},
			Usage:   "Output format: ascii, json, csv, markdown, html",
			Value:   "ascii",
		},
	}
	return append(append(flags, OutputFlags()...), ColorFlags()...)
}
