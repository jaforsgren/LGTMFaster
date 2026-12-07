package git

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testMainBranch    = "main"
	testFeatureBranch = "feature/login"
	testFileName      = "file.txt"
)

// checkoutFixture is a clone of a bare origin, with a helper clone that pushes to origin as a
// teammate would.
type checkoutFixture struct {
	t      *testing.T
	origin string
	clone  string
	pusher string
}

func newCheckoutFixture(t *testing.T) checkoutFixture {
	t.Helper()
	root := t.TempDir()
	f := checkoutFixture{
		t:      t,
		origin: filepath.Join(root, "origin.git"),
		clone:  filepath.Join(root, "clone"),
		pusher: filepath.Join(root, "pusher"),
	}
	f.git(root, "init", "--bare", "--initial-branch="+testMainBranch, f.origin)
	f.git(root, "clone", f.origin, f.pusher)
	f.configure(f.pusher)
	f.commit(f.pusher, "initial")
	f.git(f.pusher, "push", "origin", testMainBranch)
	f.git(f.pusher, "checkout", "-b", testFeatureBranch)
	f.commit(f.pusher, "feature")
	f.git(f.pusher, "push", "origin", testFeatureBranch)
	f.git(root, "clone", f.origin, f.clone)
	f.configure(f.clone)
	return f
}

func (f checkoutFixture) configure(repo string) {
	f.git(repo, "config", "user.name", "Test")
	f.git(repo, "config", "user.email", "test@example.com")
	f.git(repo, "config", "commit.gpgsign", "false")
}

func (f checkoutFixture) git(dir string, args ...string) string {
	f.t.Helper()
	output, err := runGit(dir, args...)
	if err != nil {
		f.t.Fatalf("git %v: %v", args, err)
	}
	return output
}

func (f checkoutFixture) commit(repo, content string) {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(repo, testFileName), []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
	f.git(repo, "add", testFileName)
	f.git(repo, "commit", "-m", content)
}

func (f checkoutFixture) pushFeatureCommit(content string) {
	f.commit(f.pusher, content)
	f.git(f.pusher, "push", "origin", testFeatureBranch)
}

func (f checkoutFixture) currentBranch() string {
	return f.git(f.clone, "symbolic-ref", "--short", "HEAD")
}

func TestCheckoutPRBranch_CreatesTrackingBranch(t *testing.T) {
	f := newCheckoutFixture(t)

	result, err := CheckoutPRBranch(f.clone, testFeatureBranch)
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if !result.Created || result.Previous != testMainBranch {
		t.Errorf("result = %+v, want created from %s", result, testMainBranch)
	}
	if got := f.currentBranch(); got != testFeatureBranch {
		t.Errorf("current branch = %s, want %s", got, testFeatureBranch)
	}
	if upstream := f.git(f.clone, "rev-parse", "--abbrev-ref", testFeatureBranch+"@{upstream}"); upstream != "origin/"+testFeatureBranch {
		t.Errorf("upstream = %s", upstream)
	}
}

func TestCheckoutPRBranch_FastForwardsExistingBranch(t *testing.T) {
	f := newCheckoutFixture(t)
	if _, err := CheckoutPRBranch(f.clone, testFeatureBranch); err != nil {
		t.Fatal(err)
	}
	f.git(f.clone, "checkout", testMainBranch)
	f.pushFeatureCommit("second")
	f.pushFeatureCommit("third")

	result, err := CheckoutPRBranch(f.clone, testFeatureBranch)
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if result.Created || result.FastForwarded != 2 {
		t.Errorf("result = %+v, want 2 commits fast-forwarded", result)
	}
	if head, remote := f.git(f.clone, "rev-parse", "HEAD"), f.git(f.pusher, "rev-parse", "HEAD"); head != remote {
		t.Errorf("HEAD %s, want origin's %s", head, remote)
	}
}

