package views

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
)

const (
	dashboardChecksLoading   = " · checking builds (%d left)..."
	dashboardActivityLoading = " · reading activity (%d left)..."
	dashboardFailingFormat   = "%s  (failing: %s)"
	dashboardNewsFormat      = "%s  (%s)"
	dashboardNewsMoreFormat  = "%s, +%d more"
	dashboardRunNewsFormat   = "%s on %s"
	dashboardRunsNewsLoading = " · reading runs..."
	checksLoadingIcon        = "…"
	// The pull request grid takes dashboardGridParts of dashboardHeightParts of the height; the
	// active runs pane spans the rest below it.
	dashboardGridParts   = 2
	dashboardHeightParts = dashboardGridParts + 1
	// prTitleValue is the title's index in a compact pull request row.
	prTitleValue         = 1
	dashboardRunsTitle   = "Your active pipeline runs"
	dashboardRunsLoading = "Loading pipeline runs..."
	noCursor             = -1
	// dashboardEmptyPaneRows is the height of a pane with nothing in it: only its title, without
	// padding, so the panes with something to show get the room.
	dashboardEmptyPaneRows    = 1
	dashboardEmptyPanePadding = 0
)

// dashboardRunsPane is the focus index of the active runs pane, after the pull request panes.
var dashboardRunsPane = len(dashboardSections)

// dashboardDetail is what a section needs fetched per pull request before it can sort it in.
type dashboardDetail int

const (
	dashboardDetailNone dashboardDetail = iota
	dashboardDetailChecks
	dashboardDetailActivity
)

// dashboardPRState is what the dashboard fetched for a pull request.
type dashboardPRState struct {
	checks       domain.Checks
	checksLoaded bool
}

// dashboardSection lists the pull requests it includes, except the News section, which lists the
// news feed's items instead.
type dashboardSection struct {
	title    string
	column   int
	needs    dashboardDetail
	includes func(pr domain.PullRequest, state dashboardPRState) bool
	// orderedAt sorts the section, newest first.
	orderedAt func(pr domain.PullRequest, state dashboardPRState) time.Time
}

func (s dashboardSection) isNews() bool {
	return s.needs == dashboardDetailActivity
}

func byUpdate(pr domain.PullRequest, _ dashboardPRState) time.Time {
	return pr.UpdatedAt
}

// dashboardSections are listed column by column, which is also the tab order: the left column holds
// what waits on the user, the right one what changed and the user's pull requests that need action.
var dashboardSections = []dashboardSection{
	{"Waiting for your review", 0, dashboardDetailNone, func(pr domain.PullRequest, _ dashboardPRState) bool {
		return pr.Category == domain.PRCategoryAssigned && !pr.ReviewedByMe && !pr.IsDraft && pr.Status == domain.PRStatusOpen
	}, byUpdate},
	{"Created by you", 0, dashboardDetailNone, func(pr domain.PullRequest, _ dashboardPRState) bool {
		return pr.IsOwnOpen()
	}, byUpdate},
	{"News", 1, dashboardDetailActivity, nil, nil},
	{"Failing checks", 1, dashboardDetailChecks, func(pr domain.PullRequest, state dashboardPRState) bool {
		return pr.IsOwnOpen() && state.checksLoaded && state.checks.State == domain.CheckStateFailing
	}, byUpdate},
	{"Ready to merge", 1, dashboardDetailChecks, func(pr domain.PullRequest, state dashboardPRState) bool {
		return pr.IsOwnOpen() && !pr.IsDraft && pr.ApprovalStatus == domain.ApprovalStatusApproved &&
			pr.MergeConflicts == domain.MergeConflictNone &&
			state.checksLoaded && (state.checks.State == domain.CheckStatePassing || state.checks.State == domain.CheckStateNone)
	}, byUpdate},
}

// dashboardColumnPanes holds each column's sections, top to bottom.
var dashboardColumnPanes = sectionsByColumn()

func sectionsByColumn() [][]int {
	var columns [][]int
	for section, definition := range dashboardSections {
		for len(columns) <= definition.column {
			columns = append(columns, nil)
		}
		columns[definition.column] = append(columns[definition.column], section)
	}
	return columns
}

