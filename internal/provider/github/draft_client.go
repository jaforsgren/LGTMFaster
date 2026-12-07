package github

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// The REST API cannot change a pull request's draft state, so it goes through GraphQL, which
// addresses the pull request by its node ID.
const (
	graphQLPath = "graphql"

	convertToDraftMutation = `mutation($id: ID!) {
  convertPullRequestToDraft(input: {pullRequestId: $id}) { pullRequest { isDraft } }
}`
	markReadyForReviewMutation = `mutation($id: ID!) {
  markPullRequestReadyForReview(input: {pullRequestId: $id}) { pullRequest { isDraft } }
}`
)

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

type graphQLError struct {
	Message string `json:"message"`
}

// GraphQL answers errors with 200 OK and lists them in the body.
type graphQLResponse struct {
	Errors []graphQLError `json:"errors"`
}

func (c *Client) SetPullRequestDraft(ctx context.Context, pullRequestNodeID string, isDraft bool) error {
	mutation := markReadyForReviewMutation
	if isDraft {
		mutation = convertToDraftMutation
	}

	req, err := c.client.NewRequest(http.MethodPost, graphQLPath, graphQLRequest{
		Query:     mutation,
		Variables: map[string]any{"id": pullRequestNodeID},
	})
	if err != nil {
		return fmt.Errorf("failed to build draft state request: %w", err)
	}

	var response graphQLResponse
	if _, err := c.client.Do(ctx, req, &response); err != nil {
		return fmt.Errorf("failed to update pull request draft state: %w", err)
	}
	if len(response.Errors) > 0 {
		messages := make([]string, len(response.Errors))
		for i, graphQLErr := range response.Errors {
			messages[i] = graphQLErr.Message
		}
		return fmt.Errorf("failed to update pull request draft state: %s", strings.Join(messages, "; "))
	}
	return nil
}
