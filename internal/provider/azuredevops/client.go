package azuredevops

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/jaforsgren/LGTMFaster/internal/adoclient"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/build"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/core"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/git"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/pipelinesapproval"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/workitemtracking"
	"github.com/sergi/go-diff/diffmatchpatch"
)

// Client reaches Azure DevOps through two clients: the shared adoclient for pull requests,
// threads and identities, and Microsoft's SDK for everything adoclient doesn't cover (projects,
// repositories, iterations and diffs, commits, pushes, refs, completion, work items, pipelines).
type Client struct {
	ado            *adoclient.Client
	coreClient     core.Client
	gitClient      GitClientInterface
	buildClient    BuildClientInterface
	approvalClient ApprovalClientInterface
	workItemClient WorkItemClientInterface
	organization   string
	username       string
	userID         string
}

// NewClient talks to the organization with credentials of either kind: the SDK through
// httpClient, which authenticates its requests, and adoclient through authorizer.
func NewClient(ctx context.Context, httpClient *http.Client, authorizer adoclient.Authorizer, organization string, username string) (*Client, error) {
	connection := azuredevops.NewAnonymousConnection(adoclient.DefaultHost + "/" + url.PathEscape(organization))
	areas, err := newAreaClientFactory(ctx, connection, httpClient)
	if err != nil {
		return nil, err
	}

	client := &Client{
		ado:            adoclient.New(organization, authorizer),
		coreClient:     &core.ClientImpl{Client: areas.client(core.ResourceAreaId)},
		gitClient:      &git.ClientImpl{Client: areas.client(git.ResourceAreaId)},
		buildClient:    &build.ClientImpl{Client: areas.client(build.ResourceAreaId)},
		approvalClient: &pipelinesapproval.ClientImpl{Client: areas.client(pipelinesapproval.ResourceAreaId)},
		workItemClient: &workitemtracking.ClientImpl{Client: areas.client(workitemtracking.ResourceAreaId)},
		organization:   organization,
		username:       username,
	}

	if _, err := client.GetAuthenticatedUserID(ctx); err != nil {
		logger.Log("AzureDevOps: Could not determine user ID during initialization, resolving it when needed: %v", err)
	}
	return client, nil
}

// areaClientFactory builds the SDK's per-area clients around the authenticating HTTP client. The
// SDK's own constructors make their HTTP client internally and fix the Authorization header when
// the client is created, which cannot follow an OAuth token that is renewed every hour.
type areaClientFactory struct {
	connection *azuredevops.Connection
	httpClient *http.Client
	locations  map[uuid.UUID]string
}

func newAreaClientFactory(ctx context.Context, connection *azuredevops.Connection, httpClient *http.Client) (*areaClientFactory, error) {
	factory := &areaClientFactory{connection: connection, httpClient: httpClient, locations: map[uuid.UUID]string{}}
	areas, err := factory.organizationClient().GetResourceAreas(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read Azure DevOps resource areas: %w", err)
	}
	if areas != nil {
		for _, area := range *areas {
			if area.Id != nil && area.LocationUrl != nil {
				factory.locations[*area.Id] = *area.LocationUrl
			}
		}
	}
	return factory, nil
}

// client serves the area from its own location, or from the organization URL like the SDK does
// for servers that do not list their areas.
func (f *areaClientFactory) client(areaID uuid.UUID) azuredevops.Client {
	locationURL, ok := f.locations[areaID]
	if !ok {
		locationURL = f.connection.BaseUrl
	}
	return *azuredevops.NewClientWithOptions(f.connection, locationURL, azuredevops.WithHTTPClient(f.httpClient))
}

func (f *areaClientFactory) organizationClient() *azuredevops.Client {
	return azuredevops.NewClientWithOptions(f.connection, f.connection.BaseUrl, azuredevops.WithHTTPClient(f.httpClient))
}

func (c *Client) ValidateCredentials(ctx context.Context) error {
	projects, err := c.coreClient.GetProjects(ctx, core.GetProjectsArgs{
		Top: intPtr(1),
	})
	if err != nil {
		return fmt.Errorf("failed to validate credentials: %w", err)
	}
	if projects == nil {
		return fmt.Errorf("failed to validate credentials: no response")
	}
	return nil
}

func (c *Client) GetAuthenticatedUserID(ctx context.Context) (string, error) {
	if c.userID != "" {
		return c.userID, nil
	}

	logger.Log("AzureDevOps: User ID not cached, attempting lazy resolution...")
	userID, err := c.getAuthenticatedUserID(ctx)
	if err != nil {
		return "", err
	}

	c.userID = userID
	logger.Log("AzureDevOps: Successfully resolved user ID: %s", userID)
	return c.userID, nil
}