// dashboardPanePosition is the column of a section and its row in that column.
func dashboardPanePosition(section int) (column, row int) {
	for column, sections := range dashboardColumnPanes {
		for row, candidate := range sections {
			if candidate == section {
				return column, row
			}
		}
	}
	return 0, 0
}

var checkAppearances = map[domain.CheckState]prCategoryAppearance{
	domain.CheckStatePassing: {icon: "✓", color: lipgloss.Color("#10B981")},
	domain.CheckStateFailing: {icon: "✗", color: lipgloss.Color("#EF4444")},
	domain.CheckStatePending: {icon: "●", color: lipgloss.Color("#3B82F6")},
	domain.CheckStateNone:    {icon: "○", color: lipgloss.Color("#6B7280")},
}

var activityAppearances = map[domain.ActivityKind]prCategoryAppearance{
	domain.ActivityKindOpened:  {icon: "●", color: lipgloss.Color("#A855F7")},
	domain.ActivityKindPush:    {icon: "↑", color: lipgloss.Color("#3B82F6")},
	domain.ActivityKindComment: {icon: "✎", color: lipgloss.Color("#F59E0B")},
	domain.ActivityKindReview:  {icon: "★", color: lipgloss.Color("#10B981")},
}

// DashboardViewModel shows the loaded pull requests in a fixed grid of panes, one per section, each
// with its own cursor. Checks are only fetched for the user's own pull requests; the News pane
// shows the news feed, which it shares with the News view.
type DashboardViewModel struct {
	prs           []domain.PullRequest
	runs          []domain.PipelineRun
	runsLoaded    bool
	runsCursor    kit.ListCursor
	checks        map[string]domain.Checks
	checksPending map[string]bool
	feed          *NewsFeed
	// news holds the News section's items; sections leaves that section empty.
	news      []NewsItem
	sections  [][]domain.PullRequest
	repoLinks RepositoryLinks
	metadata  PRMetadata
	modes     []DashboardMode
	cursors   []kit.ListCursor
	focus     int
	// focusChosen stops the focus from following the first filled pane once the user moved it.
	focusChosen bool
	width       int
	height      int
}

// SetRepositoryLinks marks the pull requests whose repository is linked to a local clone.
func (m *DashboardViewModel) SetRepositoryLinks(links RepositoryLinks) {
	m.repoLinks = links
}

func (m *DashboardViewModel) SetMetadata(metadata PRMetadata) {
	m.metadata = metadata
}

func NewDashboardView() *DashboardViewModel {
	cursors := make([]kit.ListCursor, len(dashboardSections))
	for i := range cursors {
		cursors[i] = kit.NewListCursor()
	}
	return &DashboardViewModel{
		checks:        make(map[string]domain.Checks),
		checksPending: make(map[string]bool),
		feed:          NewNewsFeed(),
		sections:      make([][]domain.PullRequest, len(dashboardSections)),
		cursors:       cursors,
		runsCursor:    kit.NewListCursor(),
	}
}

// NewsFeed is the feed behind the News pane, for the News view to share.
func (m *DashboardViewModel) NewsFeed() *NewsFeed {
	return m.feed
}

func (m *DashboardViewModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.fitCursors()
}

// fitCursors sizes every pane's cursor to its pane, which changes with the size and whenever a pane
// becomes empty or filled.
func (m *DashboardViewModel) fitCursors() {
	layout := m.layout()
	for section := range m.cursors {
		m.cursors[section].SetVisibleRows(visibleListRows(layout.sectionHeight(section), m.sectionLen(section)))
	}
	m.runsCursor.SetVisibleRows(visibleListRows(layout.runs.inner, len(m.runs)))
}

// visibleListRows is how many of a list's count rows fit a pane of the inner height under its title
// and column header; the scroll position takes a row only when they do not all fit.
func visibleListRows(inner, count int) int {
	rows := inner - kit.ListTitleRows - kit.ListHeaderRows
	if count > rows {
		rows -= kit.ListScrollInfoRows
	}
	return rows
}

// sectionLen is how many rows the section lists.
func (m *DashboardViewModel) sectionLen(section int) int {
	if dashboardSections[section].isNews() {
		return len(m.news)
	}
	return len(m.sections[section])
}

