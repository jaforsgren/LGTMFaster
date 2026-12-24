package components

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

const (
	ViewNameAccounts      = "Accounts"
	ViewNameLogin         = "Login"
	ViewNamePRList        = "PR List"
	ViewNamePRDescription = "PR Description"
	ViewNamePRDiff        = "PR Diff"
	ViewNamePRInspect     = "PR Inspect"
	ViewNamePRCommits     = "PR Commits"
	ViewNamePRCommit      = "PR Commit"
	ViewNameDashboard     = "Dashboard"
	ViewNameNews          = "News"
	ViewNamePipelines     = "Pipelines"
	ViewNamePipelineRuns  = "Pipeline Runs"
	ViewNamePipelineRun   = "Pipeline Run"
	ViewNamePipelineLog   = "Pipeline Logs"
)

const (
	topBarSectionRows = 6 // rows under each section heading
	// topBarMaxShortcutRows is how tall the shortcuts may grow the top bar when they don't fit
	// side by side.
	topBarMaxShortcutRows = 10
	topBarTitle           = "LGTMFaster"
	topBarNameMax         = 25
	topBarPathMax         = 35
	// topBarContextMax caps the context column, so a long repository, path or branch name never
	// leaves the shortcuts without room.
	topBarContextMax      = 70
	accountActiveMarker   = "● "
	accountPassiveMarker  = "○ "
	lastRefreshTimeFormat = "15:04:05"
)

const (
	linkedCheckedOutText    = "⎇ checked out"
	linkedNotCheckedOutText = "not checked out"
	linkedSeparator         = " · "
)

var (
	titleStyle           = lipgloss.NewStyle().Foreground(theme.ColorTitle).Background(theme.ColorBarBackground)
	titleOrangeStyle     = lipgloss.NewStyle().Foreground(theme.ColorLabel).Bold(true)
	labelOrangeStyle     = lipgloss.NewStyle().Foreground(theme.ColorLabel)
	valueWhiteStyle      = lipgloss.NewStyle().Foreground(theme.ColorTextBright)
	dimStyle             = lipgloss.NewStyle().Foreground(theme.ColorDim)
	activeStyle          = lipgloss.NewStyle().Foreground(theme.ColorOK).Bold(true)
	autoRefreshOffStyle  = lipgloss.NewStyle().Foreground(theme.ColorAlert).Bold(true)
	shortcutBlueStyle    = lipgloss.NewStyle().Foreground(theme.ColorShortcut).Bold(true)
	descGrayStyle        = lipgloss.NewStyle().Foreground(theme.ColorHelp)
	topBarHeadingStyle   = lipgloss.NewStyle().Foreground(theme.ColorDim).Bold(true)
	topBarSeparatorStyle = lipgloss.NewStyle().Foreground(theme.ColorBorder)
	accountProblemStyle  = lipgloss.NewStyle().Foreground(theme.ColorAlert)

	topBarLayout = kit.TopBar{
		Title:           topBarTitle,
		SectionRows:     topBarSectionRows,
		MaxShortcutRows: topBarMaxShortcutRows,
		Styles: kit.TopBarStyles{
			Bar:                 titleStyle,
			Title:               titleOrangeStyle,
			Heading:             topBarHeadingStyle,
			Separator:           topBarSeparatorStyle,
			ShortcutKey:         shortcutBlueStyle,
			ShortcutDescription: descGrayStyle,
		},
	}
)

// Account is an account, PAT or OAuth, as the top bar lists it. Selected accounts are the active
// ones; Healthy is false when the account has to sign in again or could not connect.
type Account struct {
	Name     string
	Provider string
	Selected bool
	Primary  bool
	Status   string
	Healthy  bool
}

type TopBarModel struct {
	width             int
	totalPRs          int
	authoredPRs       int
	assignedPRs       int
	otherPRs          int
	repoCount         int
	currentRepo       string
	currentPR         string
	prStatus          string
	prConflicts       domain.MergeConflictStatus
	prApproval        string
	selectedCount     int
	totalAccountCount int
	accounts          []Account
	currentView       string
	shortcuts         []kit.Shortcut
	linkedRepoPath    string
	linkedBranch      string
	// linkedCheckedOut is set when the inspected pull request's branch is the clone's.
	linkedCheckedOut bool
	pipelineRepo     string
	pipelineName     string
	pipelineRun      string
	pipelineCount    int
	commentThreads   *domain.CommentThreads
	excludedFiles    ExcludedFilesState
	autoRefresh      bool
	refreshEvery     time.Duration
	lastRefresh      time.Time
}

