package ui

import (
	"context"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/ui/views"
)

type mockRepository struct {
	accounts           map[string]*domain.Account
	accountOrder       []string
	removedLegacy      bool
	pipelineFavorites  []string
	pipelineLastViewed map[string]time.Time
	settings           domain.Settings
	session            domain.Session
}

// ordered lists the accounts in the order they were saved, then any set up directly in the map.
func (m *mockRepository) ordered() []*domain.Account {
	accounts := make([]*domain.Account, 0, len(m.accounts))
	seen := map[string]bool{}
	for _, id := range m.accountOrder {
		if account, ok := m.accounts[id]; ok && !seen[id] {
			accounts = append(accounts, account)
			seen[id] = true
		}
	}
	ids := make([]string, 0, len(m.accounts))
	for id := range m.accounts {
		if !seen[id] {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		accounts = append(accounts, m.accounts[id])
	}
	return accounts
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
		return nil, fmt.Errorf("account not found")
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
		return fmt.Errorf("account not found")
	}
	delete(m.accounts, id)
	if account.IsPrimary {
		if selected := m.selected(); len(selected) > 0 {
			selected[0].IsPrimary = true
		}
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
		return fmt.Errorf("account not found")
	}
	if account.IsSelected && len(m.selected()) == 1 {
		return fmt.Errorf("cannot deselect the last selected account")
	}
	account.IsSelected = !account.IsSelected
	if !account.IsSelected && account.IsPrimary {
		account.IsPrimary = false
		m.selected()[0].IsPrimary = true
	}
	return nil
}

func (m *mockRepository) RemovedLegacyCredentials() bool {
	return m.removedLegacy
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

func (m *mockRepository) ListRepositoryLinks() ([]domain.RepositoryLink, error) {
	return nil, nil
}

func (m *mockRepository) GetRepositoryLink(id string) (*domain.RepositoryLink, error) {
	return nil, nil
}

func (m *mockRepository) GetRepositoryLinkByRepoFullName(repoFullName string) (*domain.RepositoryLink, error) {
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
	for i, favorite := range m.pipelineFavorites {
		if favorite == key {
			m.pipelineFavorites = append(m.pipelineFavorites[:i], m.pipelineFavorites[i+1:]...)
			return false, nil
		}
	}
	m.pipelineFavorites = append(m.pipelineFavorites, key)
	return true, nil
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

func (m *mockRepository) GetSettings() (domain.Settings, error) {
	settings := m.settings
	if settings.HideOldOtherPRsDays <= 0 {
		settings.HideOldOtherPRsDays = domain.DefaultHideOldOtherPRsDays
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
	linkedWorkItems    []domain.WorkItem
	assignedWorkItems  []domain.WorkItem
	linkedWorkItemID   int
}

func (m *mockProvider) ListPullRequests(ctx context.Context, username string) ([]domain.PullRequest, error) {
	return nil, nil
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

func (m *mockProvider) ListLinkedWorkItems(ctx context.Context, identifier domain.PRIdentifier) ([]domain.WorkItem, error) {
	return m.linkedWorkItems, nil
}

func (m *mockProvider) ListAssignedWorkItems(ctx context.Context, identifier domain.PRIdentifier) ([]domain.WorkItem, error) {
	return m.assignedWorkItems, nil
}

func (m *mockProvider) LinkWorkItem(ctx context.Context, identifier domain.PRIdentifier, workItemID int) error {
	m.linkedWorkItemID = workItemID
	return nil
}

func (m *mockProvider) GetType() domain.ProviderType {
	return domain.ProviderGitHub
}

func TestOwnPRValidation_ApproveConvertsToComment(t *testing.T) {
	repo := &mockRepository{
		accounts: map[string]*domain.Account{
			"account-1": {
				ID:       "account-1",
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
			"account-1": provider,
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
		AccountID:    "account-1",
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
			"account-1": {
				ID:       "account-1",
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
			"account-1": provider,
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
		AccountID:    "account-1",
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
			"account-1": {
				ID:       "account-1",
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
			"account-1": provider,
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
		AccountID:    "account-1",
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
			"account-1": {
				ID:       "account-1",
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
			"account-1": provider,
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
		AccountID:    "account-1",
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
		t.Errorf("Expected action to remain approve when no AccountID, got %s", provider.lastReview.Action)
	}
}

func TestSubmitReview_ApproveOtherUserPR_SubmitsApproval(t *testing.T) {
	repo := &mockRepository{
		accounts: map[string]*domain.Account{
			"account-1": {
				ID:       "account-1",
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
			"account-1": provider,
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
		AccountID:    "account-1",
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
			"account-1": {
				ID:       "account-1",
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
			"account-1": provider,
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
		AccountID:    "account-1",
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
			"account-1": {
				ID:       "account-1",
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
			"account-1": provider,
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
		AccountID:    "account-1",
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
			"account-1": {
				ID:           "account-1",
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
			"account-1": provider,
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
		AccountID:    "account-1",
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
