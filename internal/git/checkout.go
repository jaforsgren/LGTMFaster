package git

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/johanforsgren/lgtmfaster/internal/logger"
)

const (
	localBranchRefPrefix  = "refs/heads/"
	remoteBranchRefPrefix = "refs/remotes/" + remoteName + "/"
	remoteBranchPrefix    = remoteName + "/"
	checkoutLogOperation  = "CHECKOUT"
	repairLogOperation    = "CHECKOUT_REPAIR"
	// maxNamedFiles is how many changed files a refused checkout names; the status bar is one line.
	maxNamedFiles = 3
)

// inProgressMarkers are the files git keeps in its directory while a merge, rebase, cherry-pick,
// revert or bisect waits for the user; switching branches then would bury that work.
var inProgressMarkers = []string{"MERGE_HEAD", "rebase-merge", "rebase-apply", "CHERRY_PICK_HEAD", "REVERT_HEAD", "BISECT_LOG"}

var (
	ErrNotGitRepository    = errors.New("not a git repository")
	ErrUncommittedChanges  = errors.New("uncommitted changes")
	ErrOperationInProgress = errors.New("a git operation is in progress")
	ErrInvalidBranchName   = errors.New("invalid branch name")
	ErrFetchFailed         = errors.New("fetching from " + remoteName + " failed")
	ErrCheckoutFailed      = errors.New("checkout failed")
	ErrRepairFailed        = errors.New("restoring the repository failed")
)

// CheckoutResult tells what CheckoutPRBranch did, for the user to read.
type CheckoutResult struct {
	Branch   string
	Previous string
	// Created is set when the branch did not exist locally and now tracks origin's.
	Created bool
	// FastForwarded counts the commits the local branch was behind origin's and was moved over.
	FastForwarded int
	// AheadOfRemote counts local commits origin does not have; a diverged branch is left as it was.
	AheadOfRemote int
	Diverged      bool
}

// Summary is the one-line outcome shown in the status bar.
func (r CheckoutResult) Summary() string {
	switch {
	case r.Created:
		return fmt.Sprintf("Checked out %s (new branch tracking %s%s)", r.Branch, remoteBranchPrefix, r.Branch)
	case r.Diverged:
		return fmt.Sprintf("Checked out %s, but it has diverged from %s%s (%d local commit(s)); not updated",
			r.Branch, remoteBranchPrefix, r.Branch, r.AheadOfRemote)
	case r.FastForwarded > 0:
		return fmt.Sprintf("Checked out %s, fast-forwarded %d commit(s)", r.Branch, r.FastForwarded)
	case r.AheadOfRemote > 0:
		return fmt.Sprintf("Checked out %s (%d local commit(s) not on %s)", r.Branch, r.AheadOfRemote, remoteName)
	}
	return fmt.Sprintf("Checked out %s, up to date with %s", r.Branch, remoteName)
}

// CheckoutPRBranch checks out branch as it is on origin, all or nothing: a repository with
// uncommitted changes or an unfinished git operation is refused before anything is touched, and
// when a step fails after the switch the previous branch is restored.
func CheckoutPRBranch(repoPath, branch string) (CheckoutResult, error) {
	result := CheckoutResult{Branch: branch}
	expandedPath, err := ExpandPath(repoPath)
	if err != nil {
		return result, err
	}
	logger.Log("Checkout: %s in %s", branch, expandedPath)

	if err := ensureCheckoutPossible(expandedPath, branch); err != nil {
		logger.LogError(checkoutLogOperation, expandedPath, err)
		return result, err
	}

	previous, err := currentRef(expandedPath)
	if err != nil {
		logger.LogError(checkoutLogOperation, expandedPath, err)
		return result, err
	}
	result.Previous = previous

	if _, err := runGit(expandedPath, "fetch", remoteName, "+"+localBranchRefPrefix+branch+":"+remoteBranchRefPrefix+branch); err != nil {
		err = fmt.Errorf("%w: branch %s: %v", ErrFetchFailed, branch, err)
		logger.LogError(checkoutLogOperation, expandedPath, err)
		return result, err
	}

	result, err = switchToBranch(expandedPath, result)
	if err != nil {
		logger.LogError(checkoutLogOperation, expandedPath, err)
		if repairErr := restore(expandedPath, result); repairErr != nil {
			logger.LogError(repairLogOperation, expandedPath, repairErr)
			return result, fmt.Errorf("%w; %w: %v (check out %s by hand)", err, ErrRepairFailed, repairErr, previous)
		}
		logger.Log("Checkout: restored %s in %s", previous, expandedPath)
		return result, fmt.Errorf("%w; %s restored", err, previous)
	}

	logger.Log("Checkout: %s", result.Summary())
	return result, nil
}

