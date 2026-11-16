package domain

import "time"

type Repository interface {
	ListAccounts() ([]Account, error)

	GetAccount(id string) (*Account, error)

	// SaveAccount adds or updates an account. A new account is selected, and becomes the primary
	// one when no other account is selected.
	SaveAccount(account Account) error

	DeleteAccount(id string) error

	GetSelectedAccounts() ([]Account, error)

	ToggleAccountSelection(id string) error

	// RemovedLegacyCredentials reports whether loading the config dropped personal access tokens
	// from an earlier version, whose users have to sign in again.
	RemovedLegacyCredentials() bool

	ListRepositoryLinks() ([]RepositoryLink, error)

	GetRepositoryLink(id string) (*RepositoryLink, error)

	GetRepositoryLinkByRepoFullName(repoFullName string) (*RepositoryLink, error)

	SaveRepositoryLink(link RepositoryLink) error

	DeleteRepositoryLink(id string) error

	ListPipelineFavorites() ([]string, error)

	// TogglePipelineFavorite returns whether the key is a favorite after the toggle.
	TogglePipelineFavorite(key string) (bool, error)

	ListPipelineLastViewed() (map[string]time.Time, error)

	MarkPipelineViewed(key string, viewedAt time.Time) error

	GetSettings() (Settings, error)

	SaveSettings(settings Settings) error

	GetSession() (Session, error)

	SaveSession(session Session) error

	ConfigPath() string

	Reload() error
}
