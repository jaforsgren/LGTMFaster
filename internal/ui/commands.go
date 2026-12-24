package ui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/pat"
	"github.com/jaforsgren/LGTMFaster/internal/ui/components"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/views"
)

type CommandHandler func(Model, []string) (Model, tea.Cmd)

type KeyHandler func(Model) (Model, tea.Cmd)

type Command struct {
	Name        string
	Aliases     []string
	Description string
	ShortHelp   string
	Handler     CommandHandler
	AvailableIn []ViewState
}

// KeyBinding is the same struct in LGTMFaster, cmdban and postOffice, so the registry reads the
// same everywhere; a field an app does not use stays at its zero value.
type KeyBinding struct {
	Keys        []string
	Description string
	ShortHelp   string
	Handler     KeyHandler
	AvailableIn []ViewState
	Navigation  bool // status-bar help line, not top-bar shortcuts
	Repeatable  bool // repeated by "."
	// Available, when set, lists the binding in the top bar only while it returns true, like the
	// linked-clone keys while the selected PR's repository is linked. The handler still runs and
	// says why it cannot act.
	Available func(Model) bool
}

const (
	helpSeparator = " | "
	helpCommand   = "help"
)

// hasLinkedRepo is true while the selected pull request's repository is linked to a local clone.
func hasLinkedRepo(m Model) bool {
	_, linked := m.repoLinks.For(m.selectedPR())
	return linked
}

// isOwnOpenPR is true while the selected pull request is the user's own and open.
func isOwnOpenPR(m Model) bool {
	pr := m.selectedPR()
	return pr != nil && pr.IsOwnOpen()
}

var allViewStates = []ViewState{ViewAccounts, ViewLogin, ViewPRList, ViewPRInspect, ViewPipelineList, ViewPipelineRuns, ViewPipelineRun, ViewPipelineLog, ViewDashboard, ViewNews}

// splitViewStates are the lists with a details pane beside them.
var splitViewStates = []ViewState{ViewPRList, ViewPipelineList, ViewPipelineRuns, ViewNews}

// paneViewStates are the views whose panes tab, → and ← move between: the split lists and the
// pipeline logs, whose steps and log sit side by side.
var paneViewStates = append(slices.Clone(splitViewStates), ViewPipelineLog)

type CommandRegistry struct {
	commands    map[string]*Command
	keyBindings []*KeyBinding
}

func NewCommandRegistry() *CommandRegistry {
	registry := &CommandRegistry{
		commands:    make(map[string]*Command),
		keyBindings: []*KeyBinding{},
	}
	registry.registerCommands()
	registry.registerKeyBindings()
	registry.registerPipelineSortBindings()
	registry.registerPRSortBindings()
	registry.registerDiffCountBindings()
	return registry
}

func (cr *CommandRegistry) registerCommands() {
	commands := []*Command{
		{
			Name:        "accounts",
			Aliases:     []string{"account", "acc", "pats", "p", "pat"},
			Description: "Manage accounts: OAuth sign-ins and personal access tokens",
			ShortHelp:   ":accounts",
			Handler:     handleAccountsCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        "login",
			Aliases:     []string{"signin"},
			Description: "Add an account: :login [github|azure] [tenant] signs in with the browser",
			ShortHelp:   ":login",
			Handler:     handleLoginCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        "logout",
			Aliases:     []string{"signout"},
			Description: "Disconnect the selected account",
			ShortHelp:   ":logout",
			Handler:     handleLogoutCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        "pr",
			Aliases:     []string{"prs", "pulls"},
			Description: "List pull requests, or :pr <repository>:<branch> to open one",
			ShortHelp:   ":pr",
			Handler:     handlePRCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        "closed",
			Aliases:     []string{"merged", "history"},
			Description: "List merged and abandoned pull requests",
			ShortHelp:   ":closed",
			Handler:     handleClosedPRsCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        "pipelines",
			Aliases:     []string{"pl", "pipes"},
			Description: "List pipelines (Azure DevOps)",
			ShortHelp:   ":pl",
			Handler:     handlePipelinesCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        "dashboard",
			Aliases:     []string{"dash", "d"},
			Description: "PRs waiting for your review, failing checks, ready to merge",
			ShortHelp:   ":d",
			Handler:     handleDashboardCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        "news",
			Aliases:     []string{"n"},
			Description: "What happened on your PRs and pipeline runs",
			ShortHelp:   ":n",
			Handler:     handleNewsCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        "session",
			Aliases:     []string{"resume"},
			Description: "Resume where you were when you last quit",
			ShortHelp:   ":session",
			Handler:     handleSessionCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        "logs",
			Aliases:     []string{"log"},
			Description: "View session logs",
			ShortHelp:   ":logs",
			Handler:     handleLogsCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        "merge",
			Aliases:     []string{"m"},
			Description: "Merge pull request",
			ShortHelp:   ":merge",
			Handler:     handleMergeCommand,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Name:        "quit",
			Aliases:     []string{"q", "exit"},
			Description: "Quit application",
			ShortHelp:   ":q",
			Handler:     handleQuitCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        "link",
			Aliases:     []string{"l"},
			Description: "Link PR to local repository",
			ShortHelp:   ":link",
			Handler:     handleLinkCommand,
			AvailableIn: []ViewState{ViewPRInspect, ViewPRList, ViewDashboard},
		},
		{
			Name:        "repos",
			Aliases:     []string{},
			Description: "Manage linked repositories",
			ShortHelp:   ":repos",
			Handler:     handleReposCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        "config",
			Aliases:     []string{"settings", "s"},
			Description: "Edit the config file",
			ShortHelp:   ":config",
			Handler:     handleSettingsCommand,
			AvailableIn: allViewStates,
		},
		{
			Name:        helpCommand,
			Aliases:     []string{"h", "?"},
			Description: "Show help",
			ShortHelp:   ":h",
			Handler:     nil,
			AvailableIn: allViewStates,
		},
	}

	for _, cmd := range commands {
		cr.commands[cmd.Name] = cmd
		for _, alias := range cmd.Aliases {
			cr.commands[alias] = cmd
		}
	}
}

