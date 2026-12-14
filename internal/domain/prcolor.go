package domain

import "slices"

// NoPRColor is the colour name of a pull request the user has not coloured.
const NoPRColor = ""

// MaxPRColors is how many presets the colour chord's digit keys can pick, so only the first
// MaxPRColors of the palette are reachable.
const MaxPRColors = 6

// PRColor is a preset a pull request can be coloured with; it is local metadata only. Pull requests
// store the preset's name, so changing a preset's Color recolours its pull requests.
type PRColor struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

// PRColorPalette is the configured presets, in the order the colour chord numbers them and the
// colour sort mode lists them.
type PRColorPalette []PRColor

// DefaultPRColors are saturated enough to tell apart at a glance in a dark terminal.
var DefaultPRColors = PRColorPalette{
	{Name: "blue", Color: "#6c9bd2"},
	{Name: "red", Color: "#c96a6a"},
	{Name: "yellow", Color: "#ecd250"},
	{Name: "green", Color: "#6fdc6a"},
	{Name: "purple", Color: "#b98cff"},
	{Name: "orange", Color: "#d09a6a"},
}

// Selectable returns the presets the colour chord can pick.
func (p PRColorPalette) Selectable() PRColorPalette {
	return p[:min(len(p), MaxPRColors)]
}

// ByName finds the preset a pull request refers to; a pull request can name one that was since
// removed from the config.
func (p PRColorPalette) ByName(name string) (PRColor, bool) {
	i := p.indexOf(name)
	if i < 0 {
		return PRColor{}, false
	}
	return p[i], true
}

// SortIndex is the preset's position in the palette; no colour, or a name no longer in the
// palette, sorts after every colour.
func (p PRColorPalette) SortIndex(name string) int {
	if i := p.indexOf(name); i >= 0 {
		return i
	}
	return len(p)
}

func (p PRColorPalette) indexOf(name string) int {
	if name == NoPRColor {
		return -1
	}
	return slices.IndexFunc(p, func(color PRColor) bool { return color.Name == name })
}
