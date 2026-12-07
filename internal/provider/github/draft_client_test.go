package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/google/go-github/v57/github"
)

const testPullRequestNodeID = "PR_kwDOAbc123"

// graphQLTestClient serves GraphQL requests with the given body and records the last request.
func graphQLTestClient(t *testing.T, responseBody string) (*Client, *graphQLRequest) {
	t.Helper()
	var received graphQLRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/"+graphQLPath {
			t.Errorf("expected POST /%s, got %s %s", graphQLPath, r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(responseBody))
	}))
	t.Cleanup(server.Close)

	ghClient := github.NewClient(nil)
	baseURL, err := url.Parse(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	ghClient.BaseURL = baseURL
	return &Client{client: ghClient}, &received
}

func TestSetPullRequestDraft_SendsTheMutationForTheState(t *testing.T) {
	cases := []struct {
		isDraft  bool
		mutation string
	}{
		{isDraft: true, mutation: "convertPullRequestToDraft"},
		{isDraft: false, mutation: "markPullRequestReadyForReview"},
	}
	for _, tc := range cases {
		client, received := graphQLTestClient(t, `{"data":{}}`)

		if err := client.SetPullRequestDraft(context.Background(), testPullRequestNodeID, tc.isDraft); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !strings.Contains(received.Query, tc.mutation) {
			t.Errorf("isDraft %v: expected %s, got %q", tc.isDraft, tc.mutation, received.Query)
		}
		if received.Variables["id"] != testPullRequestNodeID {
			t.Errorf("expected the node ID as variable, got %v", received.Variables)
		}
	}
}

func TestSetPullRequestDraft_ReportsGraphQLErrors(t *testing.T) {
	client, _ := graphQLTestClient(t, `{"errors":[{"message":"Resource not accessible"},{"message":"try again"}]}`)

	err := client.SetPullRequestDraft(context.Background(), testPullRequestNodeID, true)

	if err == nil || !strings.Contains(err.Error(), "Resource not accessible; try again") {
		t.Errorf("expected the GraphQL errors, got %v", err)
	}
}