func (cr *CommandRegistry) registerKeyBindings() {
	cr.keyBindings = []*KeyBinding{
		{
			Keys:        []string{keyQuit},
			Description: "back (quit at the top)",
			ShortHelp:   keyQuit,
			Handler:     handleQuitKey,
			AvailableIn: allViewStates,
			Navigation:  true,
		},
		{
			Keys:        []string{keyEnter},
			Description: "select",
			ShortHelp:   keyEnter,
			Handler:     handleEnterKey,
			AvailableIn: []ViewState{ViewAccounts, ViewLogin, ViewPRList, ViewPipelineList, ViewPipelineRuns, ViewDashboard, ViewNews},
			Navigation:  true,
		},
		{
			Keys:        []string{keySpace},
			Description: "Toggle active",
			ShortHelp:   "space",
			Handler:     handleSpaceKey,
			AvailableIn: []ViewState{ViewAccounts},
		},
		{
			Keys:        []string{keySpace},
			Description: "toggle",
			ShortHelp:   "space",
			Handler:     handleSpaceKey,
			AvailableIn: []ViewState{ViewLogin},
			Navigation:  true,
		},
		{
			Keys:        []string{keyFocusPaneOut, keyFocusPaneIn, keyToggleSidePane},
			Description: "switch button",
			ShortHelp:   "←/→",
			Handler:     handleLoginButtonKey,
			AvailableIn: []ViewState{ViewLogin},
			Navigation:  true,
		},
		{
			Keys:        []string{keyBackspace, keyBack},
			Description: "back",
			ShortHelp:   keyBack,
			Handler:     handleBackKey,
			AvailableIn: []ViewState{ViewPRList, ViewPRInspect, ViewPipelineList, ViewPipelineRuns, ViewPipelineRun, ViewDashboard, ViewNews},
			Navigation:  true,
		},
		{
			Keys:        []string{keyUp, keyUpVim},
			Description: "navigate",
			ShortHelp:   keyDownVim + "/" + keyUpVim,
			Handler:     handleUpKey,
			AvailableIn: allViewStates,
			Navigation:  true,
		},
		{
			Keys:        []string{keyDown, keyDownVim},
			Description: "navigate",
			ShortHelp:   keyDownVim + "/" + keyUpVim,
			Handler:     handleDownKey,
			AvailableIn: allViewStates,
			Navigation:  true,
		},
		{
			Keys:        []string{keyFocusPaneIn},
			Description: "focus pane",
			ShortHelp:   "→/←",
			Handler:     handleFocusPaneInKey,
			AvailableIn: paneViewStates,
			Navigation:  true,
		},
		{
			Keys:        []string{keyFocusPaneOut},
			Description: "focus pane",
			ShortHelp:   "→/←",
			Handler:     handleFocusPaneOutKey,
			AvailableIn: paneViewStates,
			Navigation:  true,
		},
		{
			Keys:        []string{keyFilter},
			Description: "filter",
			ShortHelp:   keyFilter,
			Handler:     handleFilterKey,
			AvailableIn: []ViewState{ViewPRList, ViewPipelineList, ViewPipelineRuns, ViewNews},
			Navigation:  true,
		},
		{
			Keys:        []string{keySearch},
			Description: "search",
			ShortHelp:   keySearch,
			Handler:     handleSearchKey,
			AvailableIn: []ViewState{ViewPipelineLog, ViewPRInspect},
			Navigation:  true,
		},
		{
			Keys:        []string{keyTop},
			Description: "top/bottom",
			ShortHelp:   keyTop + "/" + keyBottom,
			Handler:     handleLogTopKey,
			AvailableIn: []ViewState{ViewPipelineLog},
			Navigation:  true,
		},
		{
			Keys:        []string{keyBottom},
			Description: "top/bottom",
			ShortHelp:   keyTop + "/" + keyBottom,
			Handler:     handleLogBottomKey,
			AvailableIn: []ViewState{ViewPipelineLog},
			Navigation:  true,
		},
		{
			Keys:        []string{keyPageUp},
			Description: "page",
			ShortHelp:   "pgup/pgdn",
			Handler:     handleLogPageUpKey,
			AvailableIn: []ViewState{ViewPipelineLog},
			Navigation:  true,
		},
		{
			Keys:        []string{keyPageDown},
			Description: "page",
			ShortHelp:   "pgup/pgdn",
			Handler:     handleLogPageDownKey,
			AvailableIn: []ViewState{ViewPipelineLog},
			Navigation:  true,
		},
		{
			Keys:        []string{keyHalfPageUp},
			Description: "half page",
			ShortHelp:   keyHalfPageUp + "/" + keyHalfPageDown,
			Handler:     handleHalfPageUpKey,
			AvailableIn: allViewStates,
			Navigation:  true,
		},
		{
			Keys:        []string{keyHalfPageDown},
			Description: "half page",
			ShortHelp:   keyHalfPageUp + "/" + keyHalfPageDown,
			Handler:     handleHalfPageDownKey,
			AvailableIn: allViewStates,
			Navigation:  true,
		},
		{
			Keys:        []string{keyHelp},
			Description: "help",
			ShortHelp:   keyHelp,
			Handler:     handleHelpKey,
			AvailableIn: allViewStates,
			Navigation:  true,
		},
		{
			Keys:        []string{keyEsc},
			Description: "cancel/back",
			ShortHelp:   keyEsc,
			Handler:     handleEscKey,
			AvailableIn: allViewStates,
			Navigation:  true,
		},
		{
			Keys:        []string{keyCommandMode},
			Description: "command",
			ShortHelp:   keyCommandMode,
			Handler:     handleColonKey,
			AvailableIn: allViewStates,
			Navigation:  true,
		},
		{
			Keys:        []string{pat.KeyAdd},
			Description: "Add account",
			ShortHelp:   pat.KeyAdd,
			Handler:     handleAddKey,
			AvailableIn: []ViewState{ViewAccounts},
		},
		{
			Keys:        []string{keyDisconnect, pat.KeyDelete},
			Description: "Disconnect / delete",
			ShortHelp:   keyDisconnect,
			Handler:     handleDeleteKey,
			AvailableIn: []ViewState{ViewAccounts},
		},
		{
			Keys:        []string{keyReauthenticate},
			Description: "Sign in again / replace token",
			ShortHelp:   keyReauthenticate,
			Handler:     handleReauthenticateKey,
			AvailableIn: []ViewState{ViewAccounts},
		},
		{
			Keys:        []string{pat.KeyEdit},
			Description: "Edit PAT",
			ShortHelp:   pat.KeyEdit,
			Handler:     handleEditKey,
			AvailableIn: []ViewState{ViewAccounts},
		},
		{
			Keys:        []string{pat.KeyReveal},
			Description: "Reveal / hide token",
			ShortHelp:   pat.KeyReveal,
			Handler:     handleRevealKey,
			AvailableIn: []ViewState{ViewAccounts},
		},
		{
			Keys:        []string{keySetPrimary},
			Description: "Make primary",
			ShortHelp:   keySetPrimary,
			Handler:     handleSetPrimaryKey,
			AvailableIn: []ViewState{ViewAccounts},
		},
		{
			Keys:        []string{keyToggleSidePane},
			Description: "next pane",
			ShortHelp:   keyToggleSidePane,
			Handler:     handleDashboardNextPaneKey,
			AvailableIn: []ViewState{ViewDashboard},
			Navigation:  true,
		},
		{
			Keys:        []string{keyPrevPane},
			Description: "previous pane",
			ShortHelp:   keyPrevPane,
			Handler:     handleDashboardPrevPaneKey,
			AvailableIn: []ViewState{ViewDashboard},
			Navigation:  true,
		},
		{
			Keys:        []string{keyFocusPaneIn},
			Description: "pane beside",
			ShortHelp:   "→/←",
			Handler:     handleDashboardRightKey,
			AvailableIn: []ViewState{ViewDashboard},
			Navigation:  true,
		},
		{
			Keys:        []string{keyFocusPaneOut},
			Description: "pane beside",
			ShortHelp:   "→/←",
			Handler:     handleDashboardLeftKey,
			AvailableIn: []ViewState{ViewDashboard},
			Navigation:  true,
		},
		{
			Keys:        []string{keyDashboard},
			Description: "Dashboard",
			ShortHelp:   keyDashboard,
			Handler:     handleDashboardKey,
			AvailableIn: []ViewState{ViewPRList, ViewNews},
		},
		{
			Keys:        []string{keyNews},
			Description: "News",
			ShortHelp:   keyNews,
			Handler:     handleNewsKey,
			AvailableIn: []ViewState{ViewPRList, ViewDashboard},
		},
		{
			Keys:        []string{keyClosedPRs},
			Description: "Open/closed PRs",
			ShortHelp:   keyClosedPRs,
			Handler:     handleToggleClosedPRsKey,
			AvailableIn: []ViewState{ViewPRList},
		},
		{
			Keys:        []string{keyMergeRuns},
			Description: "Runs of the merge",
			ShortHelp:   keyMergeRuns,
			Handler:     handleMergeRunsKey,
			AvailableIn: []ViewState{ViewPRList},
		},
		{
			Keys:        []string{keyToggleSidePane},
			Description: "Toggle details pane",
			ShortHelp:   keyToggleSidePane,
			Handler:     handleTogglePreviewKey,
			AvailableIn: paneViewStates,
		},
		{
			Keys:        []string{keyToggleTopBar},
			Description: "Toggle top bar",
			ShortHelp:   keyToggleTopBar,
			Handler:     handleToggleTopBarKey,
			AvailableIn: allViewStates,
			Navigation:  true,
		},
		{
			Keys:        []string{keyToggleSidePane},
			Description: "Work items pane",
			ShortHelp:   keyToggleSidePane,
			Handler:     handleTogglePreviewKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyLinkWorkItem},
			Description: "Link work item",
			ShortHelp:   keyLinkWorkItem,
			Handler:     handleLinkWorkItemKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyRefresh},
			Description: "Refresh",
			ShortHelp:   keyRefresh,
			Handler:     handleRefreshKey,
			AvailableIn: []ViewState{ViewPRList, ViewPipelineList, ViewPipelineRuns, ViewPipelineRun, ViewPipelineLog, ViewDashboard, ViewNews},
		},
		{
			Keys:        []string{keyOpenBrowser},
			Description: "Open in browser",
			ShortHelp:   keyOpenBrowser,
			Handler:     handleOpenBrowserKey,
			AvailableIn: []ViewState{ViewLogin, ViewPRList, ViewPRInspect, ViewPipelineList, ViewPipelineRuns, ViewPipelineRun, ViewPipelineLog, ViewDashboard, ViewNews},
		},
		{
			Keys:        []string{keyNextFile},
			Description: "Next/previous file (n/N: match while searching)",
			ShortHelp:   keyNextFile + "/" + keyPrevFile,
			Handler:     handleNextFileOrMatchKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyFocusPaneIn},
			Description: "Next/previous file",
			Handler:     handleNextFileKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keySpace},
			Description: "Find file (space space)",
			ShortHelp:   "␣␣",
			Handler:     handleDiffLeaderKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyPrevFile, keyFocusPaneOut},
			Description: "Next/previous file",
			ShortHelp:   keyNextFile + "/" + keyPrevFile,
			Handler:     handlePrevFileKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyViewDiff},
			Description: "View diff",
			ShortHelp:   keyViewDiff,
			Handler:     handleViewDiffKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyComments},
			Description: "View comments",
			ShortHelp:   keyComments,
			Handler:     handleViewCommentsKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyApprove},
			Description: "Approve PR",
			ShortHelp:   keyApprove,
			Handler:     handleApproveKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyRequestChange},
			Description: "Request changes",
			ShortHelp:   keyRequestChange,
			Handler:     handleRequestChangesKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			// In the diff enter opens the review box in comment mode, which posts the queued inline
			// comments without a vote; in the commit list it still opens the selected commit.
			Keys:        []string{keyEnter},
			Description: "Post comments (no vote)",
			ShortHelp:   keyEnter,
			Handler:     handleEnterKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyMerge},
			Description: "Merge PR",
			ShortHelp:   keyMerge,
			Handler:     handleMergeKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyToggleDraft},
			Description: "Toggle draft",
			ShortHelp:   keyToggleDraft,
			Handler:     handleToggleDraftKey,
			AvailableIn: []ViewState{ViewPRInspect, ViewPRList, ViewDashboard},
			Available:   isOwnOpenPR,
		},
		{
			Keys:        []string{keyInlineComment},
			Description: "Inline comment on line",
			ShortHelp:   keyInlineComment,
			Handler:     handleInlineCommentKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyToggleDiff},
			Description: "Toggle diff view mode",
			ShortHelp:   keyToggleDiff,
			Handler:     handleToggleDiffViewKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyCommits},
			Description: "Commits",
			ShortHelp:   keyCommits,
			Handler:     handleCommitsKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyNextChange, keyNextChangeCtrl, keyNextChangeArrow},
			Description: "Next/previous change (run of +/- lines)",
			ShortHelp:   keyNextChange + "/" + keyPrevChange,
			Handler:     changeJumpHandler(true),
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyPrevChange, keyPrevChangeCtrl, keyPrevChangeArrow},
			Description: "Next/previous change (run of +/- lines)",
			ShortHelp:   keyNextChange + "/" + keyPrevChange,
			Handler:     changeJumpHandler(false),
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyBottom},
			Description: "Go to line ([n]gg), top (gg), bottom (G)",
			ShortHelp:   "[n]gg/G",
			Handler:     handleDiffBottomKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyWhitespace},
			Description: "Hide/show whitespace changes",
			ShortHelp:   keyWhitespace,
			Handler:     handleWhitespaceKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyFileFilter},
			Description: "Filter files by extension",
			ShortHelp:   keyFileFilter,
			Handler:     handleFileFilterKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyExcludedFiles},
			Description: "Hide/show excluded files",
			ShortHelp:   keyExcludedFiles,
			Handler:     handleExcludedFilesKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyYankFile},
			Description: "Yank current file diff",
			ShortHelp:   keyYankFile,
			Handler:     handleYankCurrentFileKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyYank},
			Description: "Copy PR link",
			ShortHelp:   keyYank + keyYankPRLink,
			Handler:     handleYankPrefixKey,
			AvailableIn: []ViewState{ViewPRList, ViewDashboard, ViewNews},
		},
		{
			Keys:        []string{keyColorPrefix},
			Description: "Color PR (0 clears)",
			ShortHelp:   colorShortHelp,
			Handler:     handleColorPrefixKey,
			AvailableIn: []ViewState{ViewPRList, ViewDashboard},
		},
		{
			Keys:        []string{keyNewPRPrefix},
			Description: "New pull request",
			ShortHelp:   keyNewPRPrefix + keyNewPR,
			Handler:     handleNewPRPrefixKey,
			AvailableIn: []ViewState{ViewPRList, ViewDashboard},
		},
		{
			Keys:        []string{keyYank},
			Description: "Copy step log / run logs",
			ShortHelp:   keyYank + keyYankStepLog + "/" + keyYank + keyYankRunLogs,
			Handler:     handleYankPrefixKey,
			AvailableIn: []ViewState{ViewPipelineLog},
		},
		{
			Keys:        []string{keyYankAll},
			Description: "Yank all files diff",
			ShortHelp:   keyYankAll,
			Handler:     handleYankAllFilesKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyEdit},
			Description: "Edit PR description",
			ShortHelp:   keyEdit,
			Handler:     handleEditDescriptionKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keySubmitReview},
			Description: "Submit review",
			ShortHelp:   keySubmitReview,
			Handler:     handleReviewSubmitKey,
			AvailableIn: []ViewState{ViewPRInspect},
		},
		{
			Keys:        []string{keyLinkRepo},
			Description: "Link to local repo",
			ShortHelp:   keyLinkRepo,
			Handler:     handleLinkKey,
			AvailableIn: []ViewState{ViewPRInspect, ViewPRList, ViewDashboard},
		},
		{
			Keys:        []string{keyCheckout},
			Description: "Checkout branch",
			ShortHelp:   keyCheckout,
			Handler:     handleCheckoutKey,
			AvailableIn: []ViewState{ViewPRInspect, ViewPRList, ViewDashboard},
			Available:   hasLinkedRepo,
		},
		{
			Keys:        []string{keyOpenLocation},
			Description: "Open local repo folder",
			ShortHelp:   keyOpenLocation,
			Handler:     handleOpenFolderKey,
			AvailableIn: []ViewState{ViewPRInspect, ViewPRList, ViewDashboard},
			Available:   hasLinkedRepo,
		},
		{
			Keys:        []string{keyPull},
			Description: "Pull latest changes",
			ShortHelp:   keyPull,
			Handler:     handlePullKey,
			AvailableIn: []ViewState{ViewPRInspect, ViewPRList, ViewDashboard},
			Available:   hasLinkedRepo,
		},
		{
			Keys:        []string{keyApprove},
			Description: "Approve stage",
			ShortHelp:   keyApprove,
			Handler:     handleApproveStageKey,
			AvailableIn: []ViewState{ViewPipelineRun},
		},
		{
			Keys:        []string{keyReject},
			Description: "Reject stage",
			ShortHelp:   keyReject,
			Handler:     handleRejectStageKey,
			AvailableIn: []ViewState{ViewPipelineRun},
		},
		{
			Keys:        []string{keyLogs},
			Description: "Logs",
			ShortHelp:   keyLogs,
			Handler:     handleLogsKey,
			AvailableIn: []ViewState{ViewPipelineRun},
		},
		{
			Keys:        []string{keyRetry},
			Description: "Retry run",
			ShortHelp:   keyRetry,
			Handler:     handleRetryKey,
			AvailableIn: []ViewState{ViewPipelineRuns, ViewPipelineRun, ViewPipelineLog},
		},
		{
			Keys:        []string{keyTrigger},
			Description: "Run pipeline",
			ShortHelp:   keyTrigger,
			Handler:     handleTriggerKey,
			AvailableIn: []ViewState{ViewPipelineList, ViewPipelineRuns},
		},
		{
			Keys:        []string{keyFollow},
			Description: "Follow log",
			ShortHelp:   keyFollow,
			Handler:     handleFollowKey,
			AvailableIn: []ViewState{ViewPipelineLog},
		},
		{
			Keys:        []string{keyNextMatch},
			Description: "Next/previous match",
			ShortHelp:   keyNextMatch + "/" + keyPrevMatch,
			Handler:     handleNextMatchKey,
			AvailableIn: []ViewState{ViewPipelineLog},
		},
		{
			Keys:        []string{keyPrevMatch},
			Description: "Next/previous match",
			ShortHelp:   keyNextMatch + "/" + keyPrevMatch,
			Handler:     handlePrevMatchKey,
			AvailableIn: []ViewState{ViewPipelineLog, ViewPRInspect},
		},
		{
			Keys:        []string{keyNextError},
			Description: "Next/previous error",
			ShortHelp:   keyNextError + "/" + keyPrevError,
			Handler:     logLevelJumpHandler(domain.LogLineError, true),
			AvailableIn: []ViewState{ViewPipelineLog},
		},
		{
			Keys:        []string{keyPrevError},
			Description: "Next/previous error",
			ShortHelp:   keyNextError + "/" + keyPrevError,
			Handler:     logLevelJumpHandler(domain.LogLineError, false),
			AvailableIn: []ViewState{ViewPipelineLog},
		},
		{
			Keys:        []string{keyNextWarning},
			Description: "Next/previous warning",
			ShortHelp:   keyNextWarning + "/" + keyPrevWarning,
			Handler:     logLevelJumpHandler(domain.LogLineWarning, true),
			AvailableIn: []ViewState{ViewPipelineLog},
		},
		{
			Keys:        []string{keyPrevWarning},
			Description: "Next/previous warning",
			ShortHelp:   keyNextWarning + "/" + keyPrevWarning,
			Handler:     logLevelJumpHandler(domain.LogLineWarning, false),
			AvailableIn: []ViewState{ViewPipelineLog},
		},
		{
			Keys:        []string{keyFold},
			Description: "Fold/unfold",
			ShortHelp:   keyFold,
			Handler:     handleFoldKey,
			AvailableIn: []ViewState{ViewPipelineList},
		},
		{
			Keys:        []string{keyFavoritesOnly},
			Description: "Favorites only",
			ShortHelp:   keyFavoritesOnly,
			Handler:     handleFavoritesOnlyKey,
			AvailableIn: []ViewState{ViewPipelineList, ViewPRList},
		},
		{
			Keys:        []string{keyAutoRefresh},
			Description: "Toggle auto-refresh",
			ShortHelp:   keyAutoRefresh,
			Handler:     handleAutoRefreshKey,
			AvailableIn: []ViewState{ViewPRList, ViewPipelineList, ViewPipelineRuns, ViewPipelineRun, ViewDashboard, ViewNews},
		},
		{
			Keys:        []string{keyFoldAll},
			Description: "Fold/unfold all",
			ShortHelp:   keyFoldAll,
			Handler:     handleFoldAllKey,
			AvailableIn: []ViewState{ViewPipelineList},
		},
		{
			Keys:        []string{keyFavorite},
			Description: "Toggle favorite",
			ShortHelp:   keyFavorite,
			Handler:     handleFavoriteKey,
			AvailableIn: []ViewState{ViewPipelineList, ViewPipelineRuns, ViewPipelineRun, ViewPRList, ViewDashboard},
		},
	}
}

