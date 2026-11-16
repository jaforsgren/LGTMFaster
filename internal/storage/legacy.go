package storage

import (
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/logger"
)

// favoriteKeyParts splits a favorite key, "<kind>:<account ID>:<rest>", around its account ID.
const favoriteKeyParts = 3

// legacyAccount is what is kept of a personal access token entry from an earlier version: only
// enough to recognise the account when it signs in again, so its pipeline favorites follow it.
// The token itself is never read.
type legacyAccount struct {
	ID           string              `json:"id"`
	Provider     domain.ProviderType `json:"provider"`
	Username     string              `json:"username,omitempty"`
	Organization string              `json:"organization,omitempty"`
}

// legacyCredentials are the parts of an earlier config.json read during migration.
type legacyCredentials struct {
	PATs []struct {
		ID           string
		Provider     domain.ProviderType
		Username     string
		Organization string
	} `json:"pats"`
}

// readLegacyAccounts decodes the identifying fields of the legacy entries, leaving the tokens out.
func readLegacyAccounts(data []byte) []legacyAccount {
	var legacy legacyCredentials
	if err := json.Unmarshal(data, &legacy); err != nil {
		return nil
	}
	accounts := make([]legacyAccount, 0, len(legacy.PATs))
	for _, pat := range legacy.PATs {
		accounts = append(accounts, legacyAccount{ID: pat.ID, Provider: pat.Provider, Username: pat.Username, Organization: pat.Organization})
	}
	return accounts
}

// matches recognises the account by organization for Azure DevOps and by user for GitHub.
func (l legacyAccount) matches(account domain.Account) bool {
	if l.Provider != account.Provider {
		return false
	}
	if account.Provider == domain.ProviderAzureDevOps {
		return l.Organization != "" && strings.EqualFold(l.Organization, account.Organization)
	}
	return l.Username != "" && strings.EqualFold(l.Username, account.Username)
}

// adoptLegacyFavorites moves the favorites and view times of a matching legacy entry to the new
// account and forgets the entry. Callers hold the write lock.
func (r *LocalRepository) adoptLegacyFavorites(account domain.Account) {
	for i, legacy := range r.config.LegacyAccounts {
		if !legacy.matches(account) {
			continue
		}
		for j, key := range r.config.PipelineFavorites {
			r.config.PipelineFavorites[j] = rekeyFavorite(key, legacy.ID, account.ID)
		}
		lastViewed := make(map[string]time.Time, len(r.config.PipelineLastViewed))
		for key, viewedAt := range r.config.PipelineLastViewed {
			lastViewed[rekeyFavorite(key, legacy.ID, account.ID)] = viewedAt
		}
		r.config.PipelineLastViewed = lastViewed
		r.config.LegacyAccounts = slices.Delete(r.config.LegacyAccounts, i, i+1)
		logger.Log("Moved the pipeline favorites of a former personal access token to account %s", account.Name)
		return
	}
}

func rekeyFavorite(key, fromAccountID, toAccountID string) string {
	parts := strings.SplitN(key, ":", favoriteKeyParts)
	if len(parts) != favoriteKeyParts || parts[1] != fromAccountID {
		return key
	}
	return strings.Join([]string{parts[0], toAccountID, parts[2]}, ":")
}
