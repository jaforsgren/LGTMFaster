# Commands and keys

## Opening things

cmdban, postOffice and LGTMFaster use the same keys to open an item outside the TUI:

| Key | Action |
|---|---|
| `ctrl+g` | Edit in `$EDITOR`; the change is saved back |
| `o` | View read-only in `$EDITOR` (markdown, report) |
| `ctrl+o` | Open in the browser |
| `O` | Open what the item lives in: the board in the browser, the file in Finder, the repository folder |

## Commands

`:` opens the command bar; `tab` completes command names (and branches after `:pr `).

| Command | Aliases | |
|---|---|---|
| `:pats` | `:p`, `:pat` | Manage PATs |
| `:pr` | `:prs`, `:pulls` | List pull requests |
| `:pr <repository>:<branch>` | | Create a pull request from a branch |
| `:dashboard` | `:dash`, `:d` | Dashboard |
| `:pipelines` | `:pl`, `:pipes` | Pipelines (Azure DevOps) |
| `:session` | `:resume` | Go back to where you were when you last quit |
| `:merge` | `:m` | Merge the inspected PR |
| `:link [path]` | `:l` | Link the PR's repository to a local folder |
| `:repos` | | Manage linked repositories |
| `:settings` | `:s` | Edit the config file in `$EDITOR` |
| `:logs` | `:log` | Session log |
| `:help` | `:h`, `:?` | List the commands |
| `:quit` | `:q`, `:exit` | Quit |

## Keys

Keys mean the same thing in every list.

| Key | |
|---|---|
| `j`/`k`, `↑`/`↓` | Move |
| `enter` | Open / select |
| `/` | Filter (`esc` clears it) |
| `tab` | Toggle the details pane next to the list |
| `→` / `←` | Focus the details pane (then `j`/`k` scroll it) / back to the list |
| `r` | Refresh |
| `ctrl+o` | Open in the browser |
| `h`, `backspace`, `esc` | Back |
| `q` | Back; quits from the PAT list |
| `ctrl+c` | Quit from anywhere |

### Dashboard

The app starts on the dashboard; `:dashboard` (or `D` in the PR list) brings you back. It shows five panes:

| | |
|---|---|
| **Waiting for your review**: assigned to you, not reviewed by you yet, not draft | **News**: PRs you created or review where someone else opened, pushed, commented or voted/reviewed since you last opened the PR (at most `news_window_hours` in `config.json`, default 24, back), newest first, with the latest event (`●` opened, `↑` push, `✎` comment, `★` vote) |
| **Created by you**: all your open PRs, with their check status | **Failing checks**: your PRs whose latest builds or checks failed (the failing ones are named) |
| | **Ready to merge**: your PRs that are approved, mergeable, not draft, with passing or no checks |

Opening a PR takes it out of News until something new happens on it.

Each pane has its own cursor: `tab` / `shift+tab` move to the next / previous pane, `→` / `←` to the pane beside, `j`/`k` within the focused (yellow) pane. Checks are fetched for your own PRs when the dashboard opens (Azure DevOps: the latest build of each pipeline on the PR's merge ref). `enter` inspects a PR and going back returns to the dashboard; `r` reloads.

### Pull request list

The details pane (`tab`) shows the PR's info, including how many comment threads are resolved (`💬 1/3 resolved`, also in the top bar while inspecting), and its description. Rows are marked `✎` yours, `→` assigned to you, `○` other; `✓`/`✗`/`◯` is the review state.

| Key | |
|---|---|
| `C` then `1`–`6` / `0` | Colour the PR (also on the dashboard) with that `pr_colors` preset / clear it; the status bar lists the presets after `C` |

### Inspecting a pull request

| Key | |
|---|---|
| `d` | Diff (`q` goes back to the description) |
| `n`/`p`, `→`/`←` | Next / previous file |
| `f` | Toggle full file / changed lines only |
| `w` | Hide / show whitespace-only changes |
| `F` | Choose which file extensions the diff shows |
| `y` / `Y` | Copy the shown file's diff / all shown diffs (after the `w` and `F` filters) |
| `i` | Comment on the line under the cursor |
| `enter` | Write a review comment, posting the queued comments without voting |
| `a` / `r` | Approve / request changes, posting the queued comments too |
| `ctrl+s` | Submit the review |
| `c` | Commits; `enter` opens a commit's diff, `q` steps back (commit → commits → PR diff → description) |
| `C` | Comments view; `o` there opens all comments read-only in `$EDITOR` as markdown |
| `e` | Edit the description (`ctrl+g` opens `$EDITOR`) |
| `m` | Merge |
| `L` | Link the repository to a local folder |
| `g` / `P` / `O` | Check out the branch / pull / open the folder (linked repositories) |

Inline comments show the file, line and surrounding code while you write them. They are queued (💭 in the diff) and posted with the review.

### Creating a pull request

Type `:pr ` (with a space): the status bar lists the branches you pushed in the last hour that have no open PR yet, and `tab` cycles through them. `enter` opens the form:

| Key | |
|---|---|
| `tab` / `shift+tab` | Next / previous field |
| `↑`/`↓`, `enter` | Pick the target branch (type to filter) |
| `space` | Toggle draft |
| `ctrl+g` | Write the description in `$EDITOR` |
| `ctrl+s` | Create the PR and open it |
| `esc` | Cancel |

### Pipelines (Azure DevOps)

| Key | |
|---|---|
| `enter` | Unfold a group, open a pipeline's runs, or open a run |
| `z` / `Z` | Fold the group / unfold a pipeline's latest runs; fold or unfold everything |
| `f` | Favorite the pipeline, repository, project or run |
| `F` | Show favorites only |
| `0`–`5` | Sort: favorites & recently viewed, project, repository, name, last run, status |
| `R` | Toggle auto-refresh (shown in the top bar) |
| `a` / `x` | Approve / reject the selected stage (run view) |
| `yy` / `yY` | Copy the shown step's log / every step's log of the run (logs view) |

Favorites are listed in their own section at the top of the list.
