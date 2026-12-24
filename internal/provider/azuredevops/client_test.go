package azuredevops

import (
	"context"
	"errors"
	"github.com/jaforsgren/LGTMFaster/internal/adoclient"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/git"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/webapi"
)

type mockGitClient struct {
	iterations       *[]git.GitPullRequestIteration
	iterationChanges *git.GitPullRequestIterationChanges
	blobContent      map[string]string
	getIterationsErr error
	getChangesErr    error
	getBlobErr       error
	pushes           *[]git.GitPush
	refPages         []*git.GetRefsResponseValue
	repository       *git.GitRepository
	lastPushesArgs   *git.GetPushesArgs
	commitChanges    *git.GitCommitChanges
	commit           *git.GitCommit
	commitCalls      int
	itemObjectIDs    map[string]string
	itemContents     map[string]string
	prCommits        *git.GetPullRequestCommitsResponseValue
	workItemRefs     *[]webapi.ResourceRef
	pullRequest      *git.GitPullRequest
	lastUpdateArgs   *git.UpdatePullRequestArgs
	repositories     *[]git.GitRepository
}

func (m *mockGitClient) GetRepositories(ctx context.Context, args git.GetRepositoriesArgs) (*[]git.GitRepository, error) {
	return m.repositories, nil
}

func (m *mockGitClient) GetPullRequest(ctx context.Context, args git.GetPullRequestArgs) (*git.GitPullRequest, error) {
	return m.pullRequest, nil
}

func (m *mockGitClient) GetPullRequestCommits(ctx context.Context, args git.GetPullRequestCommitsArgs) (*git.GetPullRequestCommitsResponseValue, error) {
	return m.prCommits, nil
}

func (m *mockGitClient) GetPullRequestWorkItemRefs(ctx context.Context, args git.GetPullRequestWorkItemRefsArgs) (*[]webapi.ResourceRef, error) {
	return m.workItemRefs, nil
}

func (m *mockGitClient) GetPullRequestIterations(ctx context.Context, args git.GetPullRequestIterationsArgs) (*[]git.GitPullRequestIteration, error) {
	if m.getIterationsErr != nil {
		return nil, m.getIterationsErr
	}
	return m.iterations, nil
}

func (m *mockGitClient) GetPullRequestIterationChanges(ctx context.Context, args git.GetPullRequestIterationChangesArgs) (*git.GitPullRequestIterationChanges, error) {
	if m.getChangesErr != nil {
		return nil, m.getChangesErr
	}
	return m.iterationChanges, nil
}

func (m *mockGitClient) GetBlobContent(ctx context.Context, args git.GetBlobContentArgs) (io.ReadCloser, error) {
	if m.getBlobErr != nil {
		return nil, m.getBlobErr
	}
	if args.Sha1 == nil {
		return nil, nil
	}
	content, exists := m.blobContent[*args.Sha1]
	if !exists {
		return nil, nil
	}
	return io.NopCloser(strings.NewReader(content)), nil
}

func (m *mockGitClient) GetPushes(ctx context.Context, args git.GetPushesArgs) (*[]git.GitPush, error) {
	m.lastPushesArgs = &args
	return m.pushes, nil
}

// GetRefs serves refPages in order, one per call, as the API serves continuation pages.
func (m *mockGitClient) GetRefs(ctx context.Context, args git.GetRefsArgs) (*git.GetRefsResponseValue, error) {
	if len(m.refPages) == 0 {
		return &git.GetRefsResponseValue{}, nil
	}
	page := m.refPages[0]
	m.refPages = m.refPages[1:]
	return page, nil
}

func (m *mockGitClient) GetChanges(ctx context.Context, args git.GetChangesArgs) (*git.GitCommitChanges, error) {
	return m.commitChanges, nil
}

func (m *mockGitClient) GetCommit(ctx context.Context, args git.GetCommitArgs) (*git.GitCommit, error) {
	m.commitCalls++
	return m.commit, nil
}

