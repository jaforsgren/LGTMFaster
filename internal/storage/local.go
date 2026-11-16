package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/logger"
)

const (
	configDir  = ".lgtmfaster"
	configFile = "config.json"
)

type LocalRepository struct {
	configPath string
	config     *Config
	mu         sync.RWMutex
	// removedLegacyCredentials is set when loading dropped personal access tokens.
	removedLegacyCredentials bool
}

var (
	errAccountNotFound     = errors.New("account not found")
	errLastSelectedAccount = errors.New("cannot deselect the last selected account")
)

func NewLocalRepository() (*LocalRepository, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	configPath := filepath.Join(homeDir, configDir, configFile)

	repo := &LocalRepository{
		configPath: configPath,
		config:     &Config{Accounts: []domain.Account{}},
	}

	if err := repo.ensureConfigDir(); err != nil {
		return nil, err
	}

	if err := repo.load(); err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		repo.config.Settings = repo.config.Settings.WithDefaults()
	}

	return repo, nil
}

func (r *LocalRepository) ensureConfigDir() error {
	dir := filepath.Dir(r.configPath)
	return os.MkdirAll(dir, 0o700)
}

func (r *LocalRepository) load() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	logger.LogFileOpen(r.configPath)
	data, err := os.ReadFile(r.configPath)
	if err != nil {
		logger.LogError("LOAD", r.configPath, err)
		return err
	}

	if err := json.Unmarshal(data, r.config); err != nil {
		logger.LogError("UNMARSHAL", r.configPath, err)
		return err
	}

	needsSave := false

	if hasLegacyCredentials(data) {
		logger.Log("Removing personal access tokens left by an earlier version; accounts have to sign in again")
		r.config.LegacyAccounts = append(r.config.LegacyAccounts, readLegacyAccounts(data)...)
		r.removedLegacyCredentials = true
		needsSave = true
	}

	if defaulted := r.config.Settings.WithDefaults(); defaulted != r.config.Settings {
		logger.Log("Defaulting missing settings: %+v", defaulted)
		r.config.Settings = defaulted
		needsSave = true
	}

	if needsSave {
		r.mu.Unlock()
		if err := r.save(); err != nil {
			r.mu.Lock()
			logger.LogError("MIGRATION_SAVE", r.configPath, err)
			return err
		}
		r.mu.Lock()
		logger.Log("Config migration completed successfully")
	}

	logger.Log("Config loaded successfully from %s", r.configPath)
	return nil
}

// hasLegacyCredentials only looks for the legacy field names; their values are never decoded.
func hasLegacyCredentials(data []byte) bool {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return false
	}
	for _, key := range legacyCredentialKeys {
		if _, ok := fields[key]; ok {
			return true
		}
	}
	return false
}

