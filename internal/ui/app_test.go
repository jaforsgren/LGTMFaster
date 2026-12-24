package ui

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/ui/views"
)

type mockRepository struct {
	accounts           map[string]*domain.Account
	accountOrder       []string
	pipelineFavorites  []string
	prFavorites        []string
	prColors           map[string]string
	pipelineLastViewed map[string]time.Time
	prLastViewed       map[string]time.Time
	runLastViewed      map[string]time.Time
	settings           domain.Settings
	session            domain.Session
	repositoryLinks    []domain.RepositoryLink
}

// ordered lists the accounts in the order they were saved, then any set up directly in the map,
// by ID, so tests see them in a stable order.
func (m *mockRepository) ordered() []*domain.Account {
	accounts := make([]*domain.Account, 0, len(m.accounts))
	seen := map[string]bool{}
	for _, id := range m.accountOrder {
		if account, ok := m.accounts[id]; ok && !seen[id] {
			accounts = append(accounts, account)
			seen[id] = true
		}
	}
	var rest []string
	for id := range m.accounts {
		if !seen[id] {
			rest = append(rest, id)
		}
	}
	slices.Sort(rest)
	for _, id := range rest {
		accounts = append(accounts, m.accounts[id])
	}
	return accounts
}

func (m *mockRepository) selected() []*domain.Account {
	var selected []*domain.Account
	for _, account := range m.ordered() {
		if account.IsSelected {
			selected = append(selected, account)
		}
	}
	return selected
}

func (m *mockRepository) ListAccounts() ([]domain.Account, error) {
	accounts := make([]domain.Account, 0, len(m.accounts))
	for _, account := range m.ordered() {
		accounts = append(accounts, *account)
	}
	return accounts, nil
}

func (m *mockRepository) GetAccount(id string) (*domain.Account, error) {
	account, ok := m.accounts[id]
	if !ok {
		return nil, fmt.Errorf("account %s not found", id)
	}
	return account, nil
}

func (m *mockRepository) SaveAccount(account domain.Account) error {
	if m.accounts == nil {
		m.accounts = map[string]*domain.Account{}
	}
	if existing, ok := m.accounts[account.ID]; ok {
		account.IsSelected, account.IsPrimary = existing.IsSelected, existing.IsPrimary
		m.accounts[account.ID] = &account
		return nil
	}
	account.IsSelected = true
	account.IsPrimary = len(m.selected()) == 0
	m.accounts[account.ID] = &account
	m.accountOrder = append(m.accountOrder, account.ID)
	return nil
}

func (m *mockRepository) DeleteAccount(id string) error {
	account, ok := m.accounts[id]
	if !ok {
		return fmt.Errorf("account %s not found", id)
	}
	delete(m.accounts, id)
	if selected := m.selected(); account.IsPrimary && len(selected) > 0 {
		selected[0].IsPrimary = true
	}
	return nil
}

func (m *mockRepository) GetSelectedAccounts() ([]domain.Account, error) {
	var selected []domain.Account
	for _, account := range m.selected() {
		selected = append(selected, *account)
	}
	return selected, nil
}

func (m *mockRepository) ToggleAccountSelection(id string) error {
	account, ok := m.accounts[id]
	if !ok {
		return fmt.Errorf("account %s not found", id)
	}
	if account.IsSelected && len(m.selected()) == 1 {
		return fmt.Errorf("cannot deactivate the last active account")
	}
	account.IsSelected = !account.IsSelected
	if !account.IsSelected && account.IsPrimary {
		account.IsPrimary = false
		m.selected()[0].IsPrimary = true
	}
	return nil
}

func (m *mockRepository) SetPrimaryAccount(id string) error {
	if _, ok := m.accounts[id]; !ok {
		return fmt.Errorf("account %s not found", id)
	}
	for _, account := range m.accounts {
		account.IsPrimary = account.ID == id
	}
	return nil
}

func (m *mockRepository) ListRepositoryLinks() ([]domain.RepositoryLink, error) {
	return m.repositoryLinks, nil
}