func NewTopBar() *TopBarModel {
	return &TopBarModel{}
}

func (m *TopBarModel) SetWidth(width int) {
	m.width = width
}

func (m *TopBarModel) SetStats(totalPRs, repoCount int) {
	m.totalPRs = totalPRs
	m.repoCount = repoCount
}

func (m *TopBarModel) SetPRBreakdown(authored, assigned, other int) {
	m.authoredPRs = authored
	m.assignedPRs = assigned
	m.otherPRs = other
}

func (m *TopBarModel) SetContext(repo, pr string) {
	m.currentRepo = repo
	m.currentPR = pr
}

func (m *TopBarModel) SetPRStatus(status string, conflicts domain.MergeConflictStatus) {
	m.prStatus = status
	m.prConflicts = conflicts
}

func (m *TopBarModel) SetMergeConflicts(conflicts domain.MergeConflictStatus) {
	m.prConflicts = conflicts
}

func (m *TopBarModel) SetPRApproval(approval string) {
	m.prApproval = approval
}

func (m *TopBarModel) SetAccountCounts(selected, total int) {
	m.selectedCount = selected
	m.totalAccountCount = total
}

func (m *TopBarModel) SetAccounts(accounts []Account) {
	m.accounts = accounts
}

func (m *TopBarModel) SetView(view string) {
	m.currentView = view
}

func (m *TopBarModel) SetShortcuts(shortcuts []kit.Shortcut) {
	m.shortcuts = shortcuts
}

// SetLinkedRepo shows the clone of the inspected pull request's repository, the branch checked out
// there (empty when unknown) and whether it is the pull request's.
func (m *TopBarModel) SetLinkedRepo(path, branch string, checkedOut bool) {
	m.linkedRepoPath = path
	m.linkedBranch = branch
	m.linkedCheckedOut = checkedOut
}

func (m *TopBarModel) ClearLinkedRepo() {
	m.linkedRepoPath = ""
	m.linkedBranch = ""
	m.linkedCheckedOut = false
}

func (m *TopBarModel) SetPipelineContext(repo, pipeline, run string) {
	m.pipelineRepo = repo
	m.pipelineName = pipeline
	m.pipelineRun = run
}

func (m *TopBarModel) SetPipelineCount(count int) {
	m.pipelineCount = count
}

func (m *TopBarModel) SetAutoRefresh(enabled bool, interval time.Duration) {
	m.autoRefresh = enabled
	m.refreshEvery = interval
}

// SetLastRefresh records when pipeline data last arrived, which shows that auto-refresh is working.
func (m *TopBarModel) SetLastRefresh(at time.Time) {
	m.lastRefresh = at
}

// SetCommentThreads shows how many of the inspected PR's comment threads are resolved; nil hides it
// until they are loaded.
func (m *TopBarModel) SetCommentThreads(threads *domain.CommentThreads) {
	m.commentThreads = threads
}

// ExcludedFilesState is what the diff does with the files matching the diff exclusions.
type ExcludedFilesState int

const (
	ExcludedFilesUnconfigured ExcludedFilesState = iota
	ExcludedFilesShown
	ExcludedFilesHidden
)

// excludedFilesKeyHint names the key that toggles the excluded files, since the shortcuts columns
// rarely have room for it in a diff.
const excludedFilesKeyHint = " <X>"

// SetExcludedFiles shows in a diff's context whether the excluded files are hidden.
func (m *TopBarModel) SetExcludedFiles(state ExcludedFilesState) {
	m.excludedFiles = state
}

// View lays the context, the accounts and the shortcuts out as headed sections divided by
// vertical rules.
func (m *TopBarModel) View() string {
	return topBarLayout.Render(m.width, m.sections(), m.shortcuts)
}

// Height is the rendered height, which grows while the shortcuts don't fit side by side.
func (m *TopBarModel) Height() int {
	return topBarLayout.Height(m.width, m.sections(), m.shortcuts)
}

func (m *TopBarModel) sections() []kit.TopBarSection {
	return []kit.TopBarSection{
		{Heading: "CONTEXT", Lines: m.buildContextInfo()},
		{Heading: m.accountsHeading(), Lines: m.buildAccountsSection()},
	}
}

// truncatePathStart keeps the end of a path, which is the part that tells repositories apart.
func truncatePathStart(path string, maxLength int) string {
	shown, _ := kit.TruncateStart(path, maxLength)
	return shown
}

