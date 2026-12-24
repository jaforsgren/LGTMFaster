package azuredevops

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jaforsgren/LGTMFaster/internal/adoclient"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/git"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/webapi"
)

var activityStart = time.Date(2026, 11, 19, 9, 0, 0, 0, time.UTC)

func activityTime(minutes int) *azuredevops.Time {
	return &azuredevops.Time{Time: activityStart.Add(time.Duration(minutes) * time.Minute)}
}

func activityIdentity(id, name string) adoclient.IdentityRef {
	return adoclient.IdentityRef{ID: id, DisplayName: name}
}

func activityComment(id, minutes int, content string, commentType string, author adoclient.IdentityRef) adoclient.Comment {
	return adoclient.Comment{ID: id, Content: content, CommentType: commentType, PublishedDate: adoclient.Time{Time: activityTime(minutes).Time}, Author: author}
}

func iteration(id, minutes int, reason git.IterationReason, pusher adoclient.IdentityRef) git.GitPullRequestIteration {
	pushedBy := &webapi.IdentityRef{Id: strPtr(pusher.ID), DisplayName: strPtr(pusher.DisplayName)}
	return git.GitPullRequestIteration{Id: &id, CreatedDate: activityTime(minutes), Reason: &reason, Push: &git.GitPushRef{PushedBy: pushedBy}}
}

func TestListActivity_ReadsCommentsVotesAndPushesOldestFirst(t *testing.T) {
	anna, me := activityIdentity("anna-id", "Anna"), activityIdentity(testUserID, "Johan")
	deleted := activityComment(5, 4, "Oops", adoclient.CommentTypeText, anna)
	deleted.IsDeleted = true
	threads := []adoclient.Thread{
		{Comments: []adoclient.Comment{
			activityComment(1, 30, "Please rename\nthe second line", adoclient.CommentTypeText, anna),
			activityComment(2, 40, "Done", adoclient.CommentTypeText, me),
			deleted,
		}},
		{Comments: []adoclient.Comment{activityComment(3, 50, "Anna voted 10", adoclient.CommentTypeSystem, anna)}},
		{Comments: []adoclient.Comment{activityComment(4, 55, "Anna added Bob as a reviewer", adoclient.CommentTypeSystem, anna)}},
	}
	provider := threadsTestProvider(t, threads)
	provider.client.gitClient = &mockGitClient{
		iterations: &[]git.GitPullRequestIteration{
			iteration(1, 0, git.IterationReasonValues.Create, me),
			iteration(2, 35, git.IterationReasonValues.ForcePush, anna),
		},
	}

	activity, err := provider.ListActivity(context.Background(), domain.PRIdentifier{Repository: testRepository, Number: 1})
	if err != nil {
		t.Fatal(err)
	}

	expected := []domain.Activity{
		{Kind: domain.ActivityKindComment, Summary: "commented: Please rename"},
		{Kind: domain.ActivityKindPush, Summary: "force-pushed"},
		{Kind: domain.ActivityKindComment, Summary: "commented: Done", ByMe: true},
		{Kind: domain.ActivityKindReview, Summary: "approved"},
	}
	if len(activity) != len(expected) {
		t.Fatalf("expected %d items, got %+v", len(expected), activity)
	}
	for i, want := range expected {
		got := activity[i]
		if got.Kind != want.Kind || got.Summary != want.Summary || got.ByMe != want.ByMe {
			t.Errorf("item %d: expected %+v, got %+v", i, want, got)
		}
	}
	if activity[1].Author.Username != "Anna" {
		t.Errorf("expected Anna as the commenter, got %+v", activity[1].Author)
	}
}

func TestListActivity_ReportsIterationErrors(t *testing.T) {
	provider := threadsTestProvider(t, nil)
	provider.client.gitClient = &mockGitClient{getIterationsErr: errors.New("forbidden")}

	_, err := provider.ListActivity(context.Background(), domain.PRIdentifier{Repository: testRepository, Number: 1})

	if err == nil {
		t.Error("expected the iterations error")
	}
}
