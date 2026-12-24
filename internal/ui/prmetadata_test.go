package ui

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
)

const favoriteMarkerText = "★ "

var (
	favoriteTestPR = domain.PullRequest{Number: 1, Title: "Starred", Category: domain.PRCategoryAuthored, Status: domain.PRStatusOpen, AccountID: testAccountID, Repository: domain.Repo{FullName: "Proj/api"}}
	otherTestPR    = domain.PullRequest{Number: 2, Title: "Plain", Category: domain.PRCategoryAssigned, Status: domain.PRStatusOpen, AccountID: testAccountID, Repository: domain.Repo{FullName: "Proj/web"}}
)

func prMetadataTestModel(t *testing.T) (Model, *mockRepository) {
	t.Helper()
	repository := &mockRepository{}
	m := newPRTestModel(t, &mockProvider{})
	m.repository = repository
	m.state = ViewPRList
	m.prListView.SetPRs([]domain.PullRequest{favoriteTestPR, otherTestPR})
	return m, repository
}

func TestFavoriteKey_TogglesSelectedPRFavorite(t *testing.T) {
	m, repository := prMetadataTestModel(t)

	m, _ = pressKey(t, m, keyFavorite)
	if len(repository.prFavorites) != 1 || repository.prFavorites[0] != favoriteTestPR.Key() {
		t.Fatalf("expected the selected PR saved as favorite, got %v", repository.prFavorites)
	}
	if !strings.Contains(m.prListView.View(), favoriteMarkerText+favoriteTestPR.Title) {
		t.Error("expected the favorite marker in front of the PR's title")
	}

	m, _ = pressKey(t, m, keyFavorite)
	if len(repository.prFavorites) != 0 {
		t.Fatalf("expected the favorite removed, got %v", repository.prFavorites)
	}
	if strings.Contains(m.prListView.View(), favoriteMarkerText) {
		t.Error("expected no favorite marker after removing the favorite")
	}
}

func TestFavoriteKey_TogglesPRFavoriteOnDashboard(t *testing.T) {
	m, repository := prMetadataTestModel(t)
	m.state = ViewDashboard
	m.dashboardView.SetPRs(m.prListView.AllPRs())

	selected := m.dashboardView.GetSelectedPR()
	if selected == nil {
		t.Fatal("expected a PR selected on the dashboard")
	}
	m, _ = pressKey(t, m, keyFavorite)
	if len(repository.prFavorites) != 1 || repository.prFavorites[0] != selected.Key() {
		t.Fatalf("expected the dashboard's selected PR saved as favorite, got %v", repository.prFavorites)
	}
	if !strings.Contains(m.dashboardView.View(), favoriteMarkerText+selected.Title) {
		t.Error("expected the favorite marker on the dashboard")
	}
}

func TestFavoritesOnlyKey_ListsOnlyFavoritePRs(t *testing.T) {
	m, repository := prMetadataTestModel(t)
	repository.prFavorites = []string{otherTestPR.Key()}
	m.applyPRMetadata()

	m, _ = pressKey(t, m, keyFavoritesOnly)
	view := m.prListView.View()
	if strings.Contains(view, favoriteTestPR.Title) || !strings.Contains(view, otherTestPR.Title) {
		t.Fatalf("expected only the favorite PR listed, got:\n%s", view)
	}

	m, _ = pressKey(t, m, keyFavoritesOnly)
	view = m.prListView.View()
	if !strings.Contains(view, favoriteTestPR.Title) || !strings.Contains(view, otherTestPR.Title) {
		t.Fatalf("expected every PR listed again, got:\n%s", view)
	}
}

