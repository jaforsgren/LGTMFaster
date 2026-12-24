package ui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/editor"
	"github.com/jaforsgren/LGTMFaster/internal/logger"
	"github.com/jaforsgren/LGTMFaster/internal/signin"
	"github.com/jaforsgren/LGTMFaster/internal/ui/components"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/views"
)

type ViewState int

const (
	ViewAccounts ViewState = iota
	ViewLogin
	ViewPRList
	ViewPRInspect
	ViewPipelineList
	ViewPipelineRuns
	ViewPipelineRun
	ViewDashboard
	ViewPipelineLog
	ViewNews
)

const prCacheTTL = 30 * time.Second

// pendingCommentMessage says how inline comments get posted: they wait for the review.
const pendingCommentMessage = "Comment queued (%d pending). Post with enter (comment only), a (approve) or r (request changes), then ctrl+s"

type LoadingState struct {
	IsLoading         bool
	TotalAccounts     int
	LoadedAccounts    int
	AccumulatedGroups []domain.PRGroup
	FailedAccounts    []string
}

type PRCache struct {
	Groups    []domain.PRGroup
	AllPRs    []domain.PullRequest
	FetchedAt time.Time
}

type EditorSource int

const (
	EditorSourceReview EditorSource = iota
	EditorSourceInlineComment
	EditorSourceDescriptionEdit
	EditorSourceNewPR
)

type Model struct {
	state               ViewState
	width               int
	height              int
	topBar              *components.TopBarModel
	statusBar           *kit.StatusBar
	commandBar          *kit.CommandBar
	accountsView        *views.AccountsViewModel
	loginView           *views.LoginViewModel
	prListView          *views.PRListViewModel
	prInspect           *views.PRInspectViewModel
	reviewView          *views.ReviewViewModel
	mergeView           *views.MergeViewModel
	inlineCommentView   *views.InlineCommentViewModel
	commentDetailView   *views.CommentDetailViewModel
	descriptionEditView *views.DescriptionEditViewModel
	logsView            *views.LogsViewModel
	repoLinkView        *views.RepoLinkViewModel
	// repoLinks are the local clones pull requests' repositories are linked to.
	repoLinks views.RepositoryLinks
	// checkedOutBranches maps each linked clone's path to its checked out branch, as last read.
	checkedOutBranches map[string]string
	// checkoutRunning refuses a second checkout while one is still changing a clone.
	checkoutRunning     bool
	reposView           *views.ReposViewModel
	pipelineListView    *views.PipelineListViewModel
	pipelineRunsView    *views.PipelineRunsViewModel
	pipelineRunView     *views.PipelineRunViewModel
	stageApprovalView   *views.StageApprovalViewModel
	pipelineLogView     *views.PipelineLogViewModel
	pipelineRetryView   *views.PipelineRetryViewModel
	pipelineTriggerView *views.PipelineTriggerViewModel
	fileFinderView      *views.FileFinderViewModel
	newPRView           *views.NewPRViewModel
	extensionFilterView *views.ExtensionFilterViewModel
	topBarHidden        bool
	sizedTopBarHeight   int
	workItemPickerView  *views.WorkItemPickerViewModel
	mergeRunsView       *views.MergeRunsViewModel
	dashboardView       *views.DashboardViewModel
	newsView            *views.NewsViewModel
	// prInspectOrigin is the view a pull request was opened from, which going back returns to.
	prInspectOrigin       ViewState
	mergeConflicts        mergeConflictCheck
	recentBranches        recentBranches
	autoRefreshGeneration int
	// pipelineLogWatchGeneration is the generation of the loop following a run's log.
	pipelineLogWatchGeneration int
	// pipelineRunOrigin is the view the open run was entered from, which going back returns to.
	pipelineRunOrigin ViewState
	repository        domain.Repository
	authenticator     signin.Authenticator
	providerFactory   providerFactory
	// accounts are every configured account, PAT and OAuth, as last loaded.
	accounts []domain.Account
	// connections holds every connected account's credentials and provider; providers only the
	// active ones that do not need to sign in again. Both maps, and accountStatuses, are replaced
	// rather than changed, since running commands read the ones they were started with.
	connections     map[string]*accountConnection
	providers       map[string]domain.Provider
	accountStatuses map[string]domain.AccountStatus
	// pendingConnections counts the accounts still connecting; accountsReady runs when it is 0.
	pendingConnections int
	primaryAccountID   string
	// openPRsWhenReady opens the dashboard once the accounts of a new sign-in have connected.
	openPRsWhenReady bool
	// login is the sign-in in progress, loginGeneration tells its messages from a cancelled one's.
	login           *loginAttempt
	loginGeneration int
	// loginOrigin is the view the login screen was opened from, which leaving it returns to.
	loginOrigin      ViewState
	ctx              context.Context
	commandRegistry  *CommandRegistry
	isInitialStartup bool
	// startupPR is the pull request the command line asked to open the form for once the
	// accounts have connected (lgtmfaster -pr -i).
	startupPR    *startupPullRequest
	loadingState LoadingState
	spinner      spinner.Model
	prCache      *PRCache
	// resume is the stored session still waiting for its PRs or pipelines to load.
	resume *domain.Session
	// lastSession is the session saved when the app last quit, which :session resumes.
	lastSession *domain.Session
	// savedSession is the session as last written, so only a changed one is saved again.
	savedSession domain.Session
	// sessionSavedAt is when the session was last written, which throttles saving it.
	sessionSavedAt time.Time
	// pendingPrefix is the first key of a two-key sequence (yp, pr, yy, ...), waiting for the key
	// that completes it.
	pendingPrefix string
}