// GetItem serves itemObjectIDs by "path@commit".
func (m *mockGitClient) GetItem(ctx context.Context, args git.GetItemArgs) (*git.GitItem, error) {
	if args.IncludeContent != nil && *args.IncludeContent {
		content, ok := m.itemContents[*args.Path+"@"+*args.VersionDescriptor.Version]
		if !ok {
			return nil, errors.New("item not found")
		}
		return &git.GitItem{Content: &content}, nil
	}
	objectID, ok := m.itemObjectIDs[*args.Path+"@"+*args.VersionDescriptor.Version]
	if !ok {
		return nil, nil
	}
	return &git.GitItem{ObjectId: &objectID}, nil
}

func (m *mockGitClient) GetRepository(ctx context.Context, args git.GetRepositoryArgs) (*git.GitRepository, error) {
	return m.repository, nil
}

func (m *mockGitClient) UpdatePullRequest(ctx context.Context, args git.UpdatePullRequestArgs) (*git.GitPullRequest, error) {
	m.lastUpdateArgs = &args
	return nil, nil
}

func TestGetPullRequestIterationChanges_AddedFile(t *testing.T) {
	iterationID := 1
	changeType := git.VersionControlChangeTypeValues.Add

	iterations := []git.GitPullRequestIteration{
		{Id: &iterationID},
	}

	path := "/src/newfile.go"
	objectId := "abc123"
	isFolder := false
	item := map[string]interface{}{
		"path":     path,
		"objectId": objectId,
		"isFolder": isFolder,
	}

	changes := git.GitPullRequestIterationChanges{
		ChangeEntries: &[]git.GitPullRequestChange{
			{
				ChangeType: &changeType,
				Item:       item,
			},
		},
	}

	mockClient := &mockGitClient{
		iterations:       &iterations,
		iterationChanges: &changes,
		blobContent: map[string]string{
			objectId: "package main\n\nfunc main() {\n\tprintln(\"Hello\")\n}",
		},
	}

	client := &Client{
		gitClient: mockClient,
	}

	result, err := client.GetPullRequestIterationChanges(context.Background(), "project1", "repo1", 42)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if !strings.Contains(result, "diff --git a/src/newfile.go b/src/newfile.go") {
		t.Errorf("Expected diff header for added file")
	}
	if !strings.Contains(result, "--- /dev/null") {
		t.Errorf("Expected /dev/null for added file")
	}
	if !strings.Contains(result, "+++ b/src/newfile.go") {
		t.Errorf("Expected +++ b/src/newfile.go for added file")
	}
	if !strings.Contains(result, "+package main") {
		t.Errorf("Expected added line with + prefix")
	}
}

func TestGetPullRequestIterationChanges_DeletedFile(t *testing.T) {
	iterationID := 1
	changeType := git.VersionControlChangeTypeValues.Delete

	iterations := []git.GitPullRequestIteration{
		{Id: &iterationID},
	}

	path := "/src/oldfile.go"
	originalObjectId := "def456"
	isFolder := false
	item := map[string]interface{}{
		"path":             path,
		"originalObjectId": originalObjectId,
		"isFolder":         isFolder,
		"originalPath":     path,
	}

	changes := git.GitPullRequestIterationChanges{
		ChangeEntries: &[]git.GitPullRequestChange{
			{
				ChangeType: &changeType,
				Item:       item,
			},
		},
	}

	mockClient := &mockGitClient{
		iterations:       &iterations,
		iterationChanges: &changes,
		blobContent: map[string]string{
			originalObjectId: "package main\n\nfunc old() {\n\tprintln(\"Goodbye\")\n}",
		},
	}

	client := &Client{
		gitClient: mockClient,
	}

	result, err := client.GetPullRequestIterationChanges(context.Background(), "project1", "repo1", 42)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if !strings.Contains(result, "diff --git a/src/oldfile.go b/src/oldfile.go") {
		t.Errorf("Expected diff header for deleted file")
	}
	if !strings.Contains(result, "--- a/src/oldfile.go") {
		t.Errorf("Expected --- a/src/oldfile.go for deleted file")
	}
	if !strings.Contains(result, "+++ /dev/null") {
		t.Errorf("Expected /dev/null for deleted file")
	}
	if !strings.Contains(result, "-package main") {
		t.Errorf("Expected deleted line with - prefix")
	}
}

