# Configuration

PATs are stored in `~/.lgtmfaster/pats.yaml` with `0600` permissions, apart from the config so the config can live in dotfiles; older versions kept them in `config.json` and move them over once on startup. OAuth accounts keep their metadata in `config.json` (`oauth_accounts`) and their credentials encrypted in `credentials/`; see [Authentication](authentication.md).

Everything else is stored in `~/.lgtmfaster/config.json` (or `$LGTMFASTER_CONFIG_DIR/config.json`): linked repositories, pipeline favorites and these settings (edit them with `:config`). When you last opened each pull request, pipeline and run (for News and the unseen markers) is kept apart in `seen.json` in the same directory; older configs have those times moved there on the next start.

| Setting | Default | |
|---|---|---|
| `hide_old_other_prs` | `false` | Hide other people's PRs older than `hide_old_other_prs_days` |
| `hide_old_other_prs_days` | `30` | |
| `pipeline_sort_mode` | `favorites` | Last used pipeline sort |
| `auto_refresh_enabled` | `false` | Auto-refresh the PR list, dashboard and pipeline views (`R`) |
| `auto_refresh_seconds` | `15` | How often |
| `recent_branch_minutes` | `60` | How far back `:pr` looks for pushed branches |
| `colors` | blue, red, yellow, green, purple, orange | Presets PRs are coloured with, picked with `C` then `1`–`6` in this order (only the first six are reachable). PRs store the `name`, so changing a preset's `color` recolours its PRs |
| `azure_tenant` | `organizations` | Microsoft Entra tenant new Azure DevOps browser sign-ins use (any work or school account by default) |
| `github_client_id` / `azure_client_id` | built in | OAuth applications browser sign-ins use; see [Authentication](authentication.md#configuration) |

Configs written before the keys were snake_case (`TopBarHidden`, `PipelineAutoRefreshEnabled`, …) are rewritten with the new keys on the next start.

Where you were when you quit (view, selected PR, pipeline and run, open panes) and whether the top bar is hidden (`T`) live in `session.json` beside it, owner-only; `:session` resumes the view. Older configs kept these under `session` and `settings.top_bar_hidden`; they are moved to `session.json` on the next start.

```json
"colors": [
  { "name": "blue", "color": "#6c9bd2" },
  { "name": "red", "color": "#c96a6a" }
]
```
