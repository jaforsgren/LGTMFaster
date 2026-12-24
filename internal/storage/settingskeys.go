package storage

import (
	"encoding/json"
	"fmt"
)

const settingsKey = "settings"

// legacySettingsKeys maps the settings keys config.json used before they were snake_case (the Go
// field names, with auto-refresh still named after the pipelines, and the OAuth settings as the
// OAuth branch wrote them), or before the colour presets took the name every app uses, to today's
// keys.
var legacySettingsKeys = map[string]string{
	"HideOldOtherPRs":            "hide_old_other_prs",
	"HideOldOtherPRsDays":        "hide_old_other_prs_days",
	"PipelineSortMode":           "pipeline_sort_mode",
	"PRSortMode":                 "pr_sort_mode",
	"PipelineAutoRefreshSeconds": "auto_refresh_seconds",
	"PipelineAutoRefreshEnabled": "auto_refresh_enabled",
	"RecentBranchMinutes":        "recent_branch_minutes",
	"NewsWindowHours":            "news_window_hours",
	"TopBarHidden":               "top_bar_hidden",
	"DiffExclusions":             "diff_exclusions",
	"PRColors":                   "colors",
	"pr_colors":                  "colors",
	"GitHubClientID":             "github_client_id",
	"AzureClientID":              "azure_client_id",
	"AzureTenant":                "azure_tenant",
}

// migrateSettingsKeys renames legacy settings keys in a config file's JSON and reports whether
// any were renamed. A key already present under its new name wins over the legacy one.
func migrateSettingsKeys(data []byte) ([]byte, bool, error) {
	var config map[string]json.RawMessage
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, false, fmt.Errorf("parse config: %w", err)
	}
	raw, ok := config[settingsKey]
	if !ok {
		return data, false, nil
	}
	var settings map[string]json.RawMessage
	if err := json.Unmarshal(raw, &settings); err != nil {
		return nil, false, fmt.Errorf("parse settings: %w", err)
	}

	migrated := false
	for legacy, current := range legacySettingsKeys {
		value, found := settings[legacy]
		if !found {
			continue
		}
		if _, exists := settings[current]; !exists {
			settings[current] = value
		}
		delete(settings, legacy)
		migrated = true
	}
	if !migrated {
		return data, false, nil
	}

	settingsData, err := json.Marshal(settings)
	if err != nil {
		return nil, false, fmt.Errorf("write migrated settings: %w", err)
	}
	config[settingsKey] = settingsData
	out, err := json.Marshal(config)
	if err != nil {
		return nil, false, fmt.Errorf("write migrated config: %w", err)
	}
	return out, true, nil
}