func ensureCheckoutPossible(repoPath, branch string) error {
	gitDir, err := runGit(repoPath, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return fmt.Errorf("%w: %s", ErrNotGitRepository, repoPath)
	}
	for _, marker := range inProgressMarkers {
		if _, err := os.Stat(filepath.Join(gitDir, marker)); err == nil {
			return fmt.Errorf("%w (%s); finish or abort it first", ErrOperationInProgress, marker)
		}
	}
	if _, err := runGit(repoPath, "check-ref-format", "--branch", branch); err != nil || strings.HasPrefix(branch, "-") {
		return fmt.Errorf("%w: %q", ErrInvalidBranchName, branch)
	}
	changes, err := changedFiles(repoPath)
	if err != nil {
		return err
	}
	if len(changes) > 0 {
		return fmt.Errorf("%w in %d file(s) (%s); commit or stash them first", ErrUncommittedChanges, len(changes), namedFiles(changes))
	}
	return nil
}

// namedFiles names the first changed files of git status --porcelain lines ("XY path").
func namedFiles(changes []string) string {
	names := make([]string, 0, maxNamedFiles)
	for _, change := range changes[:min(len(changes), maxNamedFiles)] {
		_, path, _ := strings.Cut(strings.TrimSpace(change), " ")
		names = append(names, strings.TrimSpace(path))
	}
	if len(changes) > maxNamedFiles {
		names = append(names, "…")
	}
	return strings.Join(names, ", ")
}

// switchToBranch moves HEAD to the branch and brings it up to origin's when it is only behind;
// the result records what changed, so restore knows what to undo.
func switchToBranch(repoPath string, result CheckoutResult) (CheckoutResult, error) {
	branch := result.Branch
	remoteBranch := remoteBranchPrefix + branch

	if !refExists(repoPath, localBranchRefPrefix+branch) {
		// Set before running git: a checkout that fails half-way can still have created the branch.
		result.Created = true
		if _, err := runGit(repoPath, "checkout", "--track", "-b", branch, remoteBranch, "--"); err != nil {
			return result, fmt.Errorf("%w: %v", ErrCheckoutFailed, err)
		}
		return result, verifyCheckedOut(repoPath, branch)
	}

	if result.Previous != branch {
		if _, err := runGit(repoPath, "checkout", branch, "--"); err != nil {
			return result, fmt.Errorf("%w: %v", ErrCheckoutFailed, err)
		}
	}

	ahead, behind, err := aheadBehind(repoPath, branch, remoteBranch)
	if err != nil {
		return result, err
	}
	result.AheadOfRemote = ahead
	switch {
	case behind > 0 && ahead > 0:
		result.Diverged = true
	case behind > 0:
		if _, err := runGit(repoPath, "merge", "--ff-only", remoteBranch); err != nil {
			return result, fmt.Errorf("%w: fast-forward to %s: %v", ErrCheckoutFailed, remoteBranch, err)
		}
		result.FastForwarded = behind
	}
	return result, verifyCheckedOut(repoPath, branch)
}