func (r *LocalRepository) save() error {
	data, err := json.MarshalIndent(r.config, "", "  ")
	if err != nil {
		logger.LogError("MARSHAL", r.configPath, err)
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	logger.LogFileWrite(r.configPath)
	if err := os.WriteFile(r.configPath, data, 0o600); err != nil {
		logger.LogError("SAVE", r.configPath, err)
		return err
	}

	logger.Log("Config saved successfully to %s", r.configPath)
	return nil
}

func (r *LocalRepository) ListAccounts() ([]domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	logger.Log("Listing accounts: found %d", len(r.config.Accounts))
	accounts := make([]domain.Account, len(r.config.Accounts))
	for i, account := range r.config.Accounts {
		accounts[i] = r.withSelection(account)
	}
	return accounts, nil
}

func (r *LocalRepository) GetAccount(id string) (*domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	index := r.accountIndex(id)
	if index < 0 {
		return nil, fmt.Errorf("%w: %s", errAccountNotFound, id)
	}
	account := r.withSelection(r.config.Accounts[index])
	return &account, nil
}

func (r *LocalRepository) SaveAccount(account domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	account.IsSelected = false
	account.IsPrimary = false
	if index := r.accountIndex(account.ID); index >= 0 {
		r.config.Accounts[index] = account
		logger.Log("Updating account: %s (Provider: %s)", account.Name, account.Provider)
		return r.save()
	}

	r.config.Accounts = append(r.config.Accounts, account)
	r.adoptLegacyFavorites(account)
	r.config.SelectedAccounts = append(r.config.SelectedAccounts, account.ID)
	if r.config.PrimaryAccount == "" {
		r.config.PrimaryAccount = account.ID
	}
	logger.Log("Adding account: %s (Provider: %s)", account.Name, account.Provider)
	return r.save()
}

func (r *LocalRepository) DeleteAccount(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	index := r.accountIndex(id)
	if index < 0 {
		logger.LogError("DELETE_ACCOUNT", id, errAccountNotFound)
		return fmt.Errorf("%w: %s", errAccountNotFound, id)
	}

	logger.Log("Deleting account: %s (Provider: %s)", r.config.Accounts[index].Name, r.config.Accounts[index].Provider)
	r.config.Accounts = slices.Delete(r.config.Accounts, index, index+1)
	r.deselect(id)
	if len(r.config.SelectedAccounts) == 0 && len(r.config.Accounts) > 0 {
		r.config.SelectedAccounts = []string{r.config.Accounts[0].ID}
		r.config.PrimaryAccount = r.config.Accounts[0].ID
	}
	return r.save()
}

func (r *LocalRepository) GetSelectedAccounts() ([]domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	selected := make([]domain.Account, 0, len(r.config.SelectedAccounts))
	for _, id := range r.config.SelectedAccounts {
		if index := r.accountIndex(id); index >= 0 {
			selected = append(selected, r.withSelection(r.config.Accounts[index]))
		}
	}

	logger.Log("Retrieved %d selected accounts (primary: %s)", len(selected), r.config.PrimaryAccount)
	return selected, nil
}

// ToggleAccountSelection keeps at least one account selected, and moves the primary account to
// the first selected one when the primary is deselected.
func (r *LocalRepository) ToggleAccountSelection(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.accountIndex(id) < 0 {
		return fmt.Errorf("%w: %s", errAccountNotFound, id)
	}

	if !slices.Contains(r.config.SelectedAccounts, id) {
		r.config.SelectedAccounts = append(r.config.SelectedAccounts, id)
		if len(r.config.SelectedAccounts) == 1 {
			r.config.PrimaryAccount = id
		}
		logger.Log("Selected account: %s", id)
		return r.save()
	}

	if len(r.config.SelectedAccounts) == 1 {
		return errLastSelectedAccount
	}
	r.deselect(id)
	logger.Log("Deselected account: %s (primary: %s)", id, r.config.PrimaryAccount)
	return r.save()
}

func (r *LocalRepository) RemovedLegacyCredentials() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.removedLegacyCredentials
}

func (r *LocalRepository) accountIndex(id string) int {
	return slices.IndexFunc(r.config.Accounts, func(account domain.Account) bool { return account.ID == id })
}

func (r *LocalRepository) withSelection(account domain.Account) domain.Account {
	account.IsSelected = slices.Contains(r.config.SelectedAccounts, account.ID)
	account.IsPrimary = account.IsSelected && account.ID == r.config.PrimaryAccount
	return account
}

// deselect removes the account from the selection, handing the primary role to the first
// remaining selected account.
func (r *LocalRepository) deselect(id string) {
	r.config.SelectedAccounts = slices.DeleteFunc(r.config.SelectedAccounts, func(selected string) bool { return selected == id })
	if r.config.PrimaryAccount != id {
		return
	}
	r.config.PrimaryAccount = ""
	if len(r.config.SelectedAccounts) > 0 {
		r.config.PrimaryAccount = r.config.SelectedAccounts[0]
	}
}

func (r *LocalRepository) ListRepositoryLinks() ([]domain.RepositoryLink, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	logger.Log("Listing repository links: found %d", len(r.config.RepositoryLinks))
	links := make([]domain.RepositoryLink, len(r.config.RepositoryLinks))
	copy(links, r.config.RepositoryLinks)
	return links, nil
}

func (r *LocalRepository) GetRepositoryLink(id string) (*domain.RepositoryLink, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, link := range r.config.RepositoryLinks {
		if link.ID == id {
			return &link, nil
		}
	}

	return nil, fmt.Errorf("repository link not found: %s", id)
}

