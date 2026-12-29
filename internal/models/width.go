package models

import "github.com/mattn/go-runewidth"

// widthCondition keeps layout width independent of the host locale: CJK
// ideographs count as two columns while ambiguous characters count as one.
var widthCondition = &runewidth.Condition{EastAsianWidth: false}

func runeWidth(r rune) int {
	w := widthCondition.RuneWidth(r)
	if w < 0 {
		return 0
	}
	return w
}