func NewModel(repository domain.Repository, authenticator signin.Authenticator) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = spinnerStyle

	prListView := views.NewPRListView()
	dashboardView := views.NewDashboardView()
	settings, settingsErr := repository.GetSettings()
	if settingsErr == nil {
		prListView.SetSettings(settings)
		dashboardView.SetNewsWindow(settings.NewsWindow())
	}
	if lastViewed, err := repository.ListPRLastViewed(); err == nil {
		dashboardView.SetLastViewed(lastViewed)
	}
	if lastViewed, err := repository.ListPipelineRunLastViewed(); err == nil {
		dashboardView.SetRunLastViewed(lastViewed)
	}

	m := Model{
		state:               ViewAccounts,
		topBar:              components.NewTopBar(),
		statusBar:           kit.NewStatusBar(statusBarStyles),
		commandBar:          kit.NewCommandBar(commandBarStyles),
		accountsView:        views.NewAccountsView(),
		loginView:           views.NewLoginView(),
		prListView:          prListView,
		prInspect:           views.NewPRInspectView(),
		reviewView:          views.NewReviewView(),
		mergeView:           views.NewMergeView(),
		inlineCommentView:   views.NewInlineCommentView(),
		commentDetailView:   views.NewCommentDetailView(),
		descriptionEditView: views.NewDescriptionEditView(),
		logsView:            views.NewLogsView(),
		repoLinkView:        views.NewRepoLinkView(),
		reposView:           views.NewReposView(),
		pipelineListView:    views.NewPipelineListView(),
		pipelineRunsView:    views.NewPipelineRunsView(),
		pipelineRunView:     views.NewPipelineRunView(),
		stageApprovalView:   views.NewStageApprovalView(),
		pipelineLogView:     views.NewPipelineLogView(),
		pipelineRetryView:   views.NewPipelineRetryView(),
		pipelineTriggerView: views.NewPipelineTriggerView(),
		fileFinderView:      views.NewFileFinderView(),
		newPRView:           views.NewNewPRView(),
		extensionFilterView: views.NewExtensionFilterView(),
		workItemPickerView:  views.NewWorkItemPickerView(),
		mergeRunsView:       views.NewMergeRunsView(),
		dashboardView:       dashboardView,
		newsView:            views.NewNewsView(dashboardView.NewsFeed()),
		repository:          repository,
		authenticator:       authenticator,
		providerFactory:     newDefaultProviderFactory(),
		connections:         map[string]*accountConnection{},
		providers:           map[string]domain.Provider{},
		accountStatuses:     map[string]domain.AccountStatus{},
		ctx:                 context.Background(),
		commandRegistry:     NewCommandRegistry(),
		isInitialStartup:    true,
		spinner:             s,
	}
	if settingsErr == nil {
		m.setDiffExclusions(settings.DiffExclusions)
	}
	m = m.reloadRepositoryLinks()
	m.applyPRMetadata()
	m.dashboardView.SetModes(m.commandRegistry.Modes())
	return m.loadSession()
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.loadAccounts(), m.readCheckedOutBranches())
}

func (m Model) isInInputMode() bool {
	if m.commandBar.IsActive() {
		return true
	}
	if m.reviewView.IsActive() {
		return true
	}
	if m.mergeView.IsActive() {
		return true
	}
	if m.inlineCommentView.IsActive() {
		return true
	}
	if m.commentDetailView.IsActive() {
		return true
	}
	if m.logsView.IsActive() {
		return true
	}
	if m.descriptionEditView.IsActive() {
		return true
	}
	if m.repoLinkView.IsActive() {
		return true
	}
	if m.reposView.IsActive() {
		return true
	}
	if m.stageApprovalView.IsActive() {
		return true
	}
	if m.pipelineRetryView.IsActive() || m.pipelineTriggerView.IsActive() || m.fileFinderView.IsActive() {
		return true
	}
	if m.newPRView.IsActive() {
		return true
	}
	if m.extensionFilterView.IsActive() {
		return true
	}
	if m.workItemPickerView.IsActive() {
		return true
	}
	if m.mergeRunsView.IsActive() {
		return true
	}
	if m.isFiltering() {
		return true
	}
	if m.state == ViewAccounts && m.accountsView.IsConfirmingDisconnect() {
		return true
	}
	if m.state == ViewLogin && (m.loginView.IsTypingOrganization() || m.loginView.IsEditingPAT()) {
		return true
	}
	return false
}

// Update refreshes the top bar's shortcuts after every message: which ones apply depends on the
// selected pull request (is its repository linked?), and nearly any key or load can change that.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	model, ok := next.(Model)
	if !ok {
		return next, cmd
	}
	model.updateShortcuts()
	if _, isKey := msg.(tea.KeyMsg); isKey {
		model.saveSessionIfChanged(time.Now())
	}
	return model.resizeOnTopBarHeightChange(), cmd
}