func contextLine(emoji, label, value string) string {
	return emoji + " " + labelOrangeStyle.Render(label+": ") + valueWhiteStyle.Render(value)
}

func (m *TopBarModel) isPRView() bool {
	switch m.currentView {
	case ViewNamePRDescription, ViewNamePRDiff, ViewNamePRInspect, ViewNamePRCommits, ViewNamePRCommit:
		return true
	}
	return false
}

func (m *TopBarModel) isPipelineView() bool {
	switch m.currentView {
	case ViewNamePipelines, ViewNamePipelineRuns, ViewNamePipelineRun, ViewNamePipelineLog:
		return true
	}
	return false
}

func (m *TopBarModel) buildContextInfo() []string {
	viewName := m.currentView
	if viewName == "" {
		viewName = ViewNameAccounts
	}
	lines := []string{contextLine("📍", "Mode", viewName)}

	switch {
	case m.isPipelineView():
		lines = append(lines, m.buildPipelineContextInfo()...)
	case m.isPRView() && m.currentRepo != "":
		lines = append(lines, m.buildPRContextInfo()...)
	case m.currentView != ViewNameAccounts && m.currentView != ViewNameLogin:
		lines = append(lines,
			contextLine("❤️", "Yours", fmt.Sprintf("%d", m.authoredPRs)),
			contextLine("👀", "Assigned", fmt.Sprintf("%d", m.assignedPRs)),
			contextLine("⏳", "Pending", fmt.Sprintf("%d", m.otherPRs)),
			contextLine("📦", "Repos", fmt.Sprintf("%d", m.repoCount)),
			m.autoRefreshLine(),
		)
	}
	for i := range lines {
		lines[i] = kit.TruncateEnd(lines[i], topBarContextMax)
	}
	return lines
}

func (m *TopBarModel) buildPRContextInfo() []string {
	lines := []string{contextLine("📦", "Repo", m.currentRepo)}

	if m.currentPR != "" {
		prValue := valueWhiteStyle.Render("#" + m.currentPR)
		if badge := m.statusBadge(); badge != "" {
			prValue += " " + badge
		}
		if badge := m.mergeConflictBadge(); badge != "" {
			prValue += " " + badge
		}
		if badge := m.approvalBadge(); badge != "" {
			prValue += " " + badge
		}
		lines = append(lines, "📋 "+labelOrangeStyle.Render("PR: ")+prValue)
	}

	if m.commentThreads != nil {
		lines = append(lines, contextLine("💬", "Comments", m.commentThreads.Describe()))
	}

	if line := m.excludedFilesLine(); line != "" {
		lines = append(lines, line)
	}

	if m.linkedRepoPath != "" {
		// The checkout state and branch come first, so a narrow column cuts the path rather than them.
		linkValue := dimStyle.Render(linkedNotCheckedOutText)
		if m.linkedCheckedOut {
			linkValue = activeStyle.Render(linkedCheckedOutText)
		}
		// A checked out clone is on the PR's own branch, so only another branch is worth naming.
		if m.linkedBranch != "" && !m.linkedCheckedOut {
			linkValue += " " + shortcutBlueStyle.Render("["+kit.TruncateEnd(m.linkedBranch, topBarNameMax)+"]")
		}
		linkValue += dimStyle.Render(linkedSeparator) + valueWhiteStyle.Render(truncatePathStart(m.linkedRepoPath, topBarPathMax))
		lines = append(lines, "🔗 "+labelOrangeStyle.Render("Local: ")+linkValue)
	}
	return lines
}

type badgeAppearance struct {
	text  string
	color lipgloss.Color
}

var prStatusBadges = map[string]badgeAppearance{
	"merged": {"MERGED ✓", theme.ColorOK},
	"closed": {"CLOSED", theme.ColorFaint},
}

var prApprovalBadges = map[string]badgeAppearance{
	"approved":          {"APPROVED ✓", theme.ColorOK},
	"changes_requested": {"CHANGES ✗", theme.ColorAlert},
	"pending":           {"PENDING ◯", theme.ColorLabel},
}

var mergeConflictBadges = map[domain.MergeConflictStatus]badgeAppearance{
	domain.MergeConflictNone:     {"NO CONFLICTS ✓", theme.ColorOK},
	domain.MergeConflictFound:    {"CONFLICTS ✗", theme.ColorAlert},
	domain.MergeConflictChecking: {"CHECKING MERGE…", theme.ColorHelp},
}