func TestGetPullRequestIterationChanges_EditedFile(t *testing.T) {
	iterationID := 1
	changeType := git.VersionControlChangeTypeValues.Edit

	iterations := []git.GitPullRequestIteration{
		{Id: &iterationID},
	}

	path := "/src/modified.go"
	objectId := "new789"
	originalObjectId := "old789"
	isFolder := false
	item := map[string]interface{}{
		"path":             path,
		"objectId":         objectId,
		"originalObjectId": originalObjectId,
		"isFolder":         isFolder,
		"originalPath":     path,
	}

	changes := git.GitPullRequestIterationChanges{
		ChangeEntries: &[]git.GitPullRequestChange{
			{
				ChangeType: &changeType,
				Item:       item,
			},
		},
	}

	mockClient := &mockGitClient{
		iterations:       &iterations,
		iterationChanges: &changes,
		blobContent: map[string]string{
			originalObjectId: "package main\n\nfunc hello() {\n\tprintln(\"Hello\")\n}",
			objectId:         "package main\n\nfunc hello() {\n\tprintln(\"Hello World\")\n}",
		},
	}

	client := &Client{
		gitClient: mockClient,
	}

	result, err := client.GetPullRequestIterationChanges(context.Background(), "project1", "repo1", 42)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if !strings.Contains(result, "diff --git a/src/modified.go b/src/modified.go") {
		t.Errorf("Expected diff header for edited file")
	}
	if !strings.Contains(result, "--- a/src/modified.go") {
		t.Errorf("Expected --- a/src/modified.go for edited file")
	}
	if !strings.Contains(result, "+++ b/src/modified.go") {
		t.Errorf("Expected +++ b/src/modified.go for edited file")
	}
	if !strings.Contains(result, "-\tprintln(\"Hello\")") {
		t.Errorf("Expected old line with - prefix")
	}
	if !strings.Contains(result, "+\tprintln(\"Hello World\")") {
		t.Errorf("Expected new line with + prefix")
	}
}

func TestGetPullRequestIterationChanges_SkipsFolders(t *testing.T) {
	iterationID := 1
	changeType := git.VersionControlChangeTypeValues.Add

	iterations := []git.GitPullRequestIteration{
		{Id: &iterationID},
	}

	path := "/src"
	isFolder := true
	item := map[string]interface{}{
		"path":     path,
		"isFolder": isFolder,
	}

	changes := git.GitPullRequestIterationChanges{
		ChangeEntries: &[]git.GitPullRequestChange{
			{
				ChangeType: &changeType,
				Item:       item,
			},
		},
	}

	mockClient := &mockGitClient{
		iterations:       &iterations,
		iterationChanges: &changes,
		blobContent:      map[string]string{},
	}

	client := &Client{
		gitClient: mockClient,
	}

	result, err := client.GetPullRequestIterationChanges(context.Background(), "project1", "repo1", 42)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if result != "" {
		t.Errorf("Expected empty result for folder changes, got: %s", result)
	}
}

func TestGetPullRequestIterationChanges_MultipleFiles(t *testing.T) {
	iterationID := 1
	addType := git.VersionControlChangeTypeValues.Add
	editType := git.VersionControlChangeTypeValues.Edit

	iterations := []git.GitPullRequestIteration{
		{Id: &iterationID},
	}

	path1 := "/src/new.go"
	objectId1 := "abc111"
	isFolder1 := false
	item1 := map[string]interface{}{
		"path":     path1,
		"objectId": objectId1,
		"isFolder": isFolder1,
	}

	path2 := "/src/edit.go"
	objectId2 := "abc222"
	originalObjectId2 := "old222"
	isFolder2 := false
	item2 := map[string]interface{}{
		"path":             path2,
		"objectId":         objectId2,
		"originalObjectId": originalObjectId2,
		"isFolder":         isFolder2,
		"originalPath":     path2,
	}

	changes := git.GitPullRequestIterationChanges{
		ChangeEntries: &[]git.GitPullRequestChange{
			{
				ChangeType: &addType,
				Item:       item1,
			},
			{
				ChangeType: &editType,
				Item:       item2,
			},
		},
	}

	mockClient := &mockGitClient{
		iterations:       &iterations,
		iterationChanges: &changes,
		blobContent: map[string]string{
			objectId1:         "package main",
			objectId2:         "package test\n",
			originalObjectId2: "package main\n",
		},
	}

	client := &Client{
		gitClient: mockClient,
	}

	result, err := client.GetPullRequestIterationChanges(context.Background(), "project1", "repo1", 42)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if !strings.Contains(result, "diff --git a/src/new.go b/src/new.go") {
		t.Errorf("Expected diff for first file")
	}
	if !strings.Contains(result, "diff --git a/src/edit.go b/src/edit.go") {
		t.Errorf("Expected diff for second file")
	}
}