func (m *DashboardViewModel) SetPRs(prs []domain.PullRequest) {
	m.prs = prs
	m.feed.SetPRs(prs)
	m.rebuild()
}

// PendingChecks returns the user's open pull requests whose checks are not fetched yet, and marks
// them in flight.
func (m *DashboardViewModel) PendingChecks() []domain.PullRequest {
	var pending []domain.PullRequest
	for _, pr := range m.prs {
		key := pr.Key()
		if _, loaded := m.checks[key]; loaded || m.checksPending[key] || !pr.IsOwnOpen() {
			continue
		}
		m.checksPending[key] = true
		pending = append(pending, pr)
	}
	return pending
}

// PendingActivity returns the followed pull requests whose activity is not fetched yet, and marks
// them in flight.
func (m *DashboardViewModel) PendingActivity() []domain.PullRequest {
	return m.feed.PendingActivity()
}

// StaleActivity returns every followed pull request not already being fetched, to refetch their
// activity for a watch tick.
func (m *DashboardViewModel) StaleActivity() []domain.PullRequest {
	return m.feed.StaleActivity()
}

func (m *DashboardViewModel) SetActivity(prKey string, activity []domain.Activity) {
	m.feed.SetActivity(prKey, activity)
	m.rebuild()
}

func (m *DashboardViewModel) ActivityFailed(prKey string) {
	m.feed.ActivityFailed(prKey)
}

func (m *DashboardViewModel) SetLastViewed(lastViewed map[string]time.Time) {
	m.feed.SetPRLastViewed(lastViewed)
	m.rebuild()
}

// MarkViewed takes the pull request out of the News pane until something new happens on it.
func (m *DashboardViewModel) MarkViewed(prKey string, viewedAt time.Time) {
	m.feed.MarkPRViewed(prKey, viewedAt)
	m.rebuild()
}

func (m *DashboardViewModel) SetNewsWindow(window time.Duration) {
	m.feed.SetWindow(window)
	m.rebuild()
}

// NewsSince is the oldest time the news reaches back to, which the recent runs are fetched from.
func (m *DashboardViewModel) NewsSince() time.Time {
	return m.feed.Since()
}

// SetRecentRuns takes the user's runs within the news window, which the News pane picks from.
func (m *DashboardViewModel) SetRecentRuns(runs []domain.PipelineRun) {
	m.feed.SetRuns(runs)
	m.rebuild()
}

func (m *DashboardViewModel) SetRunLastViewed(lastViewed map[string]time.Time) {
	m.feed.SetRunLastViewed(lastViewed)
	m.rebuild()
}

// MarkRunViewed takes the run out of the News pane until it changes, unless it is its pipeline's
// latest failed run.
func (m *DashboardViewModel) MarkRunViewed(runKey string, viewedAt time.Time) {
	m.feed.MarkRunViewed(runKey, viewedAt)
	m.rebuild()
}

// SetActiveRuns shows the runs newest first, keeping the cursor on the same run.
func (m *DashboardViewModel) SetActiveRuns(runs []domain.PipelineRun) {
	selectedKey := ""
	if run := m.selectedRun(); run != nil {
		selectedKey = run.FavoriteKey()
	}

	sorted := append([]domain.PipelineRun(nil), runs...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].QueuedAt.After(sorted[j].QueuedAt) })
	m.runs = sorted
	m.runsLoaded = true
	m.fitCursors()

	m.runsCursor.Clamp(len(sorted))
	for i, run := range sorted {
		if run.FavoriteKey() == selectedKey {
			m.runsCursor.SetIndex(i, len(sorted))
		}
	}
}

func (m *DashboardViewModel) ActiveRuns() []domain.PipelineRun {
	return m.runs
}

func (m *DashboardViewModel) SetChecks(prKey string, checks domain.Checks) {
	delete(m.checksPending, prKey)
	m.checks[prKey] = checks
	m.rebuild()
}

// ChecksFailed forgets the request; the pull request stays out of the sections that need checks.
func (m *DashboardViewModel) ChecksFailed(prKey string) {
	delete(m.checksPending, prKey)
}