func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	m = m.syncSessionStatuses()

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.topBar.SetWidth(msg.Width)
		m.statusBar.SetWidth(msg.Width)
		m.commandBar.SetWidth(msg.Width)
		m.resizeViews()

	case tea.KeyMsg:
		key := msg.String()

		// ctrl+c quits from every view, input modes included, as in postOffice.
		if key == keyInterrupt {
			return m.quit()
		}

		if m.isInInputMode() {
			if m.commandBar.IsActive() {
				switch key {
				case "enter":
					return m.handleCommand()
				case "esc":
					m.commandBar.Deactivate()
					return m, nil
				case keyComplete:
					return m.completeCommand(), nil
				default:
					return m.handleCommandInput(msg)
				}
			}

			if m.reviewView.IsActive() {
				switch key {
				case "ctrl+s":
					return m, m.submitReview()
				case keyOpenEditor:
					content := m.reviewView.GetValue()
					return m, openExternalEditor(content, EditorSourceReview)
				case "esc":
					m.reviewView.Deactivate()
					return m, nil
				default:
					cmd = m.reviewView.Update(msg)
					return m, cmd
				}
			}

			if m.mergeView.IsActive() {
				switch key {
				case "enter":
					return m, m.executeMerge()
				case "esc":
					m.mergeView.Deactivate()
					return m, nil
				case "up", "k":
					m.mergeView.PrevOption()
					return m, nil
				case "down", "j":
					m.mergeView.NextOption()
					return m, nil
				default:
					cmd = m.mergeView.Update(msg)
					return m, cmd
				}
			}

			if m.inlineCommentView.IsActive() {
				switch key {
				case "ctrl+s":
					comment := m.inlineCommentView.GetComment()
					if comment != "" {
						m.prInspect.AddPendingComment(comment)
						m.statusBar.SetMessage(fmt.Sprintf(pendingCommentMessage, m.prInspect.GetPendingCommentCount()), false)
					}
					m.inlineCommentView.Deactivate()
					return m, nil
				case keyOpenEditor:
					content := m.inlineCommentView.GetValue()
					return m, openExternalEditor(content, EditorSourceInlineComment)
				case "esc":
					m.inlineCommentView.Deactivate()
					return m, nil
				default:
					cmd = m.inlineCommentView.Update(msg)
					return m, cmd
				}
			}

			if m.commentDetailView.IsActive() {
				switch key {
				case "esc", "q":
					m.commentDetailView.Deactivate()
					return m, nil
				case keyOpenReadOnly:
					return m.openCommentsMarkdown()
				default:
					cmd = m.commentDetailView.Update(msg)
					return m, cmd
				}
			}

			if m.logsView.IsActive() {
				switch key {
				case "esc", "q":
					m.logsView.Deactivate()
					return m, nil
				default:
					cmd = m.logsView.Update(msg)
					return m, cmd
				}
			}

			if m.newPRView.IsActive() {
				return m.handleNewPRKey(msg)
			}

			if m.extensionFilterView.IsActive() {
				return m.handleExtensionFilterKey(msg)
			}

			if m.workItemPickerView.IsActive() {
				return m.handleWorkItemPickerKey(msg)
			}

			if m.mergeRunsView.IsActive() {
				return m.handleMergeRunsViewKey(msg)
			}

			if m.descriptionEditView.IsActive() {
				switch key {
				case "ctrl+s":
					return m, m.saveDescription()
				case keyOpenEditor:
					content := m.descriptionEditView.GetValue()
					return m, openExternalEditor(content, EditorSourceDescriptionEdit)
				case "esc":
					m.descriptionEditView.Deactivate()
					return m, nil
				default:
					cmd = m.descriptionEditView.Update(msg)
					return m, cmd
				}
			}

			if m.repoLinkView.IsActive() {
				switch key {
				case "enter":
					return m.confirmRepoLink()
				case "tab":
					m.repoLinkView.SelectSuggestion()
					return m, nil
				case "up":
					m.repoLinkView.PrevSuggestion()
					return m, nil
				case "down":
					m.repoLinkView.NextSuggestion()
					return m, nil
				case "esc":
					m.repoLinkView.Deactivate()
					return m, nil
				default:
					cmd = m.repoLinkView.Update(msg)
					return m, cmd
				}
			}

			if m.reposView.IsActive() {
				switch key {
				case "esc", "q":
					m.reposView.Deactivate()
					return m, nil
				case "j", "down":
					m.reposView.MoveDown()
					return m, nil
				case "k", "up":
					m.reposView.MoveUp()
					return m, nil
				case keyOpenLocation:
					return m.handleReposOpenFolder()
				case "d":
					return m.handleReposDeleteLink()
				case "r":
					m.reposView.RefreshStatus()
					m.statusBar.SetMessage("Repository status refreshed", false)
					return m, nil
				default:
					cmd = m.reposView.Update(msg)
					return m, cmd
				}
			}

			if m.stageApprovalView.IsActive() {
				switch key {
				case "enter":
					return m, m.submitStageApproval()
				case "esc":
					m.stageApprovalView.Deactivate()
					return m, nil
				default:
					cmd = m.stageApprovalView.Update(msg)
					return m, cmd
				}
			}

			if m.pipelineRetryView.IsActive() {
				return m.handlePipelineRetryKey(msg)
			}

			if m.pipelineTriggerView.IsActive() {
				return m.handlePipelineTriggerKey(msg)
			}

			if m.fileFinderView.IsActive() {
				return m.handleFileFinderKey(msg)
			}

			if search, ok := m.activeTextSearch(); ok && search.IsSearching() {
				return m.handleTextSearchInputKey(search, msg)
			}

			if m.state == ViewPipelineList && m.pipelineListView.IsFiltering() {
				switch key {
				case "enter", "esc":
					m.pipelineListView.DeactivateFilter()
					return m, nil
				default:
					cmd = m.pipelineListView.UpdateFilter(msg)
					return m, cmd
				}
			}

			if m.state == ViewPipelineRuns && m.pipelineRunsView.IsFiltering() {
				switch key {
				case "enter", "esc":
					m.pipelineRunsView.DeactivateFilter()
					return m, nil
				default:
					cmd = m.pipelineRunsView.UpdateFilter(msg)
					return m, cmd
				}
			}

			if m.state == ViewAccounts && m.accountsView.IsConfirmingDisconnect() {
				switch key {
				case keyConfirm:
					return m.confirmDisconnect()
				case keyDecline, keyEsc:
					m.accountsView.CancelDisconnect()
				}
				return m, nil
			}

			if m.state == ViewLogin && m.loginView.IsTypingOrganization() {
				switch key {
				case keyEnter:
					return m.confirmOrganizations()
				case keyEsc:
					return m.cancelLoginStep()
				default:
					return m, m.loginView.UpdateOrganizationInput(msg)
				}
			}

			if m.state == ViewLogin && m.loginView.IsEditingPAT() {
				switch key {
				case keyEnter:
					return m.savePATAccount()
				case keyEsc:
					return m.cancelLoginStep()
				default:
					return m, m.loginView.UpdatePATForm(msg)
				}
			}

			if m.state == ViewNews && m.newsView.IsFiltering() {
				switch key {
				case "enter", "esc":
					m.newsView.DeactivateFilter()
					return m, nil
				default:
					cmd = m.newsView.UpdateFilter(msg)
					return m, cmd
				}
			}

			if m.state == ViewPRList && m.prListView.IsFiltering() {
				switch key {
				case "enter", "esc":
					m.prListView.DeactivateFilter()
					return m, nil
				default:
					cmd = m.prListView.UpdateFilter(msg)
					return m, tea.Batch(cmd, m.loadPRListWorkItemIDs())
				}
			}
		}

		if m.state == ViewPRInspect && !isDiffMotionKey(key) {
			m.prInspect.ResetMotion()
		}
		if m.pendingPrefix != "" {
			var completed bool
			if m, cmd, completed = m.completePrefix(key); completed {
				return m, cmd
			}
		}
		newModel, cmd, handled := m.commandRegistry.HandleKey(m, key)
		if handled {
			return newModel, cmd
		}

	case AccountsLoadedMsg:
		return m.handleAccountsLoaded(msg)

	case AccountConnectedMsg:
		return m.handleAccountConnected(msg)

	case LoginStartedMsg:
		return m.handleLoginStarted(msg)

	case LoginCompletedMsg:
		return m.handleLoginCompleted(msg)

	case OrganizationsLoadedMsg:
		return m.handleOrganizationsLoaded(msg)

	case spinner.TickMsg:
		if m.loadingState.IsLoading {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
		return m, nil

	case PRLoadingStartedMsg:
		m.loadingState = LoadingState{
			IsLoading:         true,
			TotalAccounts:     msg.TotalAccounts,
			LoadedAccounts:    0,
			AccumulatedGroups: []domain.PRGroup{},
			FailedAccounts:    []string{},
		}
		var resultsCmd tea.Cmd
		m, resultsCmd = m.showPRResults()
		m.statusBar.SetMessage(fmt.Sprintf("%s Loading PRs (0/%d accounts)...",
			m.spinner.View(), msg.TotalAccounts), false)
		return m, tea.Batch(m.spinner.Tick, resultsCmd)

	case PRGroupLoadedMsg:
		if !m.loadingState.IsLoading {
			return m, nil
		}

		m.loadingState.LoadedAccounts++

		if msg.LoadError != nil {
			logger.LogError("LOAD_PRS_STREAMING", msg.Group.AccountName, msg.LoadError)
			m.loadingState.FailedAccounts = append(m.loadingState.FailedAccounts, msg.Group.AccountName)
		} else if len(msg.Group.PRs) > 0 || msg.Group.AccountID != "" {
			m.loadingState.AccumulatedGroups = append(m.loadingState.AccumulatedGroups, msg.Group)
		}

		if len(m.loadingState.AccumulatedGroups) > 0 {
			m.prListView.SetPRGroups(m.loadingState.AccumulatedGroups)
		}
		var resumeCmd tea.Cmd
		m, resumeCmd = m.resumePRs(m.loadingState.LoadedAccounts >= m.loadingState.TotalAccounts)
		resumeCmd = tea.Batch(resumeCmd, m.loadPRListDetails(), m.refreshDashboardPRs())

		totalPRs := 0
		repoMap := make(map[string]bool)
		authored, assigned, other := 0, 0, 0
		for _, group := range m.loadingState.AccumulatedGroups {
			for _, pr := range group.PRs {
				totalPRs++
				repoMap[pr.Repository.FullName] = true
				switch pr.Category {
				case domain.PRCategoryAuthored:
					authored++
				case domain.PRCategoryAssigned:
					assigned++
				default:
					other++
				}
			}
		}
		m.topBar.SetStats(totalPRs, len(repoMap))
		m.topBar.SetPRBreakdown(authored, assigned, other)

		if m.loadingState.LoadedAccounts < m.loadingState.TotalAccounts {
			progress := fmt.Sprintf("%d/%d", m.loadingState.LoadedAccounts, m.loadingState.TotalAccounts)
			m.statusBar.SetMessage(fmt.Sprintf("%s Loading PRs (%s accounts)... %d PRs",
				m.spinner.View(), progress, totalPRs), false)
			return m, tea.Batch(m.spinner.Tick, resumeCmd)
		}

		m.loadingState.IsLoading = false

		var allPRs []domain.PullRequest
		for _, group := range m.loadingState.AccumulatedGroups {
			allPRs = append(allPRs, group.PRs...)
		}
		m.prCache = &PRCache{
			Groups:    m.loadingState.AccumulatedGroups,
			AllPRs:    allPRs,
			FetchedAt: time.Now(),
		}

		var finalMsg string
		if len(m.loadingState.FailedAccounts) > 0 {
			finalMsg = fmt.Sprintf("Loaded %d PRs (%d account(s) failed)", totalPRs, len(m.loadingState.FailedAccounts))
		} else {
			finalMsg = fmt.Sprintf("Loaded %d pull requests", totalPRs)
		}
		m.statusBar.SetMessage(finalMsg, len(m.loadingState.FailedAccounts) > 0)
		return m, tea.Batch(m.clearStatusLater(), resumeCmd)

	case PRsLoadedMsg:
		if msg.background && msg.failedAccountCount > 0 {
			return m, m.setWarning(fmt.Sprintf("Auto-refresh failed to load PRs for %d account(s)", msg.failedAccountCount))
		}
		if msg.groups != nil && len(msg.groups) > 0 {
			m.prListView.SetPRGroups(msg.groups)

			var allPRs []domain.PullRequest
			for _, group := range msg.groups {
				allPRs = append(allPRs, group.PRs...)
			}
			m.prCache = &PRCache{
				Groups:    msg.groups,
				AllPRs:    allPRs,
				FetchedAt: time.Now(),
			}
		} else {
			m.prListView.SetPRs(msg.prs)
			m.prCache = &PRCache{
				Groups:    nil,
				AllPRs:    msg.prs,
				FetchedAt: time.Now(),
			}
		}

		repoMap := make(map[string]bool)
		authored, assigned, other := 0, 0, 0
		for _, pr := range msg.prs {
			repoMap[pr.Repository.FullName] = true
			switch pr.Category {
			case domain.PRCategoryAuthored:
				authored++
			case domain.PRCategoryAssigned:
				assigned++
			default:
				other++
			}
		}
		m.topBar.SetStats(len(msg.prs), len(repoMap))
		m.topBar.SetPRBreakdown(authored, assigned, other)
		if msg.background {
			m.topBar.SetLastRefresh(time.Now())
			return m, tea.Batch(m.loadPRListDetails(), m.refreshDashboardPRs(), m.readCheckedOutBranches())
		}
		var resultsCmd, resumeCmd tea.Cmd
		m, resultsCmd = m.showPRResults()
		m.statusBar.SetMessage(fmt.Sprintf("Loaded %d pull requests", len(msg.prs)), false)
		m, resumeCmd = m.resumePRs(true)
		return m, tea.Batch(m.clearStatusLater(), resultsCmd, resumeCmd, m.readCheckedOutBranches())

	case MergeRunsLoadedMsg:
		return m.handleMergeRunsLoaded(msg)

	case PRWorkItemIDsLoadedMsg:
		return m.handlePRWorkItemIDsLoaded(msg)

	case ClosedPRsLoadedMsg:
		return m.handleClosedPRsLoaded(msg)

	case PRDetailLoadedMsg:
		return m.handlePRDetailLoaded(msg)

	case MergeConflictRecheckMsg:
		return m.handleMergeConflictRecheck(msg)

	case MergeConflictRecheckFailedMsg:
		return m.handleMergeConflictRecheckFailed(msg)

	case DiffLoadedMsg:
		logger.Log("UI: DiffLoadedMsg received - diff has %d files", len(msg.diff.Files))
		for i, file := range msg.diff.Files {
			filePath := file.NewPath
			if filePath == "" {
				filePath = file.OldPath
			}
			logger.Log("UI: DiffLoadedMsg - File %d: %s (%d hunks)", i+1, filePath, len(file.Hunks))
			for j, hunk := range file.Hunks {
				logger.Log("UI: DiffLoadedMsg - File %d Hunk %d: %s (%d lines)", i+1, j+1, hunk.Header, len(hunk.Lines))
			}
		}
		m.prInspect.SetDiff(msg.diff)
		logger.Log("UI: SetDiff called on prInspect view")
		return m, nil

	case CommentsLoadedMsg:
		return m.handleCommentsLoaded(msg)

	case PRCommentThreadsLoadedMsg:
		return m.handlePRCommentThreadsLoaded(msg)

	case ErrorMsg:
		m.statusBar.SetMessage(msg.err.Error(), true)
		return m, nil

	case SuccessMsg:
		m.statusBar.SetMessage(msg.message, false)
		if msg.reloadComments && msg.reloadCommentsPR != nil {
			m.prInspect.ClearPendingComments()
			return m, m.loadComments(*msg.reloadCommentsPR)
		}
		return m, nil

	case MergeSuccessMsg:
		m.statusBar.SetMessage(fmt.Sprintf("PR %s merged successfully", msg.prIdentifier), false)
		if pr := m.prInspect.GetPR(); pr != nil {
			return m, tea.Batch(m.loadPRDetail(*pr), m.clearStatusLater())
		}
		return m, m.clearStatusLater()

	case MergeErrorMsg:
		return m, m.setError("Merge failed", msg.err)

	case DescriptionUpdateSuccessMsg:
		m.statusBar.SetMessage("PR description updated", false)
		if pr := m.prInspect.GetPR(); pr != nil {
			pr.Description = msg.description
			m.prInspect.SetPR(pr)
		}
		return m, m.clearStatusLater()

	case PRDraftToggledMsg:
		return m.handlePRDraftToggled(msg)

	case PRDraftToggleErrorMsg:
		return m.handlePRDraftToggleError(msg)

	case DescriptionUpdateErrorMsg:
		return m, m.setError("Failed to update description", msg.err)

	case ExternalEditorFinishedMsg:
		return m.handleExternalEditorFinished(msg)

	case PipelineRunLogsReadMsg:
		return m.handlePipelineRunLogsRead(msg)

	case CommentsMarkdownClosedMsg:
		return m.handleCommentsMarkdownClosed(msg)

	case SettingsEditorFinishedMsg:
		if msg.err != nil {
			return m, m.setError("Editor error", msg.err)
		}

		if err := m.repository.Reload(); err != nil {
			return m, m.setError("Failed to reload settings", err)
		}

		settings, err := m.repository.GetSettings()
		if err != nil {
			return m, m.setError("Failed to load settings", err)
		}
		m.prListView.SetSettings(settings)
		m.dashboardView.SetNewsWindow(settings.NewsWindow())
		m.setDiffExclusions(settings.DiffExclusions)
		m.pipelineListView.SetSortMode(settings.PipelineSortMode)
		m.applyPRMetadata()
		m.resizeViews()
		m.statusBar.SetMessage("Settings reloaded", false)
		if isPipelineView(m.state) {
			return m, tea.Batch(m.startAutoRefresh(), m.clearStatusLater())
		}
		return m, m.clearStatusLater()

	case PipelinesLoadedMsg:
		return m.handlePipelinesLoaded(msg)

	case PipelineRunsLoadedMsg:
		return m.handlePipelineRunsLoaded(msg)

	case RecentBranchesLoadedMsg:
		return m.handleRecentBranchesLoaded(msg)

	case NewPRBranchesLoadedMsg:
		return m.handleNewPRBranchesLoaded(msg)

	case PullRequestCreatedMsg:
		return m.handlePullRequestCreated(msg)

	case DashboardChecksLoadedMsg:
		return m.handleDashboardChecksLoaded(msg)

	case DashboardActivityLoadedMsg:
		return m.handleDashboardActivityLoaded(msg)

	case DashboardRunsLoadedMsg:
		return m.handleDashboardRunsLoaded(msg)

	case RecentRunsLoadedMsg:
		return m.handleRecentRunsLoaded(msg)

	case CommitsLoadedMsg:
		return m.handleCommitsLoaded(msg)

	case WorkItemsLoadedMsg:
		return m.handleWorkItemsLoaded(msg)

	case AssignedWorkItemsLoadedMsg:
		return m.handleAssignedWorkItemsLoaded(msg)

	case WorkItemLinkedMsg:
		return m.handleWorkItemLinked(msg)

	case CommitDiffLoadedMsg:
		return m.handleCommitDiffLoaded(msg)

	case PipelineRunsFailedMsg:
		return m.handlePipelineRunsFailed(msg)

	case PipelineRunLoadedMsg:
		return m.handlePipelineRunLoaded(msg)

	case kit.AutoRefreshTickMsg:
		return m.handleAutoRefreshTick(msg)

	case StageApprovalSubmittedMsg:
		return m.handleStageApprovalSubmitted(msg)

	case PipelineLogsLoadedMsg:
		return m.handlePipelineLogsLoaded(msg)

	case PipelineLogLinesLoadedMsg:
		return m.handlePipelineLogLinesLoaded(msg)

	case PipelineLogLinesFailedMsg:
		return m.handlePipelineLogLinesFailed(msg)

	case PipelineLogTickMsg:
		return m.handlePipelineLogTick(msg)

	case PipelineRetriedMsg:
		return m.handlePipelineRetried(msg)

	case PipelineTriggerOptionsLoadedMsg:
		return m.handlePipelineTriggerOptionsLoaded(msg)

	case PipelineTriggeredMsg:
		return m.handlePipelineTriggered(msg)

	case CheckoutFinishedMsg:
		return m.handleCheckoutFinished(msg)

	case CheckedOutBranchesMsg:
		return m.handleCheckedOutBranches(msg), nil

	case statusClearMsg:
		m.statusBar.ClearIfCurrent(msg.generation)
		return m, nil
	}

	if m.state == ViewPRInspect {
		cmd = m.prInspect.Update(msg)
	}

	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	rows := []string{m.renderContent(), m.commandBar.View(), m.statusBar.View(m.helpLine())}
	if !m.topBarHidden {
		rows = append([]string{m.topBar.View()}, rows...)
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func (m Model) handleCommand() (tea.Model, tea.Cmd) {
	input := m.commandBar.Value()
	m.commandBar.Deactivate()

	input = strings.TrimPrefix(input, ":")
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return m, nil
	}

	cmdName := parts[0]
	args := parts[1:]

	logger.Log("UI: Executing command: %s %v", cmdName, args)
	return m.commandRegistry.ExecuteCommand(m, cmdName, args)
}

