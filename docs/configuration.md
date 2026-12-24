# Configuration

PATs are stored in `~/.lgtmfaster/pats.yaml` with `0600` permissions, apart from the config so the config can live in dotfiles; older versions kept them in `config.json` and move them over once on startup.

Everything else is stored in `~/.lgtmfaster/config.json` (or `$LGTMFASTER_CONFIG_DIR/config.json`): linked repositories, pipeline favorites, the last session and these settings (edit them with `:config`):

| Setting | Default | |
|---|---|---|
| `hide_old_other_prs` | `false` | Hide other people's PRs older than `hide_old_other_prs_days` |
| `hide_old_other_prs_days` | `30` | |
| `pipeline_sort_mode` | `favorites` | Last used pipeline sort |
| `auto_refresh_enabled` | `false` | Auto-refresh the PR list, dashboard and pipeline views (`R`) |
| `auto_refresh_seconds` | `15` | How often |
| `recent_branch_minutes` | `60` | How far back `:pr` looks for pushed branches |
| `pr_colors` | blue, red, yellow, green, purple, orange | Presets PRs are coloured with, picked with `C` then `1`–`6` in this order (only the first six are reachable). PRs store the `name`, so changing a preset's `color` recolours its PRs |

Configs written before the keys were snake_case (`TopBarHidden`, `PipelineAutoRefreshEnabled`, …) are rewritten with the new keys on the next start.

```json
"pr_colors": [
  { "name": "blue", "color": "#6c9bd2" },
  { "name": "red", "color": "#c96a6a" }
]
```