// registerPipelineSortBindings binds the number keys to the pipeline list's sort modes.
func (cr *CommandRegistry) registerPipelineSortBindings() {
	cr.registerSortBindings(ViewPipelineList, "Sort (fav/proj/repo/name/run/status)", len(domain.PipelineSortModes), func(i int) (string, KeyHandler) {
		mode := domain.PipelineSortModes[i]
		return views.PipelineSortModeLabel(mode), sortPipelinesHandler(mode)
	})
}

// registerPRSortBindings binds the number keys to the PR list's sort modes.
func (cr *CommandRegistry) registerPRSortBindings() {
	cr.registerSortBindings(ViewPRList, "Sort (def/new/name/ticket/repo/author/color)", len(domain.PRSortModes), func(i int) (string, KeyHandler) {
		mode := domain.PRSortModes[i]
		return views.PRSortModeLabel(mode), sortPRsHandler(mode)
	})
}

// registerSortBindings binds the number keys 0..count-1 to sort modes. Only the first binding carries
// a ShortHelp so the top bar shows a single "<0-n> Sort" hint instead of one per mode.
func (cr *CommandRegistry) registerSortBindings(view ViewState, summary string, count int, mode func(int) (string, KeyHandler)) {
	for i := range count {
		label, handler := mode(i)
		binding := &KeyBinding{
			Keys:        []string{strconv.Itoa(i)},
			Description: "Sort " + label,
			Handler:     handler,
			AvailableIn: []ViewState{view},
		}
		if i == 0 {
			binding.Description = summary
			binding.ShortHelp = fmt.Sprintf("0-%d", count-1)
		}
		cr.keyBindings = append(cr.keyBindings, binding)
	}
}