func (m *mockRepository) GetRepositoryLink(id string) (*domain.RepositoryLink, error) {
	return nil, nil
}

func (m *mockRepository) SaveRepositoryLink(link domain.RepositoryLink) error {
	return nil
}

func (m *mockRepository) DeleteRepositoryLink(id string) error {
	return nil
}

func (m *mockRepository) ListPipelineFavorites() ([]string, error) {
	return m.pipelineFavorites, nil
}

func (m *mockRepository) TogglePipelineFavorite(key string) (bool, error) {
	return toggleKey(&m.pipelineFavorites, key), nil
}

func (m *mockRepository) ListPRFavorites() ([]string, error) {
	return m.prFavorites, nil
}

func (m *mockRepository) TogglePRFavorite(key string) (bool, error) {
	return toggleKey(&m.prFavorites, key), nil
}

func (m *mockRepository) ListPRColors() (map[string]string, error) {
	return m.prColors, nil
}

func (m *mockRepository) SetPRColor(key string, name string) error {
	if name == domain.NoPRColor {
		delete(m.prColors, key)
		return nil
	}
	if m.prColors == nil {
		m.prColors = make(map[string]string)
	}
	m.prColors[key] = name
	return nil
}

func toggleKey(keys *[]string, key string) bool {
	if i := slices.Index(*keys, key); i >= 0 {
		*keys = slices.Delete(*keys, i, i+1)
		return false
	}
	*keys = append(*keys, key)
	return true
}

func (m *mockRepository) ListPipelineLastViewed() (map[string]time.Time, error) {
	return m.pipelineLastViewed, nil
}

func (m *mockRepository) MarkPipelineViewed(key string, viewedAt time.Time) error {
	if m.pipelineLastViewed == nil {
		m.pipelineLastViewed = make(map[string]time.Time)
	}
	m.pipelineLastViewed[key] = viewedAt
	return nil
}

func (m *mockRepository) ListPipelineRunLastViewed() (map[string]time.Time, error) {
	return m.runLastViewed, nil
}

func (m *mockRepository) MarkPipelineRunViewed(key string, viewedAt time.Time) error {
	if m.runLastViewed == nil {
		m.runLastViewed = make(map[string]time.Time)
	}
	m.runLastViewed[key] = viewedAt
	return nil
}

func (m *mockRepository) ListPRLastViewed() (map[string]time.Time, error) {
	return m.prLastViewed, nil
}

func (m *mockRepository) MarkPRViewed(key string, viewedAt time.Time) error {
	if m.prLastViewed == nil {
		m.prLastViewed = make(map[string]time.Time)
	}
	m.prLastViewed[key] = viewedAt
	return nil
}

func (m *mockRepository) GetSettings() (domain.Settings, error) {
	settings := m.settings
	if settings.HideOldOtherPRsDays <= 0 {
		settings.HideOldOtherPRsDays = domain.DefaultHideOldOtherPRsDays
	}
	if settings.PRColors == nil {
		settings.PRColors = domain.DefaultPRColors
	}
	return settings, nil
}

func (m *mockRepository) SaveSettings(settings domain.Settings) error {
	m.settings = settings
	return nil
}

func (m *mockRepository) GetSession() (domain.Session, error) {
	return m.session, nil
}

func (m *mockRepository) SaveSession(session domain.Session) error {
	m.session = session
	return nil
}

func (m *mockRepository) ConfigPath() string {
	return ""
}

func (m *mockRepository) Reload() error {
	return nil
}

type mockProvider struct {
	submitReviewCalled bool
	lastReview         domain.Review
	pushedBranches     []domain.PushedBranch
	branches           domain.RepositoryBranches
	createdPR          *domain.PullRequest
	lastNewPR          *domain.NewPullRequest
	commits            []domain.Commit
	commitDiffs        map[string]*domain.Diff
	checks             map[int]domain.Checks
	activity           map[int][]domain.Activity
	linkedWorkItems    []domain.WorkItem
	linkedWorkItemIDs  map[int][]int
	assignedWorkItems  []domain.WorkItem
	linkedWorkItemID   int
	linkWorkItemCalls  []int
	linkWorkItemErrs   map[int]error
	closedPRs          []domain.PullRequest
	mergeRuns          []domain.PipelineRun
	mergeRunsErr       error
	lastMerge          *domain.MergeCommit
	draftCalls         []bool
	draftErr           error
}