func (m Model) navigateBack() (tea.Model, tea.Cmd) {
	switch m.state {
	case ViewPRList:
		logger.Log("UI: Navigating back from PR List to the accounts")
		return m.openAccounts(), nil
	case ViewPRInspect:
		if stepped, ok := m.stepBackInPRInspect(); ok {
			return stepped, nil
		}
		if m.prInspectOrigin == ViewDashboard {
			logger.Log("UI: Navigating back from PR Inspect to Dashboard")
			return m.openDashboard()
		}
		if m.prInspectOrigin == ViewNews {
			logger.Log("UI: Navigating back from PR Inspect to News")
			return m.openNews()
		}
		logger.Log("UI: Navigating back from PR Inspect to PR List")
		m.state = ViewPRList
		m.topBar.SetContext("", "")
		m.topBar.SetView(components.ViewNamePRList)
		m.updateShortcuts()
		return m, nil
	case ViewDashboard:
		logger.Log("UI: Navigating back from Dashboard to PR List")
		return m.showPRList(), nil
	case ViewNews:
		logger.Log("UI: Navigating back from News to Dashboard")
		return m.openDashboard()
	case ViewPipelineList:
		logger.Log("UI: Navigating back from Pipelines to PR List")
		m.state = ViewPRList
		m.topBar.SetPipelineContext("", "", "")
		m.topBar.SetView(components.ViewNamePRList)
		m.updateShortcuts()
		return m, m.loadPRsWithCache()
	case ViewPipelineRuns:
		logger.Log("UI: Navigating back from Pipeline Runs to Pipelines")
		return m.showPipelineList()
	case ViewPipelineRun:
		return m.leavePipelineRun()
	case ViewPipelineLog:
		return m.leavePipelineLogs()
	}
	return m, nil
}

