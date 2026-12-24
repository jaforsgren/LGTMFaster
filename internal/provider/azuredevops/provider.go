package azuredevops

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jaforsgren/LGTMFaster/internal/adoclient"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/provider/common"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/webapi"
)

type ResolvedRepository struct {
	ProjectID string
	RepoID    string
	CachedAt  time.Time
}

type Provider struct {
	client     *Client
	repoCache  map[string]*ResolvedRepository
	cacheMutex sync.RWMutex
	cacheTTL   time.Duration
	// commitMessages maps "repoID@commitID" to the commit's summary line.
	commitMessages sync.Map
}

// NewProvider talks to the organization with an account's credentials: httpClient and
// authorizer authenticate the requests, whether with a PAT or an OAuth token.
func NewProvider(ctx context.Context, httpClient *http.Client, authorizer adoclient.Authorizer, organization string, username string) (*Provider, error) {
	client, err := NewClient(ctx, httpClient, authorizer, organization, username)
	if err != nil {
		return nil, err
	}
	return &Provider{
		client:    client,
		repoCache: make(map[string]*ResolvedRepository),
		cacheTTL:  5 * time.Minute,
	}, nil
}

func (p *Provider) GetType() domain.ProviderType {
	return domain.ProviderAzureDevOps
}

// closedPullRequestsPerRepository caps how many of each repository's latest pull requests are read for
// the closed list; the API has no closed-date filter, so this bounds how far back it reaches.
const closedPullRequestsPerRepository = 20

// allPullRequests as a page size reads every matching pull request.
const allPullRequests = 0

func (p *Provider) ListPullRequests(ctx context.Context, username string) ([]domain.PullRequest, error) {
	return p.listPullRequests(ctx, username, adoclient.PullRequestStatusActive, allPullRequests)
}

// ListClosedPullRequests reads every state in one call per repository and drops the active ones,
// rather than one call each for completed and abandoned.
func (p *Provider) ListClosedPullRequests(ctx context.Context, username string) ([]domain.PullRequest, error) {
	prs, err := p.listPullRequests(ctx, username, adoclient.PullRequestStatusAll, closedPullRequestsPerRepository)
	return closedPullRequests(prs), err
}

func closedPullRequests(prs []domain.PullRequest) []domain.PullRequest {
	closed := []domain.PullRequest{}
	for _, pr := range prs {
		if pr.IsClosed() {
			closed = append(closed, pr)
		}
	}
	return closed
}

func (p *Provider) listPullRequests(ctx context.Context, username string, status string, top int) ([]domain.PullRequest, error) {
	allPRs := []domain.PullRequest{}
	var mu sync.Mutex

	err := p.visitRepositories(ctx, func(projectID, projectName, repoID, repoName string) {
		prs, err := p.client.ListPullRequests(ctx, projectID, repoID, status, top)
		if err != nil {
			logger.Log("AzureDevOps: Skipping inaccessible repo %s/%s: %v", projectName, repoName, err)
			return
		}

		for _, pr := range prs {
			domainPR := p.toDomainPullRequest(pr, projectName, repoName, username)
			mu.Lock()
			allPRs = append(allPRs, domainPR)
			mu.Unlock()
		}
	})

	return allPRs, err
}

type repositoryVisitor func(projectID, projectName, repoID, repoName string)

// visitRepositories walks every repository in every project, one goroutine per project.
// The visitor is therefore called concurrently and must synchronise any shared state itself.
func (p *Provider) visitRepositories(ctx context.Context, visit repositoryVisitor) error {
	projects, err := p.client.ListProjects(ctx)
	if err != nil {
		return err
	}

	if projects == nil || len(*projects) == 0 {
		return nil
	}

	var wg sync.WaitGroup
	errChan := make(chan error, len(*projects))

	for _, project := range *projects {
		wg.Add(1)
		go func(projectID, projectName string) {
			defer wg.Done()

			repos, err := p.client.ListRepositories(ctx, projectID)
			if err != nil {
				errChan <- err
				return
			}

			if repos == nil {
				return
			}

			for _, repo := range *repos {
				if repo.Id == nil {
					continue
				}
				visit(projectID, projectName, repo.Id.String(), common.GetString(repo.Name))
			}
		}(common.GetUUIDString(project.Id), common.GetString(project.Name))
	}

	wg.Wait()
	close(errChan)

	if len(errChan) > 0 {
		return <-errChan
	}

	return nil
}

