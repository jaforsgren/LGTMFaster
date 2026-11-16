# Authentication

LGTMFaster signs in with your browser. There are no tokens to create or paste.

- **GitHub** uses the OAuth device flow.
- **Azure DevOps** signs in through Microsoft Entra ID with MSAL's device code flow.

## First launch

If no account is configured, LGTMFaster opens the login screen:

1. Choose **Login with GitHub** or **Login with Azure DevOps**.
2. The screen shows a verification URL and a code. Press `enter` on **[Open Browser]** (or `ctrl+o`), enter the code and authorize LGTMFaster.
3. **Azure DevOps only:** choose the organizations to use.
   - `space` toggles an organization and `enter` confirms.
   - If none are found, type the organization name.
   - Each organization becomes its own account.
4. The dashboard opens with your pull requests.

`esc` or **[Cancel]** stops waiting for authorization. On the welcome screen, `q` quits.

## Signing in from the command line

`lgtmfaster --login github|azure` signs in without the TUI, for instance over SSH, and exits:

```bash
lgtmfaster --login azure
lgtmfaster --login azure --tenant contoso.onmicrosoft.com --clientId 00000000-0000-0000-0000-000000000000
lgtmfaster --login github --clientId Iv1.0123456789abcdef
```

1. It prints the verification link and the code. Open the link in any browser and enter the code.
2. **Azure DevOps only:** it lists your organizations; type the numbers to add, separated by commas, or press `enter` for all of them. If none are found, type the organization name.
3. It prints the accounts it added, then exits. The next `lgtmfaster` starts with them.

| Flag | |
|---|---|
| `--login` | `github` or `azure` (also `gh`, `azuredevops`, `ado`) |
| `--tenant` | Microsoft Entra tenant ID or domain, as with `:login azure <tenant>`. Azure only. |
| `--clientId` | Sign in with this OAuth application instead of the configured one. It is saved as `GitHubClientID`/`AzureClientID` in the settings, because a refresh token only works with the application that issued it. |

`ctrl+c` stops the sign-in and keeps nothing.

## Accounts

`:accounts` lists every account with its provider, who it is signed in as, and its status.

- `●` marks an active account. Pull requests, pipelines and runs are loaded from active accounts, all at once.
- The primary account (marked `(primary)`) is used where no other account applies, such as `:pr <repo>:<branch>` without a pushed branch. It is the first account you signed in with. When it is deactivated or disconnected, the next active account takes over.

| Key | |
|---|---|
| `a` | Add an account (same as `:login`) |
| `space` | Toggle the account active |
| `enter` | Continue to the pull requests |
| `d` | Disconnect (asks `y`/`n`; removes its credentials from this computer) |
| `r` | Sign the account in again |

| Command | |
|---|---|
| `:accounts` | Account management |
| `:login` | Add an account |
| `:login github` / `:login azure [tenant]` | Start that sign-in directly. The tenant is a Microsoft Entra tenant ID or domain, for organizations backed by a tenant other than your home one. |
| `:logout` | Disconnect the selected account (from the accounts view), or the primary one, after confirmation |

You can add any number of accounts, including several for the same provider. Each account keeps its own credentials and is connected on its own, so one account that fails does not hold up the others.

If you sign in again as a user and organization you already have an account for, that account takes over the new sign-in instead of being duplicated.

## Staying signed in

Credentials are restored on every start.

- **GitHub:** OAuth App tokens don't expire. If the app issues expiring tokens (GitHub Apps by default, or OAuth Apps with token expiration turned on), the eight-hour token is refreshed with its refresh token. GitHub replaces the refresh token on every refresh, and the new one is stored.
- **Azure DevOps:** Entra access tokens last about an hour. MSAL renews them silently from its token cache.

An account only has to sign in again when its refresh token expired or was revoked, or when the provider keeps rejecting its token. The status then shows **Sign-in required**, both in `:accounts` and in the top bar. Press `r` on the account to sign it in again. If no active account can connect at startup, the login screen opens, with **Manage accounts** to get there.

On a `401`, LGTMFaster drops the cached token and retries once with a fresh one, but only for requests that cannot change anything (`GET`, `HEAD`, `OPTIONS`). Reviews, comments, merges, approvals and pull request creation are never sent twice.

## Where credentials are stored

