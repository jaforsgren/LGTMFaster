# Authentication

An account authenticates in one of two ways, and you can mix them freely:

- **Sign in with the browser (OAuth).** Nothing to create or paste.
  - **GitHub** uses the OAuth device flow.
  - **Azure DevOps** signs in through Microsoft Entra ID with MSAL's device code flow.
- **Personal access token (PAT).** Paste a token you created on GitHub or Azure DevOps. PATs are kept in `pats.yaml`, as before, so existing PATs keep working without any change.

## Adding an account

If no account is configured, LGTMFaster opens the login screen; `:accounts` then `a` (or `:login`) opens it later.

1. Choose **GitHub** or **Azure DevOps**.
2. Choose **Sign in with the browser (OAuth)** or **Use a personal access token**.

**Browser sign-in:**

1. The screen shows a verification URL and a code. Press `enter` on **[Open Browser]** (or `ctrl+o`), enter the code and authorize LGTMFaster.
2. **Azure DevOps only:** choose the organizations to use.
   - `space` toggles an organization and `enter` confirms.
   - If none are found, type the organization name.
   - Each organization becomes its own account.
3. The dashboard opens with your pull requests.

`esc` or **[Cancel]** stops waiting for authorization.

**Personal access token:** fill in a name, the token, your username and, for Azure DevOps, the organization; `tab`/`shift+tab` move between the fields and `enter` saves. The dashboard opens once the token connects.

`esc` steps back (form → methods → providers). On the welcome screen, `q` quits.

## Signing in from the command line

`lgtmfaster -login github|azure` signs in with the browser without the TUI, for instance over SSH, and exits:

```bash
lgtmfaster -login azure
lgtmfaster -login azure -tenant contoso.onmicrosoft.com -clientId 00000000-0000-0000-0000-000000000000
lgtmfaster -login github -clientId Iv1.0123456789abcdef
```

1. It prints the verification link and the code. Open the link in any browser and enter the code.
2. **Azure DevOps only:** it lists your organizations; type the numbers to add, separated by commas, or press `enter` for all of them. If none are found, type the organization name.
3. It prints the accounts it added, then exits. The next `lgtmfaster` starts with them.

| Flag | |
|---|---|
| `-login` | `github` or `azure` (also `gh`, `azuredevops`, `ado`) |
| `-tenant` | Microsoft Entra tenant ID or domain, as with `:login azure <tenant>`. Azure only. |
| `-clientId` | Sign in with this OAuth application instead of the configured one. It is saved as `github_client_id`/`azure_client_id` in the settings, because a refresh token only works with the application that issued it. |

`ctrl+c` stops the sign-in and keeps nothing.

## Accounts