// ResetDetails makes every check and activity be fetched again, for a refresh.
func (m *DashboardViewModel) ResetDetails() {
	m.checks = make(map[string]domain.Checks)
	m.checksPending = make(map[string]bool)
	m.feed.ResetActivity()
	m.rebuild()
}

func (m *DashboardViewModel) SectionCounts() []int {
	counts := make([]int, len(m.sections))
	for section := range m.sections {
		counts[section] = m.sectionLen(section)
	}
	return counts
}

// GetSelectedPR is the pull request under the cursor of the focused pane, nil while the runs pane
// or a run in the News pane is selected.
func (m *DashboardViewModel) GetSelectedPR() *domain.PullRequest {
	if m.focus == dashboardRunsPane {
		return nil
	}
	if dashboardSections[m.focus].isNews() {
		if item := m.selectedNews(); item != nil {
			return item.PR
		}
		return nil
	}
	section := m.sections[m.focus]
	index := m.cursors[m.focus].Index()
	if index < 0 || index >= len(section) {
		return nil
	}
	return &section[index]
}

// GetSelectedRun is the run under the cursor of the runs pane, or the run selected in the News pane.
func (m *DashboardViewModel) GetSelectedRun() *domain.PipelineRun {
	if m.focus == dashboardRunsPane {
		return m.selectedRun()
	}
	if !dashboardSections[m.focus].isNews() {
		return nil
	}
	if item := m.selectedNews(); item != nil {
		return item.Run
	}
	return nil
}

func (m *DashboardViewModel) selectedNews() *NewsItem {
	section := dashboardNewsSection()
	index := m.cursors[section].Index()
	if index < 0 || index >= len(m.news) {
		return nil
	}
	return &m.news[index]
}

func dashboardNewsSection() int {
	for section, definition := range dashboardSections {
		if definition.isNews() {
			return section
		}
	}
	return noCursor
}

func (m *DashboardViewModel) selectedRun() *domain.PipelineRun {
	index := m.runsCursor.Index()
	if index < 0 || index >= len(m.runs) {
		return nil
	}
	return &m.runs[index]
}

func (m *DashboardViewModel) MoveUp() {
	m.focusedCursor().MoveUp()
}

func (m *DashboardViewModel) MoveDown() {
	if m.focus == dashboardRunsPane {
		m.runsCursor.MoveDown(len(m.runs))
		return
	}
	m.cursors[m.focus].MoveDown(m.sectionLen(m.focus))
}

func (m *DashboardViewModel) focusedCursor() *kit.ListCursor {
	if m.focus == dashboardRunsPane {
		return &m.runsCursor
	}
	return &m.cursors[m.focus]
}

// FocusNext and FocusPrev cycle through the pull request panes column by column, then the runs pane.
func (m *DashboardViewModel) FocusNext() {
	m.setFocus((m.focus + 1) % dashboardPaneCount())
}

func (m *DashboardViewModel) FocusPrev() {
	m.setFocus((m.focus + dashboardPaneCount() - 1) % dashboardPaneCount())
}

func dashboardPaneCount() int {
	return dashboardRunsPane + 1
}

// FocusRight and FocusLeft move to the pull request pane beside the focused one, or the column's
// last pane when it has fewer; the runs pane spans both columns, so they leave it alone.
func (m *DashboardViewModel) FocusRight() {
	m.focusColumn(1)
}

func (m *DashboardViewModel) FocusLeft() {
	m.focusColumn(-1)
}

func (m *DashboardViewModel) focusColumn(step int) {
	if m.focus == dashboardRunsPane {
		return
	}
	column, row := dashboardPanePosition(m.focus)
	target := column + step
	if target < 0 || target >= len(dashboardColumnPanes) {
		return
	}
	panes := dashboardColumnPanes[target]
	m.setFocus(panes[min(row, len(panes)-1)])
}

func (m *DashboardViewModel) setFocus(section int) {
	m.focus = section
	m.focusChosen = true
}

func (m *DashboardViewModel) prState(pr domain.PullRequest) dashboardPRState {
	checks, loaded := m.checks[pr.Key()]
	return dashboardPRState{checks: checks, checksLoaded: loaded}
}