func (p *Provider) GetPullRequest(ctx context.Context, identifier domain.PRIdentifier) (*domain.PullRequest, error) {
	projectID, repoID, err := p.resolveProjectAndRepoWithCache(ctx, identifier.Repository)
	if err != nil {
		return nil, err
	}

	projectName, repoName, err := parseRepositoryIdentifier(identifier.Repository)
	if err != nil {
		return nil, err
	}

	pr, err := p.client.GetPullRequest(ctx, projectID, repoID, identifier.Number)
	if err != nil {
		return nil, err
	}

	domainPR := p.toDomainPullRequest(pr, projectName, repoName, p.client.username)
	return &domainPR, nil
}

func (p *Provider) GetDiff(ctx context.Context, identifier domain.PRIdentifier) (*domain.Diff, error) {
	projectID, repoID, err := p.resolveProjectAndRepoWithCache(ctx, identifier.Repository)
	if err != nil {
		return nil, err
	}

	pr, err := p.client.GetPullRequest(ctx, projectID, repoID, identifier.Number)
	if err != nil {
		return nil, err
	}

	if pr.LastMergeSourceCommit.CommitID == "" || pr.LastMergeTargetCommit.CommitID == "" {
		logger.Log("AzureDevOps: PR #%d has no merge commits (LastMergeSourceCommit or LastMergeTargetCommit is empty), attempting to fetch diff anyway", identifier.Number)
	}

	logger.Log("AzureDevOps: Requesting PR iteration changes for PR #%d", identifier.Number)
	diffText, err := p.client.GetPullRequestIterationChanges(ctx, projectID, repoID, identifier.Number)
	if err != nil {
		logger.LogError("AZURE_GET_DIFF", fmt.Sprintf("project=%s repo=%s PR=%d", projectID, repoID, identifier.Number), err)
		return nil, err
	}

	logger.Log("AzureDevOps: Received diff text length: %d bytes", len(diffText))
	if len(diffText) > 0 {
		logger.Log("AzureDevOps: First 200 chars of diff: %s", diffText[:min(200, len(diffText))])
	}

	diff := common.ParseUnifiedDiff(diffText)
	logger.Log("AzureDevOps: Parsed diff with %d files", len(diff.Files))
	for i, file := range diff.Files {
		logger.Log("AzureDevOps: File %d: %s -> %s (%d hunks)", i+1, file.OldPath, file.NewPath, len(file.Hunks))
	}
	return diff, nil
}

func (p *Provider) GetComments(ctx context.Context, identifier domain.PRIdentifier) ([]domain.Comment, error) {
	projectID, repoID, err := p.resolveProjectAndRepoWithCache(ctx, identifier.Repository)
	if err != nil {
		return nil, err
	}

	threads, err := p.client.GetPullRequestThreads(ctx, projectID, repoID, identifier.Number)
	if err != nil {
		return nil, err
	}

	comments := []domain.Comment{}
	for _, thread := range threads {
		threadID := strconv.Itoa(thread.ID)
		threadState := threadStateOf(thread)
		anchor := thread.Anchor()
		for _, comment := range thread.Comments {
			body := comment.Content
			if comment.IsSystem() {
				body = describeVote(body)
			}
			comments = append(comments, domain.Comment{
				ID:          strconv.Itoa(comment.ID),
				Body:        body,
				Author:      convertIdentity(comment.Author),
				CreatedAt:   comment.PublishedDate.Time,
				UpdatedAt:   comment.LastUpdatedDate.Time,
				IsSystem:    comment.IsSystem(),
				ThreadID:    threadID,
				ThreadState: threadState,
				FilePath:    anchor.FilePath,
				Line:        anchor.Line,
				Side:        commentSide(anchor.Side),
			})
		}
	}

	return p.displayMentions(ctx, comments), nil
}