func TestGetPullRequestIterationChanges_EmptyIteration(t *testing.T) {
	iterations := []git.GitPullRequestIteration{}

	mockClient := &mockGitClient{
		iterations:  &iterations,
		blobContent: map[string]string{},
	}

	client := &Client{
		gitClient: mockClient,
	}

	_, err := client.GetPullRequestIterationChanges(context.Background(), "project1", "repo1", 42)
	if err == nil {
		t.Errorf("Expected error for empty iterations")
	}
	if !strings.Contains(err.Error(), "no iterations found") {
		t.Errorf("Expected 'no iterations found' error, got: %v", err)
	}
}

func TestGetPullRequestIterationChanges_NoChanges(t *testing.T) {
	iterationID := 1
	iterations := []git.GitPullRequestIteration{
		{Id: &iterationID},
	}

	changes := git.GitPullRequestIterationChanges{
		ChangeEntries: &[]git.GitPullRequestChange{},
	}

	mockClient := &mockGitClient{
		iterations:       &iterations,
		iterationChanges: &changes,
		blobContent:      map[string]string{},
	}

	client := &Client{
		gitClient: mockClient,
	}

	_, err := client.GetPullRequestIterationChanges(context.Background(), "project1", "repo1", 42)
	if err == nil {
		t.Errorf("Expected error for no changes")
	}
	if !strings.Contains(err.Error(), "no changes found") {
		t.Errorf("Expected 'no changes found' error, got: %v", err)
	}
}

func TestMatchesUsername_ExactDisplayName(t *testing.T) {
	client := &Client{username: "johan"}

	displayName := "johan"
	if !client.matchesUsername(adoclient.IdentityRef{DisplayName: displayName}) {
		t.Error("Expected exact display name match")
	}
}

func TestMatchesUsername_CaseInsensitiveDisplayName(t *testing.T) {
	client := &Client{username: "johan"}

	displayName := "Johan"
	if !client.matchesUsername(adoclient.IdentityRef{DisplayName: displayName}) {
		t.Error("Expected case-insensitive display name match")
	}

	displayName = "JOHAN"
	if !client.matchesUsername(adoclient.IdentityRef{DisplayName: displayName}) {
		t.Error("Expected case-insensitive display name match (uppercase)")
	}
}

func TestMatchesUsername_ExactUniqueName(t *testing.T) {
	client := &Client{username: "johan"}

	uniqueName := "johan"
	if !client.matchesUsername(adoclient.IdentityRef{UniqueName: uniqueName}) {
		t.Error("Expected exact unique name match")
	}
}

func TestMatchesUsername_EmailPrefix(t *testing.T) {
	client := &Client{username: "johan"}

	uniqueName := "johan@company.com"
	if !client.matchesUsername(adoclient.IdentityRef{UniqueName: uniqueName}) {
		t.Error("Expected email prefix match")
	}

	uniqueName = "johan@domain.org"
	if !client.matchesUsername(adoclient.IdentityRef{UniqueName: uniqueName}) {
		t.Error("Expected email prefix match with different domain")
	}
}

func TestMatchesUsername_EmailPrefixCaseInsensitive(t *testing.T) {
	client := &Client{username: "johan"}

	uniqueName := "Johan@Company.com"
	if !client.matchesUsername(adoclient.IdentityRef{UniqueName: uniqueName}) {
		t.Error("Expected case-insensitive email prefix match")
	}
}

func TestMatchesUsername_NoMatch(t *testing.T) {
	client := &Client{username: "johan"}

	displayName := "otheruser"
	uniqueName := "otheruser@company.com"
	if client.matchesUsername(adoclient.IdentityRef{DisplayName: displayName, UniqueName: uniqueName}) {
		t.Error("Expected no match for different user")
	}
}