// registerDiffCountBindings binds the digits that count a vim motion in the diff, like 10gg. They
// carry no ShortHelp; the G binding's "[n]gg/G" hint covers them.
func (cr *CommandRegistry) registerDiffCountBindings() {
	for digit := range diffCountDigits {
		cr.keyBindings = append(cr.keyBindings, &KeyBinding{
			Keys:        []string{strconv.Itoa(digit)},
			Description: "Line count for gg/G",
			Handler:     diffCountHandler(digit),
			AvailableIn: []ViewState{ViewPRInspect},
		})
	}
}

func diffCountHandler(digit int) KeyHandler {
	return func(m Model) (Model, tea.Cmd) {
		if m.prInspect.GetMode() == views.PRInspectModeDiff {
			m.prInspect.PushMotionDigit(digit)
		}
		return m, nil
	}
}

// isDiffMotionKey reports the keys that continue a vim motion in the diff; any other key drops a
// half-typed one.
func isDiffMotionKey(key string) bool {
	if key == keyTop || key == keyBottom || key == keySpace {
		return true
	}
	digit, err := strconv.Atoi(key)
	return err == nil && digit >= 0 && digit < diffCountDigits
}

const noMoreChangesMessage = "No more changes"

func changeJumpHandler(forward bool) KeyHandler {
	return func(m Model) (Model, tea.Cmd) {
		if m.prInspect.GetMode() != views.PRInspectModeDiff {
			return m, nil
		}
		jump := m.prInspect.PrevChange
		if forward {
			jump = m.prInspect.NextChange
		}
		return m.jumpOrReport(jump, noMoreChangesMessage)
	}
}

