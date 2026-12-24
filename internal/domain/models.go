package domain

import (
	"slices"
	"time"
)

type ProviderType string

const (
	ProviderGitHub      ProviderType = "github"
	ProviderAzureDevOps ProviderType = "azuredevops"
)

type ReviewAction string

const (
	ReviewActionApprove        ReviewAction = "approve"
	ReviewActionRequestChanges ReviewAction = "request_changes"
	ReviewActionComment        ReviewAction = "comment"
)

type PRStatus string

const (
	PRStatusOpen   PRStatus = "open"
	PRStatusClosed PRStatus = "closed"
	PRStatusMerged PRStatus = "merged"
)

type PRCategory string

const (
	PRCategoryAuthored PRCategory = "authored"
	PRCategoryAssigned PRCategory = "assigned"
	PRCategoryOther    PRCategory = "other"
)

type ApprovalStatus string

const (
	ApprovalStatusNone             ApprovalStatus = "none"
	ApprovalStatusApproved         ApprovalStatus = "approved"
	ApprovalStatusChangesRequested ApprovalStatus = "changes_requested"
	ApprovalStatusPending          ApprovalStatus = "pending"
)

type MergeMethod string

const (
	MergeMethodMerge         MergeMethod = "merge"
	MergeMethodSquash        MergeMethod = "squash"
	MergeMethodRebase        MergeMethod = "rebase"
	MergeMethodNoFastForward MergeMethod = "noFastForward"
)

type User struct {
	ID       string
	Username string
	Email    string
	Avatar   string
}

type Repo struct {
	ID       string
	Name     string
	FullName string
	Owner    string
	URL      string
}

type PullRequest struct {
	ID             string
	Number         int
	Title          string
	Description    string
	Author         User
	Repository     Repo
	SourceBranch   string
	TargetBranch   string
	Status         PRStatus
	Category       PRCategory
	ApprovalStatus ApprovalStatus
	CreatedAt      time.Time
	UpdatedAt      time.Time
	// ClosedAt is when the pull request was completed or abandoned; zero while it is open.
	ClosedAt time.Time
	// MergeCommitID is the commit the merge left on the target branch (the squash commit when
	// squashed); empty unless the pull request was merged.
	MergeCommitID string
	URL           string
	IsDraft       bool
	// MergeConflicts stays unknown when the provider gave no answer.
	MergeConflicts MergeConflictStatus
	// ReviewedByMe is set once the current user voted on or reviewed the pull request.
	ReviewedByMe bool
	ProviderType ProviderType
	AccountID    string
}

// IsOwnOpen reports whether the user authored the pull request and it is still open.
func (pr PullRequest) IsOwnOpen() bool {
	return pr.Category == PRCategoryAuthored && pr.Status == PRStatusOpen
}

// IsClosed reports whether the pull request was merged or abandoned.
func (pr PullRequest) IsClosed() bool {
	return pr.Status == PRStatusMerged || pr.Status == PRStatusClosed
}

const (
	DefaultHideOldOtherPRsDays = 30
	DefaultAutoRefreshSeconds  = 15
	DefaultRecentBranchMinutes = 60
	DefaultNewsWindowHours     = 24
	// DefaultAzureTenant lets any Microsoft Entra work or school account sign in.
	DefaultAzureTenant = "organizations"
)

// Settings are stored under "settings" in config.json; the keys were the Go field names until
// storage migrated them to these snake_case ones.
type Settings struct {
	HideOldOtherPRs     bool             `json:"hide_old_other_prs"`
	HideOldOtherPRsDays int              `json:"hide_old_other_prs_days"`
	PipelineSortMode    PipelineSortMode `json:"pipeline_sort_mode"`
	PRSortMode          PRSortMode       `json:"pr_sort_mode"`
	// AutoRefreshSeconds is how often the PR list, dashboard and pipeline views refresh while
	// auto-refresh is on.
	AutoRefreshSeconds int `json:"auto_refresh_seconds"`
	// AutoRefreshEnabled turns auto-refresh on; it is off by default.
	AutoRefreshEnabled bool `json:"auto_refresh_enabled"`
	// RecentBranchMinutes is how far back :pr looks for pushed branches to open a pull request from.
	RecentBranchMinutes int `json:"recent_branch_minutes"`
	// NewsWindowHours is how far back the dashboard's News pane looks on a pull request that was
	// never opened; once opened, it shows what happened since.
	NewsWindowHours int `json:"news_window_hours"`
	// DiffExclusions are the patterns of the files X hides from a pull request's diff: "tests/" hides
	// files under a folder of that name, "*.test.*" files whose name matches, "src/*.props" a path.
	DiffExclusions []string `json:"diff_exclusions"`
	// PRColors are the presets C colours a pull request with, picked by their position.
	PRColors PRColorPalette `json:"colors"`
	// GitHubClientID and AzureClientID override the OAuth applications built into the binary;
	// AzureTenant is the Microsoft Entra tenant new Azure DevOps sign-ins use.
	GitHubClientID string `json:"github_client_id,omitempty"`
	AzureClientID  string `json:"azure_client_id,omitempty"`
	AzureTenant    string `json:"azure_tenant"`
}

