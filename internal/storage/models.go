package storage

import (
	"time"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

// Config is config.json. It holds no credentials: those are in the encrypted credential store.
type Config struct {
	Accounts           []domain.Account        `json:"accounts"`
	SelectedAccounts   []string                `json:"selected_accounts"`
	PrimaryAccount     string                  `json:"primary_account"`
	RepositoryLinks    []domain.RepositoryLink `json:"repository_links,omitempty"`
	PipelineFavorites  []string                `json:"pipeline_favorites,omitempty"`
	PipelineLastViewed map[string]time.Time    `json:"pipeline_last_viewed,omitempty"`
	Settings           domain.Settings         `json:"settings"`
	Session            domain.Session          `json:"session"`
	// LegacyAccounts identify the personal access tokens an earlier version used, without their
	// tokens, until the same accounts sign in again and take over their pipeline favorites.
	LegacyAccounts []legacyAccount `json:"legacy_accounts,omitempty"`
}

// legacyCredentialKeys are the config.json fields earlier versions kept personal access tokens
// and their selection in. Loading drops them; their tokens are never read.
var legacyCredentialKeys = []string{"pats", "active_pat", "selected_pats", "primary_pat"}
