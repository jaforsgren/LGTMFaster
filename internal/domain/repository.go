package domain

import "time"

type Repository interface {
	// ListAccounts lists the personal access token accounts (pats.yaml) and then the OAuth ones.
	ListAccounts() ([]Account, error)

	GetAccount(id string) (*Account, error)

	// SaveAccount adds or updates an account; a PAT account keeps its token in pats.yaml. A new
	// account is selected, and becomes the primary one when no account is primary.
	SaveAccount(account Account) error

	DeleteAccount(id string) error

	GetSelectedAccounts() ([]Account, error)

	// ToggleAccountSelection activates or deactivates an account; the last selected account
	// cannot be deactivated, and a deactivated primary passes to the first remaining selected one.
	ToggleAccountSelection(id string) error

	// SetPrimaryAccount makes a selected account the one primary account, whatever its kind.
	SetPrimaryAccount(id string) error

	ListRepositoryLinks() ([]RepositoryLink, error)

	GetRepositoryLink(id string) (*RepositoryLink, error)

	SaveRepositoryLink(link RepositoryLink) error

	DeleteRepositoryLink(id string) error

	ListPipelineFavorites() ([]string, error)

	// TogglePipelineFavorite returns whether the key is a favorite after the toggle.
	TogglePipelineFavorite(key string) (bool, error)

	ListPipelineLastViewed() (map[string]time.Time, error)

	// ListPRFavorites lists the PullRequest.Key of every favorite pull request.
	ListPRFavorites() ([]string, error)

	// TogglePRFavorite returns whether the pull request is a favorite after the toggle.
	TogglePRFavorite(key string) (bool, error)

	// ListPRColors maps PullRequest.Key to the name of the PRColor the user coloured it with.
	ListPRColors() (map[string]string, error)

	// SetPRColor colours the pull request with the named PRColor; NoPRColor removes its colour.
	SetPRColor(key string, name string) error

	MarkPipelineViewed(key string, viewedAt time.Time) error

	// ListPipelineRunLastViewed maps PipelineRun.FavoriteKey to when the run was last opened.
	ListPipelineRunLastViewed() (map[string]time.Time, error)

	MarkPipelineRunViewed(key string, viewedAt time.Time) error

	// ListPRLastViewed maps PullRequest.Key to when the pull request was last opened.
	ListPRLastViewed() (map[string]time.Time, error)

	MarkPRViewed(key string, viewedAt time.Time) error

	GetSettings() (Settings, error)

	SaveSettings(settings Settings) error

	GetSession() (Session, error)

	SaveSession(session Session) error

	ConfigPath() string

	Reload() error
}