func TestCheckoutPRBranch_LeavesDivergedBranchAsIs(t *testing.T) {
	f := newCheckoutFixture(t)
	if _, err := CheckoutPRBranch(f.clone, testFeatureBranch); err != nil {
		t.Fatal(err)
	}
	f.commit(f.clone, "local")
	localHead := f.git(f.clone, "rev-parse", "HEAD")
	f.git(f.clone, "checkout", testMainBranch)
	f.pushFeatureCommit("remote")

	result, err := CheckoutPRBranch(f.clone, testFeatureBranch)
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if !result.Diverged || result.AheadOfRemote != 1 {
		t.Errorf("result = %+v, want diverged by 1", result)
	}
	if head := f.git(f.clone, "rev-parse", "HEAD"); head != localHead {
		t.Errorf("HEAD moved to %s, want the local %s", head, localHead)
	}
	if !strings.Contains(result.Summary(), "diverged") {
		t.Errorf("summary %q does not mention the divergence", result.Summary())
	}
}

func TestCheckoutPRBranch_RefusesUncommittedChanges(t *testing.T) {
	f := newCheckoutFixture(t)
	if err := os.WriteFile(filepath.Join(f.clone, testFileName), []byte("edited"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := CheckoutPRBranch(f.clone, testFeatureBranch)
	if !errors.Is(err, ErrUncommittedChanges) || !strings.Contains(err.Error(), "("+testFileName+")") {
		t.Fatalf("err = %v, want ErrUncommittedChanges naming %s", err, testFileName)
	}
	if got := f.currentBranch(); got != testMainBranch {
		t.Errorf("current branch = %s, want %s untouched", got, testMainBranch)
	}
}

func TestCheckoutPRBranch_IgnoresUntrackedFiles(t *testing.T) {
	f := newCheckoutFixture(t)
	untracked := filepath.Join(f.clone, "notes.md")
	if err := os.WriteFile(untracked, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := CheckoutPRBranch(f.clone, testFeatureBranch); err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if got := f.currentBranch(); got != testFeatureBranch {
		t.Errorf("current branch = %s, want %s", got, testFeatureBranch)
	}
	if content, err := os.ReadFile(untracked); err != nil || string(content) != "mine" {
		t.Errorf("untracked file = %q, %v; want it kept", content, err)
	}
}

func TestCheckoutPRBranch_LeavesEverythingWhenAnUntrackedFileIsInTheWay(t *testing.T) {
	f := newCheckoutFixture(t)
	const blocking = "added-on-feature.txt"
	if err := os.WriteFile(filepath.Join(f.pusher, blocking), []byte("theirs"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.git(f.pusher, "add", blocking)
	f.git(f.pusher, "commit", "-m", "add file")
	f.git(f.pusher, "push", "origin", testFeatureBranch)
	if err := os.WriteFile(filepath.Join(f.clone, blocking), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := CheckoutPRBranch(f.clone, testFeatureBranch)
	if !errors.Is(err, ErrCheckoutFailed) || errors.Is(err, ErrRepairFailed) {
		t.Fatalf("err = %v, want ErrCheckoutFailed with the repository restored", err)
	}
	if got := f.currentBranch(); got != testMainBranch {
		t.Errorf("current branch = %s, want %s untouched", got, testMainBranch)
	}
	if content, _ := os.ReadFile(filepath.Join(f.clone, blocking)); string(content) != "mine" {
		t.Errorf("untracked file = %q, want it kept", content)
	}
	if refExists(f.clone, localBranchRefPrefix+testFeatureBranch) {
		t.Errorf("branch %s was left behind", testFeatureBranch)
	}
}

func TestCheckoutPRBranch_RefusesOperationInProgress(t *testing.T) {
	f := newCheckoutFixture(t)
	gitDir := f.git(f.clone, "rev-parse", "--absolute-git-dir")
	if err := os.WriteFile(filepath.Join(gitDir, "MERGE_HEAD"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := CheckoutPRBranch(f.clone, testFeatureBranch)
	if !errors.Is(err, ErrOperationInProgress) {
		t.Fatalf("err = %v, want ErrOperationInProgress", err)
	}
}

func TestCheckoutPRBranch_FailsWhenBranchIsNotOnOrigin(t *testing.T) {
	f := newCheckoutFixture(t)

	_, err := CheckoutPRBranch(f.clone, "does-not-exist")
	if !errors.Is(err, ErrFetchFailed) {
		t.Fatalf("err = %v, want ErrFetchFailed", err)
	}
	if got := f.currentBranch(); got != testMainBranch {
		t.Errorf("current branch = %s, want %s untouched", got, testMainBranch)
	}
}

func TestCheckoutPRBranch_RejectsOptionLikeBranch(t *testing.T) {
	f := newCheckoutFixture(t)

	_, err := CheckoutPRBranch(f.clone, "--orphan")
	if !errors.Is(err, ErrInvalidBranchName) {
		t.Fatalf("err = %v, want ErrInvalidBranchName", err)
	}
}

func TestCheckoutPRBranch_RefusesPathThatIsNoRepository(t *testing.T) {
	_, err := CheckoutPRBranch(t.TempDir(), testFeatureBranch)
	if !errors.Is(err, ErrNotGitRepository) {
		t.Fatalf("err = %v, want ErrNotGitRepository", err)
	}
}

// failCheckoutsOf installs a post-checkout hook that fails whenever branch ends up checked out:
// git has then already switched, which is the half-done checkout the rollback has to undo.
func (f checkoutFixture) failCheckoutsOf(branch string) {
	f.t.Helper()
	hooks := filepath.Join(f.git(f.clone, "rev-parse", "--absolute-git-dir"), "hooks")
	script := "#!/bin/sh\n[ \"$(git symbolic-ref --short HEAD)\" = \"" + branch + "\" ] && exit 1\nexit 0\n"
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooks, "post-checkout"), []byte(script), 0o755); err != nil {
		f.t.Fatal(err)
	}
}

func TestCheckoutPRBranch_RestoresPreviousBranchWhenSwitchFails(t *testing.T) {
	f := newCheckoutFixture(t)
	f.git(f.clone, "checkout", "--track", "-b", testFeatureBranch, "origin/"+testFeatureBranch)
	f.git(f.clone, "checkout", testMainBranch)
	f.failCheckoutsOf(testFeatureBranch)

	_, err := CheckoutPRBranch(f.clone, testFeatureBranch)
	if !errors.Is(err, ErrCheckoutFailed) || errors.Is(err, ErrRepairFailed) {
		t.Fatalf("err = %v, want ErrCheckoutFailed with the repository restored", err)
	}
	if got := f.currentBranch(); got != testMainBranch {
		t.Errorf("current branch = %s, want %s restored", got, testMainBranch)
	}
	if !refExists(f.clone, localBranchRefPrefix+testFeatureBranch) {
		t.Errorf("the existing branch %s was removed", testFeatureBranch)
	}
}

func TestCheckoutPRBranch_RemovesCreatedBranchWhenSwitchFails(t *testing.T) {
	f := newCheckoutFixture(t)
	f.failCheckoutsOf(testFeatureBranch)

	_, err := CheckoutPRBranch(f.clone, testFeatureBranch)
	if !errors.Is(err, ErrCheckoutFailed) || errors.Is(err, ErrRepairFailed) {
		t.Fatalf("err = %v, want ErrCheckoutFailed with the repository restored", err)
	}
	if got := f.currentBranch(); got != testMainBranch {
		t.Errorf("current branch = %s, want %s restored", got, testMainBranch)
	}
	if refExists(f.clone, localBranchRefPrefix+testFeatureBranch) {
		t.Errorf("created branch %s was not removed", testFeatureBranch)
	}
}

func TestNamedFiles_NamesTheFirstFiles(t *testing.T) {
	changes := []string{"M a.go", " M b.go", "MM c.go", "D  d.go"}
	if got := namedFiles(changes); got != "a.go, b.go, c.go, …" {
		t.Errorf("namedFiles = %q", got)
	}
	if got := namedFiles(changes[:1]); got != "a.go" {
		t.Errorf("namedFiles = %q", got)
	}
}

func TestCheckoutResultSummary(t *testing.T) {
	tests := []struct {
		name   string
		result CheckoutResult
		want   string
	}{
		{"created", CheckoutResult{Branch: "b", Created: true}, "new branch tracking origin/b"},
		{"fast-forwarded", CheckoutResult{Branch: "b", FastForwarded: 3}, "fast-forwarded 3 commit(s)"},
		{"ahead", CheckoutResult{Branch: "b", AheadOfRemote: 2}, "2 local commit(s) not on origin"},
		{"up to date", CheckoutResult{Branch: "b"}, "up to date with origin"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.result.Summary(); !strings.Contains(got, tt.want) {
				t.Errorf("Summary() = %q, want it to contain %q", got, tt.want)
			}
		})
	}
}
