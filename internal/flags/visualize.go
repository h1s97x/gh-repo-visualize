package flags

import "github.com/urfave/cli/v2"

// VisualizeFlags returns flags for the visualize command
func VisualizeFlags() []cli.Flag {
	flags := []cli.Flag{
		&cli.IntFlag{
			Name:    "limit",
			Aliases: []string{"n"},
			Usage:   "Limit the number of commits to display (0 = no limit)",
			Value:   20,
		},
		&cli.StringFlag{
			Name:    "branch",
			Aliases: []string{"b"},
			Usage:   "Show commits from a specific branch",
			Value:   "",
		},
		&cli.StringFlag{
			Name:  "refs",
			Usage: "Comma-separated list of refs to include (default: all refs except notes)",
			Value: "",
		},
		&cli.StringFlag{
			Name:  "baseline",
			Usage: "Show only commits after this ref (baseline..HEAD)",
			Value: "",
		},
		&cli.StringFlag{
			Name:    "author",
			Aliases: []string{"a"},
			Usage:   "Show commits by a specific author (case-insensitive)",
			Value:   "",
		},
		&cli.StringFlag{
			Name:  "since",
			Usage: "Show commits since this date (ISO 8601 or relative like '2 weeks ago')",
			Value: "",
		},
		&cli.StringFlag{
			Name:  "until",
			Usage: "Show commits until this date (ISO 8601 or relative like 'yesterday')",
			Value: "",
		},
		&cli.StringFlag{
			Name:    "format",
			Aliases: []string{"f"},
			Usage:   "Output format: ascii, compact, json, csv, markdown, html",
			Value:   "ascii",
		},
		&cli.BoolFlag{
			Name:  "check",
			Usage: "Check commit messages against Conventional Commits (exit 7 on violations)",
			Value: false,
		},
		&cli.BoolFlag{
			Name:  "graph",
			Usage: "Render the commit DAG instead of a flat list",
			Value: false,
		},
		&cli.StringFlag{
			Name:  "graph-format",
			Usage: "Graph output: ascii, dot, json",
			Value: "ascii",
		},
	}
	return append(append(flags, OutputFlags()...), ColorFlags()...)
}
