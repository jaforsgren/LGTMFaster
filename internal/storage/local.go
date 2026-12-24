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
	"github.com/jaforsgren/LGTMFaster/internal/pat"
	"github.com/jaforsgren/LGTMFaster/internal/seen"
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
	// seen holds when pipelines, runs and pull requests were last opened, in seen.json.
	seen   *seen.Store
	pats   *pat.Store
	patsMu sync.Mutex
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
		config:     &Config{},
	}

	if err := repo.ensureConfigDir(); err != nil {
		return nil, err
	}

	seenStore, err := loadSeen(filepath.Join(dir, seen.FileName), configPath)
	if err != nil {
		return nil, err
	}
	repo.seen = seenStore

	pats, err := loadPATs(filepath.Join(dir, pat.FileName))
	if err != nil {
		return nil, err
	}
	if err := migrateLegacyPATs(configPath, pats); err != nil {
		logger.LogError("MIGRATE_PATS", configPath, err)
		return nil, err
	}
	repo.pats = pats

	if err := repo.load(); err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		repo.config.Settings = repo.config.Settings.WithDefaults()
	}
	if err := repo.selectActivePAT(); err != nil {
		logger.LogError("SELECT_ACTIVE_PAT", repo.pats.Path(), err)
		return nil, err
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
	fresh := &Config{}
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
	return r.seen.Times(seenKindPipeline), nil
}

func (r *LocalRepository) MarkPipelineViewed(key string, viewedAt time.Time) error {
	return r.markViewed(seenKindPipeline, key, viewedAt)
}

func (r *LocalRepository) ListPipelineRunLastViewed() (map[string]time.Time, error) {
	return r.seen.Times(seenKindRun), nil
}

func (r *LocalRepository) MarkPipelineRunViewed(key string, viewedAt time.Time) error {
	return r.markViewed(seenKindRun, key, viewedAt)
}

func (r *LocalRepository) ListPRLastViewed() (map[string]time.Time, error) {
	return r.seen.Times(seenKindPR), nil
}

func (r *LocalRepository) MarkPRViewed(key string, viewedAt time.Time) error {
	return r.markViewed(seenKindPR, key, viewedAt)
}

func (r *LocalRepository) markViewed(kind, key string, viewedAt time.Time) error {
	if !r.seen.Set(seen.Key(kind, key), seen.Mark{At: viewedAt}) {
		return nil
	}
	if err := r.seen.Save(); err != nil {
		logger.LogError("SAVE_SEEN", key, err)
		return err
	}
	return nil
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
	return r.reloadPATs()
}
