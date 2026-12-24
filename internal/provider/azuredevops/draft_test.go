package azuredevops

import (
	"context"
	"net/http"
	"testing"
)

func TestUpdatePullRequestDraft_SendsOnlyTheDraftState(t *testing.T) {
	for _, isDraft := range []bool{true, false} {
		var sent map[string]any
		client := &Client{ado: adoTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPatch || r.URL.Path != "/myorg/proj/_apis/git/repositories/repo/pullrequests/42" {
				t.Errorf("expected a PATCH of PR 42 in proj/repo, got %s %s", r.Method, r.URL.Path)
			}
			decodeJSON(t, r, &sent)
		})}

		if err := client.UpdatePullRequestDraft(context.Background(), "proj", "repo", 42, isDraft); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(sent) != 1 || sent["isDraft"] != isDraft {
			t.Errorf("expected only isDraft %v sent, got %v", isDraft, sent)
		}
	}
}