func (r *LocalRepository) GetRepositoryLinkByRepoFullName(repoFullName string) (*domain.RepositoryLink, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, link := range r.config.RepositoryLinks {
		if link.RepoFullName == repoFullName {
			logger.Log("Found repository link for %s -> %s", repoFullName, link.LocalPath)
			return &link, nil
		}
	}

	return nil, nil
}

func (r *LocalRepository) SaveRepositoryLink(link domain.RepositoryLink) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	found := false
	for i, l := range r.config.RepositoryLinks {
		if l.ID == link.ID {
			r.config.RepositoryLinks[i] = link
			found = true
			logger.Log("Updating existing repository link: %s -> %s", link.RepoFullName, link.LocalPath)
			break
		}
	}

	if !found {
		for i, l := range r.config.RepositoryLinks {
			if l.RepoFullName == link.RepoFullName {
				r.config.RepositoryLinks[i] = link
				found = true
				logger.Log("Updating repository link by repo name: %s -> %s", link.RepoFullName, link.LocalPath)
				break
			}
		}
	}

	if !found {
		r.config.RepositoryLinks = append(r.config.RepositoryLinks, link)
		logger.Log("Adding new repository link: %s -> %s", link.RepoFullName, link.LocalPath)
	}

	return r.save()
}

func (r *LocalRepository) DeleteRepositoryLink(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, link := range r.config.RepositoryLinks {
		if link.ID == id {
			logger.Log("Deleting repository link: %s -> %s", link.RepoFullName, link.LocalPath)
			r.config.RepositoryLinks = append(r.config.RepositoryLinks[:i], r.config.RepositoryLinks[i+1:]...)
			return r.save()
		}
	}

	logger.LogError("DELETE_REPO_LINK", id, fmt.Errorf("repository link not found"))
	return fmt.Errorf("repository link not found: %s", id)
}

func (r *LocalRepository) ListPipelineFavorites() ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	favorites := make([]string, len(r.config.PipelineFavorites))
	copy(favorites, r.config.PipelineFavorites)
	return favorites, nil
}

func (r *LocalRepository) TogglePipelineFavorite(key string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i, favorite := range r.config.PipelineFavorites {
		if favorite == key {
			r.config.PipelineFavorites = append(r.config.PipelineFavorites[:i], r.config.PipelineFavorites[i+1:]...)
			logger.Log("Removed pipeline favorite: %s", key)
			return false, r.save()
		}
	}

	r.config.PipelineFavorites = append(r.config.PipelineFavorites, key)
	logger.Log("Added pipeline favorite: %s", key)
	return true, r.save()
}

func (r *LocalRepository) ListPipelineLastViewed() (map[string]time.Time, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	lastViewed := make(map[string]time.Time, len(r.config.PipelineLastViewed))
	for key, viewedAt := range r.config.PipelineLastViewed {
		lastViewed[key] = viewedAt
	}
	return lastViewed, nil
}

func (r *LocalRepository) MarkPipelineViewed(key string, viewedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.config.PipelineLastViewed == nil {
		r.config.PipelineLastViewed = make(map[string]time.Time)
	}
	r.config.PipelineLastViewed[key] = viewedAt
	return r.save()
}

func (r *LocalRepository) GetSettings() (domain.Settings, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.config.Settings.WithDefaults(), nil
}

func (r *LocalRepository) SaveSettings(settings domain.Settings) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.config.Settings = settings.WithDefaults()
	logger.Log("Saved settings: %+v", r.config.Settings)
	return r.save()
}

func (r *LocalRepository) GetSession() (domain.Session, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.config.Session, nil
}

func (r *LocalRepository) SaveSession(session domain.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.config.Session = session
	logger.Log("Saved session: view=%s", session.View)
	return r.save()
}

func (r *LocalRepository) ConfigPath() string {
	return r.configPath
}

func (r *LocalRepository) Reload() error {
	logger.Log("Reloading config from %s", r.configPath)
	if err := r.load(); err != nil {
		return err
	}
	return nil
}