func (m Model) submitReview() tea.Cmd {
	review := m.reviewView.GetReview()
	m.reviewView.Deactivate()

	pr := m.prInspect.GetPR()
	if pr == nil {
		logger.LogError("SUBMIT_REVIEW", "UI", fmt.Errorf("no PR selected"))
		return func() tea.Msg {
			return ErrorMsg{err: fmt.Errorf("no PR selected")}
		}
	}

	provider := m.getProviderForPR(*pr)
	if provider == nil {
		logger.LogError("SUBMIT_REVIEW", "UI", fmt.Errorf("no provider available for PR"))
		return func() tea.Msg {
			return ErrorMsg{err: fmt.Errorf("no provider available for PR")}
		}
	}

	pendingComments := m.prInspect.GetPendingComments()
	review.Comments = append(review.Comments, pendingComments...)

	var authenticatedUser string
	if pr.AccountID != "" {
		account, err := m.repository.GetAccount(pr.AccountID)
		if err == nil && account != nil {
			authenticatedUser = account.Username
		}
	}

	isOwnPR := authenticatedUser != "" && pr.Author.Username == authenticatedUser
	if isOwnPR && (review.Action == domain.ReviewActionApprove || review.Action == domain.ReviewActionRequestChanges) {
		logger.Log("UI: Cannot %s your own PR, converting to comment", review.Action)
		review.Action = domain.ReviewActionComment
	}

	review.PRIdentifier = fmt.Sprintf("%s/%d", pr.Repository.FullName, pr.Number)

	commentCount := len(review.Comments)
	inlineCount := len(pendingComments)
	logger.Log("UI: Submitting review for %s using provider %s (account: %s, Action: %s, Comments: %d, Inline: %d)",
		review.PRIdentifier, pr.ProviderType, pr.AccountID, review.Action, commentCount, inlineCount)

	return func() tea.Msg {
		if err := provider.SubmitReview(m.ctx, review); err != nil {
			return ErrorMsg{err: err}
		}

		successMsg := "Review submitted successfully"
		if inlineCount > 0 {
			successMsg = fmt.Sprintf("Review submitted with %d inline comment(s). Press 'c' to view comments.", inlineCount)
		}

		return SuccessMsg{
			message:          successMsg,
			reloadComments:   true,
			reloadCommentsPR: pr,
		}
	}
}

