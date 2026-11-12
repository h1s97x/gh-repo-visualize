package flags

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/urfave/cli/v2"
)

var (
	forceColor   bool
	disableColor bool
)

// ColorFlags returns the color flags shared by the app and every subcommand.
// All instances write to the same destinations, so both `--color stats` and
// `stats --color` resolve to one setting.
func ColorFlags() []cli.Flag {
	return []cli.Flag{
		&cli.BoolFlag{
			Name:        "color",
			Usage:       "Force enable color output",
			Destination: &forceColor,
		},
		&cli.BoolFlag{
			Name:        "no-color",
			Usage:       "Force disable color output",
			Destination: &disableColor,
		},
	}
}

// ColorEnabled resolves the color setting and configures lipgloss so forcing
// colors also works when stdout is not a TTY.
// Priority: --no-color / NO_COLOR / TERM=dumb > --color / CLICOLOR_FORCE > TTY.
func ColorEnabled() bool {
	enabled := false
	switch {
	case disableColor || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb":
		enabled = false
	case forceColor || os.Getenv("CLICOLOR_FORCE") != "":
		enabled = true
	default:
		enabled = isTTY()
	}

	if enabled {
		lipgloss.SetColorProfile(termenv.TrueColor)
	} else {
		lipgloss.SetColorProfile(termenv.Ascii)
	}
	return enabled
}

func isTTY() bool {
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
