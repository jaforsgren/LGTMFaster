package azuredevops

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/jaforsgren/LGTMFaster/internal/adoclient"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/git"
)

const (
	testUserID     = "fb02028f-4708-6070-83a0-d6fb0136613e"
	testRepository = "Proj/api"
)

func newPullRequestTestProvider(gitClient *mockGitClient) *Provider {
	return &Provider{
		client: &Client{gitClient: gitClient, organization: testOrganization, userID: testUserID},
		repoCache: map[string]*ResolvedRepository{
			testRepository: {ProjectID: "proj-id", RepoID: "repo-id", CachedAt: time.Now()},
		},
		cacheTTL: time.Hour,
	}
}

func refUpdate(name, newObjectID string) git.GitRefUpdate {
	return git.GitRefUpdate{Name: strPtr(name), NewObjectId: strPtr(newObjectID)}
}

func TestPushedBranches_KeepsCreatedAndUpdatedBranchesOnly(t *testing.T) {
	pushedAt := time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)
	updates := []git.GitRefUpdate{
		refUpdate("refs/heads/feature/login", "abc"),
		refUpdate("refs/heads/old-branch", deletedRefObjectID),
		refUpdate("refs/tags/v1.0", "def"),
	}
	pushes := []git.GitPush{
		{Date: &azuredevops.Time{Time: pushedAt}, RefUpdates: &updates},
		{RefUpdates: &updates},
	}
	repo := domain.Repo{FullName: testRepository}

	branches := pushedBranches(pushes, repo)

	if len(branches) != 1 {
		t.Fatalf("expected only the updated branch, got %+v", branches)
	}
	if branches[0].Branch != "feature/login" || !branches[0].PushedAt.Equal(pushedAt) || branches[0].Key() != "Proj/api:feature/login" {
		t.Errorf("unexpected branch %+v", branches[0])
	}
}

func TestListRecentPushes_SearchesTheUsersPushesSince(t *testing.T) {
	gitClient := &mockGitClient{pushes: &[]git.GitPush{}}
	provider := newPullRequestTestProvider(gitClient)
	since := time.Date(2026, 11, 12, 8, 0, 0, 0, time.UTC)

	if _, err := provider.client.ListRecentPushes(context.Background(), "proj-id", "repo-id", since); err != nil {
		t.Fatal(err)
	}

	criteria := gitClient.lastPushesArgs.SearchCriteria
	if !criteria.FromDate.Time.Equal(since) || criteria.PusherId.String() != testUserID || !*criteria.IncludeRefUpdates {
		t.Errorf("unexpected search criteria %+v", criteria)
	}
}

func TestListBranches_ReturnsSortedBranchesOfEveryPageAndTheDefault(t *testing.T) {
	gitClient := &mockGitClient{
		repository: &git.GitRepository{DefaultBranch: strPtr("refs/heads/main")},
		refPages: []*git.GetRefsResponseValue{
			{Value: []git.GitRef{{Name: strPtr("refs/heads/main")}, {Name: strPtr("refs/heads/develop")}}, ContinuationToken: "next"},
			{Value: []git.GitRef{{Name: strPtr("refs/heads/release")}}},
		},
	}

	branches, err := newPullRequestTestProvider(gitClient).ListBranches(context.Background(), testRepository)
	if err != nil {
		t.Fatal(err)
	}

	if branches.Default != "main" {
		t.Errorf("expected main as default, got %q", branches.Default)
	}
	expected := []string{"develop", "main", "release"}
	if len(branches.Names) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, branches.Names)
	}
	for i, name := range expected {
		if branches.Names[i] != name {
			t.Errorf("expected %v, got %v", expected, branches.Names)
		}
	}
}

func TestCreatePullRequest_SendsBranchRefsAndDraftFlag(t *testing.T) {
	var sent adoclient.NewPullRequest
	provider := newPullRequestTestProvider(&mockGitClient{})
	provider.client.ado = adoTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/myorg/proj-id/_apis/git/repositories/repo-id/pullrequests" {
			t.Errorf("expected the PR created in the resolved project and repository, got %s %s", r.Method, r.URL.Path)
		}
		decodeJSON(t, r, &sent)
		writeJSON(t, w, adoclient.PullRequest{PullRequestID: 42, Title: "Add login", CreationDate: adoclient.Time{Time: time.Now()}})
	})

	pr, err := provider.CreatePullRequest(context.Background(), domain.NewPullRequest{
		RepositoryFullName: testRepository,
		SourceBranch:       "feature/login",
		TargetBranch:       "main",
		Title:              "Add login",
		Description:        "Adds the login page",
		IsDraft:            true,
	})
	if err != nil {
		t.Fatal(err)
	}

	want := adoclient.NewPullRequest{
		SourceRefName: "refs/heads/feature/login",
		TargetRefName: "refs/heads/main",
		Title:         "Add login",
		Description:   "Adds the login page",
		IsDraft:       true,
	}
	if sent != want {
		t.Errorf("sent %+v, want %+v", sent, want)
	}
	if pr.Number != 42 || pr.URL == "" {
		t.Errorf("expected the created pull request with a URL, got %+v", pr)
	}
}