func (m *mockProvider) ListPullRequests(ctx context.Context, username string) ([]domain.PullRequest, error) {
	return nil, nil
}

func (m *mockProvider) ListClosedPullRequests(ctx context.Context, username string) ([]domain.PullRequest, error) {
	return m.closedPRs, nil
}

func (m *mockProvider) GetPullRequest(ctx context.Context, identifier domain.PRIdentifier) (*domain.PullRequest, error) {
	return nil, nil
}

func (m *mockProvider) GetDiff(ctx context.Context, identifier domain.PRIdentifier) (*domain.Diff, error) {
	return nil, nil
}

func (m *mockProvider) GetComments(ctx context.Context, identifier domain.PRIdentifier) ([]domain.Comment, error) {
	return nil, nil
}

func (m *mockProvider) AddComment(ctx context.Context, identifier domain.PRIdentifier, body, filePath string, line int) error {
	return nil
}

func (m *mockProvider) SubmitReview(ctx context.Context, review domain.Review) error {
	m.submitReviewCalled = true
	m.lastReview = review
	return nil
}

func (m *mockProvider) ValidateCredentials(ctx context.Context) error {
	return nil
}

func (m *mockProvider) MergePullRequest(ctx context.Context, identifier domain.PRIdentifier, mergeMethod string, deleteBranch bool) error {
	return nil
}

func (m *mockProvider) UpdatePullRequestDescription(ctx context.Context, identifier domain.PRIdentifier, description string) error {
	return nil
}

func (m *mockProvider) SetPullRequestDraft(ctx context.Context, identifier domain.PRIdentifier, isDraft bool) error {
	m.draftCalls = append(m.draftCalls, isDraft)
	return m.draftErr
}

func (m *mockProvider) ListRecentlyPushedBranches(ctx context.Context, since time.Time) ([]domain.PushedBranch, error) {
	return m.pushedBranches, nil
}

func (m *mockProvider) ListBranches(ctx context.Context, repositoryFullName string) (domain.RepositoryBranches, error) {
	return m.branches, nil
}

func (m *mockProvider) CreatePullRequest(ctx context.Context, pr domain.NewPullRequest) (*domain.PullRequest, error) {
	m.lastNewPR = &pr
	return m.createdPR, nil
}

func (m *mockProvider) ListCommits(ctx context.Context, identifier domain.PRIdentifier) ([]domain.Commit, error) {
	return m.commits, nil
}

func (m *mockProvider) GetCommitDiff(ctx context.Context, identifier domain.PRIdentifier, commitID string) (*domain.Diff, error) {
	return m.commitDiffs[commitID], nil
}

func (m *mockProvider) GetChecks(ctx context.Context, identifier domain.PRIdentifier) (domain.Checks, error) {
	return m.checks[identifier.Number], nil
}

func (m *mockProvider) ListActivity(ctx context.Context, identifier domain.PRIdentifier) ([]domain.Activity, error) {
	return m.activity[identifier.Number], nil
}

func (m *mockProvider) ListLinkedWorkItems(ctx context.Context, identifier domain.PRIdentifier) ([]domain.WorkItem, error) {
	return m.linkedWorkItems, nil
}

func (m *mockProvider) ListLinkedWorkItemIDs(ctx context.Context, identifier domain.PRIdentifier) ([]int, error) {
	return m.linkedWorkItemIDs[identifier.Number], nil
}

func (m *mockProvider) ListAssignedWorkItems(ctx context.Context, identifier domain.PRIdentifier) ([]domain.WorkItem, error) {
	return m.assignedWorkItems, nil
}

func (m *mockProvider) LinkWorkItem(ctx context.Context, identifier domain.PRIdentifier, workItemID int) error {
	m.linkedWorkItemID = workItemID
	m.linkWorkItemCalls = append(m.linkWorkItemCalls, workItemID)
	return m.linkWorkItemErrs[workItemID]
}