func verifyCheckedOut(repoPath, branch string) error {
	current, err := currentRef(repoPath)
	if err != nil {
		return err
	}
	if current != branch {
		return fmt.Errorf("%w: %s is checked out instead of %s", ErrCheckoutFailed, current, branch)
	}
	changes, err := changedFiles(repoPath)
	if err != nil {
		return err
	}
	if len(changes) > 0 {
		return fmt.Errorf("%w: %d file(s) left changed after switching to %s", ErrCheckoutFailed, len(changes), branch)
	}
	return nil
}

// restore puts the repository back as it was before switchToBranch. Forcing is safe here: the
// working tree was clean before the checkout began, so whatever it discards came from the failed
// checkout itself.
func restore(repoPath string, result CheckoutResult) error {
	logger.Log("Checkout: restoring %s in %s", result.Previous, repoPath)
	if _, err := runGit(repoPath, "checkout", "--force", result.Previous, "--"); err != nil {
		return err
	}
	if result.Created && refExists(repoPath, localBranchRefPrefix+result.Branch) {
		if _, err := runGit(repoPath, "branch", "-D", result.Branch); err != nil {
			return err
		}
	}
	current, err := currentRef(repoPath)
	if err != nil {
		return err
	}
	if current != result.Previous {
		return fmt.Errorf("%s is checked out instead of %s", current, result.Previous)
	}
	return nil
}

// currentRef is the checked out branch, or the commit when HEAD is detached.
func currentRef(repoPath string) (string, error) {
	if branch, err := runGit(repoPath, "symbolic-ref", "--quiet", "--short", "HEAD"); err == nil {
		return branch, nil
	}
	commit, err := runGit(repoPath, "rev-parse", "HEAD")
	if err != nil {
		return "", fmt.Errorf("%w: reading HEAD: %v", ErrCheckoutFailed, err)
	}
	return commit, nil
}

// changedFiles lists the uncommitted changes to tracked files. Untracked files do not count: they
// survive switching branches, and when one is in the way git refuses the switch itself.
func changedFiles(repoPath string) ([]string, error) {
	output, err := runGit(repoPath, "status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return nil, fmt.Errorf("failed to check git status: %v", err)
	}
	if output == "" {
		return nil, nil
	}
	return strings.Split(output, "\n"), nil
}

func refExists(repoPath, ref string) bool {
	_, err := runGit(repoPath, "show-ref", "--verify", "--quiet", ref)
	return err == nil
}

// aheadBehind counts the commits only local has and the commits only remote has.
func aheadBehind(repoPath, local, remote string) (int, int, error) {
	output, err := runGit(repoPath, "rev-list", "--left-right", "--count", local+"..."+remote)
	if err != nil {
		return 0, 0, fmt.Errorf("%w: comparing %s with %s: %v", ErrCheckoutFailed, local, remote, err)
	}
	counts := strings.Fields(output)
	if len(counts) != 2 {
		return 0, 0, fmt.Errorf("%w: unexpected rev-list output %q", ErrCheckoutFailed, output)
	}
	ahead, aheadErr := strconv.Atoi(counts[0])
	behind, behindErr := strconv.Atoi(counts[1])
	if aheadErr != nil || behindErr != nil {
		return 0, 0, fmt.Errorf("%w: unexpected rev-list output %q", ErrCheckoutFailed, output)
	}
	return ahead, behind, nil
}

// runGit runs git in repoPath and returns its trimmed output, or an error carrying what git said.
func runGit(repoPath string, args ...string) (string, error) {
	output, err := exec.Command("git", append([]string{"-C", repoPath}, args...)...).CombinedOutput()
	trimmed := strings.TrimSpace(string(output))
	if err != nil {
		if trimmed == "" {
			return "", fmt.Errorf("git %s: %w", args[0], err)
		}
		return "", fmt.Errorf("git %s: %s", args[0], trimmed)
	}
	return trimmed, nil
}