// WithDefaults fills in the settings that are missing or out of range.
func (s Settings) WithDefaults() Settings {
	if s.HideOldOtherPRsDays <= 0 {
		s.HideOldOtherPRsDays = DefaultHideOldOtherPRsDays
	}
	if s.AutoRefreshSeconds <= 0 {
		s.AutoRefreshSeconds = DefaultAutoRefreshSeconds
	}
	if s.RecentBranchMinutes <= 0 {
		s.RecentBranchMinutes = DefaultRecentBranchMinutes
	}
	if s.NewsWindowHours <= 0 {
		s.NewsWindowHours = DefaultNewsWindowHours
	}
	if s.AzureTenant == "" {
		s.AzureTenant = DefaultAzureTenant
	}
	if s.DiffExclusions == nil {
		// An empty list rather than none, so the key is written to config.json, ready to fill in.
		s.DiffExclusions = []string{}
	}
	if s.PRColors == nil {
		s.PRColors = slices.Clone(DefaultPRColors)
	}
	return s
}

// WithClientID makes provider sign in with clientID; refresh tokens only work with the OAuth
// application that issued them, so an account signed in with another one needs it saved.
func (s Settings) WithClientID(provider ProviderType, clientID string) Settings {
	switch provider {
	case ProviderGitHub:
		s.GitHubClientID = clientID
	case ProviderAzureDevOps:
		s.AzureClientID = clientID
	}
	return s
}

func (s Settings) RecentBranchWindow() time.Duration {
	return time.Duration(s.WithDefaults().RecentBranchMinutes) * time.Minute
}

func (s Settings) NewsWindow() time.Duration {
	return time.Duration(s.WithDefaults().NewsWindowHours) * time.Hour
}

func (s Settings) AutoRefreshInterval() time.Duration {
	return time.Duration(s.WithDefaults().AutoRefreshSeconds) * time.Second
}

// CommentSide says which version of a file an inline comment's line number refers to.
const (
	CommentSideLeft  = "LEFT"
	CommentSideRight = "RIGHT"
)

// Comment is a pull request comment. FilePath is relative to the repository root without a leading
// slash, like the paths in a Diff, and Line counts in the file version Side names.
type Comment struct {
	ID        string
	Author    User
	Body      string
	CreatedAt time.Time
	UpdatedAt time.Time
	FilePath  string
	Line      int
	Side      string
	// IsSystem marks comments the provider wrote itself, such as vote changes.
	IsSystem bool
	// ThreadID groups a comment with its replies; ThreadState is that thread's resolution, empty
	// when the provider does not report one.
	ThreadID    string
	ThreadState ThreadState
}

type DiffLine struct {
	Type    string
	Content string
	OldLine int
	NewLine int
}

type DiffHunk struct {
	Header string
	Lines  []DiffLine
}

type FileDiff struct {
	OldPath   string
	NewPath   string
	OldMode   string
	NewMode   string
	IsNew     bool
	IsDeleted bool
	IsRenamed bool
	Hunks     []DiffHunk
	Comments  []Comment
}

type Diff struct {
	Files []FileDiff
}

type Review struct {
	PRIdentifier string
	Action       ReviewAction
	Body         string
	Comments     []Comment
}

type PRIdentifier struct {
	Provider   ProviderType
	Repository string
	Number     int
}

func (pr PullRequest) Identifier() PRIdentifier {
	return PRIdentifier{Repository: pr.Repository.FullName, Number: pr.Number}
}

type PRGroup struct {
	AccountName string
	AccountID   string
	Provider    ProviderType
	Username    string
	IsPrimary   bool
	PRs         []PullRequest
}

type RepositoryLink struct {
	ID           string
	RemoteURL    string
	RepoFullName string
	LocalPath    string
	LinkedAt     time.Time
}
