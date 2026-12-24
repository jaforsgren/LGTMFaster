package domain

import "testing"

func TestPRColorPalette_SortIndexFollowsThePaletteWithUncoloredLast(t *testing.T) {
	for i, color := range DefaultPRColors {
		if got := DefaultPRColors.SortIndex(color.Name); got != i {
			t.Errorf("expected %s at %d, got %d", color.Name, i, got)
		}
	}
	if DefaultPRColors.SortIndex(NoPRColor) != len(DefaultPRColors) || DefaultPRColors.SortIndex("bogus") != len(DefaultPRColors) {
		t.Error("expected no colour and unknown colours after every colour")
	}
}

func TestPRColorPalette_ByNameFindsOnlyConfiguredPresets(t *testing.T) {
	if got, ok := DefaultPRColors.ByName("green"); !ok || got.Color != DefaultPRColors[3].Color {
		t.Errorf("expected the green preset, got %v %v", got, ok)
	}
	if _, ok := DefaultPRColors.ByName("bogus"); ok {
		t.Error("expected no preset for an unknown name")
	}
	if _, ok := DefaultPRColors.ByName(NoPRColor); ok {
		t.Error("expected no preset for no colour")
	}
}
