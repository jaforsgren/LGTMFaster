# Configuration

`~/.lgtmfaster/config.json` stores your accounts (no credentials), linked repositories, pipeline favorites, the last session and these settings. Edit them with `:settings`.

Credentials are kept separately, encrypted in `~/.lgtmfaster/credentials/`; see [authentication](authentication.md).

| Setting | Default | |
|---|---|---|
| `HideOldOtherPRs` | `false` | Hide other people's PRs older than `HideOldOtherPRsDays` |
| `HideOldOtherPRsDays` | `30` | |
| `PipelineSortMode` | `favorites` | Last used pipeline sort |
| `PipelineAutoRefreshEnabled` | `false` | Auto-refresh the pipeline views |
| `PipelineAutoRefreshSeconds` | `15` | How often |
| `RecentBranchMinutes` | `60` | How far back `:pr` looks for pushed branches |
| `TopBarHidden` | `false` | Hide the top bar (`T` toggles it) |
| `GitHubClientID` | built in | GitHub OAuth client ID; see [authentication](authentication.md#configuration) |
| `AzureClientID` | built in | Microsoft Entra application (client) ID |
| `AzureTenant` | `organizations` | Tenant for new Azure DevOps sign-ins |
