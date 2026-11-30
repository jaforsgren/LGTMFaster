// Package repolink links local clones to the repositories pull requests are opened in, for the
// TUI's link dialog and the link command alike.
package repolink

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/git"
	"github.com/johanforsgren/lgtmfaster/internal/logger"
)

const linkLogOperation = "REPO_LINK"

var ErrRemoteMismatch = errors.New("the clone's origin is another repository")

// Store is the part of the storage that keeps repository links.
type Store interface {
	SaveRepositoryLink(link domain.RepositoryLink) error
}

// Link links the clone path is in to repoFullName, refusing a clone whose origin points at
// another repository, since checking out a pull request's branch there could not work.
func Link(store Store, repoFullName, path string) (domain.RepositoryLink, error) {
	root, remoteURL, remote, err := inspectClone(path)
	if err != nil {
		return domain.RepositoryLink{}, err
	}
	if !strings.EqualFold(remote.RepositoryFullName, repoFullName) {
		err := fmt.Errorf("%w: %s points at %s, not %s", ErrRemoteMismatch, root, remote.RepositoryFullName, repoFullName)
		logger.LogError(linkLogOperation, root, err)
		return domain.RepositoryLink{}, err
	}
	return save(store, repoFullName, remoteURL, root)
}

// LinkClone links the clone dir is in to the repository its origin points at.
func LinkClone(store Store, dir string) (domain.RepositoryLink, error) {
	root, remoteURL, remote, err := inspectClone(dir)
	if err != nil {
		return domain.RepositoryLink{}, err
	}
	return save(store, remote.RepositoryFullName, remoteURL, root)
}

func inspectClone(path string) (string, string, domain.GitRemote, error) {
	root, err := git.TopLevel(path)
	if err != nil {
		logger.LogError(linkLogOperation, path, err)
		return "", "", domain.GitRemote{}, err
	}
	remoteURL, err := git.GetRemoteURL(root)
	if err != nil {
		logger.LogError(linkLogOperation, root, err)
		return "", "", domain.GitRemote{}, err
	}
	remote, err := git.ParseRemote(remoteURL)
	if err != nil {
		logger.LogError(linkLogOperation, root, err)
		return "", "", domain.GitRemote{}, err
	}
	return root, remoteURL, remote, nil
}

func save(store Store, repoFullName, remoteURL, root string) (domain.RepositoryLink, error) {
	link := domain.RepositoryLink{
		ID:           uuid.New().String(),
		RemoteURL:    remoteURL,
		RepoFullName: repoFullName,
		LocalPath:    root,
		LinkedAt:     time.Now(),
	}
	if err := store.SaveRepositoryLink(link); err != nil {
		logger.LogError(linkLogOperation, root, err)
		return domain.RepositoryLink{}, fmt.Errorf("failed to save the link: %w", err)
	}
	logger.Log("Linked %s to %s", repoFullName, root)
	return link, nil
}