// displayMentions shows the @<identity id> mentions in comment bodies as @DisplayName, the way
// Azure DevOps renders them. Mentions stay as written when their identities can't be resolved.
func (p *Provider) displayMentions(ctx context.Context, comments []domain.Comment) []domain.Comment {
	var ids []string
	for _, comment := range comments {
		ids = append(ids, adoclient.MentionedIDs(comment.Body)...)
	}
	if len(ids) == 0 {
		return comments
	}
	people, err := p.client.ado.ResolveIdentities(ctx, ids)
	if err != nil {
		logger.LogError("AZDO_RESOLVE_MENTIONS", strings.Join(ids, ","), err)
		return comments
	}
	for i := range comments {
		comments[i].Body = adoclient.DisplayMentions(comments[i].Body, people)
	}
	return comments
}

func (p *Provider) AddComment(ctx context.Context, identifier domain.PRIdentifier, body string, filePath string, line int) error {
	projectID, repoID, err := p.resolveProjectAndRepoWithCache(ctx, identifier.Repository)
	if err != nil {
		return err
	}

	return p.client.CreateCommentThread(ctx, projectID, repoID, identifier.Number, body, filePath, line, domain.CommentSideRight)
}

func (p *Provider) SubmitReview(ctx context.Context, review domain.Review) error {
	logger.Log("AzureDevOps: Submitting review for %s (Action: %s)", review.PRIdentifier, review.Action)
	project, repo, prNumber, err := common.ParseAzureDevOpsIdentifier(review.PRIdentifier)
	if err != nil {
		logger.LogError("AZDO_SUBMIT_REVIEW", review.PRIdentifier, err)
		return fmt.Errorf("failed to parse PR identifier: %w", err)
	}

	repository := fmt.Sprintf("%s/%s", project, repo)

	projectID, repoID, err := p.resolveProjectAndRepoWithCache(ctx, repository)
	if err != nil {
		return err
	}

	var createdComments int

	if len(review.Comments) > 0 {
		logger.Log("AzureDevOps: Creating %d inline comment threads", len(review.Comments))
	}
	for i, comment := range review.Comments {
		logger.Log("AzureDevOps: Creating comment %d/%d on %s:%d", i+1, len(review.Comments), comment.FilePath, comment.Line)
		if err := p.client.CreateCommentThread(ctx, projectID, repoID, prNumber, comment.Body, comment.FilePath, comment.Line, comment.Side); err != nil {
			logger.LogError("AZDO_CREATE_COMMENT", fmt.Sprintf("%s#%d", repository, prNumber), err)
			if createdComments > 0 {
				return fmt.Errorf("%w: failed to create comment %d/%d (created %d comments before failure): %v",
					common.ErrPartialReviewSubmission, i+1, len(review.Comments), createdComments, err)
			}
			return fmt.Errorf("failed to create comment %d/%d: %w", i+1, len(review.Comments), err)
		}
		createdComments++
	}

	if review.Action != domain.ReviewActionComment {
		vote := convertReviewActionToVote(review.Action)
		logger.Log("AzureDevOps: Submitting vote %d for PR #%d", vote, prNumber)
		userID, err := p.client.GetAuthenticatedUserID(ctx)
		if err != nil {
			logger.LogError("AZDO_GET_USER_ID", fmt.Sprintf("%s#%d", repository, prNumber), err)
			return fmt.Errorf("failed to get authenticated user ID: %w", err)
		}

		logger.Log("AzureDevOps: Using user ID %s for vote", userID)
		if err := p.client.CreatePullRequestReview(ctx, projectID, repoID, prNumber, userID, vote); err != nil {
			logger.LogError("AZDO_SUBMIT_VOTE", fmt.Sprintf("%s#%d", repository, prNumber), err)
			if createdComments > 0 {
				return fmt.Errorf("%w: failed to submit vote (created %d comments): %v",
					common.ErrPartialReviewSubmission, createdComments, err)
			}
			return fmt.Errorf("failed to submit vote: %w", err)
		}
	}

	if review.Body != "" {
		logger.Log("AzureDevOps: Creating review body comment")
		if err := p.client.CreateCommentThread(ctx, projectID, repoID, prNumber, review.Body, "", 0, ""); err != nil {
			logger.LogError("AZDO_CREATE_REVIEW_BODY", fmt.Sprintf("%s#%d", repository, prNumber), err)
			if createdComments > 0 || review.Action != domain.ReviewActionComment {
				return fmt.Errorf("%w: failed to create review body comment (created %d inline comments): %v",
					common.ErrPartialReviewSubmission, createdComments, err)
			}
			return fmt.Errorf("failed to create review comment: %w", err)
		}
	}

	logger.Log("AzureDevOps: Review submitted successfully for %s#%d", repository, prNumber)
	return nil
}