- `~/.lgtmfaster/config.json` holds only account metadata: ID, name, provider, user, organization, tenant, and which accounts are active and primary.
- Each account's credentials (GitHub's token pair, or Azure DevOps's MSAL token cache) are in `~/.lgtmfaster/credentials/`, one file per account, mode `0600`.
  - The files are encrypted with AES-256-GCM, each bound to its account ID.
  - The encryption key is in the OS keychain (macOS Keychain, Windows Credential Manager, or the Secret Service on Linux) under `lgtmfaster` / `credentials-encryption-key`.
  - The credentials don't go in the keychain itself because an MSAL token cache is larger than macOS and Windows keychain entries can hold.
- If the keychain entry is deleted, the files can no longer be decrypted and the accounts ask you to sign in again. On Linux without a Secret Service (for example over SSH without a desktop session), signing in fails with "OS keychain unavailable".
- Tokens, authorization headers and token responses are never logged.

## Upgrading from personal access tokens

PAT support has been removed.

- On the first start after upgrading, LGTMFaster deletes the `pats`, `active_pat`, `selected_pats` and `primary_pat` fields from `config.json`. The tokens are never read or imported.
- The login screen says why you need to sign in again.
- Linked repositories, settings and the saved session are kept.
- Pipeline favorites and last-viewed times move to the new account once the same user (GitHub) or organization (Azure DevOps) signs in again. Until then, `config.json` keeps only the old entry's ID, provider, user and organization, under `legacy_accounts`.
- Revoke your old PATs on GitHub and Azure DevOps once you have signed in.

## Registering the OAuth applications

Release builds come with LGTMFaster's own applications. For a build from source, or to use your own applications, register them as below and set the client IDs (see [Configuration](#configuration)).

Both are public clients. Device flows need no client secret, and none is ever embedded or required.

### GitHub

Register an **OAuth App** (Settings → Developer settings → OAuth Apps → New OAuth App):

1. Choose any homepage and callback URL. The device flow doesn't use them.
2. Tick **Enable Device Flow**. Without it, sign-in fails with "device flow is not enabled".
3. Copy the **Client ID**. Don't create a client secret.

LGTMFaster asks for these scopes:

| Scope | Needed for |
|---|---|
| `repo` | Listing, reading, reviewing, commenting on, merging and creating pull requests, deleting branches after a merge, issues, commit statuses and check runs, including in private repositories |
| `read:org` | Pull requests in organizations you belong to |

Organizations with OAuth App access restrictions have to approve the app before their repositories show up.

A **GitHub App** works too:

1. Enable the device flow.
2. Grant the repository permissions Pull requests, Contents, Issues, Commit statuses and Checks, with read and write where LGTMFaster writes.

Its user tokens expire after eight hours and are refreshed automatically.

### Azure DevOps (Microsoft Entra ID)

Register an application in the Microsoft Entra admin center (Identity → Applications → App registrations → New registration):

1. **Supported account types:** *Accounts in any organizational directory* (multitenant), or *this directory only* for a single tenant.
2. **Authentication** → **Advanced settings** → **Allow public client flows**: *Yes*. The device code flow needs this.
3. **API permissions** → **Add a permission** → **Azure DevOps** → **Delegated** → `user_impersonation`.
   - LGTMFaster requests `499b84ac-1321-427f-aa17-267ca6975798/.default`, which is the Azure DevOps resource with the permissions granted to the app.
   - Some tenants require admin consent for it.
4. Copy the **Application (client) ID**. Don't create a client secret.

Microsoft Entra apps can't sign in personal Microsoft accounts (MSA) to Azure DevOps, so only work and school accounts are supported. Organizations not backed by your home tenant are reached with `:login azure <tenant>` or the `AzureTenant` setting.

The old Azure DevOps OAuth (`app.vssps.visualstudio.com`) is deprecated by Microsoft and isn't used.

### Configuration

Each value is taken from the first of these that is set:

1. the environment variable,
2. the setting in `config.json`,
3. the default built into the binary.

| Environment variable | Setting | |
|---|---|---|
| `LGTMFASTER_GITHUB_CLIENT_ID` | `GitHubClientID` | GitHub OAuth (or GitHub App) client ID |
| `LGTMFASTER_AZURE_CLIENT_ID` | `AzureClientID` | Entra application (client) ID |
| `LGTMFASTER_AZURE_TENANT` | `AzureTenant` | Tenant for new Azure DevOps sign-ins; default `organizations` (any work or school account) |

Client IDs are read when LGTMFaster starts, so restart it after changing them.

To build them into a binary, set the same environment variables when running `make build`, or as repository variables (not secrets) for the release workflow. They are public identifiers, not secrets.