func handleDiffBottomKey(m Model) (Model, tea.Cmd) {
	if m.prInspect.GetMode() == views.PRInspectModeDiff {
		m.prInspect.PressShiftG()
	}
	return m, nil
}

func sortPipelinesHandler(mode domain.PipelineSortMode) KeyHandler {
	return func(m Model) (Model, tea.Cmd) {
		return m.setPipelineSortMode(mode)
	}
}

func sortPRsHandler(mode domain.PRSortMode) KeyHandler {
	return func(m Model) (Model, tea.Cmd) {
		return m.setPRSortMode(mode)
	}
}

func (cr *CommandRegistry) ExecuteCommand(m Model, cmdName string, args []string) (Model, tea.Cmd) {
	cmdName = strings.TrimSpace(cmdName)
	if cmdName == "" {
		return m, nil
	}

	if command, ok := cr.commands[cmdName]; ok && command.Name == helpCommand {
		m.statusBar.SetMessage(cr.GenerateHelpText(), false)
		return m, nil
	}

	cmd, exists := cr.commands[cmdName]
	if !exists {
		m.statusBar.SetMessage(fmt.Sprintf("Unknown command: %s (try :help)", cmdName), true)
		return m, nil
	}

	if cmd.Handler == nil {
		m.statusBar.SetMessage(fmt.Sprintf("Command not implemented: %s", cmdName), false)
		return m, nil
	}

	return cmd.Handler(m, args)
}

// Resolve finds a command by its name or one of its aliases.
func (cr *CommandRegistry) Resolve(name string) (*Command, bool) {
	command, ok := cr.commands[name]
	return command, ok
}

func (cr *CommandRegistry) HandleKey(m Model, key string) (Model, tea.Cmd, bool) {
	for _, kb := range cr.keyBindings {
		if !isInViews(m.state, kb.AvailableIn) {
			continue
		}
		for _, k := range kb.Keys {
			if k == key {
				newModel, cmd := kb.Handler(m)
				return newModel, cmd, true
			}
		}
	}
	return m, nil, false
}

func (cr *CommandRegistry) GenerateHelpText() string {
	var parts []string
	seen := make(map[string]bool)

	for name, cmd := range cr.commands {
		if name != cmd.Name {
			continue
		}
		if seen[cmd.Name] {
			continue
		}
		seen[cmd.Name] = true

		nameWithAliases := ":" + cmd.Name
		if len(cmd.Aliases) > 0 {
			nameWithAliases += "/:" + strings.Join(cmd.Aliases, "/:")
		}
		if cmd.Description != "" {
			nameWithAliases += " (" + cmd.Description + ")"
		}
		parts = append(parts, nameWithAliases)
	}

	slices.Sort(parts)
	return "Commands: " + strings.Join(parts, " | ")
}

// GetContextualShortcuts lists the actions of m's view for the top bar.
func (cr *CommandRegistry) GetContextualShortcuts(m Model) []kit.Shortcut {
	var shortcuts []kit.Shortcut
	for _, kb := range cr.visibleBindings(m.state, false, func(kb *KeyBinding) bool { return kb.Available == nil || kb.Available(m) }) {
		shortcuts = append(shortcuts, kit.Shortcut{Key: kb.ShortHelp, Description: kb.Description})
	}
	return shortcuts
}

// NavigationHelp lists the view's navigation keys for the status bar help line.
func (cr *CommandRegistry) NavigationHelp(state ViewState) string {
	var hints []string
	for _, kb := range cr.visibleBindings(state, true, func(*KeyBinding) bool { return true }) {
		hints = append(hints, kb.ShortHelp+": "+kb.Description)
	}
	return strings.Join(hints, helpSeparator)
}

// visibleBindings returns one binding per hint, in registration order, that is either a
// navigation binding or an action binding as navigation asks.
func (cr *CommandRegistry) visibleBindings(state ViewState, navigation bool, available func(*KeyBinding) bool) []*KeyBinding {
	var bindings []*KeyBinding
	seen := make(map[string]bool)

	for _, kb := range cr.keyBindings {
		if kb.Navigation != navigation || !isInViews(state, kb.AvailableIn) {
			continue
		}
		if !available(kb) {
			continue
		}
		if kb.Description == "" || kb.ShortHelp == "" || seen[kb.ShortHelp] {
			continue
		}
		seen[kb.ShortHelp] = true
		bindings = append(bindings, kb)
	}
	return bindings
}

func (cr *CommandRegistry) GetAutocompleteSuggestion(input string, state ViewState) string {
	input = strings.ToLower(input)
	var matches []string

	for name, cmd := range cr.commands {
		if name != cmd.Name {
			continue
		}
		if !isInViews(state, cmd.AvailableIn) {
			continue
		}

		if strings.HasPrefix(strings.ToLower(cmd.Name), input) {
			matches = append(matches, cmd.Name)
		}
	}

	if len(matches) == 1 {
		return matches[0]
	}

	return ""
}

const commentsMarkdownFilePattern = "lgtmfaster-pr-%d-comments-*.md"

func isInViews(state ViewState, states []ViewState) bool {
	for _, s := range states {
		if s == state {
			return true
		}
	}
	return false
}

// handlePRCommand lists the pull requests, or with a "<repository>:<branch>" argument opens the form
// for a new one from that branch.
func handlePRCommand(m Model, args []string) (Model, tea.Cmd) {
	if len(m.providers) == 0 {
		m.statusBar.SetMessage(noActiveAccountMessage, true)
		return m, nil
	}
	if len(args) > 0 {
		return m.startNewPR(strings.Join(args, " "))
	}
	m.prListView.ShowClosed(false)
	return m.showPRList(), m.loadPRsWithCache()
}

// inspectPR opens a pull request in the inspect view and loads its details, diff and comments.
func (m Model) inspectPR(pr domain.PullRequest) (Model, tea.Cmd) {
	if m.state != ViewPRInspect {
		m.prInspectOrigin = m.state
	}
	m.state = ViewPRInspect
	m.markPRViewed(pr)
	m.topBar.SetCommentThreads(nil)
	m = m.startMergeConflictCheck(pr)
	m.prInspect.ClosePreview()
	m.prInspect.SwitchToDescription()
	m.topBar.SetContext(pr.Repository.FullName, fmt.Sprintf("%d", pr.Number))
	m.topBar.SetView(components.ViewNamePRDescription)
	m.updateShortcuts()
	return m, tea.Batch(
		m.loadPRDetail(pr),
		m.loadDiff(pr),
		m.loadComments(pr),
	)
}

func handlePipelinesCommand(m Model, args []string) (Model, tea.Cmd) {
	return m.openPipelineList()
}

func handleLogsCommand(m Model, args []string) (Model, tea.Cmd) {
	m.logsView.Activate()
	return m, nil
}

func handleQuitCommand(m Model, args []string) (Model, tea.Cmd) {
	return m.quit()
}

func handleQuitKey(m Model) (Model, tea.Cmd) {
	if m.state == ViewAccounts {
		return m.quit()
	}
	if m.state == ViewLogin {
		if m.loginView.IsWelcome() && m.loginView.Step() == views.LoginStepChooseProvider {
			return m.quit()
		}
		return m.cancelLoginStep()
	}

	newModel, cmd := m.navigateBack()
	return newModel.(Model), cmd
}

func handleSpaceKey(m Model) (Model, tea.Cmd) {
	switch m.state {
	case ViewAccounts:
		return m.handleAccountToggle()
	case ViewLogin:
		m.loginView.ToggleOrganization()
	}
	return m, nil
}

func handleLoginButtonKey(m Model) (Model, tea.Cmd) {
	m.loginView.NextButton()
	return m, nil
}