func (p *Provider) ValidateCredentials(ctx context.Context) error {
	return p.client.ValidateCredentials(ctx)
}

func (p *Provider) MergePullRequest(ctx context.Context, identifier domain.PRIdentifier, mergeMethod string, deleteBranch bool) error {
	logger.Log("AzureDevOps: Completing PR #%d from %s (method: %s, deleteBranch: %v)",
		identifier.Number, identifier.Repository, mergeMethod, deleteBranch)

	projectID, repoID, err := p.resolveProjectAndRepoWithCache(ctx, identifier.Repository)
	if err != nil {
		logger.LogError("AZDO_MERGE_PR", identifier.Repository, err)
		return err
	}

	if err := p.client.CompletePullRequest(ctx, projectID, repoID, identifier.Number, mergeMethod, deleteBranch); err != nil {
		logger.LogError("AZDO_MERGE_PR", fmt.Sprintf("%s#%d", identifier.Repository, identifier.Number), err)
		return fmt.Errorf("failed to complete PR: %w", err)
	}

	logger.Log("AzureDevOps: Successfully completed PR #%d", identifier.Number)
	return nil
}

func (p *Provider) UpdatePullRequestDescription(ctx context.Context, identifier domain.PRIdentifier, description string) error {
	logger.Log("AzureDevOps: Updating PR #%d description from %s", identifier.Number, identifier.Repository)

	projectID, repoID, err := p.resolveProjectAndRepoWithCache(ctx, identifier.Repository)
	if err != nil {
		logger.LogError("AZDO_UPDATE_PR_DESC", identifier.Repository, err)
		return err
	}

	if err := p.client.UpdatePullRequestDescription(ctx, projectID, repoID, identifier.Number, description); err != nil {
		logger.LogError("AZDO_UPDATE_PR_DESC", fmt.Sprintf("%s#%d", identifier.Repository, identifier.Number), err)
		return fmt.Errorf("failed to update PR description: %w", err)
	}

	logger.Log("AzureDevOps: Successfully updated PR #%d description", identifier.Number)
	return nil
}

func (p *Provider) SetPullRequestDraft(ctx context.Context, identifier domain.PRIdentifier, isDraft bool) error {
	logger.Log("AzureDevOps: Setting PR #%d in %s draft=%v", identifier.Number, identifier.Repository, isDraft)

	projectID, repoID, err := p.resolveProjectAndRepoWithCache(ctx, identifier.Repository)
	if err != nil {
		logger.LogError("AZDO_SET_PR_DRAFT", identifier.Repository, err)
		return err
	}

	if err := p.client.UpdatePullRequestDraft(ctx, projectID, repoID, identifier.Number, isDraft); err != nil {
		logger.LogError("AZDO_SET_PR_DRAFT", fmt.Sprintf("%s#%d", identifier.Repository, identifier.Number), err)
		return err
	}

	logger.Log("AzureDevOps: Successfully set PR #%d draft=%v", identifier.Number, isDraft)
	return nil
}

