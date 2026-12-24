package storage

import (
	"errors"
	"fmt"
	"slices"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/fsutil"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
)

// Accounts live in two files: PAT accounts with their tokens in pats.yaml, through the pat store
// shared with cmdban, and OAuth accounts in config.json. The selection rules span both, so there
// is one primary account whatever its kind. Methods that touch both files take patsMu before mu;
// nothing takes them the other way round.

var (
	ErrLastSelectedAccount = errors.New("cannot deactivate the last active account")
	ErrPrimaryNotSelected  = errors.New("the primary account must be active")
	ErrAccountIDMissing    = errors.New("account has no ID")
)

// AccountNotFoundError is an ID no account has.
type AccountNotFoundError struct {
	ID string
}

func (e *AccountNotFoundError) Error() string {
	return fmt.Sprintf("account %q not found", e.ID)
}

func loadPATs(path string) (*pat.Store, error) {
	return pat.Load(path, fsutil.WriteFileAtomic)
}

func entryFromAccount(account domain.Account) pat.Entry {
	return pat.Entry{
		ID:           account.ID,
		Name:         account.Name,
		Token:        account.Token,
		Provider:     string(account.Provider),
		Organization: account.Organization,
		Username:     account.Username,
	}
}

func oauthAccountFrom(account domain.Account, selected bool) oauthAccount {
	return oauthAccount{
		ID:           account.ID,
		Name:         account.Name,
		Provider:     account.Provider,
		Username:     account.Username,
		Organization: account.Organization,
		TenantID:     account.TenantID,
		Selected:     selected,
	}
}

// accounts lists the PAT accounts, then the OAuth ones; the caller holds patsMu and mu.
func (r *LocalRepository) accounts() []domain.Account {
	primary := r.primaryID()
	accounts := make([]domain.Account, 0, len(r.pats.PATs)+len(r.config.OAuthAccounts))
	for _, entry := range r.pats.PATs {
		key := entry.Key()
		accounts = append(accounts, domain.Account{
			ID:           key,
			Name:         entry.Name,
			Auth:         domain.AuthMethodPAT,
			Provider:     domain.ProviderType(entry.Provider),
			Token:        entry.Token,
			Username:     entry.Username,
			Organization: entry.Organization,
			IsSelected:   r.pats.IsSelected(key),
			IsPrimary:    key == primary,
		})
	}
	for _, stored := range r.config.OAuthAccounts {
		accounts = append(accounts, domain.Account{
			ID:           stored.ID,
			Name:         stored.Name,
			Auth:         domain.AuthMethodOAuth,
			Provider:     stored.Provider,
			Username:     stored.Username,
			Organization: stored.Organization,
			TenantID:     stored.TenantID,
			IsSelected:   stored.Selected,
			IsPrimary:    stored.ID == primary,
		})
	}
	return accounts
}

// primaryID is the primary account: the PAT one pats.yaml names when it still exists, else the
// OAuth one config.json names.
func (r *LocalRepository) primaryID() string {
	if _, ok := r.pats.Entry(r.pats.Primary); ok {
		return r.pats.Primary
	}
	if r.oauthIndex(r.config.PrimaryOAuthAccount) >= 0 {
		return r.config.PrimaryOAuthAccount
	}
	return ""
}

func (r *LocalRepository) oauthIndex(id string) int {
	if id == "" {
		return -1
	}
	return slices.IndexFunc(r.config.OAuthAccounts, func(stored oauthAccount) bool { return stored.ID == id })
}

func findAccount(accounts []domain.Account, id string) (domain.Account, bool) {
	i := slices.IndexFunc(accounts, func(account domain.Account) bool { return account.ID == id })
	if i < 0 {
		return domain.Account{}, false
	}
	return accounts[i], true
}

// lockAccounts takes both locks in their order, with the config as it is on disk.
func (r *LocalRepository) lockAccounts() func() {
	r.patsMu.Lock()
	r.lock()
	return func() {
		r.mu.Unlock()
		r.patsMu.Unlock()
	}
}

// saveAccounts writes both files; the caller holds both locks.
func (r *LocalRepository) saveAccounts() error {
	if err := r.savePATs(); err != nil {
		return err
	}
	return r.save()
}

// savePATs writes pats.yaml; the caller holds patsMu.
func (r *LocalRepository) savePATs() error {
	logger.Log("FILE_WRITE %s", r.pats.Path())
	if err := r.pats.Save(); err != nil {
		logger.LogError("SAVE_PATS", r.pats.Path(), err)
		return err
	}
	return nil
}

func (r *LocalRepository) ListAccounts() ([]domain.Account, error) {
	unlock := r.lockAccounts()
	defer unlock()

	accounts := r.accounts()
	logger.Log("Listing accounts: found %d", len(accounts))
	return accounts, nil
}

func (r *LocalRepository) GetAccount(id string) (*domain.Account, error) {
	unlock := r.lockAccounts()
	defer unlock()

	account, ok := findAccount(r.accounts(), id)
	if !ok {
		return nil, &AccountNotFoundError{ID: id}
	}
	return &account, nil
}

func (r *LocalRepository) GetSelectedAccounts() ([]domain.Account, error) {
	unlock := r.lockAccounts()
	defer unlock()

	selected := domain.SelectedAccounts(r.accounts())
	logger.Log("Retrieved %d selected accounts (primary: %s)", len(selected), r.primaryID())
	return selected, nil
}