`:accounts` (also `:pats`, `:p`) lists every account, OAuth and PAT, with its provider, how it authenticates (a PAT's token is masked), who it is signed in as, and its status.

- `●` marks an active account. Pull requests, pipelines and runs are loaded from active accounts, all at once, whatever their kind.
- The primary account (marked `(primary)`) is used where no other account applies, such as `:pr <repo>:<branch>` without a pushed branch, and is tried first by `lgtmfaster -pr`. There is one primary across both kinds. It is the first account you add, `*` makes another one primary, and when it is deactivated or removed the next active account takes over. The last active account cannot be deactivated.

| Key | |
|---|---|
| `a` | Add an account (same as `:login`) |
| `space` | Toggle the account active |
| `enter` | Continue to the pull requests |
| `d` / `x` | Disconnect an OAuth account (removes its credentials from this computer) or delete a PAT (removes it from `pats.yaml`); asks `y`/`n` |
| `r` | Sign an OAuth account in again; on a PAT, open its form to replace the token |
| `e` | Edit a PAT |
| `v` | Reveal / hide a PAT's token |
| `*` | Make the account primary |

| Command | |
|---|---|
| `:accounts` | Account management |
| `:login` | Add an account |
| `:login github` / `:login azure [tenant]` | Start that browser sign-in directly. The tenant is a Microsoft Entra tenant ID or domain, for organizations backed by a tenant other than your home one. |
| `:logout` | Disconnect the selected account (from the accounts view), or the primary one, after confirmation |

You can add any number of accounts, including several for the same provider, and an OAuth account and a PAT for the same user. Each account keeps its own credentials and is connected on its own, so one account that fails does not hold up the others.

If you sign in with the browser again as a user and organization you already have an OAuth account for, that account takes over the new sign-in instead of being duplicated. A sign-in never takes over a PAT account.

## Staying signed in

Credentials are restored on every start.

- **GitHub:** OAuth App tokens don't expire. If the app issues expiring tokens (GitHub Apps by default, or OAuth Apps with token expiration turned on), the eight-hour token is refreshed with its refresh token. GitHub replaces the refresh token on every refresh, and the new one is stored.
- **Azure DevOps:** Entra access tokens last about an hour. MSAL renews them silently from its token cache.

A PAT is used as it is; when it expires or is revoked its requests fail and the account shows **Unavailable**: press `e` (or `r`) on it and paste a new token.

An OAuth account only has to sign in again when its refresh token expired or was revoked, or when the provider keeps rejecting its token. The status then shows **Sign-in required**, both in `:accounts` and in the top bar. Press `r` on the account to sign it in again. If no active account can connect at startup, the login screen opens, with **Manage accounts** to get there.

On a `401`, LGTMFaster drops the cached token and retries once with a fresh one, but only for requests that cannot change anything (`GET`, `HEAD`, `OPTIONS`). Reviews, comments, merges, approvals and pull request creation are never sent twice.

## Where credentials are stored

- **PATs** are in `~/.lgtmfaster/pats.yaml` (mode `0600`), with which PATs are active and, when it is a PAT, the primary account. The file is shared with cmdban and is kept apart from the config so the config can live in dotfiles.
- `~/.lgtmfaster/config.json` holds only OAuth account metadata under `oauth_accounts`: ID, name, provider, user, organization, tenant and whether it is active, and `primary_oauth_account` when the primary account is an OAuth one.
- Each OAuth account's credentials (GitHub's token pair, or Azure DevOps's MSAL token cache) are in `~/.lgtmfaster/credentials/`, one file per account, mode `0600`.
  - The files are encrypted with AES-256-GCM, each bound to its account ID.
  - The encryption key is in the OS keychain (macOS Keychain, Windows Credential Manager, or the Secret Service on Linux) under `lgtmfaster` / `credentials-encryption-key`.
  - The credentials don't go in the keychain itself because an MSAL token cache is larger than macOS and Windows keychain entries can hold.
- If the keychain entry is deleted, the files can no longer be decrypted and the accounts ask you to sign in again. On Linux without a Secret Service (for example over SSH without a desktop session), signing in fails with "OS keychain unavailable".
- Tokens, authorization headers and token responses are never logged.

## Upgrading

Nothing changes for existing PATs: they stay in `pats.yaml`, keep their IDs (so favorites, colours and linked repositories stay with them), and show up in `:accounts` next to any OAuth accounts you add. A `pats.yaml` from a version that only had a single active PAT gets that PAT selected on the first start.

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

Microsoft Entra apps can't sign in personal Microsoft accounts (MSA) to Azure DevOps, so only work and school accounts are supported. Organizations not backed by your home tenant are reached with `:login azure <tenant>` or the `azure_tenant` setting.

The old Azure DevOps OAuth (`app.vssps.visualstudio.com`) is deprecated by Microsoft and isn't used.

### Configuration

Each value is taken from the first of these that is set:

1. the environment variable,
2. the setting in `config.json`,
3. the default built into the binary.

| Environment variable | Setting | |
|---|---|---|
| `LGTMFASTER_GITHUB_CLIENT_ID` | `github_client_id` | GitHub OAuth (or GitHub App) client ID |
| `LGTMFASTER_AZURE_CLIENT_ID` | `azure_client_id` | Entra application (client) ID |
| `LGTMFASTER_AZURE_TENANT` | `azure_tenant` | Tenant for new Azure DevOps sign-ins; default `organizations` (any work or school account) |

Without a client ID for a provider, its browser sign-in fails with "OAuth client ID is not configured"; PATs work regardless.

Client IDs are read when LGTMFaster starts, so restart it after changing them.

To build them into a binary, set the same environment variables when running `make build`, or as repository variables (not secrets) for the release workflow. They are public identifiers, not secrets.