// toDomainPullRequest converts a pull request, falling back to a built web URL when the API
// response has no link to one.
func (p *Provider) toDomainPullRequest(pr adoclient.PullRequest, projectName, repoName, currentUser string) domain.PullRequest {
	domainPR := convertPullRequest(pr, currentUser)
	if domainPR.URL == "" {
		domainPR.URL = p.buildPRURL(projectName, repoName, domainPR.Number)
	}
	return domainPR
}

func (p *Provider) buildPRURL(projectName, repoName string, prNumber int) string {
	return fmt.Sprintf("%s/%s/%s/_git/%s/pullrequest/%d",
		adoclient.DefaultHost, p.client.organization, projectName, repoName, prNumber)
}

func convertPullRequest(adoPR adoclient.PullRequest, currentUser string) domain.PullRequest {
	pr := domain.PullRequest{
		ID:             strconv.Itoa(adoPR.PullRequestID),
		Number:         adoPR.PullRequestID,
		Title:          adoPR.Title,
		Description:    adoPR.Description,
		Status:         mapPRStatus(adoPR.Status, adoPR.MergeStatus),
		Category:       determinePRCategory(adoPR, currentUser),
		ApprovalStatus: calculateApprovalStatus(adoPR),
		ReviewedByMe:   votedBy(adoPR, currentUser),
		Author:         convertIdentity(adoPR.CreatedBy),
		CreatedAt:      adoPR.CreationDate.Time,
		UpdatedAt:      getUpdateTime(adoPR),
		ClosedAt:       adoPR.ClosedDate.Time,
		URL:            adoPR.WebURL(),
		IsDraft:        adoPR.IsDraft,
		MergeConflicts: mergeConflictStatus(adoPR.MergeStatus),
		SourceBranch:   extractBranchName(adoPR.SourceRefName),
		TargetBranch:   extractBranchName(adoPR.TargetRefName),
	}

	if adoPR.Repository.ID != "" {
		pr.Repository = convertRepository(adoPR.Repository)
	}

	if pr.Status == domain.PRStatusMerged {
		pr.MergeCommitID = adoPR.LastMergeCommit.CommitID
	}

	return pr
}

func calculateApprovalStatus(adoPR adoclient.PullRequest) domain.ApprovalStatus {
	if len(adoPR.Reviewers) == 0 {
		return domain.ApprovalStatusNone
	}

	hasApproval := false
	hasRejection := false

	for _, reviewer := range adoPR.Reviewers {
		if reviewer.Vote >= adoclient.VoteApproved {
			hasApproval = true
		} else if reviewer.Vote <= adoclient.VoteRejected {
			hasRejection = true
		}
	}

	if hasRejection {
		return domain.ApprovalStatusChangesRequested
	}
	if hasApproval {
		return domain.ApprovalStatusApproved
	}
	return domain.ApprovalStatusPending
}

func convertIdentity(identity adoclient.IdentityRef) domain.User {
	return domain.User{
		ID:       identity.ID,
		Username: identity.DisplayName,
		Email:    identity.UniqueName,
		Avatar:   identity.ImageURL,
	}
}

// sdkIdentity reads an identity from the SDK, for the parts of the API adoclient doesn't cover.
func sdkIdentity(identity *webapi.IdentityRef) adoclient.IdentityRef {
	if identity == nil {
		return adoclient.IdentityRef{}
	}
	return adoclient.IdentityRef{
		ID:          common.GetString(identity.Id),
		DisplayName: common.GetString(identity.DisplayName),
		UniqueName:  common.GetString(identity.UniqueName),
		ImageURL:    common.GetString(identity.ImageUrl),
	}
}

func convertRepository(repo adoclient.Repository) domain.Repo {
	return domain.Repo{
		ID:       repo.ID,
		Name:     repo.Name,
		FullName: buildRepositoryIdentifier(repo.Project.Name, repo.Name),
		Owner:    repo.Project.Name,
		URL:      repo.WebURL,
	}
}

