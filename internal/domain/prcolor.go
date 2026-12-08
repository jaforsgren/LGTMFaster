package domain

import "slices"

// PRColor is the colour the user tagged a pull request with; it is local metadata only.
type PRColor string

const (
	PRColorNone   PRColor = ""
	PRColorRed    PRColor = "red"
	PRColorOrange PRColor = "orange"
	PRColorYellow PRColor = "yellow"
	PRColorGreen  PRColor = "green"
	PRColorBlue   PRColor = "blue"
	PRColorPurple PRColor = "purple"
)

// PRColors is ordered by the number key that assigns each colour (1 is the first) and is the order
// the colour sort mode lists them in.
var PRColors = []PRColor{
	PRColorRed,
	PRColorOrange,
	PRColorYellow,
	PRColorGreen,
	PRColorBlue,
	PRColorPurple,
}

// SortIndex is the colour's position in PRColors; no colour, or one unknown from a hand-edited
// config, sorts after every colour.
func (c PRColor) SortIndex() int {
	if i := slices.Index(PRColors, c); i >= 0 {
		return i
	}
	return len(PRColors)
}