const prStatusOpen = "open"

func (m *TopBarModel) statusBadge() string {
	appearance, ok := prStatusBadges[m.prStatus]
	if m.prStatus == prStatusOpen {
		appearance, ok = badgeAppearance{"OPEN", theme.ColorLabel}, true
	}
	if !ok {
		return ""
	}
	return renderBadge(appearance)
}

// mergeConflictBadge is for open PRs only: a closed PR's last merge status says nothing useful.
func (m *TopBarModel) mergeConflictBadge() string {
	appearance, ok := mergeConflictBadges[m.prConflicts]
	if !ok || m.prStatus != prStatusOpen {
		return ""
	}
	return renderBadge(appearance)
}

func (m *TopBarModel) approvalBadge() string {
	appearance, ok := prApprovalBadges[m.prApproval]
	if !ok {
		return ""
	}
	return renderBadge(appearance)
}

func renderBadge(appearance badgeAppearance) string {
	return lipgloss.NewStyle().Foreground(appearance.color).Bold(true).Render("[" + appearance.text + "]")
}

func (m *TopBarModel) buildPipelineContextInfo() []string {
	if m.pipelineName == "" {
		return []string{
			contextLine("🚀", "Pipelines", fmt.Sprintf("%d", m.pipelineCount)),
			m.autoRefreshLine(),
		}
	}

	lines := []string{
		contextLine("📦", "Repo", m.pipelineRepo),
		contextLine("🚀", "Pipeline", m.pipelineName),
	}
	if m.pipelineRun != "" {
		lines = append(lines, contextLine("▶️", "Run", m.pipelineRun))
	}
	return append(lines, m.autoRefreshLine())
}

// excludedFilesLine is shown in the diffs only, where X applies.
func (m *TopBarModel) excludedFilesLine() string {
	if m.excludedFiles == ExcludedFilesUnconfigured || (m.currentView != ViewNamePRDiff && m.currentView != ViewNamePRCommit) {
		return ""
	}
	state := activeStyle.Render("SHOWN")
	if m.excludedFiles == ExcludedFilesHidden {
		state = autoRefreshOffStyle.Render("HIDDEN")
	}
	return "🙈 " + labelOrangeStyle.Render("Excluded files: ") + state + shortcutBlueStyle.Render(excludedFilesKeyHint)
}

func (m *TopBarModel) autoRefreshLine() string {
	label := kit.AutoRefreshIcon(m.autoRefresh) + " " + labelOrangeStyle.Render(kit.AutoRefreshLabel+": ")
	state := kit.AutoRefreshState(m.autoRefresh, m.refreshEvery)
	if !m.autoRefresh {
		return label + autoRefreshOffStyle.Render(state)
	}
	line := label + activeStyle.Render(state)
	if !m.lastRefresh.IsZero() {
		line += dimStyle.Render(" · refreshed " + m.lastRefresh.Format(lastRefreshTimeFormat))
	}
	return line
}

func (m *TopBarModel) accountsHeading() string {
	if m.totalAccountCount == 0 {
		return "ACCOUNTS"
	}
	return fmt.Sprintf("ACCOUNTS %d/%d", m.selectedCount, m.totalAccountCount)
}

// buildAccountsSection lists every account on its own row, marking the selected ones, with a
// "+N more" row when they don't all fit.
func (m *TopBarModel) buildAccountsSection() []string {
	if len(m.accounts) == 0 {
		return []string{dimStyle.Render("none configured")}
	}

	shown := m.accounts
	if len(m.accounts) > topBarSectionRows {
		shown = m.accounts[:topBarSectionRows-1]
	}
	lines := make([]string, 0, len(shown)+1)
	for _, account := range shown {
		lines = append(lines, renderAccount(account))
	}
	if len(shown) < len(m.accounts) {
		lines = append(lines, dimStyle.Render(fmt.Sprintf("+%d more", len(m.accounts)-len(shown))))
	}
	return lines
}

func renderAccount(account Account) string {
	name := kit.TruncateEnd(account.Name, topBarNameMax)
	line := valueWhiteStyle.Render(accountPassiveMarker + name)
	if account.Selected {
		line = activeStyle.Render(accountActiveMarker + name)
	}
	if account.Provider != "" {
		line += dimStyle.Render(" " + account.Provider)
	}
	if account.Primary {
		line += dimStyle.Render(" (primary)")
	}
	if !account.Healthy {
		line += accountProblemStyle.Render(" " + account.Status)
	}
	return line
}
