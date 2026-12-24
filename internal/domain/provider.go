package domain

import (
	"context"
	"time"
)

type Provider interface {
	GetType() ProviderType

	ListPullRequests(ctx context.Context, username string) ([]PullRequest, error)

	// ListClosedPullRequests returns the most recently merged and abandoned pull requests.
	ListClosedPullRequests(ctx context.Context, username string) ([]PullRequest, error)

	GetPullRequest(ctx context.Context, identifier PRIdentifier) (*PullRequest, error)

	GetDiff(ctx context.Context, identifier PRIdentifier) (*Diff, error)

	GetComments(ctx context.Context, identifier PRIdentifier) ([]Comment, error)

	AddComment(ctx context.Context, identifier PRIdentifier, body string, filePath string, line int) error

	SubmitReview(ctx context.Context, review Review) error

	MergePullRequest(ctx context.Context, identifier PRIdentifier, mergeMethod string, deleteBranch bool) error

	UpdatePullRequestDescription(ctx context.Context, identifier PRIdentifier, description string) error

	// SetPullRequestDraft converts the pull request to a draft, or marks it ready for review.
	SetPullRequestDraft(ctx context.Context, identifier PRIdentifier, isDraft bool) error

	// ListRecentlyPushedBranches returns the branches the user pushed since the given time.
	ListRecentlyPushedBranches(ctx context.Context, since time.Time) ([]PushedBranch, error)

	ListBranches(ctx context.Context, repositoryFullName string) (RepositoryBranches, error)

	CreatePullRequest(ctx context.Context, pr NewPullRequest) (*PullRequest, error)

	// ListCommits returns the pull request's commits, oldest first.
	ListCommits(ctx context.Context, identifier PRIdentifier) ([]Commit, error)

	GetCommitDiff(ctx context.Context, identifier PRIdentifier, commitID string) (*Diff, error)

	// GetChecks returns the latest builds or checks that ran for the pull request.
	GetChecks(ctx context.Context, identifier PRIdentifier) (Checks, error)

	// ListActivity returns the pushes, comments and votes (GitHub: reviews) on the pull request.
	ListActivity(ctx context.Context, identifier PRIdentifier) ([]Activity, error)

	// ListMergeRuns returns the pipeline runs (GitHub: workflow runs) that built the merge commit,
	// oldest first.
	ListMergeRuns(ctx context.Context, merge MergeCommit) ([]PipelineRun, error)

	// ListLinkedWorkItems returns the work items linked to the pull request (GitHub: the issues its
	// description closes).
	ListLinkedWorkItems(ctx context.Context, identifier PRIdentifier) ([]WorkItem, error)

	// ListLinkedWorkItemIDs returns only the IDs of the linked work items, which costs one request
	// per pull request, so the PR list can sort and filter by them.
	ListLinkedWorkItemIDs(ctx context.Context, identifier PRIdentifier) ([]int, error)

	// ListAssignedWorkItems returns the user's open bugs, tasks and user stories (GitHub: the open
	// issues assigned to the user in the pull request's repository).
	ListAssignedWorkItems(ctx context.Context, identifier PRIdentifier) ([]WorkItem, error)

	LinkWorkItem(ctx context.Context, identifier PRIdentifier, workItemID int) error

	ValidateCredentials(ctx context.Context) error
}

// ProviderFactory connects an account, PAT or OAuth, and builds the provider it talks through.
type ProviderFactory func(ctx context.Context, account Account) (Provider, error)

// PipelineProvider is optional: providers without CI/CD support (currently GitHub) do not implement it,
// so callers must type-assert a Provider before use.
type PipelineProvider interface {
	ListPipelines(ctx context.Context) ([]Pipeline, error)

	ListPipelineRuns(ctx context.Context, identifier PipelineIdentifier) ([]PipelineRun, error)

	GetPipelineRun(ctx context.Context, identifier PipelineRunIdentifier) (*PipelineRun, error)

	// ListActivePipelineRuns returns the unfinished runs requested for the authenticated user,
	// across every project.
	ListActivePipelineRuns(ctx context.Context) ([]PipelineRun, error)

	// ListRecentPipelineRuns returns the runs requested for the authenticated user that were queued
	// after since, finished or not, across every project.
	ListRecentPipelineRuns(ctx context.Context, since time.Time) ([]PipelineRun, error)

	GetPipelineRunStages(ctx context.Context, identifier PipelineRunIdentifier) ([]PipelineStage, error)

	SubmitStageApproval(ctx context.Context, approval StageApproval) error

	// ListPipelineRunLogs returns the logs of the run's steps, in run order.
	ListPipelineRunLogs(ctx context.Context, identifier PipelineRunIdentifier) ([]PipelineLog, error)

	// GetPipelineLogLines returns the lines of a step's log after the first offset ones, so a log
	// that is still being written can be followed by asking for what was added since.
	GetPipelineLogLines(ctx context.Context, identifier PipelineRunIdentifier, logID int, offset int) ([]string, error)

	// RetryPipelineRun returns the run that retries: the same run, or a new one for a rerun.
	RetryPipelineRun(ctx context.Context, retry PipelineRetry) (*PipelineRun, error)

	GetPipelineTriggerOptions(ctx context.Context, identifier PipelineIdentifier) (*PipelineTriggerOptions, error)

	TriggerPipeline(ctx context.Context, trigger PipelineTrigger) (*PipelineRun, error)
}
