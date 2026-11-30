package repolink

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

const (
	testGitHubRemote = "git@github.com:owner/repo.git"
	testADORemote    = "https://org@dev.azure.com/org/Project/_git/Repo"
)

var errSaveFailed = errors.New("disk full")

type fakeStore struct {
	saved []domain.RepositoryLink
	err   error
}

func (s *fakeStore) SaveRepositoryLink(link domain.RepositoryLink) error {
	if s.err != nil {
		return s.err
	}
	s.saved = append(s.saved, link)
	return nil
}

// newClone makes a repository whose origin is remoteURL and returns its root, resolved like git
// resolves it (macOS temp dirs sit behind a symlink).
func newClone(t *testing.T, remoteURL string) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "--quiet"}, {"remote", "add", "origin", remoteURL}} {
		if output, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, output)
		}
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestLinkClone_LinksTheRootOfTheCloneToItsOrigin(t *testing.T) {
	tests := []struct {
		name     string
		remote   string
		fullName string
	}{
		{"github", testGitHubRemote, "owner/repo"},
		{"azure devops", testADORemote, "Project/Repo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newClone(t, tt.remote)
			subfolder := filepath.Join(root, "src")
			if err := os.Mkdir(subfolder, 0o755); err != nil {
				t.Fatal(err)
			}
			store := &fakeStore{}

			link, err := LinkClone(store, subfolder)
			if err != nil {
				t.Fatalf("LinkClone: %v", err)
			}
			if link.RepoFullName != tt.fullName || link.LocalPath != root || link.RemoteURL != tt.remote {
				t.Errorf("link = %+v, want %s at %s", link, tt.fullName, root)
			}
			if len(store.saved) != 1 || store.saved[0].ID != link.ID {
				t.Errorf("saved = %+v, want the link", store.saved)
			}
		})
	}
}

func TestLinkClone_RefusesFolderOutsideAClone(t *testing.T) {
	if _, err := LinkClone(&fakeStore{}, t.TempDir()); err == nil {
		t.Fatal("want an error for a folder that is no clone")
	}
}

func TestLinkClone_RefusesUnknownRemote(t *testing.T) {
	root := newClone(t, "https://gitlab.com/owner/repo.git")
	if _, err := LinkClone(&fakeStore{}, root); err == nil {
		t.Fatal("want an error for a remote that is neither GitHub nor Azure DevOps")
	}
}

func TestLink_AcceptsCloneOfThePullRequestsRepository(t *testing.T) {
	root := newClone(t, testGitHubRemote)
	store := &fakeStore{}

	if _, err := Link(store, "Owner/Repo", root); err != nil {
		t.Fatalf("Link: %v", err)
	}
	if len(store.saved) != 1 || store.saved[0].RepoFullName != "Owner/Repo" {
		t.Errorf("saved = %+v, want the PR's repository name", store.saved)
	}
}

func TestLink_RefusesCloneOfAnotherRepository(t *testing.T) {
	root := newClone(t, testGitHubRemote)
	store := &fakeStore{}

	_, err := Link(store, "owner/other", root)
	if !errors.Is(err, ErrRemoteMismatch) {
		t.Fatalf("err = %v, want ErrRemoteMismatch", err)
	}
	if len(store.saved) != 0 {
		t.Errorf("saved = %+v, want nothing", store.saved)
	}
}

func TestLink_ReportsStorageFailure(t *testing.T) {
	root := newClone(t, testGitHubRemote)

	_, err := Link(&fakeStore{err: errSaveFailed}, "owner/repo", root)
	if !errors.Is(err, errSaveFailed) {
		t.Fatalf("err = %v, want the storage error", err)
	}
}