func mapPRStatus(status, mergeStatus string) domain.PRStatus {
	switch status {
	case adoclient.PullRequestStatusCompleted:
		if mergeStatus == adoclient.MergeStatusSucceeded {
			return domain.PRStatusMerged
		}
		return domain.PRStatusClosed
	case adoclient.PullRequestStatusAbandoned:
		return domain.PRStatusClosed
	default:
		return domain.PRStatusOpen
	}
}

// votedBy reports whether the user is a reviewer who has voted.
func votedBy(pr adoclient.PullRequest, currentUser string) bool {
	for _, reviewer := range pr.Reviewers {
		if identityMatchesUsername(reviewer.IdentityRef, currentUser) && reviewer.Vote != adoclient.VoteNone {
			return true
		}
	}
	return false
}

func determinePRCategory(pr adoclient.PullRequest, currentUser string) domain.PRCategory {
	if identityMatchesUsername(pr.CreatedBy, currentUser) {
		return domain.PRCategoryAuthored
	}
	for _, reviewer := range pr.Reviewers {
		if identityMatchesUsername(reviewer.IdentityRef, currentUser) {
			return domain.PRCategoryAssigned
		}
	}
	return domain.PRCategoryOther
}

func getUpdateTime(pr adoclient.PullRequest) time.Time {
	if !pr.ClosedDate.IsZero() {
		return pr.ClosedDate.Time
	}
	if !pr.CreationDate.IsZero() {
		return pr.CreationDate.Time
	}
	return time.Now()
}

func (p *Provider) resolveProjectAndRepoWithCache(ctx context.Context, repository string) (projectID, repoID string, err error) {
	p.cacheMutex.RLock()
	if cached, ok := p.repoCache[repository]; ok {
		if time.Since(cached.CachedAt) < p.cacheTTL {
			p.cacheMutex.RUnlock()
			logger.Log("AzureDevOps: Cache HIT for repository %s", repository)
			return cached.ProjectID, cached.RepoID, nil
		}
		logger.Log("AzureDevOps: Cache EXPIRED for repository %s", repository)
	}
	p.cacheMutex.RUnlock()

	logger.Log("AzureDevOps: Cache MISS for repository %s - resolving", repository)
	projectID, repoID, err = p.resolveProjectAndRepo(ctx, repository)
	if err != nil {
		logger.LogError("AZDO_RESOLVE_REPO", repository, err)
		p.cacheMutex.Lock()
		delete(p.repoCache, repository)
		p.cacheMutex.Unlock()
		return "", "", err
	}

	p.cacheMutex.Lock()
	p.repoCache[repository] = &ResolvedRepository{
		ProjectID: projectID,
		RepoID:    repoID,
		CachedAt:  time.Now(),
	}
	p.cacheMutex.Unlock()

	logger.Log("AzureDevOps: Cached repository %s (Project: %s, Repo: %s)", repository, projectID, repoID)
	return projectID, repoID, nil
}

func (p *Provider) resolveProjectAndRepo(ctx context.Context, repository string) (projectID, repoID string, err error) {
	projectName, repoName, err := parseRepositoryIdentifier(repository)
	if err != nil {
		return "", "", err
	}

	projects, err := p.client.ListProjects(ctx)
	if err != nil {
		return "", "", err
	}

	for _, project := range *projects {
		if common.GetString(project.Name) == projectName {
			projectID = common.GetUUIDString(project.Id)
			break
		}
	}

	if projectID == "" {
		return "", "", fmt.Errorf("project not found: %s", projectName)
	}

	repos, err := p.client.ListRepositories(ctx, projectID)
	if err != nil {
		return "", "", err
	}

	for _, repo := range *repos {
		if common.GetString(repo.Name) == repoName {
			repoID = repo.Id.String()
			break
		}
	}

	if repoID == "" {
		return "", "", fmt.Errorf("repository not found: %s", repoName)
	}

	return projectID, repoID, nil
}

func convertReviewActionToVote(action domain.ReviewAction) int {
	switch action {
	case domain.ReviewActionApprove:
		return adoclient.VoteApproved
	case domain.ReviewActionRequestChanges:
		return adoclient.VoteRejected
	default:
		return adoclient.VoteNone
	}
}
