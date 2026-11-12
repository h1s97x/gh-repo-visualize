package flags

import "testing"

func TestColorEnabledPrecedence(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR_FORCE", "")
	t.Setenv("TERM", "xterm")

	defer func() {
		forceColor, disableColor = false, false
	}()

	forceColor, disableColor = true, false
	if !ColorEnabled() {
		t.Error("--color should enable colors even without a TTY")
	}

	disableColor = true
	if ColorEnabled() {
		t.Error("--no-color must win over --color")
	}

	forceColor, disableColor = true, false
	t.Setenv("NO_COLOR", "1")
	if ColorEnabled() {
		t.Error("NO_COLOR must win over --color")
	}

	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	t.Setenv("CLICOLOR_FORCE", "1")
	if ColorEnabled() {
		t.Error("TERM=dumb must disable colors")
	}
}
