# Commands and keys

<!-- Generated from the command registry (internal/ui/commands.go); do not edit.
     Regenerate with: go test ./internal/ui -run TestCommandsDoc -update -->

The same key means the same thing in LGTMFaster, cmdban and postOffice. `ctrl+c` quits from
anywhere; `q` goes back and quits only from the top. Text boxes take `ctrl+g` to edit in `$EDITOR`.
See [the guide](guide.md) for what each view shows.

## Commands

| Command | Aliases | |
|---|---|---|
| `:accounts` | `:account`, `:acc`, `:pats`, `:p`, `:pat` | Manage accounts: OAuth sign-ins and personal access tokens |
| `:closed` | `:merged`, `:history` | List merged and abandoned pull requests |
| `:config` | `:settings`, `:s` | Edit the config file |
| `:dashboard` | `:dash`, `:d` | PRs waiting for your review, failing checks, ready to merge |
| `:help` | `:h`, `:?` | Show help |
| `:link` | `:l` | Link PR to local repository |
| `:login` | `:signin` | Add an account: :login [github|azure] [tenant] signs in with the browser |
| `:logout` | `:signout` | Disconnect the selected account |
| `:logs` | `:log` | View session logs |
| `:merge` | `:m` | Merge pull request |
| `:news` | `:n` | What happened on your PRs and pipeline runs |
| `:pipelines` | `:pl`, `:pipes` | List pipelines (Azure DevOps) |
| `:pr` | `:prs`, `:pulls` | List pull requests, or :pr <repository>:<branch> to open one |
| `:quit` | `:q`, `:exit` | Quit application |
| `:repos` |  | Manage linked repositories |
| `:session` | `:resume` | Resume where you were when you last quit |

## Keys

### Dashboard

| Key | |
|---|---|
| `N` | News |
| `r` | Refresh |
| `ctrl+o` | Open in browser |
| `W` | Toggle draft |
| `yp` | Copy PR link |
| `C 0-6` | Color PR (0 clears) |
| `pr` | New pull request |
| `L` | Link to local repo |
| `g` | Checkout branch |
| `O` | Open local repo folder |
| `P` | Pull latest changes |
| `R` | Toggle auto-refresh |
| `f` | Toggle favorite |
| `q` | back (quit at the top) |
| `enter` | select |
| `h` | back |
| `j/k` | navigate |
| `ctrl+u/ctrl+d` | half page |
| `?` | help |
| `esc` | cancel/back |
| `:` | command |
| `tab` | next pane |
| `shift+tab` | previous pane |
| `→/←` | pane beside |
| `T` | Toggle top bar |

### News

| Key | |
|---|---|
| `D` | Dashboard |
| `tab` | Toggle details pane |
| `r` | Refresh |
| `ctrl+o` | Open in browser |
| `yp` | Copy PR link |
| `R` | Toggle auto-refresh |
| `q` | back (quit at the top) |
| `enter` | select |
| `h` | back |
| `j/k` | navigate |
| `→/←` | focus pane |
| `/` | filter |
| `ctrl+u/ctrl+d` | half page |
| `?` | help |
| `esc` | cancel/back |
| `:` | command |
| `T` | Toggle top bar |

### PR List

| Key | |
|---|---|
| `D` | Dashboard |
| `N` | News |
| `H` | Open/closed PRs |
| `b` | Runs of the merge |
| `tab` | Toggle details pane |
| `r` | Refresh |
| `ctrl+o` | Open in browser |
| `W` | Toggle draft |
| `yp` | Copy PR link |
| `C 0-6` | Color PR (0 clears) |
| `pr` | New pull request |
| `L` | Link to local repo |
| `g` | Checkout branch |
| `O` | Open local repo folder |
| `P` | Pull latest changes |
| `F` | Favorites only |
| `R` | Toggle auto-refresh |
| `f` | Toggle favorite |
| `0-6` | Sort (def/new/name/ticket/repo/author/color) |
| `q` | back (quit at the top) |
| `enter` | select |
| `h` | back |
| `j/k` | navigate |
| `→/←` | focus pane |
| `/` | filter |
| `ctrl+u/ctrl+d` | half page |
| `?` | help |
| `esc` | cancel/back |
| `:` | command |
| `T` | Toggle top bar |

### PR Inspect