func (r *LocalRepository) SaveAccount(account domain.Account) error {
	if account.ID == "" {
		return ErrAccountIDMissing
	}
	unlock := r.lockAccounts()
	defer unlock()

	logger.Log("Saving %s account: %s (Provider: %s)", account.Auth.DisplayName(), account.Name, account.Provider)
	_, exists := findAccount(r.accounts(), account.ID)
	if account.IsOAuth() {
		r.saveOAuthAccount(account, exists)
	} else {
		r.pats.Upsert(entryFromAccount(account))
		if !exists {
			r.pats.Selected = append(r.pats.Selected, account.ID)
		}
	}
	r.ensurePrimary()
	return r.saveAccounts()
}

// saveOAuthAccount updates the stored account, keeping its selection, or adds it selected.
func (r *LocalRepository) saveOAuthAccount(account domain.Account, exists bool) {
	if i := r.oauthIndex(account.ID); exists && i >= 0 {
		r.config.OAuthAccounts[i] = oauthAccountFrom(account, r.config.OAuthAccounts[i].Selected)
		return
	}
	r.config.OAuthAccounts = append(r.config.OAuthAccounts, oauthAccountFrom(account, true))
}

func (r *LocalRepository) DeleteAccount(id string) error {
	unlock := r.lockAccounts()
	defer unlock()

	account, ok := findAccount(r.accounts(), id)
	if !ok {
		return &AccountNotFoundError{ID: id}
	}
	if account.IsOAuth() {
		r.config.OAuthAccounts = slices.Delete(r.config.OAuthAccounts, r.oauthIndex(id), r.oauthIndex(id)+1)
	} else if err := r.pats.Delete(id); err != nil {
		logger.LogError("DELETE_ACCOUNT", id, err)
		return err
	}
	r.ensurePrimary()
	logger.Log("DELETE_ACCOUNT %s", id)
	return r.saveAccounts()
}

func (r *LocalRepository) ToggleAccountSelection(id string) error {
	unlock := r.lockAccounts()
	defer unlock()

	accounts := r.accounts()
	account, ok := findAccount(accounts, id)
	if !ok {
		return &AccountNotFoundError{ID: id}
	}
	if account.IsSelected && len(domain.SelectedAccounts(accounts)) == 1 {
		return ErrLastSelectedAccount
	}
	r.setSelected(account, !account.IsSelected)
	if account.IsPrimary && account.IsSelected {
		r.setPrimary(domain.Account{})
	}
	r.ensurePrimary()
	logger.Log("TOGGLE_ACCOUNT_SELECTION %s (selected: %v)", id, !account.IsSelected)
	return r.saveAccounts()
}

func (r *LocalRepository) SetPrimaryAccount(id string) error {
	unlock := r.lockAccounts()
	defer unlock()

	account, ok := findAccount(r.accounts(), id)
	if !ok {
		return &AccountNotFoundError{ID: id}
	}
	if !account.IsSelected {
		return ErrPrimaryNotSelected
	}
	r.setPrimary(account)
	logger.Log("SET_PRIMARY_ACCOUNT %s", id)
	return r.saveAccounts()
}

func (r *LocalRepository) setSelected(account domain.Account, selected bool) {
	if account.IsOAuth() {
		r.config.OAuthAccounts[r.oauthIndex(account.ID)].Selected = selected
		return
	}
	if selected {
		r.pats.Selected = append(r.pats.Selected, account.ID)
		return
	}
	r.pats.Selected = slices.DeleteFunc(r.pats.Selected, func(key string) bool { return key == account.ID })
}

// setPrimary records the account as the one primary, in its own file, and clears the other
// file's; the zero account clears both.
func (r *LocalRepository) setPrimary(account domain.Account) {
	r.pats.Primary, r.config.PrimaryOAuthAccount = "", ""
	switch {
	case account.ID == "":
	case account.IsOAuth():
		r.config.PrimaryOAuthAccount = account.ID
	default:
		r.pats.Primary = account.ID
	}
}

// ensurePrimary makes the first selected account primary when no selected account is.
func (r *LocalRepository) ensurePrimary() {
	selected := domain.SelectedAccounts(r.accounts())
	if slices.ContainsFunc(selected, func(account domain.Account) bool { return account.IsPrimary }) {
		return
	}
	if len(selected) == 0 {
		r.setPrimary(domain.Account{})
		return
	}
	r.setPrimary(selected[0])
}

// selectActivePAT carries an earlier version's single active PAT over to the selection, for a
// pats.yaml that has an active PAT but nothing selected; without it that PAT would stop working.
func (r *LocalRepository) selectActivePAT() error {
	unlock := r.lockAccounts()
	defer unlock()

	if len(domain.SelectedAccounts(r.accounts())) > 0 {
		return nil
	}
	if _, ok := r.pats.Entry(r.pats.Active); !ok {
		return nil
	}
	logger.Log("Selecting the active PAT %s, as nothing is selected", r.pats.Active)
	r.pats.Selected = []string{r.pats.Active}
	r.ensurePrimary()
	return r.savePATs()
}

// reloadPATs reads pats.yaml again, for Reload after the user edited the files.
func (r *LocalRepository) reloadPATs() error {
	r.patsMu.Lock()
	defer r.patsMu.Unlock()

	fresh, err := loadPATs(r.pats.Path())
	if err != nil {
		return fmt.Errorf("reloading PATs: %w", err)
	}
	r.pats = fresh
	return nil
}