func (m Model) executeMerge() tea.Cmd {
	selectedMethod := m.mergeView.GetSelectedMethod()
	pr := m.mergeView.GetPR()
	m.mergeView.Deactivate()

	if pr == nil {
		return func() tea.Msg {
			return MergeErrorMsg{err: fmt.Errorf("no PR selected")}
		}
	}

	provider := m.getProviderForPR(*pr)
	if provider == nil {
		return func() tea.Msg {
			return MergeErrorMsg{err: fmt.Errorf("no provider available")}
		}
	}

	identifier := domain.PRIdentifier{
		Provider:   pr.ProviderType,
		Repository: pr.Repository.FullName,
		Number:     pr.Number,
	}

	prIdentifier := fmt.Sprintf("%s#%d", pr.Repository.FullName, pr.Number)
	logger.Log("UI: Merging PR %s with method %s", prIdentifier, selectedMethod)

	return func() tea.Msg {
		if err := provider.MergePullRequest(m.ctx, identifier, selectedMethod, true); err != nil {
			return MergeErrorMsg{err: err}
		}
		return MergeSuccessMsg{prIdentifier: prIdentifier}
	}
}

func (m Model) saveDescription() tea.Cmd {
	newDescription := m.descriptionEditView.GetDescription()
	m.descriptionEditView.Deactivate()

	pr := m.prInspect.GetPR()
	if pr == nil {
		return func() tea.Msg {
			return DescriptionUpdateErrorMsg{err: fmt.Errorf("no PR selected")}
		}
	}

	provider := m.getProviderForPR(*pr)
	if provider == nil {
		return func() tea.Msg {
			return DescriptionUpdateErrorMsg{err: fmt.Errorf("no provider available")}
		}
	}

	identifier := domain.PRIdentifier{
		Provider:   pr.ProviderType,
		Repository: pr.Repository.FullName,
		Number:     pr.Number,
	}

	prIdentifier := fmt.Sprintf("%s#%d", pr.Repository.FullName, pr.Number)
	logger.Log("UI: Updating description for PR %s", prIdentifier)

	return func() tea.Msg {
		if err := provider.UpdatePullRequestDescription(m.ctx, identifier, newDescription); err != nil {
			return DescriptionUpdateErrorMsg{err: err}
		}
		return DescriptionUpdateSuccessMsg{description: newDescription}
	}
}