func TestMatchesUsername_PartialNameNoMatch(t *testing.T) {
	client := &Client{username: "johan"}

	uniqueName := "johansson@company.com"
	if client.matchesUsername(adoclient.IdentityRef{UniqueName: uniqueName}) {
		t.Error("Expected no match for partial name (johansson should not match johan)")
	}
}

func TestMatchesUsername_NilValues(t *testing.T) {
	client := &Client{username: "johan"}

	if client.matchesUsername(adoclient.IdentityRef{}) {
		t.Error("Expected no match when both display name and unique name are nil")
	}
}

func TestMatchesUsername_EmptyStrings(t *testing.T) {
	client := &Client{username: "johan"}

	emptyString := ""
	if client.matchesUsername(adoclient.IdentityRef{DisplayName: emptyString, UniqueName: emptyString}) {
		t.Error("Expected no match for empty strings")
	}
}

// recordingADOClient answers every request with an empty object and records each request's
// method, path and JSON body.
type recordedRequest struct {
	method string
	path   string
	body   map[string]any
}

func recordingADOClient(t *testing.T, requests *[]recordedRequest) *Client {
	return &Client{ado: adoTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		request := recordedRequest{method: r.Method, path: r.URL.Path}
		decodeJSON(t, r, &request.body)
		*requests = append(*requests, request)
		w.Write([]byte(`{}`))
	})}
}

func TestCreatePullRequestReview_PutsTheVote(t *testing.T) {
	for _, vote := range []int{adoclient.VoteApproved, adoclient.VoteRejected} {
		var requests []recordedRequest
		client := recordingADOClient(t, &requests)

		if err := client.CreatePullRequestReview(context.Background(), "project1", "repo1", 42, "user-id-123", vote); err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		got := requests[0]
		if got.method != http.MethodPut || got.path != "/myorg/project1/_apis/git/repositories/repo1/pullrequests/42/reviewers/user-id-123" || got.body["vote"] != float64(vote) {
			t.Errorf("expected the vote %d put on the reviewer, got %+v", vote, got)
		}
	}
}

func threadContextSent(t *testing.T, requests []recordedRequest) map[string]any {
	t.Helper()
	if len(requests) != 1 || requests[0].method != http.MethodPost {
		t.Fatalf("expected one thread created, got %+v", requests)
	}
	context, _ := requests[0].body["threadContext"].(map[string]any)
	return context
}

func line(position any) float64 {
	start, _ := position.(map[string]any)
	value, _ := start["line"].(float64)
	return value
}

func TestCreateCommentThread_InlineComment(t *testing.T) {
	var requests []recordedRequest
	client := recordingADOClient(t, &requests)

	err := client.CreateCommentThread(context.Background(), "project1", "repo1", 42, "This is a comment", "src/file.go", 10, domain.CommentSideRight)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	context := threadContextSent(t, requests)
	if context["filePath"] != "/src/file.go" {
		t.Errorf("expected the path from the repository root with a leading slash, got %v", context["filePath"])
	}
	if line(context["rightFileStart"]) != 10 || context["leftFileStart"] != nil {
		t.Errorf("expected the comment on line 10 of the new file, got %+v", context)
	}
}

func TestCreateCommentThread_DeletedLineGoesOnTheOldFile(t *testing.T) {
	var requests []recordedRequest
	client := recordingADOClient(t, &requests)

	err := client.CreateCommentThread(context.Background(), "project1", "repo1", 42, "Why remove this?", "/src/file.go", 7, domain.CommentSideLeft)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	context := threadContextSent(t, requests)
	if context["filePath"] != "/src/file.go" {
		t.Errorf("expected a single leading slash, got %v", context["filePath"])
	}
	if line(context["leftFileStart"]) != 7 || context["rightFileStart"] != nil {
		t.Errorf("expected the comment on line 7 of the old file, got %+v", context)
	}
}

func TestCreateCommentThread_ReviewBodyComment(t *testing.T) {
	var requests []recordedRequest
	client := recordingADOClient(t, &requests)

	err := client.CreateCommentThread(context.Background(), "project1", "repo1", 42, "LGTM! Great work.", "", 0, "")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if threadContextSent(t, requests) != nil {
		t.Error("expected a review body comment not to be anchored to a line")
	}
}