func handleEnterKey(m Model) (Model, tea.Cmd) {
	switch m.state {
	case ViewAccounts:
		return m.handleAccountsContinue()
	case ViewLogin:
		return m.handleLoginEnter()
	case ViewPRList:
		if pr := m.prListView.GetSelectedPR(); pr != nil {
			return m.inspectPR(*pr)
		}
	case ViewDashboard:
		if pr := m.dashboardView.GetSelectedPR(); pr != nil {
			return m.inspectPR(*pr)
		}
		if run := m.dashboardView.GetSelectedRun(); run != nil {
			return m.enterPipelineRun(*run)
		}
	case ViewNews:
		if pr := m.newsView.GetSelectedPR(); pr != nil {
			return m.inspectPR(*pr)
		}
		if run := m.newsView.GetSelectedRun(); run != nil {
			return m.enterPipelineRun(*run)
		}
	case ViewPRInspect:
		switch m.prInspect.GetMode() {
		case views.PRInspectModeCommits:
			return m.openSelectedCommit()
		case views.PRInspectModeDiff:
			if m.prInspect.ViewingCommit() != nil {
				m.statusBar.SetMessage(commitCommentsBlockedMessage, true)
				return m, nil
			}
			m.reviewView.Activate(views.ReviewModeComment)
		}
		return m, nil
	case ViewPipelineList:
		if run := m.pipelineListView.GetSelectedRun(); run != nil {
			return m.enterPipelineRun(*run)
		}
		if pipeline := m.pipelineListView.GetSelectedPipeline(); pipeline != nil {
			return m.enterPipelineRuns(*pipeline)
		}
		m.pipelineListView.ToggleSelected()
		return m, m.loadPipelinePreview()
	case ViewPipelineRuns:
		if run := m.pipelineRunsView.GetSelectedRun(); run != nil {
			return m.enterPipelineRun(*run)
		}
	}
	return m, nil
}

func handleBackKey(m Model) (Model, tea.Cmd) {
	newModel, cmd := m.navigateBack()
	return newModel.(Model), cmd
}

func handleUpKey(m Model) (Model, tea.Cmd) {
	var cmd tea.Cmd
	if m.scrollFocusedPane(-paneScrollStep) {
		return m, nil
	}
	switch m.state {
	case ViewAccounts:
		m.accountsView.MoveUp()
	case ViewLogin:
		m.loginView.MoveUp()
	case ViewPRList:
		m.prListView.MoveUp()
		cmd = m.loadPRListDetails()
	case ViewDashboard:
		m.dashboardView.MoveUp()
	case ViewNews:
		m.newsView.MoveUp()
	case ViewPRInspect:
		if m.prInspect.GetMode() == views.PRInspectModeCommits {
			m.prInspect.MoveCommitUp()
			return m, nil
		}
		if m.prInspect.GetMode() == views.PRInspectModeDiff {
			m.prInspect.PrevLine()
			return m, nil
		}
		cmd = m.prInspect.Update(tea.KeyMsg{Type: tea.KeyUp})
	case ViewPipelineList:
		m.pipelineListView.MoveUp()
		cmd = m.loadPipelinePreview()
	case ViewPipelineRuns:
		m.pipelineRunsView.MoveUp()
		cmd = m.loadPipelinePreview()
	case ViewPipelineRun:
		m.pipelineRunView.MoveUp()
	case ViewPipelineLog:
		m.pipelineLogView.MoveUp()
		cmd = m.loadPendingLogLines()
	}
	return m, cmd
}

func handleDownKey(m Model) (Model, tea.Cmd) {
	var cmd tea.Cmd
	if m.scrollFocusedPane(paneScrollStep) {
		return m, nil
	}
	switch m.state {
	case ViewAccounts:
		m.accountsView.MoveDown()
	case ViewLogin:
		m.loginView.MoveDown()
	case ViewPRList:
		m.prListView.MoveDown()
		cmd = m.loadPRListDetails()
	case ViewDashboard:
		m.dashboardView.MoveDown()
	case ViewNews:
		m.newsView.MoveDown()
	case ViewPRInspect:
		if m.prInspect.GetMode() == views.PRInspectModeCommits {
			m.prInspect.MoveCommitDown()
			return m, nil
		}
		if m.prInspect.GetMode() == views.PRInspectModeDiff {
			m.prInspect.NextLine()
			return m, nil
		}
		cmd = m.prInspect.Update(tea.KeyMsg{Type: tea.KeyDown})
	case ViewPipelineList:
		m.pipelineListView.MoveDown()
		cmd = m.loadPipelinePreview()
	case ViewPipelineRuns:
		m.pipelineRunsView.MoveDown()
		cmd = m.loadPipelinePreview()
	case ViewPipelineRun:
		m.pipelineRunView.MoveDown()
	case ViewPipelineLog:
		m.pipelineLogView.MoveDown()
		cmd = m.loadPendingLogLines()
	}
	return m, cmd
}

func handleHalfPageUpKey(m Model) (Model, tea.Cmd) {
	return m.moveHalfPage(handleUpKey)
}

func handleHalfPageDownKey(m Model) (Model, tea.Cmd) {
	return m.moveHalfPage(handleDownKey)
}

