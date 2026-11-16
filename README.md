# LGTMFaster

A fast, keyboard-driven TUI for reviewing pull requests and monitoring pipelines on Azure DevOps and GitHub.

Manage PRs across multiple accounts, review diffs, leave comments, approve, merge, and work with local repositories — without leaving the terminal.

![Dashboard](docs/img/dashboard.png)

### Review pull requests

Browse diffs with vim motions, search files, comment on lines, approve, request changes, and merge. Filter whitespace changes, switch diff modes, and navigate files with fuzzy search (`<space><space>`).

![Diff view](docs/img/diff.png)

### Monitor pipelines

Browse Azure DevOps pipelines across projects, track runs and stages, manage approvals, and inspect logs with search and follow mode.

![Pipeline logs](docs/img/logs.png)

## Install

```bash
brew install --cask jaforsgren/tap/lgtmfaster
```

Or build from source:

```bash
make build      # build ./lgtmfaster
make install    # install to $GOPATH/bin
```

Or build directly with Go:

```bash
go build -o lgtmfaster ./cmd/lgtmfaster
```

Run with `lgtmfaster`, or use `lgtmfaster --debug /tmp/lgtm.log` to write logs to a file.

## Getting started

1. Launch the app. On first launch the login screen opens.
2. Choose **Login with GitHub** or **Login with Azure DevOps**, open the shown URL in your browser and enter the code.
3. For Azure DevOps, pick the organizations to use.
4. Your pull requests load on the dashboard.

To sign in without the TUI (for instance over SSH), run `lgtmfaster --login azure` or `lgtmfaster --login github`, optionally with `--tenant` and `--clientId`: it prints the device-login link and code, then saves the account. See [docs/authentication.md](docs/authentication.md).

Add more accounts with `:login`, including several from the same provider, and manage them with `:accounts`: `space` toggles an account active, `d` disconnects it and `r` signs it in again. You stay signed in across restarts; credentials are encrypted with a key held in your OS keychain. Use `:session` to restore your previous view.

> **Upgrading?** Personal access tokens are no longer supported. Sign in again on the first start; your settings, linked repositories and session are kept.

See [authentication](docs/authentication.md) for multiple accounts, how credentials are stored, and how to register your own GitHub and Microsoft Entra applications.

## Commands and keys

| Command | Action |
|---|---|
| `:accounts` | Manage signed-in accounts |
| `:login` / `:logout` | Add an account / disconnect one |
| `:dashboard` | Open dashboard |
| `:pr` | Browse pull requests |
| `:pr <repo>:<branch>` | Create a pull request (Azure DevOps) |
| `:pipelines` | Browse Azure DevOps pipelines |
| `:session` | Restore previous view |
| `:settings` | Edit configuration |

| Key | Action |
|---|---|
| `j` / `k`, `enter` | Navigate and open |
| `/` | Search or filter |
| `d` | View PR diff |
| `a` / `r` | Approve / request changes |
| `ctrl+s` | Submit review |
| `q` / `ctrl+c` | Back / quit |

See [all commands and shortcuts](docs/commands-and-keys.md).

## Configuration

Configuration is stored in `~/.lgtmfaster/config.json`, credentials in `~/.lgtmfaster/credentials/`. Use `:settings` to edit the configuration in `$EDITOR`.

See [configuration](docs/configuration.md) for available options.

## Development

```bash
make test    # race detector and coverage
make lint    # golangci-lint
make fmt
```

Builds from source need OAuth client IDs: register your own applications as described in [authentication](docs/authentication.md#registering-the-oauth-applications), then set `LGTMFASTER_GITHUB_CLIENT_ID` and `LGTMFASTER_AZURE_CLIENT_ID` when running or building.