package domain

import "testing"

func TestPRColor_SortIndexFollowsThePaletteWithUncoloredLast(t *testing.T) {
	for i, color := range PRColors {
		if color.SortIndex() != i {
			t.Errorf("expected %s at %d, got %d", color, i, color.SortIndex())
		}
	}
	if PRColorNone.SortIndex() != len(PRColors) || PRColor("bogus").SortIndex() != len(PRColors) {
		t.Error("expected no colour and unknown colours after every colour")
	}
}