func (m *mockProvider) ListMergeRuns(ctx context.Context, merge domain.MergeCommit) ([]domain.PipelineRun, error) {
	m.lastMerge = &merge
	return append([]domain.PipelineRun(nil), m.mergeRuns...), m.mergeRunsErr
}

func (m *mockProvider) GetType() domain.ProviderType {
	return domain.ProviderGitHub
}

func TestOwnPRValidation_ApproveConvertsToComment(t *testing.T) {
	repo := &mockRepository{
		accounts: map[string]*domain.Account{
			"pat-1": {
				ID:       "pat-1",
				Username: "testuser",
				Provider: domain.ProviderGitHub,
			},
		},
	}

	provider := &mockProvider{}

	prInspect := views.NewPRInspectView()
	reviewView := views.NewReviewView()

	m := Model{
		ctx:        context.Background(),
		repository: repo,
		prInspect:  prInspect,
		reviewView: reviewView,
		providers: map[string]domain.Provider{
			"pat-1": provider,
		},
	}

	pr := &domain.PullRequest{
		Number: 1,
		Author: domain.User{
			Username: "testuser",
		},
		Repository: domain.Repo{
			FullName: "owner/repo",
		},
		AccountID:    "pat-1",
		ProviderType: domain.ProviderGitHub,
	}

	m.prInspect.SetPR(pr)
	m.reviewView.Activate(views.ReviewModeApprove)

	cmd := m.submitReview()
	msg := cmd()

	successMsg, ok := msg.(SuccessMsg)
	if !ok {
		t.Fatalf("Expected SuccessMsg, got %T", msg)
	}

	if !provider.submitReviewCalled {
		t.Error("Expected SubmitReview to be called")
	}

	if provider.lastReview.Action != domain.ReviewActionComment {
		t.Errorf("Expected action to be converted to comment, got %s", provider.lastReview.Action)
	}

	if !successMsg.reloadComments {
		t.Error("Expected reloadComments to be true")
	}

	if successMsg.reloadCommentsPR == nil {
		t.Error("Expected reloadCommentsPR to be set")
	}
}

func TestOwnPRValidation_RequestChangesConvertsToComment(t *testing.T) {
	repo := &mockRepository{
		accounts: map[string]*domain.Account{
			"pat-1": {
				ID:       "pat-1",
				Username: "testuser",
				Provider: domain.ProviderGitHub,
			},
		},
	}

	provider := &mockProvider{}

	prInspect := views.NewPRInspectView()
	reviewView := views.NewReviewView()

	m := Model{
		ctx:        context.Background(),
		repository: repo,
		prInspect:  prInspect,
		reviewView: reviewView,
		providers: map[string]domain.Provider{
			"pat-1": provider,
		},
	}

	pr := &domain.PullRequest{
		Number: 1,
		Author: domain.User{
			Username: "testuser",
		},
		Repository: domain.Repo{
			FullName: "owner/repo",
		},
		AccountID:    "pat-1",
		ProviderType: domain.ProviderGitHub,
	}

	m.prInspect.SetPR(pr)
	m.reviewView.Activate(views.ReviewModeRequestChanges)

	cmd := m.submitReview()
	msg := cmd()

	successMsg, ok := msg.(SuccessMsg)
	if !ok {
		t.Fatalf("Expected SuccessMsg, got %T", msg)
	}

	if !provider.submitReviewCalled {
		t.Error("Expected SubmitReview to be called")
	}

	if provider.lastReview.Action != domain.ReviewActionComment {
		t.Errorf("Expected action to be converted to comment, got %s", provider.lastReview.Action)
	}

	if !successMsg.reloadComments {
		t.Error("Expected reloadComments to be true")
	}
}