// rebuild sorts the pull requests into the sections, newest first, and takes the news from the
// feed, keeping each pane's cursor on the same entry.
func (m *DashboardViewModel) rebuild() {
	states := make(map[string]dashboardPRState, len(m.prs))
	for _, pr := range m.prs {
		states[pr.Key()] = m.prState(pr)
	}

	for section, definition := range dashboardSections {
		if definition.isNews() {
			m.rebuildNews(section)
			continue
		}
		selectedKey := ""
		if index := m.cursors[section].Index(); index < len(m.sections[section]) {
			selectedKey = m.sections[section][index].Key()
		}

		var members []domain.PullRequest
		for _, pr := range m.prs {
			if definition.includes(pr, states[pr.Key()]) {
				members = append(members, pr)
			}
		}
		sort.SliceStable(members, func(i, j int) bool {
			return definition.orderedAt(members[i], states[members[i].Key()]).After(definition.orderedAt(members[j], states[members[j].Key()]))
		})
		m.sections[section] = members

		m.cursors[section].Clamp(len(members))
		for i, pr := range members {
			if pr.Key() == selectedKey {
				m.cursors[section].SetIndex(i, len(members))
			}
		}
	}

	if !m.focusChosen {
		for section := range m.sections {
			if m.sectionLen(section) > 0 {
				m.focus = section
				break
			}
		}
	}
	m.fitCursors()
}

func (m *DashboardViewModel) rebuildNews(section int) {
	selectedKey := ""
	if item := m.selectedNews(); item != nil {
		selectedKey = item.Key()
	}
	m.news = m.feed.Items()
	selectNewsItem(&m.cursors[section], m.news, selectedKey)
}

// selectNewsItem keeps the cursor on the item with key, or within the items when it is gone.
func selectNewsItem(cursor *kit.ListCursor, items []NewsItem, key string) {
	cursor.Clamp(len(items))
	for i, item := range items {
		if item.Key() == key {
			cursor.SetIndex(i, len(items))
			return
		}
	}
}

// paneHeight is a pane's inner height and the vertical padding around it.
type paneHeight struct {
	inner   int
	padding int
}

var collapsedPaneHeight = paneHeight{inner: dashboardEmptyPaneRows, padding: dashboardEmptyPanePadding}

func (h paneHeight) outer() int {
	return kit.OuterSize(h.inner, h.padding)
}

// dashboardLayout holds the inner sizes of the panes, which together occupy exactly the main
// window. Each column stacks its pull request panes on its own, so a short list only gives its room
// to the panes under or over it; the runs pane below spans the window.
type dashboardLayout struct {
	widths []int
	// heights holds the pull request panes' heights by section.
	heights []paneHeight
	// gridHeight is the outer height of the columns.
	gridHeight int
	runs       paneHeight
}

func (l dashboardLayout) sectionHeight(section int) int {
	return l.heights[section].inner
}

func (m *DashboardViewModel) layout() dashboardLayout {
	outer := kit.OuterSize(m.height, kit.PaneVerticalPadding)
	// A short window gives the grid the runs pane's rows rather than squeezing a column's panes
	// below their title.
	gridOuter := max(outer/dashboardHeightParts*dashboardGridParts, minDashboardGridOuter())
	runs := paneHeight{inner: kit.InnerSize(outer-gridOuter, kit.PaneVerticalPadding), padding: kit.PaneVerticalPadding}
	gridNeeded := m.gridNeededOuter()
	switch {
	case m.runsLoaded && len(m.runs) == 0:
		runs = collapsedPaneHeight
	case m.runsLoaded:
		// The runs pane takes only the rows its runs need, and more of the grid's when the grid's
		// lists need less than their share.
		runs.inner = min(fittedListRows(len(m.runs)), runs.inner+max(gridOuter-gridNeeded, 0))
	}
	gridOuter = outer - runs.outer()

	heights := make([]paneHeight, len(dashboardSections))
	for _, sections := range dashboardColumnPanes {
		for row, height := range stackPanes(gridOuter, m.wantedRows(sections)) {
			heights[sections[row]] = height
		}
	}
	return dashboardLayout{
		widths:     splitEvenly(kit.OuterSize(m.width, kit.PaneHorizontalPadding)-m.modesOuterWidth(), len(dashboardColumnPanes), kit.PaneHorizontalPadding),
		heights:    heights,
		gridHeight: gridOuter,
		runs:       runs,
	}
}

