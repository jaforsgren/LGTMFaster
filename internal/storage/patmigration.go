package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/fsutil"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
)

// legacyPATConfig is how config.json held the PATs before they moved to pats.yaml.
type legacyPATConfig struct {
	PATs         []domain.PAT `json:"pats"`
	ActivePAT    string       `json:"active_pat"`
	SelectedPATs []string     `json:"selected_pats"`
	PrimaryPAT   string       `json:"primary_pat"`
}

var legacyPATKeys = []string{"pats", "active_pat", "selected_pats", "primary_pat"}

const configFilePerms = 0o600

// MissingMigratedPATError is a PAT that was not in pats.yaml when it was read back after the
// migration wrote it; config.json then keeps its PATs.
type MissingMigratedPATError struct {
	ID   string
	Path string
}

func (e *MissingMigratedPATError) Error() string {
	return fmt.Sprintf("PAT %q missing from %s after migrating it", e.ID, e.Path)
}

// migrateLegacyPATs moves the PATs and the active/selected/primary choice out of config.json into
// store's pats.yaml. pats.yaml is written and read back before the keys leave config.json, so a
// crash in between leaves the tokens in both files and the next start finishes the move. Entries
// pats.yaml already has are kept as they are there.
func migrateLegacyPATs(configPath string, store *pat.Store) error {
	data, err := os.ReadFile(configPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reading %s for the PAT migration: %w", configPath, err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("decoding %s for the PAT migration: %w", configPath, err)
	}
	if !slices.ContainsFunc(legacyPATKeys, func(key string) bool { _, ok := raw[key]; return ok }) {
		return nil
	}
	var legacy legacyPATConfig
	if err := json.Unmarshal(data, &legacy); err != nil {
		return fmt.Errorf("decoding the PATs in %s: %w", configPath, err)
	}

	logger.Log("Migrating %d PAT(s) from %s to %s", len(legacy.PATs), configPath, store.Path())
	mergeLegacyPATs(store, legacy)
	if err := store.Save(); err != nil {
		return fmt.Errorf("writing migrated PATs: %w", err)
	}
	if err := verifyMigratedPATs(store.Path(), legacy.PATs); err != nil {
		return err
	}

	for _, key := range legacyPATKeys {
		delete(raw, key)
	}
	cleaned, err := json.MarshalIndent(raw, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding %s without PATs: %w", configPath, err)
	}
	if err := fsutil.WriteFileAtomic(configPath, cleaned, configFilePerms); err != nil {
		return fmt.Errorf("removing PATs from %s: %w", configPath, err)
	}
	logger.Log("PAT migration completed: tokens now live in %s", store.Path())
	return nil
}

// mergeLegacyPATs adds the legacy PATs pats.yaml lacks and takes over the legacy choice where
// pats.yaml has none. Configs from before multi-select only name an active PAT, which becomes the
// selected and primary one.
func mergeLegacyPATs(store *pat.Store, legacy legacyPATConfig) {
	for _, p := range legacy.PATs {
		if _, exists := store.Entry(p.ID); !exists {
			store.Upsert(entryFromPAT(p))
		}
	}
	if store.Active == "" {
		store.Active = legacy.ActivePAT
	}
	selected, primary := legacy.SelectedPATs, legacy.PrimaryPAT
	if len(selected) == 0 && legacy.ActivePAT != "" {
		selected, primary = []string{legacy.ActivePAT}, legacy.ActivePAT
	}
	if len(store.Selected) == 0 {
		store.Selected = slices.DeleteFunc(slices.Clone(selected), func(key string) bool {
			_, exists := store.Entry(key)
			return !exists
		})
	}
	if store.Primary == "" && store.IsSelected(primary) {
		store.Primary = primary
	}
}

func verifyMigratedPATs(path string, legacy []domain.PAT) error {
	written, err := loadPATs(path)
	if err != nil {
		return fmt.Errorf("reading back migrated PATs: %w", err)
	}
	for _, p := range legacy {
		if _, ok := written.Entry(p.ID); !ok {
			return &MissingMigratedPATError{ID: p.ID, Path: path}
		}
	}
	return nil
}
