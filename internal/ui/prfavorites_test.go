package ui

import (
	"strings"
	"testing"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

const favoriteMarkerText = "★ "

var (
	favoriteTestPR = domain.PullRequest{Number: 1, Title: "Starred", Category: domain.PRCategoryAuthored, Status: domain.PRStatusOpen, PATID: testPATID, Repository: domain.Repo{FullName: "Proj/api"}}
	otherTestPR    = domain.PullRequest{Number: 2, Title: "Plain", Category: domain.PRCategoryAssigned, Status: domain.PRStatusOpen, PATID: testPATID, Repository: domain.Repo{FullName: "Proj/web"}}
)

func favoritesTestModel(t *testing.T) (Model, *mockRepository) {
	t.Helper()
	repository := &mockRepository{}
	m := newPRTestModel(t, &mockProvider{})
	m.repository = repository
	m.state = ViewPRList
	m.prListView.SetPRs([]domain.PullRequest{favoriteTestPR, otherTestPR})
	return m, repository
}

func TestFavoriteKey_TogglesSelectedPRFavorite(t *testing.T) {
	m, repository := favoritesTestModel(t)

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
	m, repository := favoritesTestModel(t)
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
	m, repository := favoritesTestModel(t)
	repository.prFavorites = []string{otherTestPR.Key()}
	m.applyPRFavorites()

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