// fittedListRows is the inner height of a pane that shows all of its count rows: the title, the
// column header and the rows, with no scroll position.
func fittedListRows(count int) int {
	return kit.ListTitleRows + kit.ListHeaderRows + count
}

// wantedRows is the inner height each section's list needs, 0 for an empty one.
func (m *DashboardViewModel) wantedRows(sections []int) []int {
	wants := make([]int, len(sections))
	for row, section := range sections {
		if count := m.sectionLen(section); count > 0 {
			wants[row] = fittedListRows(count)
		}
	}
	return wants
}

// gridNeededOuter is the height of the column whose lists need the most rows.
func (m *DashboardViewModel) gridNeededOuter() int {
	tallest := max(minDashboardGridOuter(), m.modesNeededOuter())
	for _, sections := range dashboardColumnPanes {
		needed := 0
		for _, want := range m.wantedRows(sections) {
			if want == 0 {
				needed += collapsedPaneHeight.outer()
				continue
			}
			needed += kit.OuterSize(want, kit.PaneVerticalPadding)
		}
		tallest = max(tallest, needed)
	}
	return tallest
}

// minDashboardGridOuter is the height of the tallest column with every pane but one shrunk to its
// title, the one left showing a single row, so a long list is never squeezed out by short ones.
func minDashboardGridOuter() int {
	tallest := 0
	for _, sections := range dashboardColumnPanes {
		tallest = max(tallest, len(sections))
	}
	return (tallest-1)*collapsedPaneHeight.outer() + kit.OuterSize(kit.MinPaneSize, kit.PaneVerticalPadding)
}

// stackPanes divides an outer height between panes stacked on each other, given the inner rows
// each one's list wants (0 when empty). Empty panes collapse to their title; the others get what
// their list needs, shorter lists first, and share what is left evenly when it is not enough. Rows
// no list needs go to the panes with a list, or to every pane when all are empty, so the stack
// always fills the height.
func stackPanes(outer int, wants []int) []paneHeight {
	heights := make([]paneHeight, len(wants))
	var filled []int
	for i, want := range wants {
		if want == 0 {
			heights[i] = collapsedPaneHeight
			continue
		}
		filled = append(filled, i)
	}
	room := outer - (len(wants)-len(filled))*collapsedPaneHeight.outer()

	sort.SliceStable(filled, func(i, j int) bool { return wants[filled[i]] < wants[filled[j]] })
	for n, pane := range filled {
		share := kit.InnerSize(room/(len(filled)-n), kit.PaneVerticalPadding)
		heights[pane] = paneHeight{inner: min(wants[pane], share), padding: kit.PaneVerticalPadding}
		room -= heights[pane].outer()
	}

	growing := filled
	if len(growing) == 0 {
		growing = make([]int, len(wants))
		for i := range growing {
			growing[i] = i
		}
	}
	growPanes(heights, growing, room)
	return heights
}

// growPanes spreads rows evenly over the given panes, the last ones taking the remainder.
func growPanes(heights []paneHeight, panes []int, rows int) {
	if rows <= 0 || len(panes) == 0 {
		return
	}
	sort.Ints(panes)
	for n, pane := range panes {
		share := rows / (len(panes) - n)
		heights[pane].inner += share
		rows -= share
	}
}

// splitEvenly divides an outer size into parts, the last one taking the rounding remainder, and
// returns their inner sizes.
func splitEvenly(outer, parts, padding int) []int {
	sizes := make([]int, parts)
	for i := range sizes {
		part := outer / parts
		if i == parts-1 {
			part = outer - part*(parts-1)
		}
		sizes[i] = kit.InnerSize(part, padding)
	}
	return sizes
}