func TestColorPrefix_ColorsTheSelectedPRAndZeroClearsIt(t *testing.T) {
	m, repository := prMetadataTestModel(t)
	sortMode := m.prListView.SortMode()

	m, _ = pressKey(t, m, keyColorPrefix)
	if !strings.Contains(m.statusBar.Message(), domain.DefaultPRColors[1].Name) {
		t.Fatalf("expected the presets listed after C, got %q", m.statusBar.Message())
	}
	m, _ = pressKey(t, m, "2")
	if got := repository.prColors[favoriteTestPR.Key()]; got != domain.DefaultPRColors[1].Name {
		t.Fatalf("expected C2 to color the selected PR %s, got %q", domain.DefaultPRColors[1].Name, got)
	}
	if m.prListView.SortMode() != sortMode {
		t.Error("expected the digit after C to pick a colour, not a sort mode")
	}

	m, _ = pressKey(t, m, keyColorPrefix)
	m, _ = pressKey(t, m, kit.ColorChordClearKey)
	if _, colored := repository.prColors[favoriteTestPR.Key()]; colored {
		t.Error("expected C0 to remove the colour")
	}
}

func TestColorPrefix_IgnoresKeysOutsideThePalette(t *testing.T) {
	m, repository := prMetadataTestModel(t)

	m, _ = pressKey(t, m, keyColorPrefix)
	m, _ = pressKey(t, m, strconv.Itoa(kit.MaxColorPresets+1))
	if len(repository.prColors) != 0 {
		t.Errorf("expected no colour for a key past the palette, got %v", repository.prColors)
	}
	if m.statusBar.Message() != "" {
		t.Errorf("expected the preset prompt cleared, got %q", m.statusBar.Message())
	}
}

func TestColorPrefix_ColorsThePRSelectedOnTheDashboard(t *testing.T) {
	m, repository := prMetadataTestModel(t)
	m.state = ViewDashboard
	m.dashboardView.SetPRs(m.prListView.AllPRs())
	selected := m.dashboardView.GetSelectedPR()

	m, _ = pressKey(t, m, keyColorPrefix)
	m, _ = pressKey(t, m, "1")
	if got := repository.prColors[selected.Key()]; got != domain.DefaultPRColors[0].Name {
		t.Errorf("expected the dashboard's selected PR colored %s, got %q", domain.DefaultPRColors[0].Name, got)
	}
}

func TestSortKey_SortsByColor(t *testing.T) {
	m, repository := prMetadataTestModel(t)
	repository.prColors = map[string]string{otherTestPR.Key(): domain.DefaultPRColors[0].Name}
	m.applyPRMetadata()

	m, _ = pressKey(t, m, strconv.Itoa(slices.Index(domain.PRSortModes, domain.PRSortColor)))
	if m.prListView.SortMode() != domain.PRSortColor {
		t.Fatalf("expected the colour sort mode, got %q", m.prListView.SortMode())
	}
	if got := m.prListView.GetSelectedPR(); got == nil || got.Key() != favoriteTestPR.Key() {
		t.Fatalf("expected the selection kept on the same PR, got %v", got)
	}
	view := m.prListView.View()
	if strings.Index(view, otherTestPR.Title) > strings.Index(view, favoriteTestPR.Title) {
		t.Error("expected the colored PR listed first")
	}
}

func TestColorPrefix_UsesTheConfiguredPalette(t *testing.T) {
	m, repository := prMetadataTestModel(t)
	repository.settings.PRColors = domain.PRColorPalette{{Name: "pink", Color: "#ff00ff"}}

	m, _ = pressKey(t, m, keyColorPrefix)
	if prompt := m.statusBar.Message(); !strings.Contains(prompt, "1 ") || !strings.Contains(prompt, "pink") || strings.Contains(prompt, "blue") {
		t.Fatalf("expected only the configured preset listed, got %q", prompt)
	}
	m, _ = pressKey(t, m, "2")
	if len(repository.prColors) != 0 {
		t.Fatalf("expected no colour for a key past the configured palette, got %v", repository.prColors)
	}

	m, _ = pressKey(t, m, keyColorPrefix)
	m, _ = pressKey(t, m, "1")
	if got := repository.prColors[favoriteTestPR.Key()]; got != "pink" {
		t.Errorf("expected the PR colored pink, got %q", got)
	}
}
