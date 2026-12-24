package storage

import (
	"fmt"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/fsutil"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
)

// The PAT methods of LocalRepository keep the tokens in pats.yaml beside config.json, through the
// shared pat store. They take patsMu, not mu, so a PAT change never waits on a config reload.

func loadPATs(path string) (*pat.Store, error) {
	return pat.Load(path, fsutil.WriteFileAtomic)
}

func entryFromPAT(p domain.PAT) pat.Entry {
	return pat.Entry{
		ID:           p.ID,
		Name:         p.Name,
		Token:        p.Token,
		Provider:     string(p.Provider),
		Organization: p.Organization,
		Username:     p.Username,
	}
}

func (r *LocalRepository) patFromEntry(entry pat.Entry) domain.PAT {
	key := entry.Key()
	return domain.PAT{
		ID:           entry.ID,
		Name:         entry.Name,
		Token:        entry.Token,
		Provider:     domain.ProviderType(entry.Provider),
		Username:     entry.Username,
		Organization: entry.Organization,
		IsActive:     r.pats.Active == key,
		IsSelected:   r.pats.IsSelected(key),
		IsPrimary:    r.pats.IsPrimary(key),
	}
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

func (r *LocalRepository) ListPATs() ([]domain.PAT, error) {
	r.patsMu.Lock()
	defer r.patsMu.Unlock()

	pats := make([]domain.PAT, len(r.pats.PATs))
	for i, entry := range r.pats.PATs {
		pats[i] = r.patFromEntry(entry)
	}
	logger.Log("Listing PATs: found %d", len(pats))
	return pats, nil
}

func (r *LocalRepository) GetPAT(id string) (*domain.PAT, error) {
	r.patsMu.Lock()
	defer r.patsMu.Unlock()

	entry, ok := r.pats.Entry(id)
	if !ok {
		return nil, &pat.NotFoundError{Key: id}
	}
	found := r.patFromEntry(entry)
	return &found, nil
}

func (r *LocalRepository) SavePAT(p domain.PAT) error {
	r.patsMu.Lock()
	defer r.patsMu.Unlock()

	logger.Log("Saving PAT: %s (Provider: %s)", p.Name, p.Provider)
	r.pats.Upsert(entryFromPAT(p))
	return r.savePATs()
}

func (r *LocalRepository) DeletePAT(id string) error {
	return r.changePATs("DELETE_PAT", id, r.pats.Delete)
}

func (r *LocalRepository) SetActivePAT(id string) error {
	return r.changePATs("SET_ACTIVE_PAT", id, r.pats.SetActive)
}

func (r *LocalRepository) TogglePATSelection(id string) error {
	return r.changePATs("TOGGLE_PAT_SELECTION", id, r.pats.ToggleSelected)
}

func (r *LocalRepository) SetPrimaryPAT(id string) error {
	return r.changePATs("SET_PRIMARY_PAT", id, r.pats.SetPrimary)
}

func (r *LocalRepository) SetSelectedPATs(ids []string, primaryID string) error {
	return r.changePATs("SET_SELECTED_PATS", primaryID, func(string) error {
		return r.pats.SetSelected(ids, primaryID)
	})
}

// changePATs applies change to the store and saves it, logging a failure under op.
func (r *LocalRepository) changePATs(op, id string, change func(id string) error) error {
	r.patsMu.Lock()
	defer r.patsMu.Unlock()

	if err := change(id); err != nil {
		logger.LogError(op, id, err)
		return err
	}
	logger.Log("%s %s (selected: %v, primary: %s)", op, id, r.pats.Selected, r.pats.Primary)
	return r.savePATs()
}

func (r *LocalRepository) GetActivePAT() (*domain.PAT, error) {
	return r.choosePAT(r.pats.ActiveEntry)
}

func (r *LocalRepository) GetPrimaryPAT() (*domain.PAT, error) {
	return r.choosePAT(r.pats.PrimaryEntry)
}

func (r *LocalRepository) choosePAT(chosen func() (pat.Entry, error)) (*domain.PAT, error) {
	r.patsMu.Lock()
	defer r.patsMu.Unlock()

	entry, err := chosen()
	if err != nil {
		return nil, err
	}
	found := r.patFromEntry(entry)
	return &found, nil
}

func (r *LocalRepository) GetSelectedPATs() ([]domain.PAT, error) {
	r.patsMu.Lock()
	defer r.patsMu.Unlock()

	entries := r.pats.SelectedEntries()
	selected := make([]domain.PAT, len(entries))
	for i, entry := range entries {
		selected[i] = r.patFromEntry(entry)
	}
	logger.Log("Retrieved %d selected PATs (primary: %s)", len(selected), r.pats.Primary)
	return selected, nil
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