func (m *DashboardViewModel) View() string {
	layout := m.layout()
	columns := make([]string, len(dashboardColumnPanes))
	for column, sections := range dashboardColumnPanes {
		width := layout.widths[column]
		panes := make([]string, 0, len(sections))
		for _, section := range sections {
			height := layout.heights[section]
			panes = append(panes, kit.RenderPaddedPane(m.renderSection(section, width), width, height.inner, height.padding, m.paneBorderColor(section)))
		}
		columns[column] = lipgloss.JoinVertical(lipgloss.Left, panes...)
	}
	if m.showsModes() {
		columns = append(columns, m.renderModes(layout.gridHeight))
	}
	grid := lipgloss.JoinHorizontal(lipgloss.Top, columns...)
	runs := kit.RenderPaddedPane(m.renderRuns(), m.width, layout.runs.inner, layout.runs.padding, m.paneBorderColor(dashboardRunsPane))
	return lipgloss.JoinVertical(lipgloss.Left, grid, runs)
}

func (m *DashboardViewModel) paneBorderColor(pane int) lipgloss.Color {
	if pane == m.focus {
		return focusedPaneBorderColor
	}
	return mainWindowBorderColor
}

func (m *DashboardViewModel) renderRuns() string {
	title := listTitleStyle.Render(fmt.Sprintf("%s (%d)", dashboardRunsTitle, len(m.runs)))
	if m.runsLoaded && len(m.runs) == 0 {
		return title
	}

	var b strings.Builder
	b.WriteString(title)
	b.WriteString("\n\n")
	if !m.runsLoaded {
		b.WriteString(listMutedStyle.Render(dashboardRunsLoading))
		return b.String()
	}

	cursor := m.runsCursor
	if m.focus != dashboardRunsPane {
		cursor = cursor.Unselected()
	}
	b.WriteString(listStyles.RenderRows(pipelineRunColumns(m.width), len(m.runs), cursor, func(i int) kit.ListRow {
		return pipelineRunRow(m.runs[i])
	}))
	return b.String()
}

func pipelineRunColumns(width int) []kit.ListColumn {
	const (
		runWidth         = 16
		statusWidth      = 22
		branchWidth      = 30
		queuedWidth      = 14
		durationWidth    = 10
		minPipelineWidth = 16
		columnSpacing    = 7
	)
	fixed := runWidth + statusWidth + runStageColumnWidth + branchWidth + queuedWidth + durationWidth +
		runCommitColumnWidth + columnSpacing
	return []kit.ListColumn{
		{Title: "Pipeline", Width: kit.FlexColumnWidth(width, fixed, minPipelineWidth)},
		{Title: "Run", Width: runWidth},
		{Title: "Status", Width: statusWidth},
		runStageColumn,
		{Title: "Branch", Width: branchWidth},
		{Title: "Queued", Width: queuedWidth},
		{Title: "Duration", Width: durationWidth},
		runCommitColumn,
	}
}

func pipelineRunRow(run domain.PipelineRun) kit.ListRow {
	return kit.ListRow{
		Icon: renderPipelineStatusIcon(run.Status),
		Values: []string{
			kit.ValueOrPlaceholder(run.PipelineName),
			kit.ValueOrPlaceholder(run.Number),
			run.Status.Label(),
			runStageLabel(run),
			kit.ValueOrPlaceholder(run.SourceBranch),
			kit.FormatOptionalAge(run.QueuedAt),
			formatElapsed(run.StartedAt, run.FinishedAt),
			runCommitLabel(run),
		},
		Style: listRowStyle,
	}
}

func (m *DashboardViewModel) renderSection(section, width int) string {
	definition := dashboardSections[section]
	count := m.sectionLen(section)
	title := fmt.Sprintf("%s (%d)", definition.title, count) + m.loadingSuffix(definition.needs)

	if count == 0 {
		return listTitleStyle.Render(title)
	}

	var b strings.Builder
	b.WriteString(listTitleStyle.Render(title))
	b.WriteString("\n\n")

	cursor := m.cursors[section]
	if section != m.focus {
		// Only the focused pane shows its cursor.
		cursor = cursor.Unselected()
	}
	b.WriteString(listStyles.RenderRows(prColumns(width, true, prAgeColumnTitle), count, cursor, func(i int) kit.ListRow {
		if definition.isNews() {
			return m.newsRow(m.news[i])
		}
		return m.prRow(m.sections[section][i])
	}))
	return b.String()
}

