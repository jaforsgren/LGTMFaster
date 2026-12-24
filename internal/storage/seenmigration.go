package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jaforsgren/LGTMFaster/internal/fsutil"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/seen"
)

const configFilePerms = 0o600

// The kinds of item seen.json records a view time for.
const (
	seenKindPipeline = "pipeline"
	seenKindRun      = "pipeline-run"
	seenKindPR       = "pr"
)

// legacySeenKeys are the config.json keys that held view times before seen.json, with the kind
// their items moved to.
var legacySeenKeys = map[string]string{
	"pipeline_last_viewed":     seenKindPipeline,
	"pipeline_run_last_viewed": seenKindRun,
	"pr_last_viewed":           seenKindPR,
}

// loadSeen loads seen.json, first moving the view times config.json kept into it.
func loadSeen(seenPath, configPath string) (*seen.Store, error) {
	store, err := seen.Load(seenPath)
	if err != nil {
		return nil, err
	}
	if err := migrateLegacySeen(store, seenPath, configPath); err != nil {
		return nil, err
	}
	return store, nil
}

// migrateLegacySeen moves config.json's view times into store, once. seen.json is saved before
// config.json loses them, so a crash in between at worst repeats the move; a time seen.json
// already has wins over the legacy one.
func migrateLegacySeen(store *seen.Store, seenPath, configPath string) error {
	data, err := os.ReadFile(configPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reading %s: %w", configPath, err)
	}
	var config map[string]json.RawMessage
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}

	migrated := false
	for legacyKey, kind := range legacySeenKeys {
		raw, found := config[legacyKey]
		if !found {
			continue
		}
		var viewTimes map[string]time.Time
		if err := json.Unmarshal(raw, &viewTimes); err != nil {
			return fmt.Errorf("parse %s: %w", legacyKey, err)
		}
		for item, viewedAt := range viewTimes {
			key := seen.Key(kind, item)
			if _, known := store.Get(key); !known {
				store.Set(key, seen.Mark{At: viewedAt})
			}
		}
		delete(config, legacyKey)
		migrated = true
	}
	if !migrated {
		return nil
	}

	logger.Log("Moving view times from %s to %s", configPath, seenPath)
	if err := store.Save(); err != nil {
		logger.LogError("SAVE_SEEN", seenPath, err)
		return err
	}
	out, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("write config without view times: %w", err)
	}
	if err := fsutil.WriteFileAtomic(configPath, out, configFilePerms); err != nil {
		logger.LogError("SAVE", configPath, err)
		return err
	}
	return nil
}
