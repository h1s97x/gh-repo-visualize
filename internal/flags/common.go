package flags

import "github.com/urfave/cli/v2"

// OutputFlags returns flags shared by every command for machine consumption.
func OutputFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:    "output",
			Aliases: []string{"o"},
			Usage:   "Write output to a file instead of stdout",
			Value:   "",
		},
	}
}