func (m *DashboardViewModel) loadingSuffix(needs dashboardDetail) string {
	switch {
	case needs == dashboardDetailChecks && len(m.checksPending) > 0:
		return fmt.Sprintf(dashboardChecksLoading, len(m.checksPending))
	case needs == dashboardDetailActivity && m.feed.PendingActivityCount() > 0:
		return fmt.Sprintf(dashboardActivityLoading, m.feed.PendingActivityCount())
	case needs == dashboardDetailActivity && !m.feed.RunsLoaded():
		return dashboardRunsNewsLoading
	}
	return ""
}

// newsRow shows a pull request's latest news, or one of the user's runs.
func (m *DashboardViewModel) newsRow(item NewsItem) kit.ListRow {
	if item.Run != nil {
		return runNewsRow(*item.Run)
	}
	return m.prNewsRow(*item.PR, item.Activity)
}

// prNewsRow badges the latest news by its kind, dates the row by it and says who did what.
func (m *DashboardViewModel) prNewsRow(pr domain.PullRequest, news []domain.Activity) kit.ListRow {
	latest := news[0]
	marks := newPRMarks(pr, m.repoLinks, m.metadata)
	row := prRowWith(pr, true, marks, prApprovalBadges[pr.ApprovalStatus], kit.FormatAge(latest.At))
	appearance := activityAppearances[latest.Kind]
	row.Icon = kit.RenderListIcon(appearance.icon, appearance.color)
	row.Values[prTitleValue] = prNewsTitle(pr, marks, news)
	return row
}

// prNewsTitle follows the pull request's title with who did the latest thing on it.
func prNewsTitle(pr domain.PullRequest, marks prMarks, news []domain.Activity) string {
	return fmt.Sprintf(dashboardNewsFormat, prTitle(pr, marks), describeNews(news))
}

// runNewsTitle follows the pipeline's name with how its run is doing.
func runNewsTitle(run domain.PipelineRun) string {
	return fmt.Sprintf(dashboardNewsFormat, kit.ValueOrPlaceholder(run.PipelineName), describeRun(run))
}

// describeNews says who did the latest thing, and how many more things happened.
func describeNews(news []domain.Activity) string {
	description := describeActivity(news[0])
	if more := len(news) - 1; more > 0 {
		description = fmt.Sprintf(dashboardNewsMoreFormat, description, more)
	}
	return description
}

// runNewsRow badges the run by its status and dates it by its latest change, in the columns of a
// compact pull request row.
func runNewsRow(run domain.PipelineRun) kit.ListRow {
	return kit.ListRow{
		Icon: renderPipelineStatusIcon(run.Status),
		Values: []string{
			"",
			runNewsTitle(run),
			kit.ValueOrPlaceholder(run.Number),
			kit.FormatOptionalAge(run.ChangedAt()),
		},
		Style: listRowStyle,
	}
}

// describeRun says how the run is doing and what it builds: "failed on main".
func describeRun(run domain.PipelineRun) string {
	return fmt.Sprintf(dashboardRunNewsFormat, run.Status.Label(), kit.ValueOrPlaceholder(run.SourceBranch))
}

func describeActivity(activity domain.Activity) string {
	if activity.Author.Username == "" {
		return activity.Summary
	}
	return activity.Author.Username + " " + activity.Summary
}

// prRow shows the checks in the icon column once they are known, and names the failing ones.
func (m *DashboardViewModel) prRow(pr domain.PullRequest) kit.ListRow {
	row := prRow(pr, true, newPRMarks(pr, m.repoLinks, m.metadata))
	checks, loaded := m.checks[pr.Key()]
	switch {
	case loaded:
		appearance := checkAppearances[checks.State]
		row.Icon = kit.RenderListIcon(appearance.icon, appearance.color)
	case m.checksPending[pr.Key()]:
		row.Icon = kit.RenderListIcon(checksLoadingIcon, lipgloss.Color("#6B7280"))
	}
	if failing := checks.Failing(); len(failing) > 0 {
		row.Values[prTitleValue] = fmt.Sprintf(dashboardFailingFormat, row.Values[prTitleValue], strings.Join(failing, ", "))
	}
	return row
}