// moveHalfPage repeats a one-row move over half the content area, like vim's ctrl+u/ctrl+d. Every
// step's command is kept, since a step may mark details as requested that its command loads.
func (m Model) moveHalfPage(move KeyHandler) (Model, tea.Cmd) {
	steps := max(m.contentHeight()/2, 1)
	cmds := make([]tea.Cmd, 0, steps)
	for range steps {
		var cmd tea.Cmd
		m, cmd = move(m)
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func handleHelpKey(m Model) (Model, tea.Cmd) {
	return m.commandRegistry.ExecuteCommand(m, helpCommand, nil)
}

func handleAddKey(m Model) (Model, tea.Cmd) {
	return m.openLogin(false, "")
}

func handleEditKey(m Model) (Model, tea.Cmd) {
	return m.handleEditAccount()
}

func handleRevealKey(m Model) (Model, tea.Cmd) {
	return m.handleRevealToken()
}

func handleDeleteKey(m Model) (Model, tea.Cmd) {
	return m.handleBeginDisconnect()
}

func handleReauthenticateKey(m Model) (Model, tea.Cmd) {
	return m.handleReauthenticate()
}

func handleSetPrimaryKey(m Model) (Model, tea.Cmd) {
	return m.handleSetPrimaryAccount()
}

func handleRefreshKey(m Model) (Model, tea.Cmd) {
	if m.state == ViewPRList && m.prListView.IsShowingClosed() {
		return m.reloadClosedPRs()
	}
	if m.state == ViewPRList {
		m.loadingState = LoadingState{}
		m.prCache = nil
		return m, m.loadPRsStreaming()
	}
	if isPipelineView(m.state) {
		return m.refreshPipelineView()
	}
	if m.state == ViewDashboard {
		return m.refreshDashboard()
	}
	if m.state == ViewNews {
		return m.refreshNews()
	}
	return m, nil
}

func handleFilterKey(m Model) (Model, tea.Cmd) {
	switch m.state {
	case ViewPRList:
		m.prListView.ActivateFilter()
	case ViewPipelineList:
		m.pipelineListView.ActivateFilter()
	case ViewPipelineRuns:
		m.pipelineRunsView.ActivateFilter()
	case ViewNews:
		m.newsView.ActivateFilter()
	}
	return m, nil
}

func handleViewDiffKey(m Model) (Model, tea.Cmd) {
	if m.state == ViewPRInspect {
		m.prInspect.SwitchToDiff()
		m.topBar.SetView(components.ViewNamePRDiff)
		m.updateShortcuts()
	}
	return m, nil
}

// handleNextFileKey also serves → in PR inspect, which beside the description focuses the work
// items pane instead.
func handleNextFileKey(m Model) (Model, tea.Cmd) {
	if m.state != ViewPRInspect {
		return m, nil
	}
	switch m.prInspect.GetMode() {
	case views.PRInspectModeDiff:
		m.prInspect.NextFile()
	case views.PRInspectModeDescription:
		return handleFocusPaneInKey(m)
	}
	return m, nil
}

// handleNextFileOrMatchKey is n in PR inspect: the next search match while a search is kept in
// the diff, as in vim, else the next file.
func handleNextFileOrMatchKey(m Model) (Model, tea.Cmd) {
	if search, ok := m.activeTextSearch(); ok && search.SearchQuery() != "" {
		return handleNextMatchKey(m)
	}
	return handleNextFileKey(m)
}

func handlePrevFileKey(m Model) (Model, tea.Cmd) {
	if m.state != ViewPRInspect {
		return m, nil
	}
	switch m.prInspect.GetMode() {
	case views.PRInspectModeDiff:
		m.prInspect.PrevFile()
	case views.PRInspectModeDescription:
		return handleFocusPaneOutKey(m)
	}
	return m, nil
}

func handleViewCommentsKey(m Model) (Model, tea.Cmd) {
	if m.state == ViewPRInspect {
		comments := m.prInspect.GetComments()
		diff := m.prInspect.GetDiff()
		m.commentDetailView.Activate(comments, diff)
		return m, nil
	}
	return m, nil
}

func handleApproveKey(m Model) (Model, tea.Cmd) {
	if m.state == ViewPRInspect {
		m.reviewView.Activate(views.ReviewModeApprove)
		return m, nil
	}
	return m, nil
}

func handleRequestChangesKey(m Model) (Model, tea.Cmd) {
	if m.state == ViewPRInspect {
		m.reviewView.Activate(views.ReviewModeRequestChanges)
		return m, nil
	}
	return m, nil
}

func handleMergeCommand(m Model, args []string) (Model, tea.Cmd) {
	return handleMergeKey(m)
}

func handleMergeKey(m Model) (Model, tea.Cmd) {
	if m.state != ViewPRInspect {
		return m, nil
	}

	pr := m.prInspect.GetPR()
	if pr == nil {
		m.statusBar.SetMessage("No PR selected", true)
		return m, nil
	}

	if pr.Status == domain.PRStatusMerged {
		m.statusBar.SetMessage("PR is already merged", true)
		return m, nil
	}

	if pr.Status != domain.PRStatusOpen {
		m.statusBar.SetMessage("Can only merge open PRs", true)
		return m, nil
	}

	provider := m.getProviderForPR(*pr)
	if provider == nil {
		m.statusBar.SetMessage("No provider available", true)
		return m, nil
	}

	m.mergeView.Activate(pr, provider.GetType())
	return m, nil
}

func handleColonKey(m Model) (Model, tea.Cmd) {
	m.commandBar.Activate()
	return m, nil
}

func handleReviewSubmitKey(m Model) (Model, tea.Cmd) {
	if m.reviewView.IsActive() {
		return m, m.submitReview()
	}
	return m, nil
}

func handleEscKey(m Model) (Model, tea.Cmd) {
	if m.isPaneFocused() {
		return handleFocusPaneOutKey(m)
	}
	if m.state == ViewLogin {
		return m.cancelLoginStep()
	}
	if m.reviewView.IsActive() {
		m.reviewView.Deactivate()
		return m, nil
	}
	if m.state == ViewPRList && m.prListView.GetFilterText() != "" {
		m.prListView.ClearFilter()
		return m, nil
	}
	if m.state == ViewPipelineList && m.pipelineListView.GetFilterText() != "" {
		m.pipelineListView.ClearFilter()
		return m, nil
	}
	if m.state == ViewPipelineRuns && m.pipelineRunsView.GetFilterText() != "" {
		m.pipelineRunsView.ClearFilter()
		return m, nil
	}
	if m.state == ViewNews && m.newsView.GetFilterText() != "" {
		m.newsView.ClearFilter()
		return m, nil
	}
	if search, ok := m.activeTextSearch(); ok && search.SearchQuery() != "" {
		search.ClearSearch()
		return m, nil
	}
	newModel, cmd := m.navigateBack()
	return newModel.(Model), cmd
}

func handleOpenBrowserKey(m Model) (Model, tea.Cmd) {
	if m.state == ViewLogin {
		return m.openLoginBrowser()
	}
	var url string
	target := "PR"

	if pr := m.selectedPR(); pr != nil {
		url = pr.URL
	}
	switch m.state {
	case ViewDashboard:
		if run := m.dashboardView.GetSelectedRun(); run != nil {
			url, target = run.URL, "run"
		}
	case ViewNews:
		if run := m.newsView.GetSelectedRun(); run != nil {
			url, target = run.URL, "run"
		}
	case ViewPipelineList, ViewPipelineRuns, ViewPipelineRun:
		url, target = m.pipelineBrowserTarget()
	}

	if url == "" {
		m.statusBar.SetMessage(fmt.Sprintf("No %s URL available", target), true)
		return m, nil
	}

	if err := kit.OpenURL(url); err != nil {
		m.statusBar.SetMessage(fmt.Sprintf("Failed to open browser: %v", err), true)
		return m, nil
	}

	m.statusBar.SetMessage(fmt.Sprintf("Opening %s in browser...", target), false)
	return m, nil
}

func handleFoldKey(m Model) (Model, tea.Cmd) {
	if m.state != ViewPipelineList {
		return m, nil
	}
	m.pipelineListView.ToggleSelected()
	return m, m.loadPipelinePreview()
}

func handleFoldAllKey(m Model) (Model, tea.Cmd) {
	if m.state != ViewPipelineList {
		return m, nil
	}
	m.pipelineListView.ToggleAll()
	return m, m.loadPipelinePreview()
}

func handleAutoRefreshKey(m Model) (Model, tea.Cmd) {
	return m.toggleAutoRefresh()
}

func handleFavoritesOnlyKey(m Model) (Model, tea.Cmd) {
	if m.state == ViewPRList {
		return m.togglePRFavoritesOnly()
	}
	return m.toggleFavoritesOnly()
}

func handleFavoriteKey(m Model) (Model, tea.Cmd) {
	if isPipelineView(m.state) {
		return m.togglePipelineFavorite()
	}
	return m.togglePRFavorite()
}

func handleLogsKey(m Model) (Model, tea.Cmd) {
	return m.openPipelineLogs()
}

func handleRetryKey(m Model) (Model, tea.Cmd) {
	return m.beginPipelineRetry()
}

func handleTriggerKey(m Model) (Model, tea.Cmd) {
	return m.beginPipelineTrigger()
}

func handleFollowKey(m Model) (Model, tea.Cmd) {
	return m.toggleLogFollow()
}

const (
	noErrorLineMessage   = "No more errors in this step"
	noWarningLineMessage = "No more warnings in this step"
)

func logLevelJumpHandler(level domain.LogLineLevel, forward bool) KeyHandler {
	nothingFound := noWarningLineMessage
	if level == domain.LogLineError {
		nothingFound = noErrorLineMessage
	}
	return func(m Model) (Model, tea.Cmd) {
		return m.jumpOrReport(func() bool { return m.pipelineLogView.JumpToLevel(level, forward) }, nothingFound)
	}
}

func handleLogTopKey(m Model) (Model, tea.Cmd) {
	m.pipelineLogView.ScrollToTop()
	return m, nil
}

func handleLogBottomKey(m Model) (Model, tea.Cmd) {
	m.pipelineLogView.ScrollToBottom()
	return m, nil
}

func handleLogPageUpKey(m Model) (Model, tea.Cmd) {
	m.pipelineLogView.PageUp()
	return m, nil
}

func handleLogPageDownKey(m Model) (Model, tea.Cmd) {
	m.pipelineLogView.PageDown()
	return m, nil
}

func handleApproveStageKey(m Model) (Model, tea.Cmd) {
	return m.beginStageApproval(domain.ApprovalDecisionApprove)
}

func handleRejectStageKey(m Model) (Model, tea.Cmd) {
	return m.beginStageApproval(domain.ApprovalDecisionReject)
}

func handleInlineCommentKey(m Model) (Model, tea.Cmd) {
	if m.state == ViewPRInspect && m.prInspect.GetMode() == views.PRInspectModeDiff {
		if m.prInspect.ViewingCommit() != nil {
			m.statusBar.SetMessage(commitCommentsBlockedMessage, true)
			return m, nil
		}
		if target, ok := m.prInspect.CurrentCommentTarget(); ok {
			m.inlineCommentView.Activate(target)
		}
	}
	return m, nil
}

func handleToggleDiffViewKey(m Model) (Model, tea.Cmd) {
	if m.state == ViewPRInspect && m.prInspect.GetMode() == views.PRInspectModeDiff {
		m.prInspect.ToggleDiffViewMode()
		mode := "full"
		if m.prInspect.GetDiffViewMode() == views.DiffViewModeCompact {
			mode = "compact"
		}
		m.statusBar.SetMessage(fmt.Sprintf("Diff view: %s", mode), false)
	}
	return m, nil
}

func handleYankCurrentFileKey(m Model) (Model, tea.Cmd) {
	if m.state != ViewPRInspect || m.prInspect.GetMode() != views.PRInspectModeDiff {
		return m, nil
	}

	diffText := m.prInspect.GetCurrentFileDiffText()
	if diffText == "" {
		m.statusBar.SetMessage("No diff to copy", true)
		return m, nil
	}

	return m.copyToClipboard(diffText, "current file diff"), nil
}

func handleYankAllFilesKey(m Model) (Model, tea.Cmd) {
	if m.state != ViewPRInspect || m.prInspect.GetMode() != views.PRInspectModeDiff {
		return m, nil
	}

	diffText := m.prInspect.GetAllFilesDiffText()
	if diffText == "" {
		m.statusBar.SetMessage("No diff to copy", true)
		return m, nil
	}

	return m.copyToClipboard(diffText, fmt.Sprintf("diff from %d files", m.prInspect.ShownFileCount())), nil
}

func handleEditDescriptionKey(m Model) (Model, tea.Cmd) {
	if m.state != ViewPRInspect {
		return m, nil
	}

	pr := m.prInspect.GetPR()
	if pr == nil {
		m.statusBar.SetMessage("No PR selected", true)
		return m, nil
	}

	if pr.Category != domain.PRCategoryAuthored {
		m.statusBar.SetMessage("Can only edit description on your own PRs", true)
		return m, nil
	}

	m.descriptionEditView.Activate(pr.Description)
	return m, nil
}

func handleLinkCommand(m Model, args []string) (Model, tea.Cmd) {
	return m.openLinkDialog(strings.Join(args, " ")), nil
}

func handleReposCommand(m Model, args []string) (Model, tea.Cmd) {
	links, err := m.repository.ListRepositoryLinks()
	if err != nil {
		m.statusBar.SetMessage(fmt.Sprintf("Failed to load repos: %v", err), true)
		return m, nil
	}

	m = m.reloadRepositoryLinks()
	m.reposView.SetLinks(links)
	m.reposView.Activate()
	return m, nil
}

func handleSettingsCommand(m Model, args []string) (Model, tea.Cmd) {
	return m, m.openSettingsEditor()
}

// handleCheckoutKey checks out the PR's branch, except in the diff, where g is the first key of the
// vim gg motion.
func handleCheckoutKey(m Model) (Model, tea.Cmd) {
	if m.state == ViewPRInspect && m.prInspect.GetMode() == views.PRInspectModeDiff {
		m.prInspect.PressG()
		return m, nil
	}
	return m.checkoutSelectedPR()
}

func handleOpenFolderKey(m Model) (Model, tea.Cmd) {
	return m.openSelectedRepoFolder()
}

func handlePullKey(m Model) (Model, tea.Cmd) {
	return m.pullSelectedPR()
}

func handleLinkKey(m Model) (Model, tea.Cmd) {
	return m.openLinkDialog(""), nil
}

// openCommentsMarkdown writes every comment of the inspected pull request, with the code each is
// about, to a markdown file and opens it in $EDITOR; the file is removed when the editor exits.
func (m Model) openCommentsMarkdown() (Model, tea.Cmd) {
	pr := m.prInspect.GetPR()
	number := 0
	if pr != nil {
		number = pr.Number
	}
	pattern := fmt.Sprintf(commentsMarkdownFilePattern, number)
	return m, kit.EditTempFile(pattern, m.commentDetailView.Markdown(pr), func(result kit.EditResult) tea.Msg {
		return CommentsMarkdownClosedMsg{err: result.Err}
	})
}

func (m Model) handleCommentsMarkdownClosed(msg CommentsMarkdownClosedMsg) (Model, tea.Cmd) {
	if msg.err != nil {
		return m, m.setError("Editor error", msg.err)
	}
	return m, nil
}

const noDiffExclusionsMessage = "No diff exclusions: add patterns to DiffExclusions with :config"

func handleWhitespaceKey(m Model) (Model, tea.Cmd) {
	if m.prInspect.GetMode() != views.PRInspectModeDiff {
		return m, nil
	}
	m.prInspect.ToggleIgnoreWhitespace()
	if m.prInspect.IgnoresWhitespace() {
		m.statusBar.SetMessage("Hiding whitespace-only changes", false)
	} else {
		m.statusBar.SetMessage("Showing whitespace-only changes", false)
	}
	return m, m.clearStatusLater()
}

// handleExcludedFilesKey hides or shows the files matching Settings.DiffExclusions, which y and Y
// then leave out as well.
func handleExcludedFilesKey(m Model) (Model, tea.Cmd) {
	if m.prInspect.GetMode() != views.PRInspectModeDiff {
		return m, nil
	}
	if !m.prInspect.HasDiffExclusions() {
		return m, m.setWarning(noDiffExclusionsMessage)
	}
	m.prInspect.ToggleExcludedFiles()
	m.syncExcludedFiles()
	if m.prInspect.HidesExcludedFiles() {
		m.statusBar.SetMessage("Hiding excluded files", false)
	} else {
		m.statusBar.SetMessage("Showing excluded files", false)
	}
	return m, m.clearStatusLater()
}

// setDiffExclusions applies the configured exclusions to PR inspect and the top bar.
func (m Model) setDiffExclusions(patterns []string) {
	m.prInspect.SetDiffExclusions(patterns)
	m.syncExcludedFiles()
}

func (m Model) syncExcludedFiles() {
	switch {
	case !m.prInspect.HasDiffExclusions():
		m.topBar.SetExcludedFiles(components.ExcludedFilesUnconfigured)
	case m.prInspect.HidesExcludedFiles():
		m.topBar.SetExcludedFiles(components.ExcludedFilesHidden)
	default:
		m.topBar.SetExcludedFiles(components.ExcludedFilesShown)
	}
}

func handleFileFilterKey(m Model) (Model, tea.Cmd) {
	if m.prInspect.GetMode() != views.PRInspectModeDiff || len(m.prInspect.Extensions()) == 0 {
		return m, nil
	}
	m.extensionFilterView.Activate(m.prInspect.Extensions(), m.prInspect.HiddenExtensions())
	return m, nil
}

// handleExtensionFilterKey routes keys to the open extension filter; the diff, and with it what
// y and Y copy, changes when the filter is applied.
func (m Model) handleExtensionFilterKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch m.extensionFilterView.HandleKey(msg) {
	case views.ExtensionFilterActionApply:
		m.prInspect.SetHiddenExtensions(m.extensionFilterView.Hidden())
		m.extensionFilterView.Deactivate()
	case views.ExtensionFilterActionCancel:
		m.extensionFilterView.Deactivate()
	}
	return m, nil
}
