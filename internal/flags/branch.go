package flags

import "github.com/urfave/cli/v2"

// BranchFlags returns flags for the branch command
func BranchFlags() []cli.Flag {
	flags := []cli.Flag{
		&cli.IntFlag{
			Name:    "limit",
			Aliases: []string{"n"},
			Usage:   "Limit the number of branches to display",
			Value:   20,
		},
		&cli.StringFlag{
			Name:    "format",
			Aliases: []string{"f"},
			Usage:   "Output format: ascii, tree, json",
			Value:   "ascii",
		},
	}
	return append(append(flags, OutputFlags()...), ColorFlags()...)
}