func TestOwnPRValidation_CommentRemainsComment(t *testing.T) {
	repo := &mockRepository{
		accounts: map[string]*domain.Account{
			"pat-1": {
				ID:       "pat-1",
				Username: "testuser",
				Provider: domain.ProviderGitHub,
			},
		},
	}

	provider := &mockProvider{}

	prInspect := views.NewPRInspectView()
	reviewView := views.NewReviewView()

	m := Model{
		ctx:        context.Background(),
		repository: repo,
		prInspect:  prInspect,
		reviewView: reviewView,
		providers: map[string]domain.Provider{
			"pat-1": provider,
		},
	}

	pr := &domain.PullRequest{
		Number: 1,
		Author: domain.User{
			Username: "testuser",
		},
		Repository: domain.Repo{
			FullName: "owner/repo",
		},
		AccountID:    "pat-1",
		ProviderType: domain.ProviderGitHub,
	}

	m.prInspect.SetPR(pr)
	m.reviewView.Activate(views.ReviewModeComment)

	cmd := m.submitReview()
	msg := cmd()

	successMsg, ok := msg.(SuccessMsg)
	if !ok {
		t.Fatalf("Expected SuccessMsg, got %T", msg)
	}

	if !provider.submitReviewCalled {
		t.Error("Expected SubmitReview to be called")
	}

	if provider.lastReview.Action != domain.ReviewActionComment {
		t.Errorf("Expected action to remain comment, got %s", provider.lastReview.Action)
	}

	if !successMsg.reloadComments {
		t.Error("Expected reloadComments to be true")
	}
}

func TestOwnPRValidation_OtherUserPRNotConverted(t *testing.T) {
	repo := &mockRepository{
		accounts: map[string]*domain.Account{
			"pat-1": {
				ID:       "pat-1",
				Username: "testuser",
				Provider: domain.ProviderGitHub,
			},
		},
	}

	provider := &mockProvider{}

	prInspect := views.NewPRInspectView()
	reviewView := views.NewReviewView()

	m := Model{
		ctx:        context.Background(),
		repository: repo,
		prInspect:  prInspect,
		reviewView: reviewView,
		providers: map[string]domain.Provider{
			"pat-1": provider,
		},
	}

	pr := &domain.PullRequest{
		Number: 1,
		Author: domain.User{
			Username: "otheruser",
		},
		Repository: domain.Repo{
			FullName: "owner/repo",
		},
		AccountID:    "pat-1",
		ProviderType: domain.ProviderGitHub,
	}

	m.prInspect.SetPR(pr)
	m.reviewView.Activate(views.ReviewModeApprove)

	cmd := m.submitReview()
	msg := cmd()

	successMsg, ok := msg.(SuccessMsg)
	if !ok {
		t.Fatalf("Expected SuccessMsg, got %T", msg)
	}

	if !provider.submitReviewCalled {
		t.Error("Expected SubmitReview to be called")
	}

	if provider.lastReview.Action != domain.ReviewActionApprove {
		t.Errorf("Expected action to remain approve for other user's PR, got %s", provider.lastReview.Action)
	}

	if !successMsg.reloadComments {
		t.Error("Expected reloadComments to be true")
	}
}

func TestOwnPRValidation_NoAccountIDNoConversion(t *testing.T) {
	repo := &mockRepository{
		accounts: map[string]*domain.Account{},
	}

	provider := &mockProvider{}

	prInspect := views.NewPRInspectView()
	reviewView := views.NewReviewView()

	m := Model{
		ctx:        context.Background(),
		repository: repo,
		prInspect:  prInspect,
		reviewView: reviewView,
		providers: map[string]domain.Provider{
			"": provider,
		},
	}

	pr := &domain.PullRequest{
		Number: 1,
		Author: domain.User{
			Username: "testuser",
		},
		Repository: domain.Repo{
			FullName: "owner/repo",
		},
		AccountID:    "",
		ProviderType: domain.ProviderGitHub,
	}

	m.prInspect.SetPR(pr)
	m.reviewView.Activate(views.ReviewModeApprove)

	cmd := m.submitReview()
	msg := cmd()

	_, ok := msg.(SuccessMsg)
	if !ok {
		t.Fatalf("Expected SuccessMsg, got %T", msg)
	}

	if !provider.submitReviewCalled {
		t.Error("Expected SubmitReview to be called")
	}

	if provider.lastReview.Action != domain.ReviewActionApprove {
		t.Errorf("Expected action to remain approve when no PATID, got %s", provider.lastReview.Action)
	}
}

