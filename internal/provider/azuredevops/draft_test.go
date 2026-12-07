package azuredevops

import (
	"context"
	"testing"
)

func TestUpdatePullRequestDraft_SendsOnlyTheDraftState(t *testing.T) {
	for _, isDraft := range []bool{true, false} {
		gitClient := &mockGitClient{}
		client := &Client{gitClient: gitClient}

		if err := client.UpdatePullRequestDraft(context.Background(), "proj", "repo", 42, isDraft); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		args := gitClient.lastUpdateArgs
		if *args.Project != "proj" || *args.RepositoryId != "repo" || *args.PullRequestId != 42 {
			t.Errorf("expected PR 42 in proj/repo, got %+v", args)
		}
		update := args.GitPullRequestToUpdate
		if update.IsDraft == nil || *update.IsDraft != isDraft {
			t.Errorf("expected isDraft %v sent, got %v", isDraft, update.IsDraft)
		}
		if update.Description != nil || update.Status != nil {
			t.Errorf("expected only the draft state sent, got %+v", update)
		}
	}
}
