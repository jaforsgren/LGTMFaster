# Configuration

Everything is stored in `~/.lgtmfaster/config.json` (or `$LGTMFASTER_CONFIG_DIR/config.json`): PATs, linked repositories, pipeline favorites, the last session and these settings (edit them with `:config`). When you last opened each pull request, pipeline and run (for News and the unseen markers) is kept apart in `seen.json` in the same directory; older configs have those times moved there on the next start.

| Setting | Default | |
|---|---|---|
| `hide_old_other_prs` | `false` | Hide other people's PRs older than `hide_old_other_prs_days` |
| `hide_old_other_prs_days` | `30` | |
| `pipeline_sort_mode` | `favorites` | Last used pipeline sort |
| `auto_refresh_enabled` | `false` | Auto-refresh the PR list, dashboard and pipeline views (`R`) |
| `auto_refresh_seconds` | `15` | How often |
| `recent_branch_minutes` | `60` | How far back `:pr` looks for pushed branches |
| `colors` | blue, red, yellow, green, purple, orange | Presets PRs are coloured with, picked with `C` then `1`–`6` in this order (only the first six are reachable). PRs store the `name`, so changing a preset's `color` recolours its PRs |

Configs written before the keys were snake_case (`TopBarHidden`, `PipelineAutoRefreshEnabled`, …) are rewritten with the new keys on the next start.

```json
"colors": [
  { "name": "blue", "color": "#6c9bd2" },
  { "name": "red", "color": "#c96a6a" }
]
```