func TestSubmitReview_ApproveOtherUserPR_SubmitsApproval(t *testing.T) {
	repo := &mockRepository{
		accounts: map[string]*domain.Account{
			"pat-1": {
				ID:       "pat-1",
				Username: "reviewer",
				Provider: domain.ProviderGitHub,
			},
		},
	}

	provider := &mockProvider{}

	prInspect := views.NewPRInspectView()
	reviewView := views.NewReviewView()

	m := Model{
		ctx:        context.Background(),
		repository: repo,
		prInspect:  prInspect,
		reviewView: reviewView,
		providers: map[string]domain.Provider{
			"pat-1": provider,
		},
	}

	pr := &domain.PullRequest{
		Number: 42,
		Author: domain.User{
			Username: "prauthor",
		},
		Repository: domain.Repo{
			FullName: "owner/repo",
		},
		AccountID:    "pat-1",
		ProviderType: domain.ProviderGitHub,
	}

	m.prInspect.SetPR(pr)
	m.reviewView.Activate(views.ReviewModeApprove)

	cmd := m.submitReview()
	msg := cmd()

	_, ok := msg.(SuccessMsg)
	if !ok {
		t.Fatalf("Expected SuccessMsg, got %T", msg)
	}

	if !provider.submitReviewCalled {
		t.Error("Expected SubmitReview to be called")
	}

	if provider.lastReview.Action != domain.ReviewActionApprove {
		t.Errorf("Expected action to be approve for other user's PR, got %s", provider.lastReview.Action)
	}

	if provider.lastReview.PRIdentifier != "owner/repo/42" {
		t.Errorf("Expected PR identifier to be owner/repo/42, got %s", provider.lastReview.PRIdentifier)
	}
}

func TestSubmitReview_RequestChanges_SubmitsCorrectAction(t *testing.T) {
	repo := &mockRepository{
		accounts: map[string]*domain.Account{
			"pat-1": {
				ID:       "pat-1",
				Username: "reviewer",
				Provider: domain.ProviderGitHub,
			},
		},
	}

	provider := &mockProvider{}

	prInspect := views.NewPRInspectView()
	reviewView := views.NewReviewView()

	m := Model{
		ctx:        context.Background(),
		repository: repo,
		prInspect:  prInspect,
		reviewView: reviewView,
		providers: map[string]domain.Provider{
			"pat-1": provider,
		},
	}

	pr := &domain.PullRequest{
		Number: 42,
		Author: domain.User{
			Username: "prauthor",
		},
		Repository: domain.Repo{
			FullName: "owner/repo",
		},
		AccountID:    "pat-1",
		ProviderType: domain.ProviderGitHub,
	}

	m.prInspect.SetPR(pr)
	m.reviewView.Activate(views.ReviewModeRequestChanges)

	cmd := m.submitReview()
	msg := cmd()

	_, ok := msg.(SuccessMsg)
	if !ok {
		t.Fatalf("Expected SuccessMsg, got %T", msg)
	}

	if provider.lastReview.Action != domain.ReviewActionRequestChanges {
		t.Errorf("Expected action to be request_changes, got %s", provider.lastReview.Action)
	}
}

