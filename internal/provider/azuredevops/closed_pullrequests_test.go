package azuredevops

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/jaforsgren/LGTMFaster/internal/adoclient"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/core"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/git"
)

func closedTestPR(prID int, status string, closedAt time.Time) adoclient.PullRequest {
	pr := createMockPR(prID, "PR", "")
	pr.Status = status
	pr.ClosedDate = adoclient.Time{Time: closedAt}
	pr.LastMergeCommit = adoclient.CommitRef{CommitID: "squash-sha"}
	return pr
}

// newClosedPRsTestProvider serves one repository whose pull request searches are answered by
// serve, which gets the search query.
func newClosedPRsTestProvider(t *testing.T, serve func(query map[string][]string) []adoclient.PullRequest) *Provider {
	repoID := mustParseUUID("12345678-1234-1234-1234-123456789012")
	gitClient := &mockGitClient{repositories: &[]git.GitRepository{{Id: &repoID, Name: strPtr("api")}}}
	provider := newPullRequestTestProvider(gitClient)
	provider.client.coreClient = &mockCoreClient{projects: []core.TeamProjectReference{{Name: strPtr(testProject)}}}
	provider.client.ado = adoTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, valueList[adoclient.PullRequest]{Value: serve(r.URL.Query())})
	})
	return provider
}

func TestListClosedPullRequests_KeepsCompletedAndAbandonedOnes(t *testing.T) {
	closedAt := time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC)
	provider := newClosedPRsTestProvider(t, func(map[string][]string) []adoclient.PullRequest {
		return []adoclient.PullRequest{
			closedTestPR(1, adoclient.PullRequestStatusActive, time.Time{}),
			closedTestPR(2, adoclient.PullRequestStatusCompleted, closedAt),
			closedTestPR(3, adoclient.PullRequestStatusAbandoned, closedAt),
		}
	})

	prs, err := provider.ListClosedPullRequests(context.Background(), "user")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(prs) != 2 || prs[0].Number != 2 || prs[1].Number != 3 {
		t.Fatalf("expected the completed and the abandoned PR, got %+v", prs)
	}
	if prs[0].Status != domain.PRStatusMerged || !prs[0].ClosedAt.Equal(closedAt) || prs[0].MergeCommitID != "squash-sha" {
		t.Errorf("expected a merged PR with its closing time and merge commit, got %+v", prs[0])
	}
	if prs[1].Status != domain.PRStatusClosed || prs[1].MergeCommitID != "" {
		t.Errorf("expected an abandoned PR without a merge commit, got %+v", prs[1])
	}
}

func TestListClosedPullRequests_ReadsTheLatestOfEveryState(t *testing.T) {
	var queries []map[string][]string
	provider := newClosedPRsTestProvider(t, func(query map[string][]string) []adoclient.PullRequest {
		queries = append(queries, query)
		return nil
	})

	if _, err := provider.ListClosedPullRequests(context.Background(), "user"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(queries) != 1 || queries[0]["searchCriteria.status"][0] != adoclient.PullRequestStatusAll || queries[0]["$top"][0] != "20" {
		t.Errorf("expected one read of the latest %d PRs in any state, got %v", closedPullRequestsPerRepository, queries)
	}
}

func TestListPullRequests_ReadsEveryActivePullRequest(t *testing.T) {
	const fullPage = 100
	provider := newClosedPRsTestProvider(t, func(query map[string][]string) []adoclient.PullRequest {
		if query["searchCriteria.status"][0] != adoclient.PullRequestStatusActive {
			t.Errorf("expected active PRs, got %v", query)
		}
		count := fullPage
		if len(query["$skip"]) > 0 {
			count = 1
		}
		prs := make([]adoclient.PullRequest, count)
		for i := range prs {
			prs[i] = createMockPR(len(query["$skip"])*fullPage+i+1, "PR", "")
		}
		return prs
	})

	prs, err := provider.ListPullRequests(context.Background(), "user")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(prs) != fullPage+1 {
		t.Errorf("expected every page read, got %d PRs", len(prs))
	}
}

func TestConvertPullRequest_LeavesMergeCommitOfOpenPRsEmpty(t *testing.T) {
	open := closedTestPR(1, adoclient.PullRequestStatusActive, time.Time{})

	if pr := convertPullRequest(open, "user"); pr.MergeCommitID != "" {
		t.Errorf("expected no merge commit while the PR is open, got %q", pr.MergeCommitID)
	}
}