| Key | |
|---|---|
| `tab` | Work items pane |
| `l` | Link work item |
| `ctrl+o` | Open in browser |
| `n/p` | Next/previous file (n/N: match while searching) |
| `␣␣` | Find file (space space) |
| `d` | View diff |
| `C` | View comments |
| `a` | Approve PR |
| `r` | Request changes |
| `enter` | Post comments (no vote) |
| `m` | Merge PR |
| `W` | Toggle draft |
| `i` | Inline comment on line |
| `f` | Toggle diff view mode |
| `c` | Commits |
| `J/K` | Next/previous change (run of +/- lines) |
| `[n]gg/G` | Go to line ([n]gg), top (gg), bottom (G) |
| `w` | Hide/show whitespace changes |
| `F` | Filter files by extension |
| `X` | Hide/show excluded files |
| `y` | Yank current file diff |
| `Y` | Yank all files diff |
| `e` | Edit PR description |
| `ctrl+s` | Submit review |
| `L` | Link to local repo |
| `g` | Checkout branch |
| `O` | Open local repo folder |
| `P` | Pull latest changes |
| `n/N` | Next/previous match |
| `q` | back (quit at the top) |
| `h` | back |
| `j/k` | navigate |
| `/` | search |
| `ctrl+u/ctrl+d` | half page |
| `?` | help |
| `esc` | cancel/back |
| `:` | command |
| `T` | Toggle top bar |

### Pipelines

| Key | |
|---|---|
| `tab` | Toggle details pane |
| `r` | Refresh |
| `ctrl+o` | Open in browser |
| `t` | Run pipeline |
| `z` | Fold/unfold |
| `F` | Favorites only |
| `R` | Toggle auto-refresh |
| `Z` | Fold/unfold all |
| `f` | Toggle favorite |
| `0-5` | Sort (fav/proj/repo/name/run/status) |
| `q` | back (quit at the top) |
| `enter` | select |
| `h` | back |
| `j/k` | navigate |
| `→/←` | focus pane |
| `/` | filter |
| `ctrl+u/ctrl+d` | half page |
| `?` | help |
| `esc` | cancel/back |
| `:` | command |
| `T` | Toggle top bar |

### Pipeline Runs

| Key | |
|---|---|
| `tab` | Toggle details pane |
| `r` | Refresh |
| `ctrl+o` | Open in browser |
| `ctrl+r` | Retry run |
| `t` | Run pipeline |
| `R` | Toggle auto-refresh |
| `f` | Toggle favorite |
| `q` | back (quit at the top) |
| `enter` | select |
| `h` | back |
| `j/k` | navigate |
| `→/←` | focus pane |
| `/` | filter |
| `ctrl+u/ctrl+d` | half page |
| `?` | help |
| `esc` | cancel/back |
| `:` | command |
| `T` | Toggle top bar |

### Pipeline Run

| Key | |
|---|---|
| `r` | Refresh |
| `ctrl+o` | Open in browser |
| `a` | Approve stage |
| `x` | Reject stage |
| `l` | Logs |
| `ctrl+r` | Retry run |
| `R` | Toggle auto-refresh |
| `f` | Toggle favorite |
| `q` | back (quit at the top) |
| `h` | back |
| `j/k` | navigate |
| `ctrl+u/ctrl+d` | half page |
| `?` | help |
| `esc` | cancel/back |
| `:` | command |
| `T` | Toggle top bar |

### Pipeline Logs

| Key | |
|---|---|
| `tab` | Toggle details pane |
| `r` | Refresh |
| `ctrl+o` | Open in browser |
| `yy/yY` | Copy step log / run logs |
| `ctrl+r` | Retry run |
| `F` | Follow log |
| `n/N` | Next/previous match |
| `e/E` | Next/previous error |
| `w/W` | Next/previous warning |
| `q` | back (quit at the top) |
| `j/k` | navigate |
| `→/←` | focus pane |
| `/` | search |
| `g/G` | top/bottom |
| `pgup/pgdn` | page |
| `ctrl+u/ctrl+d` | half page |
| `?` | help |
| `esc` | cancel/back |
| `:` | command |
| `T` | Toggle top bar |

### Accounts

| Key | |
|---|---|
| `space` | Toggle active |
| `a` | Add account |
| `d` | Disconnect / delete |
| `r` | Sign in again / replace token |
| `e` | Edit PAT |
| `v` | Reveal / hide token |
| `*` | Make primary |
| `q` | back (quit at the top) |
| `enter` | select |
| `j/k` | navigate |
| `ctrl+u/ctrl+d` | half page |
| `?` | help |
| `esc` | cancel/back |
| `:` | command |
| `T` | Toggle top bar |