// openExternalEditor edits content in $EDITOR; source says which text box gets the result.
func openExternalEditor(content string, source EditorSource) tea.Cmd {
	logger.Log("UI: Opening external editor %s", kit.EditorBin())
	return kit.EditTempFile(editor.TempFilePattern, content, func(result kit.EditResult) tea.Msg {
		return ExternalEditorFinishedMsg{source: source, result: result}
	})
}

func (m *Model) openSettingsEditor() tea.Cmd {
	path := m.repository.ConfigPath()
	logger.Log("UI: Opening settings file %s in %s", path, kit.EditorBin())
	return kit.OpenInEditor(path, func(err error) tea.Msg {
		return SettingsEditorFinishedMsg{err: err}
	})
}

func (m Model) loadPRs() tea.Cmd {
	if len(m.providers) == 0 {
		return func() tea.Msg {
			return ErrorMsg{err: errNoActiveAccount}
		}
	}

	return func() tea.Msg {
		listed, failedAccountCount, err := m.listForActiveAccounts(listOpenPullRequests)
		if err != nil {
			return ErrorMsg{err: err}
		}

		var allGroups []domain.PRGroup
		var allPRs []domain.PullRequest
		for _, result := range listed {
			allGroups = append(allGroups, prGroup(result.account, result.prs))
			allPRs = append(allPRs, result.prs...)
		}

		return PRsLoadedMsg{prs: allPRs, groups: allGroups, failedAccountCount: failedAccountCount}
	}
}

func prGroup(account domain.Account, prs []domain.PullRequest) domain.PRGroup {
	return domain.PRGroup{
		AccountName: account.Name,
		AccountID:   account.ID,
		Provider:    account.Provider,
		Username:    account.Username,
		IsPrimary:   account.IsPrimary,
		PRs:         prs,
	}
}

// prLister lists the pull requests of one account.
type prLister func(ctx context.Context, provider domain.Provider, account domain.Account) ([]domain.PullRequest, error)

func listOpenPullRequests(ctx context.Context, provider domain.Provider, account domain.Account) ([]domain.PullRequest, error) {
	return provider.ListPullRequests(ctx, account.Username)
}

func listClosedPullRequests(ctx context.Context, provider domain.Provider, account domain.Account) ([]domain.PullRequest, error) {
	return provider.ListClosedPullRequests(ctx, account.Username)
}

type accountPullRequests struct {
	account domain.Account
	prs     []domain.PullRequest
}

// activeAccounts are the selected accounts that are connected, whatever their kind: the ones
// whose pull requests and pipelines load.
func (m Model) activeAccounts() ([]domain.Account, error) {
	selected, err := m.repository.GetSelectedAccounts()
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(selected, func(account domain.Account) bool {
		_, connected := m.providers[account.ID]
		return !connected
	}), nil
}

// listForActiveAccounts lists every active account's pull requests at once, tagged with their
// account. Accounts that fail are logged and counted rather than failing the whole listing.
func (m Model) listForActiveAccounts(list prLister) ([]accountPullRequests, int, error) {
	active, err := m.activeAccounts()
	if err != nil {
		return nil, 0, err
	}
	type listResult struct {
		accountPullRequests
		err error
	}
	results := make(chan listResult, len(active))

	for _, account := range active {
		go func(account domain.Account, provider domain.Provider) {
			prs, err := list(m.ctx, provider, account)
			results <- listResult{accountPullRequests{account: account, prs: tagPRs(prs, account)}, err}
		}(account, m.providers[account.ID])
	}

	var listed []accountPullRequests
	failedAccountCount := 0
	for range active {
		result := <-results
		if result.err != nil {
			logger.LogError("LOAD_PRS", result.account.Name, result.err)
			failedAccountCount++
			continue
		}
		listed = append(listed, result.accountPullRequests)
	}
	return listed, failedAccountCount, nil
}

// tagPRs records which provider and account each pull request came from.
func tagPRs(prs []domain.PullRequest, account domain.Account) []domain.PullRequest {
	tagged := make([]domain.PullRequest, len(prs))
	for i, pr := range prs {
		pr.ProviderType = account.Provider
		pr.AccountID = account.ID
		tagged[i] = pr
	}
	return tagged
}

// loadPRsInBackground reloads the pull requests for an auto-refresh tick, all accounts at once so
// the list does not flicker through partial results.
func (m Model) loadPRsInBackground() tea.Cmd {
	load := m.loadPRs()
	return func() tea.Msg {
		msg := load()
		if loaded, ok := msg.(PRsLoadedMsg); ok {
			loaded.background = true
			return loaded
		}
		return msg
	}
}

func (m Model) loadPRsForAccount(account domain.Account, provider domain.Provider) tea.Cmd {
	return func() tea.Msg {
		prs, err := provider.ListPullRequests(m.ctx, account.Username)
		if err != nil {
			return PRGroupLoadedMsg{
				Group:     domain.PRGroup{AccountName: account.Name, AccountID: account.ID},
				LoadError: err,
			}
		}
		return PRGroupLoadedMsg{Group: prGroup(account, tagPRs(prs, account))}
	}
}

func (m Model) loadPRsStreaming() tea.Cmd {
	active, err := m.activeAccounts()
	if err == nil && len(active) == 0 {
		err = errNoActiveAccount
	}
	if err != nil {
		return func() tea.Msg {
			return ErrorMsg{err: err}
		}
	}

	cmds := []tea.Cmd{
		func() tea.Msg {
			return PRLoadingStartedMsg{TotalAccounts: len(active)}
		},
		m.spinner.Tick,
	}
	for _, account := range active {
		cmds = append(cmds, m.loadPRsForAccount(account, m.providers[account.ID]))
	}
	return tea.Batch(cmds...)
}