func TestSubmitReview_WithInlineComments_IncludesComments(t *testing.T) {
	repo := &mockRepository{
		accounts: map[string]*domain.Account{
			"pat-1": {
				ID:       "pat-1",
				Username: "reviewer",
				Provider: domain.ProviderGitHub,
			},
		},
	}

	provider := &mockProvider{}

	prInspect := views.NewPRInspectView()
	prInspect.SetSize(80, 24)
	reviewView := views.NewReviewView()

	diff := &domain.Diff{
		Files: []domain.FileDiff{
			{
				NewPath: "file1.go",
				Hunks: []domain.DiffHunk{
					{Header: "@@ -1,1 +1,1 @@", Lines: []domain.DiffLine{
						{Type: "add", Content: "+line1", NewLine: 1},
					}},
				},
			},
		},
	}
	prInspect.SetDiff(diff)
	prInspect.SwitchToDiff()
	prInspect.AddPendingComment("This needs fixing")

	m := Model{
		ctx:        context.Background(),
		repository: repo,
		prInspect:  prInspect,
		reviewView: reviewView,
		providers: map[string]domain.Provider{
			"pat-1": provider,
		},
	}

	pr := &domain.PullRequest{
		Number: 42,
		Author: domain.User{
			Username: "prauthor",
		},
		Repository: domain.Repo{
			FullName: "owner/repo",
		},
		AccountID:    "pat-1",
		ProviderType: domain.ProviderGitHub,
	}

	m.prInspect.SetPR(pr)
	m.reviewView.Activate(views.ReviewModeApprove)

	cmd := m.submitReview()
	msg := cmd()

	_, ok := msg.(SuccessMsg)
	if !ok {
		t.Fatalf("Expected SuccessMsg, got %T", msg)
	}

	if len(provider.lastReview.Comments) != 1 {
		t.Errorf("Expected 1 inline comment, got %d", len(provider.lastReview.Comments))
	}

	if len(provider.lastReview.Comments) > 0 {
		if provider.lastReview.Comments[0].Body != "This needs fixing" {
			t.Errorf("Expected comment body to be 'This needs fixing', got '%s'", provider.lastReview.Comments[0].Body)
		}
		if provider.lastReview.Comments[0].FilePath != "file1.go" {
			t.Errorf("Expected comment file path to be 'file1.go', got '%s'", provider.lastReview.Comments[0].FilePath)
		}
	}
}

func TestSubmitReview_AzureDevOps_SubmitsCorrectly(t *testing.T) {
	repo := &mockRepository{
		accounts: map[string]*domain.Account{
			"pat-1": {
				ID:           "pat-1",
				Username:     "reviewer",
				Provider:     domain.ProviderAzureDevOps,
				Organization: "myorg",
			},
		},
	}

	provider := &mockProvider{}

	prInspect := views.NewPRInspectView()
	reviewView := views.NewReviewView()

	m := Model{
		ctx:        context.Background(),
		repository: repo,
		prInspect:  prInspect,
		reviewView: reviewView,
		providers: map[string]domain.Provider{
			"pat-1": provider,
		},
	}

	pr := &domain.PullRequest{
		Number: 42,
		Author: domain.User{
			Username: "prauthor",
		},
		Repository: domain.Repo{
			FullName: "MyProject/MyRepo",
		},
		AccountID:    "pat-1",
		ProviderType: domain.ProviderAzureDevOps,
	}

	m.prInspect.SetPR(pr)
	m.reviewView.Activate(views.ReviewModeApprove)

	cmd := m.submitReview()
	msg := cmd()

	_, ok := msg.(SuccessMsg)
	if !ok {
		t.Fatalf("Expected SuccessMsg, got %T", msg)
	}

	if provider.lastReview.Action != domain.ReviewActionApprove {
		t.Errorf("Expected action to be approve, got %s", provider.lastReview.Action)
	}

	if provider.lastReview.PRIdentifier != "MyProject/MyRepo/42" {
		t.Errorf("Expected PR identifier to be MyProject/MyRepo/42, got %s", provider.lastReview.PRIdentifier)
	}
}

func TestSubmitReview_NoPRSelected_ReturnsError(t *testing.T) {
	repo := &mockRepository{
		accounts: map[string]*domain.Account{},
	}

	provider := &mockProvider{}

	prInspect := views.NewPRInspectView()
	reviewView := views.NewReviewView()

	m := Model{
		ctx:        context.Background(),
		repository: repo,
		prInspect:  prInspect,
		reviewView: reviewView,
		providers: map[string]domain.Provider{
			"": provider,
		},
	}

	m.reviewView.Activate(views.ReviewModeApprove)

	cmd := m.submitReview()
	msg := cmd()

	_, ok := msg.(ErrorMsg)
	if !ok {
		t.Fatalf("Expected ErrorMsg when no PR selected, got %T", msg)
	}
}
