package views

import (
	"testing"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

func prInRepository(fullName string) domain.PullRequest {
	return domain.PullRequest{Repository: domain.Repo{FullName: fullName}}
}

func TestRepositoryLinks_ForMatchesNamesCaseInsensitively(t *testing.T) {
	links := NewRepositoryLinks([]domain.RepositoryLink{{RepoFullName: "owner/repo", LocalPath: "/src/repo"}})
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

func TestPRRow_MarksLinkedRepository(t *testing.T) {
	pr := prInRepository("owner/repo")
	pr.Title = "Fix login"
	pr.IsDraft = true

	if got := prRow(pr, false, true).values[prTitleValue]; got != linkedRepoTitlePrefix+draftTitlePrefix+pr.Title {
		t.Errorf("linked title = %q", got)
	}
	if got := prRow(pr, false, false).values[prTitleValue]; got != draftTitlePrefix+pr.Title {
		t.Errorf("unlinked title = %q", got)
	}
}
