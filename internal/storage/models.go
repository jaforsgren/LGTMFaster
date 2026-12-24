package storage

import "github.com/jaforsgren/LGTMFaster/internal/domain"

// Config is config.json. It holds no credentials: PAT accounts and their tokens are in pats.yaml,
// OAuth credentials in the encrypted credential store.
type Config struct {
	// OAuthAccounts are the accounts signed in through the browser.
	OAuthAccounts []oauthAccount `json:"oauth_accounts,omitempty"`
	// PrimaryOAuthAccount is the primary account when it is an OAuth one; a PAT primary is kept
	// in pats.yaml, and only one of the two is set.
	PrimaryOAuthAccount string                  `json:"primary_oauth_account,omitempty"`
	RepositoryLinks     []domain.RepositoryLink `json:"repository_links,omitempty"`
	PipelineFavorites   []string                `json:"pipeline_favorites,omitempty"`
	PRFavorites         []string                `json:"pr_favorites,omitempty"`
	PRColors            map[string]string       `json:"pr_colors,omitempty"`
	Settings            domain.Settings         `json:"settings"`
}

type oauthAccount struct {
	ID           string              `json:"id"`
	Name         string              `json:"name"`
	Provider     domain.ProviderType `json:"provider"`
	Username     string              `json:"username,omitempty"`
	Organization string              `json:"organization,omitempty"`
	TenantID     string              `json:"tenant_id,omitempty"`
	Selected     bool                `json:"selected"`
}
