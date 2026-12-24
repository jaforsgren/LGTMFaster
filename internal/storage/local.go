package storage

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/fsutil"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
)

const (
	configDir  = ".lgtmfaster"
	configFile = "config.json"
	// ConfigDirEnv overrides where the config directory is (default ~/.lgtmfaster).
	ConfigDirEnv = "LGTMFASTER_CONFIG_DIR"
)

type LocalRepository struct {
	configPath string
	config     *Config
	// diskStamp is the config file as this process last read or wrote it; a different file on
	// disk was written by someone else (lgtmfaster link, a hand edit) and is read again first.
	diskStamp fileStamp
	// settingsKeysMigrated is set when the file last read had legacy settings keys.
	settingsKeysMigrated bool
	// legacySession is the session and top bar state the file last read still kept, which
	// belong in session.json now.
	legacySession *legacySessionState
	mu            sync.RWMutex
}

type fileStamp struct {
	modTime time.Time
	size    int64
}

func NewLocalRepository() (*LocalRepository, error) {
	dir, err := ConfigDir()
	if err != nil {
		return nil, err
	}
	configPath := filepath.Join(dir, configFile)

	repo := &LocalRepository{
		configPath: configPath,
		config:     &Config{PATs: []domain.PAT{}},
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

// ConfigDir is $LGTMFASTER_CONFIG_DIR, else ~/.lgtmfaster.
func ConfigDir() (string, error) {
	if dir := os.Getenv(ConfigDirEnv); dir != "" {
		return dir, nil
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(homeDir, configDir), nil
}

func (r *LocalRepository) ensureConfigDir() error {
	dir := filepath.Dir(r.configPath)
	return os.MkdirAll(dir, 0700)
}

func (r *LocalRepository) load() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	fresh, stamp, err := r.readConfig()
	if err != nil {
		return err
	}
	*r.config = *fresh
	r.diskStamp = stamp

	needsSave := r.settingsKeysMigrated
	if needsSave {
		logger.Log("Migrating legacy settings keys in %s", r.configPath)
	}

	if r.legacySession != nil {
		if err := r.migrateLegacySession(*r.legacySession); err != nil {
			logger.LogError("MIGRATE_SESSION", r.sessionPath(), err)
			return err
		}
		r.legacySession = nil
		needsSave = true
	}

	if len(r.config.SelectedPATs) == 0 && r.config.ActivePAT != "" {
		logger.Log("Migrating old config format: ActivePAT=%s -> SelectedPATs", r.config.ActivePAT)
		r.config.SelectedPATs = []string{r.config.ActivePAT}
		r.config.PrimaryPAT = r.config.ActivePAT
		needsSave = true
	}

	if defaulted := r.config.Settings.WithDefaults(); !reflect.DeepEqual(defaulted, r.config.Settings) {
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

// readConfig reads and parses the config file into a new Config, with its stamp. Legacy settings
// keys are read under their new names; load saves them so.
func (r *LocalRepository) readConfig() (*Config, fileStamp, error) {
	logger.Log("FILE_OPEN %s", r.configPath)
	stamp, err := r.statConfig()
	if err != nil {
		logger.LogError("LOAD", r.configPath, err)
		return nil, fileStamp{}, err
	}
	data, err := os.ReadFile(r.configPath)
	if err != nil {
		logger.LogError("LOAD", r.configPath, err)
		return nil, fileStamp{}, err
	}
	data, migrated, err := migrateSettingsKeys(data)
	if err != nil {
		logger.LogError("UNMARSHAL", r.configPath, err)
		return nil, fileStamp{}, err
	}
	r.settingsKeysMigrated = migrated
	legacy, err := readLegacySession(data)
	if err != nil {
		logger.LogError("UNMARSHAL", r.configPath, err)
		return nil, fileStamp{}, err
	}
	r.legacySession = legacy
	fresh := &Config{PATs: []domain.PAT{}}
	if err := json.Unmarshal(data, fresh); err != nil {
		logger.LogError("UNMARSHAL", r.configPath, err)
		return nil, fileStamp{}, err
	}
	return fresh, stamp, nil
}

func (r *LocalRepository) statConfig() (fileStamp, error) {
	info, err := os.Stat(r.configPath)
	if err != nil {
		return fileStamp{}, err
	}
	return fileStamp{modTime: info.ModTime(), size: info.Size()}, nil
}

// changedOnDisk reports whether another process wrote the config since this one last read or
// wrote it. The caller holds the lock.
func (r *LocalRepository) changedOnDisk() bool {
	stamp, err := r.statConfig()
	return err == nil && stamp != r.diskStamp
}

// reloadIfChanged reads the config again when another process changed it. The caller holds the
// write lock. The config is overwritten in place, since some methods hold pointers into it. A file
// that cannot be read keeps the config in memory, which the next save writes back.
func (r *LocalRepository) reloadIfChanged() {
	if !r.changedOnDisk() {
		return
	}
	fresh, stamp, err := r.readConfig()
	if err != nil {
		return
	}
	fresh.Settings = fresh.Settings.WithDefaults()
	*r.config = *fresh
	r.diskStamp = stamp
	logger.Log("Config changed on disk, reloaded from %s", r.configPath)
}

// lock takes the write lock on the config as it is on disk, so a write never overwrites what
// another process saved meanwhile.
func (r *LocalRepository) lock() {
	r.mu.Lock()
	r.reloadIfChanged()
}

// rLock takes the read lock on the config as it is on disk.
func (r *LocalRepository) rLock() {
	r.mu.RLock()
	if !r.changedOnDisk() {
		return
	}
	r.mu.RUnlock()
	r.lock()
	r.mu.Unlock()
	r.mu.RLock()
}

func (r *LocalRepository) save() error {
	data, err := json.MarshalIndent(r.config, "", "  ")
	if err != nil {
		logger.LogError("MARSHAL", r.configPath, err)
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	logger.Log("FILE_WRITE %s", r.configPath)
	if err := fsutil.WriteFilePrivate(r.configPath, data); err != nil {
		logger.LogError("SAVE", r.configPath, err)
		return err
	}
	if stamp, err := r.statConfig(); err == nil {
		r.diskStamp = stamp
	}

	logger.Log("Config saved successfully to %s", r.configPath)
	return nil
}

func (r *LocalRepository) ListPATs() ([]domain.PAT, error) {
	r.rLock()
	defer r.mu.RUnlock()

	logger.Log("Listing PATs: found %d", len(r.config.PATs))
	pats := make([]domain.PAT, len(r.config.PATs))
	for i, pat := range r.config.PATs {
		pats[i] = pat
		pats[i].IsSelected = false
		pats[i].IsPrimary = false
		for _, selectedID := range r.config.SelectedPATs {
			if pat.ID == selectedID {
				pats[i].IsSelected = true
				if selectedID == r.config.PrimaryPAT {
					pats[i].IsPrimary = true
				}
				break
			}
		}
	}
	return pats, nil
}

func (r *LocalRepository) GetPAT(id string) (*domain.PAT, error) {
	r.rLock()
	defer r.mu.RUnlock()

	for _, pat := range r.config.PATs {
		if pat.ID == id {
			return &pat, nil
		}
	}

	return nil, fmt.Errorf("PAT not found: %s", id)
}

func (r *LocalRepository) SavePAT(pat domain.PAT) error {
	r.lock()
	defer r.mu.Unlock()

	found := false
	for i, p := range r.config.PATs {
		if p.ID == pat.ID {
			r.config.PATs[i] = pat
			found = true
			logger.Log("Updating existing PAT: %s (Provider: %s)", pat.Name, pat.Provider)
			break
		}
	}

	if !found {
		r.config.PATs = append(r.config.PATs, pat)
		logger.Log("Adding new PAT: %s (Provider: %s)", pat.Name, pat.Provider)
	}

	return r.save()
}

func (r *LocalRepository) DeletePAT(id string) error {
	r.lock()
	defer r.mu.Unlock()

	for i, pat := range r.config.PATs {
		if pat.ID == id {
			logger.Log("Deleting PAT: %s (Provider: %s)", pat.Name, pat.Provider)
			r.config.PATs = append(r.config.PATs[:i], r.config.PATs[i+1:]...)

			if r.config.ActivePAT == id {
				r.config.ActivePAT = ""
				logger.Log("Cleared active PAT")
			}

			for i, selectedID := range r.config.SelectedPATs {
				if selectedID == id {
					r.config.SelectedPATs = append(r.config.SelectedPATs[:i], r.config.SelectedPATs[i+1:]...)
					logger.Log("Removed PAT from selected list")

					if r.config.PrimaryPAT == id {
						if len(r.config.SelectedPATs) > 0 {
							r.config.PrimaryPAT = r.config.SelectedPATs[0]
							logger.Log("Changed primary PAT to: %s", r.config.PrimaryPAT)
						} else {
							r.config.PrimaryPAT = ""
							logger.Log("Cleared primary PAT")
						}
					}
					break
				}
			}

			return r.save()
		}
	}

	logger.LogError("DELETE_PAT", id, fmt.Errorf("PAT not found"))
	return fmt.Errorf("PAT not found: %s", id)
}

func (r *LocalRepository) SetActivePAT(id string) error {
	r.lock()
	defer r.mu.Unlock()

	for _, pat := range r.config.PATs {
		if pat.ID == id {
			logger.Log("Setting active PAT: %s (Provider: %s)", pat.Name, pat.Provider)
			for i := range r.config.PATs {
				r.config.PATs[i].IsActive = r.config.PATs[i].ID == id
			}
			r.config.ActivePAT = id
			return r.save()
		}
	}

	logger.LogError("SET_ACTIVE_PAT", id, fmt.Errorf("PAT not found"))
	return fmt.Errorf("PAT not found: %s", id)
}

func (r *LocalRepository) GetActivePAT() (*domain.PAT, error) {
	r.rLock()
	defer r.mu.RUnlock()

	if r.config.ActivePAT == "" {
		logger.LogError("GET_ACTIVE_PAT", "", fmt.Errorf("no active PAT set"))
		return nil, fmt.Errorf("no active PAT set")
	}

	for _, pat := range r.config.PATs {
		if pat.ID == r.config.ActivePAT {
			logger.Log("Retrieved active PAT: %s (Provider: %s)", pat.Name, pat.Provider)
			return &pat, nil
		}
	}

	logger.LogError("GET_ACTIVE_PAT", r.config.ActivePAT, fmt.Errorf("active PAT not found"))
	return nil, fmt.Errorf("active PAT not found: %s", r.config.ActivePAT)
}

func (r *LocalRepository) GetSelectedPATs() ([]domain.PAT, error) {
	r.rLock()
	defer r.mu.RUnlock()

	if len(r.config.SelectedPATs) == 0 {
		logger.Log("No PATs selected")
		return []domain.PAT{}, nil
	}

	selected := make([]domain.PAT, 0, len(r.config.SelectedPATs))
	for _, id := range r.config.SelectedPATs {
		for _, pat := range r.config.PATs {
			if pat.ID == id {
				patCopy := pat
				patCopy.IsSelected = true
				patCopy.IsPrimary = (id == r.config.PrimaryPAT)
				selected = append(selected, patCopy)
				break
			}
		}
	}

	logger.Log("Retrieved %d selected PATs (primary: %s)", len(selected), r.config.PrimaryPAT)
	return selected, nil
}

func (r *LocalRepository) SetSelectedPATs(ids []string, primaryID string) error {
	r.lock()
	defer r.mu.Unlock()

	if len(ids) == 0 {
		return fmt.Errorf("must select at least one PAT")
	}

	for _, id := range ids {
		found := false
		for _, pat := range r.config.PATs {
			if pat.ID == id {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("PAT not found: %s", id)
		}
	}

	primaryFound := false
	for _, id := range ids {
		if id == primaryID {
			primaryFound = true
			break
		}
	}
	if !primaryFound {
		return fmt.Errorf("primary PAT must be in selected set")
	}

	r.config.SelectedPATs = ids
	r.config.PrimaryPAT = primaryID

	for i := range r.config.PATs {
		r.config.PATs[i].IsSelected = false
		r.config.PATs[i].IsPrimary = false
		for _, id := range ids {
			if r.config.PATs[i].ID == id {
				r.config.PATs[i].IsSelected = true
				if id == primaryID {
					r.config.PATs[i].IsPrimary = true
				}
				break
			}
		}
	}

	logger.Log("Set %d selected PATs (primary: %s)", len(ids), primaryID)
	return r.save()
}

func (r *LocalRepository) GetPrimaryPAT() (*domain.PAT, error) {
	r.rLock()
	defer r.mu.RUnlock()

	if r.config.PrimaryPAT == "" {
		logger.LogError("GET_PRIMARY_PAT", "", fmt.Errorf("no primary PAT set"))
		return nil, fmt.Errorf("no primary PAT set")
	}

	for _, pat := range r.config.PATs {
		if pat.ID == r.config.PrimaryPAT {
			patCopy := pat
			patCopy.IsPrimary = true
			logger.Log("Retrieved primary PAT: %s (Provider: %s)", pat.Name, pat.Provider)
			return &patCopy, nil
		}
	}

	logger.LogError("GET_PRIMARY_PAT", r.config.PrimaryPAT, fmt.Errorf("primary PAT not found"))
	return nil, fmt.Errorf("primary PAT not found: %s", r.config.PrimaryPAT)
}

func (r *LocalRepository) TogglePATSelection(id string) error {
	r.lock()
	defer r.mu.Unlock()

	found := false
	for _, pat := range r.config.PATs {
		if pat.ID == id {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("PAT not found: %s", id)
	}

	isSelected := false
	selectedIndex := -1
	for i, selectedID := range r.config.SelectedPATs {
		if selectedID == id {
			isSelected = true
			selectedIndex = i
			break
		}
	}

	if isSelected {
		if len(r.config.SelectedPATs) == 1 {
			return fmt.Errorf("cannot deselect the last PAT")
		}

		r.config.SelectedPATs = append(r.config.SelectedPATs[:selectedIndex], r.config.SelectedPATs[selectedIndex+1:]...)

		if r.config.PrimaryPAT == id {
			r.config.PrimaryPAT = r.config.SelectedPATs[0]
			logger.Log("Deselected PAT and changed primary to: %s", r.config.PrimaryPAT)
		} else {
			logger.Log("Deselected PAT: %s", id)
		}
	} else {
		r.config.SelectedPATs = append(r.config.SelectedPATs, id)
		if len(r.config.SelectedPATs) == 1 {
			r.config.PrimaryPAT = id
			logger.Log("Selected first PAT and set as primary: %s", id)
		} else {
			logger.Log("Selected PAT: %s", id)
		}
	}

	for i := range r.config.PATs {
		r.config.PATs[i].IsSelected = false
		r.config.PATs[i].IsPrimary = false
		for _, selectedID := range r.config.SelectedPATs {
			if r.config.PATs[i].ID == selectedID {
				r.config.PATs[i].IsSelected = true
				if selectedID == r.config.PrimaryPAT {
					r.config.PATs[i].IsPrimary = true
				}
				break
			}
		}
	}

	return r.save()
}

func (r *LocalRepository) SetPrimaryPAT(id string) error {
	r.lock()
	defer r.mu.Unlock()

	isSelected := false
	for _, selectedID := range r.config.SelectedPATs {
		if selectedID == id {
			isSelected = true
			break
		}
	}
	if !isSelected {
		return fmt.Errorf("cannot set non-selected PAT as primary: %s", id)
	}

	r.config.PrimaryPAT = id

	for i := range r.config.PATs {
		r.config.PATs[i].IsPrimary = (r.config.PATs[i].ID == id)
	}

	logger.Log("Set primary PAT: %s", id)
	return r.save()
}

func (r *LocalRepository) ListRepositoryLinks() ([]domain.RepositoryLink, error) {
	r.rLock()
	defer r.mu.RUnlock()

	logger.Log("Listing repository links: found %d", len(r.config.RepositoryLinks))
	links := make([]domain.RepositoryLink, len(r.config.RepositoryLinks))
	copy(links, r.config.RepositoryLinks)
	return links, nil
}

func (r *LocalRepository) GetRepositoryLink(id string) (*domain.RepositoryLink, error) {
	r.rLock()
	defer r.mu.RUnlock()

	for _, link := range r.config.RepositoryLinks {
		if link.ID == id {
			return &link, nil
		}
	}

	return nil, fmt.Errorf("repository link not found: %s", id)
}

func (r *LocalRepository) SaveRepositoryLink(link domain.RepositoryLink) error {
	r.lock()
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
			// Case-insensitive: a link made from a clone's remote may differ in case from the
			// repository name the provider reports.
			if strings.EqualFold(l.RepoFullName, link.RepoFullName) {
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
	r.lock()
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
	return r.listFavorites(&r.config.PipelineFavorites), nil
}

func (r *LocalRepository) TogglePipelineFavorite(key string) (bool, error) {
	return r.toggleFavorite(&r.config.PipelineFavorites, "pipeline", key)
}

func (r *LocalRepository) ListPRFavorites() ([]string, error) {
	return r.listFavorites(&r.config.PRFavorites), nil
}

func (r *LocalRepository) TogglePRFavorite(key string) (bool, error) {
	return r.toggleFavorite(&r.config.PRFavorites, "pull request", key)
}

func (r *LocalRepository) ListPRColors() (map[string]string, error) {
	r.rLock()
	defer r.mu.RUnlock()

	return maps.Clone(r.config.PRColors), nil
}

func (r *LocalRepository) SetPRColor(key string, name string) error {
	r.lock()
	defer r.mu.Unlock()

	if name == domain.NoPRColor {
		delete(r.config.PRColors, key)
		logger.Log("Removed pull request color: %s", key)
		return r.save()
	}
	if r.config.PRColors == nil {
		r.config.PRColors = make(map[string]string)
	}
	r.config.PRColors[key] = name
	logger.Log("Set pull request color: %s = %s", key, name)
	return r.save()
}

// listFavorites takes a pointer so the config field is read under the lock, after a reload.
func (r *LocalRepository) listFavorites(favorites *[]string) []string {
	r.rLock()
	defer r.mu.RUnlock()

	return slices.Clone(*favorites)
}

func (r *LocalRepository) toggleFavorite(favorites *[]string, kind, key string) (bool, error) {
	r.lock()
	defer r.mu.Unlock()

	if i := slices.Index(*favorites, key); i >= 0 {
		*favorites = slices.Delete(*favorites, i, i+1)
		logger.Log("Removed %s favorite: %s", kind, key)
		return false, r.save()
	}

	*favorites = append(*favorites, key)
	logger.Log("Added %s favorite: %s", kind, key)
	return true, r.save()
}

func (r *LocalRepository) ListPipelineLastViewed() (map[string]time.Time, error) {
	return r.listViewTimes(&r.config.PipelineLastViewed), nil
}

func (r *LocalRepository) MarkPipelineViewed(key string, viewedAt time.Time) error {
	return r.markViewed(&r.config.PipelineLastViewed, key, viewedAt)
}

func (r *LocalRepository) ListPipelineRunLastViewed() (map[string]time.Time, error) {
	return r.listViewTimes(&r.config.RunLastViewed), nil
}

func (r *LocalRepository) MarkPipelineRunViewed(key string, viewedAt time.Time) error {
	return r.markViewed(&r.config.RunLastViewed, key, viewedAt)
}

func (r *LocalRepository) ListPRLastViewed() (map[string]time.Time, error) {
	return r.listViewTimes(&r.config.PRLastViewed), nil
}

func (r *LocalRepository) MarkPRViewed(key string, viewedAt time.Time) error {
	return r.markViewed(&r.config.PRLastViewed, key, viewedAt)
}

// listViewTimes copies a map of view times, so callers can keep it while the config changes.
func (r *LocalRepository) listViewTimes(viewTimes *map[string]time.Time) map[string]time.Time {
	r.rLock()
	defer r.mu.RUnlock()

	copied := make(map[string]time.Time, len(*viewTimes))
	for key, viewedAt := range *viewTimes {
		copied[key] = viewedAt
	}
	return copied
}

func (r *LocalRepository) markViewed(viewTimes *map[string]time.Time, key string, viewedAt time.Time) error {
	r.lock()
	defer r.mu.Unlock()

	if *viewTimes == nil {
		*viewTimes = make(map[string]time.Time)
	}
	(*viewTimes)[key] = viewedAt
	return r.save()
}

func (r *LocalRepository) GetSettings() (domain.Settings, error) {
	r.rLock()
	defer r.mu.RUnlock()

	return r.config.Settings.WithDefaults(), nil
}

func (r *LocalRepository) SaveSettings(settings domain.Settings) error {
	r.lock()
	defer r.mu.Unlock()

	r.config.Settings = settings.WithDefaults()
	logger.Log("Saved settings: %+v", r.config.Settings)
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