func (m Model) loadPRsWithCache() tea.Cmd {
	cmds := []tea.Cmd{}

	if m.prCache != nil && time.Since(m.prCache.FetchedAt) < prCacheTTL {
		cmds = append(cmds, func() tea.Msg {
			return PRsLoadedMsg{prs: m.prCache.AllPRs, groups: m.prCache.Groups}
		})
		return tea.Batch(cmds...)
	}

	if m.prCache != nil {
		cmds = append(cmds, func() tea.Msg {
			return PRsLoadedMsg{prs: m.prCache.AllPRs, groups: m.prCache.Groups}
		})
	}

	cmds = append(cmds, m.loadPRsStreaming())
	return tea.Batch(cmds...)
}

func (m Model) loadPRDetail(pr domain.PullRequest) tea.Cmd {
	return func() tea.Msg {
		provider := m.getProviderForPR(pr)
		if provider == nil {
			return ErrorMsg{err: fmt.Errorf("no provider available for PR")}
		}

		identifier := domain.PRIdentifier{
			Provider:   provider.GetType(),
			Repository: pr.Repository.FullName,
			Number:     pr.Number,
		}

		prDetail, err := provider.GetPullRequest(m.ctx, identifier)
		if err != nil {
			return ErrorMsg{err: err}
		}

		prDetail.ProviderType = pr.ProviderType
		prDetail.AccountID = pr.AccountID

		return PRDetailLoadedMsg{pr: prDetail}
	}
}

func (m Model) loadDiff(pr domain.PullRequest) tea.Cmd {
	return func() tea.Msg {
		provider := m.getProviderForPR(pr)
		if provider == nil {
			return ErrorMsg{err: fmt.Errorf("no provider available for PR")}
		}

		logger.Log("Loading diff for PR #%d using provider %s (account: %s)", pr.Number, pr.ProviderType, pr.AccountID)

		identifier := domain.PRIdentifier{
			Provider:   provider.GetType(),
			Repository: pr.Repository.FullName,
			Number:     pr.Number,
		}

		diff, err := provider.GetDiff(m.ctx, identifier)
		if err != nil {
			logger.LogError("LOAD_DIFF", fmt.Sprintf("PR #%d provider %s", pr.Number, pr.ProviderType), err)
			return ErrorMsg{err: err}
		}
		return DiffLoadedMsg{diff: diff}
	}
}

func (m Model) loadComments(pr domain.PullRequest) tea.Cmd {
	return func() tea.Msg {
		provider := m.getProviderForPR(pr)
		if provider == nil {
			return ErrorMsg{err: fmt.Errorf("no provider available for PR")}
		}

		identifier := domain.PRIdentifier{
			Provider:   provider.GetType(),
			Repository: pr.Repository.FullName,
			Number:     pr.Number,
		}

		comments, err := provider.GetComments(m.ctx, identifier)
		if err != nil {
			return ErrorMsg{err: err}
		}
		return CommentsLoadedMsg{prKey: pr.Key(), comments: comments}
	}
}

func (m Model) getProviderForPR(pr domain.PullRequest) domain.Provider {
	return m.getProviderForAccount(pr.AccountID)
}

// getProviderForAccount never falls back to another account's provider: a pull request or run
// is only reachable through the account it came from.
func (m Model) getProviderForAccount(accountID string) domain.Provider {
	return m.providers[accountID]
}

func (m Model) updateShortcuts() {
	m.topBar.SetShortcuts(m.commandRegistry.GetContextualShortcuts(m))
}

// PRsLoadedMsg is background when an auto-refresh loaded it: it only updates the data, leaving the
// view as it is, and is dropped when an account failed so its pull requests do not vanish meanwhile.
type PRsLoadedMsg struct {
	prs                []domain.PullRequest
	groups             []domain.PRGroup
	failedAccountCount int
	background         bool
}

type PRDetailLoadedMsg struct {
	pr *domain.PullRequest
}

type DiffLoadedMsg struct {
	diff *domain.Diff
}

type CommentsLoadedMsg struct {
	prKey    string
	comments []domain.Comment
}

type ErrorMsg struct {
	err error
}

type SuccessMsg struct {
	message          string
	reloadComments   bool
	reloadCommentsPR *domain.PullRequest
}

type MergeSuccessMsg struct {
	prIdentifier string
}

type MergeErrorMsg struct {
	err error
}

type DescriptionUpdateSuccessMsg struct {
	description string
}

type DescriptionUpdateErrorMsg struct {
	err error
}

// ExternalEditorFinishedMsg brings back what the user wrote in $EDITOR for the source text box.
type ExternalEditorFinishedMsg struct {
	source EditorSource
	result kit.EditResult
}

// CommentsMarkdownClosedMsg reports that the editor showing the comments as markdown exited.
type CommentsMarkdownClosedMsg struct {
	err error
}

type SettingsEditorFinishedMsg struct {
	err error
}

type PRLoadingStartedMsg struct {
	TotalAccounts int
}

type PRGroupLoadedMsg struct {
	Group     domain.PRGroup
	LoadError error
}

func (m Model) handleExternalEditorFinished(msg ExternalEditorFinishedMsg) (Model, tea.Cmd) {
	if msg.result.Err != nil {
		return m, m.setError("Editor error", msg.result.Err)
	}
	edited := msg.result.Content
	logger.Log("UI: External editor returned with %d bytes", len(edited))
	switch msg.source {
	case EditorSourceReview:
		m.reviewView.SetValue(edited)
	case EditorSourceInlineComment:
		m.inlineCommentView.SetValue(edited)
	case EditorSourceDescriptionEdit:
		m.descriptionEditView.SetValue(edited)
	case EditorSourceNewPR:
		m.newPRView.SetDescription(edited)
	}
	return m, nil
}

func (m Model) handleReposOpenFolder() (tea.Model, tea.Cmd) {
	link := m.reposView.GetSelectedLink()
	if link == nil {
		return m, nil
	}

	return m.revealLinkedFolder(link.LocalPath)
}

func (m Model) handleReposDeleteLink() (tea.Model, tea.Cmd) {
	link := m.reposView.GetSelectedLink()
	if link == nil {
		return m, nil
	}

	if err := m.repository.DeleteRepositoryLink(link.ID); err != nil {
		m.statusBar.SetMessage(fmt.Sprintf("Failed to delete link: %v", err), true)
		return m, nil
	}

	m = m.reloadRepositoryLinks()
	links, _ := m.repository.ListRepositoryLinks()
	m.reposView.SetLinks(links)
	m.statusBar.SetMessage(fmt.Sprintf("Unlinked %s", link.RepoFullName), false)
	return m, nil
}
