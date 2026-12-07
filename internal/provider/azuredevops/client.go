package azuredevops

import (
	"context"
	"fmt"
	"strings"

	"github.com/johanforsgren/lgtmfaster/internal/logger"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/build"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/core"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/git"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/pipelinesapproval"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/workitemtracking"
	"github.com/sergi/go-diff/diffmatchpatch"
)

type Client struct {
	connection     *azuredevops.Connection
	coreClient     core.Client
	gitClient      GitClientInterface
	buildClient    BuildClientInterface
	approvalClient ApprovalClientInterface
	workItemClient WorkItemClientInterface
	organization   string
	username       string
	userID         string
}

func NewClient(token string, organization string, username string) (*Client, error) {
	organizationURL := fmt.Sprintf("https://dev.azure.com/%s", organization)
	connection := azuredevops.NewPatConnection(organizationURL, token)

	coreClient, err := core.NewClient(context.Background(), connection)
	if err != nil {
		return nil, fmt.Errorf("failed to create core client: %w", err)
	}

	gitClient, err := git.NewClient(context.Background(), connection)
	if err != nil {
		return nil, fmt.Errorf("failed to create git client: %w", err)
	}

	buildClient, err := build.NewClient(context.Background(), connection)
	if err != nil {
		return nil, fmt.Errorf("failed to create build client: %w", err)
	}

	approvalClient, err := pipelinesapproval.NewClient(context.Background(), connection)
	if err != nil {
		return nil, fmt.Errorf("failed to create pipelines approval client: %w", err)
	}

	workItemClient, err := workitemtracking.NewClient(context.Background(), connection)
	if err != nil {
		return nil, fmt.Errorf("failed to create work item tracking client: %w", err)
	}

	client := &Client{
		connection:     connection,
		coreClient:     coreClient,
		gitClient:      gitClient,
		buildClient:    buildClient,
		approvalClient: approvalClient,
		workItemClient: workItemClient,
		organization:   organization,
		username:       username,
	}

	userID, err := client.getAuthenticatedUserID(context.Background())
	if err != nil {
		logger.Log("AzureDevOps: Warning - Could not determine user ID during initialization: %v", err)
		logger.Log("AzureDevOps: User ID will be resolved when needed for review submission")
	} else {
		client.userID = userID
		logger.Log("AzureDevOps: Authenticated user ID: %s (username: %s)", userID, username)
	}

	return client, nil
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

func (c *Client) getAuthenticatedUserID(ctx context.Context) (string, error) {
	projects, err := c.coreClient.GetProjects(ctx, core.GetProjectsArgs{
		Top: intPtr(10),
	})
	if err != nil {
		return "", fmt.Errorf("failed to get projects: %w", err)
	}

	if projects == nil || len(projects.Value) == 0 {
		return "", fmt.Errorf("no projects found to determine user identity")
	}

	statuses := []git.PullRequestStatus{
		git.PullRequestStatusValues.Active,
		git.PullRequestStatusValues.Completed,
		git.PullRequestStatusValues.Abandoned,
	}

	for _, project := range projects.Value {
		projectIDStr := project.Id.String()

		repos, err := c.gitClient.GetRepositories(ctx, git.GetRepositoriesArgs{
			Project: &projectIDStr,
		})
		if err != nil || repos == nil || len(*repos) == 0 {
			continue
		}

		for _, repo := range *repos {
			repoIDStr := repo.Id.String()

			for _, status := range statuses {
				prs, err := c.gitClient.GetPullRequests(ctx, git.GetPullRequestsArgs{
					RepositoryId: &repoIDStr,
					Project:      &projectIDStr,
					SearchCriteria: &git.GitPullRequestSearchCriteria{
						Status: &status,
					},
					Top: intPtr(100),
				})
				if err != nil || prs == nil {
					continue
				}

				for _, pr := range *prs {
					if pr.CreatedBy != nil && pr.CreatedBy.Id != nil {
						if c.matchesUsername(pr.CreatedBy.DisplayName, pr.CreatedBy.UniqueName) {
							logger.Log("AzureDevOps: Found user ID %s from PR creator in %s/%s", *pr.CreatedBy.Id, *project.Name, *repo.Name)
							return *pr.CreatedBy.Id, nil
						}
					}

					if pr.Reviewers != nil {
						for _, reviewer := range *pr.Reviewers {
							if reviewer.Id != nil && c.matchesUsername(reviewer.DisplayName, reviewer.UniqueName) {
								logger.Log("AzureDevOps: Found user ID %s from PR reviewer in %s/%s", *reviewer.Id, *project.Name, *repo.Name)
								return *reviewer.Id, nil
							}
						}
					}
				}
			}
		}
	}

	return "", fmt.Errorf("unable to determine user ID from Azure DevOps - searched all projects/repos but found no PRs created by or reviewed by user %s", c.username)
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

// ListPullRequests returns the repository's pull requests in the given state, newest first; a nil top
// returns them all.
func (c *Client) ListPullRequests(ctx context.Context, projectID string, repoID string, status git.PullRequestStatus, top *int) (*[]git.GitPullRequest, error) {
	prs, err := c.gitClient.GetPullRequests(ctx, git.GetPullRequestsArgs{
		RepositoryId: &repoID,
		Project:      &projectID,
		SearchCriteria: &git.GitPullRequestSearchCriteria{
			Status: &status,
		},
		Top: top,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list pull requests for repo '%s' in project '%s': %w", repoID, projectID, err)
	}
	return prs, nil
}

func (c *Client) GetPullRequest(ctx context.Context, projectID string, repoID string, pullRequestID int) (*git.GitPullRequest, error) {
	pr, err := c.gitClient.GetPullRequest(ctx, git.GetPullRequestArgs{
		RepositoryId:  &repoID,
		PullRequestId: &pullRequestID,
		Project:       &projectID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get pull request %d in repo '%s' project '%s': %w", pullRequestID, repoID, projectID, err)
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

func (c *Client) GetPullRequestThreads(ctx context.Context, projectID string, repoID string, pullRequestID int) (*[]git.GitPullRequestCommentThread, error) {
	threads, err := c.gitClient.GetThreads(ctx, git.GetThreadsArgs{
		RepositoryId:  &repoID,
		PullRequestId: &pullRequestID,
		Project:       &projectID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get threads for PR %d: %w", pullRequestID, err)
	}
	return threads, nil
}

// CreateCommentThread posts a comment, on a line of a file when filePath and line are given. side
// picks the file version the line counts in: the old one for deleted lines.
func (c *Client) CreateCommentThread(ctx context.Context, projectID string, repoID string, pullRequestID int, body string, filePath string, line int, side string) error {
	thread := git.GitPullRequestCommentThread{
		Comments: &[]git.Comment{
			{
				Content:     &body,
				CommentType: &git.CommentTypeValues.Text,
			},
		},
	}

	if filePath != "" && line > 0 {
		thread.ThreadContext = commentThreadContext(filePath, line, side)
	}

	_, err := c.gitClient.CreateThread(ctx, git.CreateThreadArgs{
		CommentThread: &thread,
		RepositoryId:  &repoID,
		PullRequestId: &pullRequestID,
		Project:       &projectID,
	})
	if err != nil {
		return fmt.Errorf("failed to create comment thread: %w", err)
	}
	return nil
}

func (c *Client) CreatePullRequestReview(ctx context.Context, projectID string, repoID string, pullRequestID int, reviewerID string, vote int) error {
	reviewer := git.IdentityRefWithVote{
		Vote: &vote,
	}

	_, err := c.gitClient.CreatePullRequestReviewer(ctx, git.CreatePullRequestReviewerArgs{
		Reviewer:      &reviewer,
		RepositoryId:  &repoID,
		PullRequestId: &pullRequestID,
		ReviewerId:    &reviewerID,
		Project:       &projectID,
	})
	if err != nil {
		return fmt.Errorf("failed to create review: %w", err)
	}
	return nil
}

func (c *Client) UpdatePullRequestDescription(ctx context.Context, projectID string, repoID string, pullRequestID int, description string) error {
	if err := c.updatePullRequest(ctx, projectID, repoID, pullRequestID, git.GitPullRequest{Description: &description}); err != nil {
		return fmt.Errorf("failed to update pull request description: %w", err)
	}
	return nil
}

func (c *Client) UpdatePullRequestDraft(ctx context.Context, projectID string, repoID string, pullRequestID int, isDraft bool) error {
	if err := c.updatePullRequest(ctx, projectID, repoID, pullRequestID, git.GitPullRequest{IsDraft: &isDraft}); err != nil {
		return fmt.Errorf("failed to update pull request draft state: %w", err)
	}
	return nil
}

func (c *Client) updatePullRequest(ctx context.Context, projectID string, repoID string, pullRequestID int, update git.GitPullRequest) error {
	_, err := c.gitClient.UpdatePullRequest(ctx, git.UpdatePullRequestArgs{
		RepositoryId:           &repoID,
		PullRequestId:          &pullRequestID,
		Project:                &projectID,
		GitPullRequestToUpdate: &update,
	})
	return err
}

// CompletePullRequest sends the pull request's current source commit along, which Azure DevOps
// requires so it never completes a pull request that changed since it was last read.
func (c *Client) CompletePullRequest(ctx context.Context, projectID string, repoID string, pullRequestID int, mergeMethod string, deleteBranch bool) error {
	pr, err := c.GetPullRequest(ctx, projectID, repoID, pullRequestID)
	if err != nil {
		return err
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

func (c *Client) matchesUsername(displayName, uniqueName *string) bool {
	return identityMatchesUsername(displayName, uniqueName, c.username)
}

// identityMatchesUsername reports whether an ADO identity belongs to username, which may be
// the display name, the full unique name (usually an email) or the part of the email before the @.
func identityMatchesUsername(displayName, uniqueName *string, username string) bool {
	if username == "" {
		return false
	}

	if displayName != nil && strings.EqualFold(*displayName, username) {
		return true
	}

	if uniqueName != nil {
		un := strings.ToLower(*uniqueName)
		lowerUsername := strings.ToLower(username)
		return un == lowerUsername || strings.HasPrefix(un, lowerUsername+"@")
	}

	return false
}