// getAuthenticatedUserID reads the token owner's identity ID from the connection data.
func (c *Client) getAuthenticatedUserID(ctx context.Context) (string, error) {
	user, err := c.ado.AuthenticatedUser(ctx)
	if err != nil {
		return "", err
	}
	return user.ID, nil
}

func (c *Client) ListProjects(ctx context.Context) (*[]core.TeamProjectReference, error) {
	response, err := c.coreClient.GetProjects(ctx, core.GetProjectsArgs{})
	if err != nil {
		return nil, fmt.Errorf("failed to list projects for organization '%s': %w", c.organization, err)
	}
	if response == nil {
		return &[]core.TeamProjectReference{}, nil
	}
	return &response.Value, nil
}

func (c *Client) ListRepositories(ctx context.Context, projectID string) (*[]git.GitRepository, error) {
	repos, err := c.gitClient.GetRepositories(ctx, git.GetRepositoriesArgs{
		Project: &projectID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list repositories for project '%s': %w", projectID, err)
	}
	return repos, nil
}

// ListPullRequests returns the repository's pull requests in the given state, newest first; a zero
// top returns them all.
func (c *Client) ListPullRequests(ctx context.Context, projectID string, repoID string, status string, top int) ([]adoclient.PullRequest, error) {
	prs, err := c.ado.ListPullRequests(ctx, projectID, adoclient.PullRequestSearch{RepositoryID: repoID, Status: status, Top: top})
	if err != nil {
		return nil, fmt.Errorf("failed to list pull requests for repo '%s' in project '%s': %w", repoID, projectID, err)
	}
	return prs, nil
}

func (c *Client) GetPullRequest(ctx context.Context, projectID string, repoID string, pullRequestID int) (adoclient.PullRequest, error) {
	pr, err := c.ado.GetPullRequest(ctx, projectID, repoID, pullRequestID)
	if err != nil {
		return adoclient.PullRequest{}, fmt.Errorf("failed to get pull request %d in repo '%s' project '%s': %w", pullRequestID, repoID, projectID, err)
	}
	return pr, nil
}

func (c *Client) GetPullRequestCommits(ctx context.Context, projectID string, repoID string, pullRequestID int) (*[]git.GitCommitRef, error) {
	response, err := c.gitClient.GetPullRequestCommits(ctx, git.GetPullRequestCommitsArgs{
		RepositoryId:  &repoID,
		PullRequestId: &pullRequestID,
		Project:       &projectID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get commits for PR %d: %w", pullRequestID, err)
	}
	if response == nil {
		return &[]git.GitCommitRef{}, nil
	}
	return &response.Value, nil
}

func (c *Client) GetPullRequestIterations(ctx context.Context, projectID string, repoID string, pullRequestID int) (*[]git.GitPullRequestIteration, error) {
	iterations, err := c.gitClient.GetPullRequestIterations(ctx, git.GetPullRequestIterationsArgs{
		RepositoryId:  &repoID,
		PullRequestId: &pullRequestID,
		Project:       &projectID,
	})
	if err != nil {
		logger.LogError("AZURE_GET_ITERATIONS", fmt.Sprintf("project=%s repo=%s PR=%d", projectID, repoID, pullRequestID), err)
		return nil, fmt.Errorf("failed to get PR iterations: %w", err)
	}
	return iterations, nil
}

func (c *Client) GetPullRequestIterationChanges(ctx context.Context, projectID string, repoID string, pullRequestID int) (string, error) {
	iterations, err := c.GetPullRequestIterations(ctx, projectID, repoID, pullRequestID)
	if err != nil {
		return "", err
	}

	if iterations == nil || len(*iterations) == 0 {
		logger.LogError("AZURE_NO_ITERATIONS", fmt.Sprintf("project=%s repo=%s PR=%d", projectID, repoID, pullRequestID), fmt.Errorf("PR has no iterations"))
		return "", fmt.Errorf("no iterations found for PR #%d - this PR may not have any commits yet", pullRequestID)
	}

	logger.Log("AzureDevOps: Found %d iteration(s) for PR #%d", len(*iterations), pullRequestID)

	latestIteration := (*iterations)[len(*iterations)-1]
	if latestIteration.Id == nil {
		return "", fmt.Errorf("latest iteration has no ID")
	}

	changes, err := c.gitClient.GetPullRequestIterationChanges(ctx, git.GetPullRequestIterationChangesArgs{
		RepositoryId:  &repoID,
		PullRequestId: &pullRequestID,
		IterationId:   latestIteration.Id,
		Project:       &projectID,
	})
	if err != nil {
		logger.LogError("AZURE_GET_ITERATION_CHANGES", fmt.Sprintf("project=%s repo=%s PR=%d iteration=%d", projectID, repoID, pullRequestID, *latestIteration.Id), err)
		return "", fmt.Errorf("failed to get PR iteration changes: %w", err)
	}

	if changes == nil || changes.ChangeEntries == nil || len(*changes.ChangeEntries) == 0 {
		logger.LogError("AZURE_NO_CHANGES", fmt.Sprintf("project=%s repo=%s PR=%d iteration=%d", projectID, repoID, pullRequestID, *latestIteration.Id), fmt.Errorf("no change entries"))
		return "", fmt.Errorf("no changes found in latest iteration %d for PR #%d", *latestIteration.Id, pullRequestID)
	}

	logger.Log("AzureDevOps: Found %d change(s) in iteration %d for PR #%d", len(*changes.ChangeEntries), *latestIteration.Id, pullRequestID)

	diffText := ""
	processedFiles := 0
	skippedFiles := 0

	for _, change := range *changes.ChangeEntries {
		changeType := ""
		if change.ChangeType != nil {
			changeType = string(*change.ChangeType)
		}
		file, ok := parseFileChange(changeType, change.Item)
		if !ok {
			skippedFiles++
			continue
		}
		fileDiff, err := c.fileDiffText(ctx, projectID, repoID, file)
		if err != nil {
			logger.LogError("AZURE_GET_FILE_CONTENT", file.path, err)
			skippedFiles++
			continue
		}
		processedFiles++
		diffText += fileDiff
	}

	logger.Log("AzureDevOps: Processed %d file(s), skipped %d file(s) for PR #%d", processedFiles, skippedFiles, pullRequestID)

	return diffText, nil
}

func (c *Client) getFileContent(ctx context.Context, projectID string, repoID string, objectId string) ([]string, error) {
	stream, err := c.gitClient.GetBlobContent(ctx, git.GetBlobContentArgs{
		RepositoryId: &repoID,
		Sha1:         &objectId,
		Project:      &projectID,
	})
	if err != nil {
		return nil, err
	}
	defer stream.Close()

	content := make([]byte, 0, 4096)
	buf := make([]byte, 1024)
	for {
		n, err := stream.Read(buf)
		if n > 0 {
			content = append(content, buf[:n]...)
		}
		if err != nil {
			break
		}
	}

	text := string(content)
	lines := strings.Split(text, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines, nil
}

func generateUnifiedDiff(oldLines, newLines []string) string {
	dmp := diffmatchpatch.New()

	oldText := strings.Join(oldLines, "\n")
	newText := strings.Join(newLines, "\n")

	a, b, lineArray := dmp.DiffLinesToChars(oldText, newText)
	diffs := dmp.DiffMain(a, b, false)
	diffs = dmp.DiffCharsToLines(diffs, lineArray)

	unifiedDiff := convertDiffsToUnifiedFormat(diffs)

	return unifiedDiff
}

func convertDiffsToUnifiedFormat(diffs []diffmatchpatch.Diff) string {
	var result strings.Builder

	oldLineCount := 0
	newLineCount := 0

	for _, diff := range diffs {
		lines := strings.Split(diff.Text, "\n")
		switch diff.Type {
		case diffmatchpatch.DiffDelete:
			oldLineCount += len(lines)
			if diff.Text != "" && !strings.HasSuffix(diff.Text, "\n") {
				oldLineCount--
			}
		case diffmatchpatch.DiffInsert:
			newLineCount += len(lines)
			if diff.Text != "" && !strings.HasSuffix(diff.Text, "\n") {
				newLineCount--
			}
		case diffmatchpatch.DiffEqual:
			count := len(lines)
			if diff.Text != "" && !strings.HasSuffix(diff.Text, "\n") {
				count--
			}
			oldLineCount += count
			newLineCount += count
		}
	}

	result.WriteString(fmt.Sprintf("@@ -1,%d +1,%d @@\n", oldLineCount, newLineCount))

	for _, diff := range diffs {
		lines := strings.Split(diff.Text, "\n")

		for i, line := range lines {
			if i == len(lines)-1 && line == "" {
				continue
			}

			switch diff.Type {
			case diffmatchpatch.DiffDelete:
				result.WriteString("-")
				result.WriteString(line)
				result.WriteString("\n")
			case diffmatchpatch.DiffInsert:
				result.WriteString("+")
				result.WriteString(line)
				result.WriteString("\n")
			case diffmatchpatch.DiffEqual:
				result.WriteString(" ")
				result.WriteString(line)
				result.WriteString("\n")
			}
		}
	}

	return result.String()
}

func boolPtr(b bool) *bool {
	return &b
}

func (c *Client) GetPullRequestThreads(ctx context.Context, projectID string, repoID string, pullRequestID int) ([]adoclient.Thread, error) {
	threads, err := c.ado.ListThreads(ctx, projectID, repoID, pullRequestID)
	if err != nil {
		return nil, fmt.Errorf("failed to get threads for PR %d: %w", pullRequestID, err)
	}
	return threads, nil
}

// CreateCommentThread posts a comment, on a line of a file when filePath and line are given. side
// picks the file version the line counts in: the old one for deleted lines.
func (c *Client) CreateCommentThread(ctx context.Context, projectID string, repoID string, pullRequestID int, body string, filePath string, line int, side string) error {
	anchor := adoclient.Anchor{FilePath: filePath, Line: line, Side: fileSide(side)}
	if _, err := c.ado.CreateThread(ctx, projectID, repoID, pullRequestID, body, anchor); err != nil {
		return fmt.Errorf("failed to create comment thread: %w", err)
	}
	return nil
}

func (c *Client) CreatePullRequestReview(ctx context.Context, projectID string, repoID string, pullRequestID int, reviewerID string, vote int) error {
	if err := c.ado.SetReviewerVote(ctx, projectID, repoID, pullRequestID, reviewerID, vote); err != nil {
		return fmt.Errorf("failed to create review: %w", err)
	}
	return nil
}

func (c *Client) UpdatePullRequestDescription(ctx context.Context, projectID string, repoID string, pullRequestID int, description string) error {
	if err := c.ado.UpdatePullRequest(ctx, projectID, repoID, pullRequestID, adoclient.PullRequestUpdate{Description: &description}); err != nil {
		return fmt.Errorf("failed to update pull request description: %w", err)
	}
	return nil
}

func (c *Client) UpdatePullRequestDraft(ctx context.Context, projectID string, repoID string, pullRequestID int, isDraft bool) error {
	if err := c.ado.UpdatePullRequest(ctx, projectID, repoID, pullRequestID, adoclient.PullRequestUpdate{IsDraft: &isDraft}); err != nil {
		return fmt.Errorf("failed to update pull request draft state: %w", err)
	}
	return nil
}

// CompletePullRequest sends the pull request's current source commit along, which Azure DevOps
// requires so it never completes a pull request that changed since it was last read.
func (c *Client) CompletePullRequest(ctx context.Context, projectID string, repoID string, pullRequestID int, mergeMethod string, deleteBranch bool) error {
	pr, err := c.gitClient.GetPullRequest(ctx, git.GetPullRequestArgs{RepositoryId: &repoID, PullRequestId: &pullRequestID, Project: &projectID})
	if err != nil {
		return fmt.Errorf("failed to get pull request %d in repo '%s' project '%s': %w", pullRequestID, repoID, projectID, err)
	}
	if pr == nil || pr.LastMergeSourceCommit == nil || pr.LastMergeSourceCommit.CommitId == nil {
		return fmt.Errorf("pull request %d has no source commit to complete", pullRequestID)
	}

	completionOptions := &git.GitPullRequestCompletionOptions{
		DeleteSourceBranch: &deleteBranch,
	}

	var mergeStrategy git.GitPullRequestMergeStrategy
	switch mergeMethod {
	case "squash":
		mergeStrategy = git.GitPullRequestMergeStrategyValues.Squash
	case "rebase":
		mergeStrategy = git.GitPullRequestMergeStrategyValues.Rebase
	default:
		mergeStrategy = git.GitPullRequestMergeStrategyValues.NoFastForward
	}
	completionOptions.MergeStrategy = &mergeStrategy

	status := git.PullRequestStatusValues.Completed
	updateRequest := git.GitPullRequest{
		Status:                &status,
		CompletionOptions:     completionOptions,
		LastMergeSourceCommit: &git.GitCommitRef{CommitId: pr.LastMergeSourceCommit.CommitId},
	}

	_, err = c.gitClient.UpdatePullRequest(ctx, git.UpdatePullRequestArgs{
		RepositoryId:           &repoID,
		PullRequestId:          &pullRequestID,
		Project:                &projectID,
		GitPullRequestToUpdate: &updateRequest,
	})

	if err != nil {
		return fmt.Errorf("failed to complete pull request: %w", err)
	}

	return nil
}

func intPtr(i int) *int {
	return &i
}

func (c *Client) matchesUsername(identity adoclient.IdentityRef) bool {
	return identityMatchesUsername(identity, c.username)
}

// identityMatchesUsername reports whether an ADO identity belongs to username, which may be
// the display name, the full unique name (usually an email) or the part of the email before the @.
func identityMatchesUsername(identity adoclient.IdentityRef, username string) bool {
	if username == "" {
		return false
	}
	if strings.EqualFold(identity.DisplayName, username) {
		return true
	}
	uniqueName := strings.ToLower(identity.UniqueName)
	lowerUsername := strings.ToLower(username)
	return uniqueName != "" && (uniqueName == lowerUsername || strings.HasPrefix(uniqueName, lowerUsername+"@"))
}
