package views

import (
	"testing"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

func prInRepository(fullName string) domain.PullRequest {
	return domain.PullRequest{Repository: domain.Repo{FullName: fullName}}
}

func TestRepositoryLinks_ForMatchesNamesCaseInsensitively(t *testing.T) {
	links := NewRepositoryLinks([]domain.RepositoryLink{{RepoFullName: "owner/repo", LocalPath: "/src/repo"}}, nil)
	pr := prInRepository("Owner/Repo")

	link, ok := links.For(&pr)
	if !ok || link.LocalPath != "/src/repo" {
		t.Errorf("For = %+v, %v; want the link", link, ok)
	}
	other := prInRepository("owner/other")
	if _, ok := links.For(&other); ok {
		t.Error("another repository is linked")
	}
	if _, ok := links.For(nil); ok {
		t.Error("no pull request is linked")
	}
}

func TestPRRow_MarksCloneState(t *testing.T) {
	pr := prInRepository("owner/repo")
	pr.Title = "Fix login"
	pr.IsDraft = true

	tests := map[cloneState]string{
		cloneNone:       draftTitlePrefix + pr.Title,
		cloneLinked:     cloneTitlePrefixes[cloneLinked] + draftTitlePrefix + pr.Title,
		cloneCheckedOut: cloneTitlePrefixes[cloneCheckedOut] + draftTitlePrefix + pr.Title,
	}
	for clone, want := range tests {
		if got := prRow(pr, false, prMarks{clone: clone}).values[prTitleValue]; got != want {
			t.Errorf("clone state %d: title = %q, want %q", clone, got, want)
		}
	}
}

func TestRepositoryLinks_TellsWhetherThePRBranchIsCheckedOut(t *testing.T) {
	link := domain.RepositoryLink{RepoFullName: "owner/repo", LocalPath: "/src/repo"}
	pr := prInRepository("owner/repo")
	pr.SourceBranch = "feature/a"
	tests := []struct {
		name       string
		checkedOut map[string]string
		wantState  cloneState
		wantDetail string
	}{
		{"branch not read yet", nil, cloneLinked, "/src/repo"},
		{"on another branch", map[string]string{"/src/repo": "main"}, cloneLinked, "/src/repo (on main)"},
		{"on the PR branch", map[string]string{"/src/repo": "feature/a"}, cloneCheckedOut, "/src/repo (checked out)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			links := NewRepositoryLinks([]domain.RepositoryLink{link}, tt.checkedOut)

			if got := links.stateOf(pr); got != tt.wantState {
				t.Errorf("stateOf = %d, want %d", got, tt.wantState)
			}
			if detail, _ := links.localDetail(pr); detail != tt.wantDetail {
				t.Errorf("localDetail = %q, want %q", detail, tt.wantDetail)
			}
		})
	}
	if got := NewRepositoryLinks(nil, nil).stateOf(pr); got != cloneNone {
		t.Errorf("unlinked stateOf = %d, want none", got)
	}
}
