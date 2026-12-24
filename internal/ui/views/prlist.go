package views

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
	"github.com/jaforsgren/LGTMFaster/internal/ui/theme"
)

const (
	prListTitle         = "Pull Requests"
	closedPRListTitle   = "Closed"
	prAgeColumnTitle    = "Age"
	draftTitlePrefix    = "[draft] "
	prClosedColumnTitle = "Closed"
	prInfoPaneTitle     = "Info"
	prDescriptionTitle  = "Description"
	noDescriptionText   = "No description provided."
	noPRSelectedText    = "No pull request selected."
	loadingCommentsText = "loading..."
	noLinkedWorkItemIDs = "none"
	prDetailLabelWidth  = 12
	prLocalCloneLabel   = "Local"
	noFavoritePRsText   = "No favorite pull requests. Press f on a pull request to add one."
)

type prCategoryAppearance struct {
	icon     string
	color    lipgloss.Color
	rowStyle lipgloss.Style
}

var prCategoryAppearances = map[domain.PRCategory]prCategoryAppearance{
	domain.PRCategoryAuthored: {"✎", theme.ColorAuthored, lipgloss.NewStyle().Foreground(theme.ColorAuthored)},
	domain.PRCategoryAssigned: {"→", theme.ColorWarning, listRowStyle},
	domain.PRCategoryOther:    {"○", theme.ColorMuted, lipgloss.NewStyle().Foreground(theme.ColorMuted)},
}

var prCategoryOrder = map[domain.PRCategory]int{
	domain.PRCategoryAuthored: 0,
	domain.PRCategoryAssigned: 1,
	domain.PRCategoryOther:    2,
}

var prApprovalBadges = map[domain.ApprovalStatus]string{
	domain.ApprovalStatusApproved:         "✓",
	domain.ApprovalStatusChangesRequested: "✗",
	domain.ApprovalStatusPending:          "◯",
}

var prClosedStatusBadges = map[domain.PRStatus]string{
	domain.PRStatusMerged: "✓",
	domain.PRStatusClosed: "✗",
}

var prApprovalLabels = map[domain.ApprovalStatus]string{
	domain.ApprovalStatusApproved:         "approved",
	domain.ApprovalStatusChangesRequested: "changes requested",
	domain.ApprovalStatusPending:          "pending",
}

func prCategoryAppearanceFor(category domain.PRCategory) prCategoryAppearance {
	if appearance, ok := prCategoryAppearances[category]; ok {
		return appearance
	}
	return prCategoryAppearances[domain.PRCategoryOther]
}

type PRListViewModel struct {
	// Source data (never mutated by sorting/filtering)
	sourcePRs    []domain.PullRequest
	sourceGroups []domain.PRGroup

	// closedPRs are listed instead of the open ones while showClosed is set; they are kept apart so
	// the dashboard, which reads AllPRs, only ever sees open pull requests.
	closedPRs    []domain.PullRequest
	closedLoaded bool
	showClosed   bool

	// Derived view data (filtered + sorted)
	visiblePRs []domain.PullRequest

	// commentThreads caches each PR's thread summary for the Info pane, fetched while it is shown.
	commentThreads  map[string]domain.CommentThreads
	commentsPending map[string]bool
	// mergeRuns caches the runs that built each merged PR's merge commit, fetched while it is shown.
	mergeRuns        map[string][]domain.PipelineRun
	mergeRunsPending map[string]bool
	// workItemIDs caches each PR's linked work items, fetched only while sorting or filtering by them.
	workItemIDs        map[string][]int
	workItemIDsPending map[string]bool
	repoLinks          RepositoryLinks
	metadata           PRMetadata
	favoritesOnly      bool
	sortMode           domain.PRSortMode
	cursor             kit.ListCursor
	filter             kit.ListFilter
	split              kit.SplitView
	settings           domain.Settings
	width              int
	height             int
}

func NewPRListView() *PRListViewModel {
	return &PRListViewModel{
		commentThreads:     make(map[string]domain.CommentThreads),
		commentsPending:    make(map[string]bool),
		mergeRuns:          make(map[string][]domain.PipelineRun),
		mergeRunsPending:   make(map[string]bool),
		workItemIDs:        make(map[string][]int),
		workItemIDsPending: make(map[string]bool),
		sortMode:           domain.PRSortDefault,
		cursor:             kit.NewListCursor(),
		filter:             kit.NewListFilter(fieldStyles, "Filter by title, author, repo, PR or work item number..."),
	}
}

// SetRepositoryLinks marks the pull requests whose repository is linked to a local clone.
func (m *PRListViewModel) SetRepositoryLinks(links RepositoryLinks) {
	m.repoLinks = links
}

func (m *PRListViewModel) SetMetadata(metadata PRMetadata) {
	m.metadata = metadata
	m.rebuild()
}

func (m *PRListViewModel) ToggleFavoritesOnly() {
	m.favoritesOnly = !m.favoritesOnly
	m.cursor.Reset()
	m.split.ResetScroll()
	m.rebuild()
}

func (m *PRListViewModel) IsFavoritesOnly() bool {
	return m.favoritesOnly
}

func (m *PRListViewModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.cursor.SetVisibleRows(height - listChromeRows)
}

func (m *PRListViewModel) SetSettings(settings domain.Settings) {
	m.settings = settings
	m.sortMode = settings.PRSortMode.OrDefault()
	m.rebuild()
}

func (m *PRListViewModel) SetPRs(prs []domain.PullRequest) {
	m.sourceGroups = nil
	m.sourcePRs = append([]domain.PullRequest(nil), prs...)
	m.rebuild()
}

func (m *PRListViewModel) SetPRGroups(groups []domain.PRGroup) {
	m.sourceGroups = groups
	m.sourcePRs = flattenGroups(groups)
	m.rebuild()
}

// SetDraft records a pull request's new draft state.
func (m *PRListViewModel) SetDraft(prKey string, isDraft bool) {
	if m.sourceGroups == nil {
		m.SetPRs(withDraft(m.sourcePRs, prKey, isDraft))
		return
	}
	groups := make([]domain.PRGroup, len(m.sourceGroups))
	for i, group := range m.sourceGroups {
		group.PRs = withDraft(group.PRs, prKey, isDraft)
		groups[i] = group
	}
	m.SetPRGroups(groups)
}

// withDraft copies the pull requests, so slices shared with the caller's groups are left alone.
func withDraft(prs []domain.PullRequest, prKey string, isDraft bool) []domain.PullRequest {
	updated := slices.Clone(prs)
	for i := range updated {
		if updated[i].Key() == prKey {
			updated[i].IsDraft = isDraft
		}
	}
	return updated
}

func (m *PRListViewModel) SetClosedPRs(prs []domain.PullRequest) {
	m.closedPRs = append([]domain.PullRequest(nil), prs...)
	m.closedLoaded = true
	m.rebuild()
}

// HasClosedPRs reports whether the closed pull requests were loaded, so showing them needs no fetch.
func (m *PRListViewModel) HasClosedPRs() bool {
	return m.closedLoaded
}

// ShowClosed switches the list between the open and the closed pull requests.
func (m *PRListViewModel) ShowClosed(show bool) {
	if m.showClosed == show {
		return
	}
	m.showClosed = show
	m.cursor.Reset()
	m.split.ResetScroll()
	m.rebuild()
}

func (m *PRListViewModel) IsShowingClosed() bool {
	return m.showClosed
}

// rebuild runs source → filter → sort → visible, keeping the cursor on the same PR so streamed
// results arriving from other accounts do not move the selection.
func (m *PRListViewModel) rebuild() {
	selectedKey := ""
	if pr := m.GetSelectedPR(); pr != nil {
		selectedKey = pr.Key()
	}

	if m.showClosed {
		m.visiblePRs = m.sortPRs(m.filterPRs(m.filterFavorites(m.closedPRs)), sortClosedPRs, closedDate)
	} else {
		filtered := m.filterOldOtherPRs(m.sourcePRs)
		filtered = m.filterFavorites(filtered)
		filtered = m.filterPRs(filtered)
		m.visiblePRs = m.sortPRs(filtered, sortOpenPRs, createdDate)
	}

	for i, pr := range m.visiblePRs {
		if pr.Key() == selectedKey {
			m.cursor.SetIndex(i, len(m.visiblePRs))
			return
		}
	}
	m.cursor.Clamp(len(m.visiblePRs))
}

// sortPRs applies the chosen sort mode; the default mode keeps each list's own order.
func (m *PRListViewModel) sortPRs(prs []domain.PullRequest, defaultSort func([]domain.PullRequest) []domain.PullRequest, dateOf func(domain.PullRequest) time.Time) []domain.PullRequest {
	if m.sortMode == domain.PRSortDefault {
		return defaultSort(prs)
	}
	return prSorter{mode: m.sortMode, dateOf: dateOf, workItemIDs: m.workItemIDs, metadata: m.metadata}.sort(prs)
}

func createdDate(pr domain.PullRequest) time.Time {
	return pr.CreatedAt
}

func closedDate(pr domain.PullRequest) time.Time {
	return pr.ClosedAt
}

func sortOpenPRs(prs []domain.PullRequest) []domain.PullRequest {
	out := append([]domain.PullRequest(nil), prs...)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Category != out[j].Category {
			return prCategoryOrder[out[i].Category] < prCategoryOrder[out[j].Category]
		}
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	return out
}

// sortClosedPRs lists the most recently closed first.
func sortClosedPRs(prs []domain.PullRequest) []domain.PullRequest {
	out := append([]domain.PullRequest(nil), prs...)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].ClosedAt.After(out[j].ClosedAt)
	})
	return out
}

func (m *PRListViewModel) filterOldOtherPRs(prs []domain.PullRequest) []domain.PullRequest {
	if !m.settings.HideOldOtherPRs {
		return prs
	}
	return domain.WithoutOldOtherPRs(prs, m.settings.HideOldOtherPRsDays, time.Now())
}

func (m *PRListViewModel) filterFavorites(prs []domain.PullRequest) []domain.PullRequest {
	if !m.favoritesOnly {
		return prs
	}
	var out []domain.PullRequest
	for _, pr := range prs {
		if m.metadata.IsFavorite(pr) {
			out = append(out, pr)
		}
	}
	return out
}

func (m *PRListViewModel) filterPRs(prs []domain.PullRequest) []domain.PullRequest {
	var out []domain.PullRequest
	for _, pr := range prs {
		fields := []string{pr.Title, pr.Author.Username, pr.Repository.FullName, strconv.Itoa(pr.Number)}
		for _, id := range m.workItemIDs[pr.Key()] {
			fields = append(fields, strconv.Itoa(id))
		}
		if m.filter.Matches(fields...) {
			out = append(out, pr)
		}
	}
	return out
}

func (m *PRListViewModel) SetSortMode(mode domain.PRSortMode) {
	m.sortMode = mode.OrDefault()
	m.rebuild()
}

func (m *PRListViewModel) SortMode() domain.PRSortMode {
	return m.sortMode
}

// PendingWorkItemIDRequests returns the listed PRs whose linked work items are not known yet, while
// the list is sorted or filtered by them, and marks them in flight.
func (m *PRListViewModel) PendingWorkItemIDRequests() []domain.PullRequest {
	if m.sortMode != domain.PRSortWorkItem && m.filter.Text() == "" {
		return nil
	}
	source := m.sourcePRs
	if m.showClosed {
		source = m.closedPRs
	}
	var pending []domain.PullRequest
	for _, pr := range source {
		key := pr.Key()
		if _, loaded := m.workItemIDs[key]; loaded || m.workItemIDsPending[key] {
			continue
		}
		m.workItemIDsPending[key] = true
		pending = append(pending, pr)
	}
	return pending
}

// SetWorkItemIDs records the linked work items of the PRs in ids; failed lists the PRs whose lookup
// failed, so they are fetched again next time.
func (m *PRListViewModel) SetWorkItemIDs(ids map[string][]int, failed []string) {
	for key, linked := range ids {
		delete(m.workItemIDsPending, key)
		m.workItemIDs[key] = linked
	}
	for _, key := range failed {
		delete(m.workItemIDsPending, key)
	}
	m.rebuild()
}

func (m *PRListViewModel) GetSelectedPR() *domain.PullRequest {
	idx := m.cursor.Index()
	if idx < 0 || idx >= len(m.visiblePRs) {
		return nil
	}
	return &m.visiblePRs[idx]
}

// SelectPR moves the cursor to the PR with key and reports whether it is listed.
func (m *PRListViewModel) SelectPR(key string) bool {
	for i, pr := range m.visiblePRs {
		if pr.Key() == key {
			m.cursor.SetIndex(i, len(m.visiblePRs))
			return true
		}
	}
	return false
}

func (m *PRListViewModel) MoveUp() {
	m.cursor.MoveUp()
	m.split.ResetScroll()
}

func (m *PRListViewModel) MoveDown() {
	m.cursor.MoveDown(len(m.visiblePRs))
	m.split.ResetScroll()
}

func (m *PRListViewModel) ActivateFilter() {
	m.filter.Activate()
}

func (m *PRListViewModel) DeactivateFilter() {
	m.filter.Deactivate()
}

func (m *PRListViewModel) ClearFilter() {
	m.filter.Clear()
	m.rebuild()
}

func (m *PRListViewModel) IsFiltering() bool {
	return m.filter.IsActive()
}

func (m *PRListViewModel) UpdateFilter(msg tea.Msg) tea.Cmd {
	cmd := m.filter.Update(msg)
	m.rebuild()
	m.cursor.Reset()
	return cmd
}

func (m *PRListViewModel) GetFilterText() string {
	return m.filter.Text()
}

// PendingCommentRequest returns the selected PR when the open Info pane needs its comment threads
// counted, and marks the request in flight so cursor movement does not refetch it.
func (m *PRListViewModel) PendingCommentRequest() *domain.PullRequest {
	pr := m.GetSelectedPR()
	if !m.split.IsOpen() || pr == nil {
		return nil
	}
	key := pr.Key()
	if _, loaded := m.commentThreads[key]; loaded || m.commentsPending[key] {
		return nil
	}
	m.commentsPending[key] = true
	return pr
}

func (m *PRListViewModel) SetCommentThreads(prKey string, threads domain.CommentThreads) {
	delete(m.commentsPending, prKey)
	m.commentThreads[prKey] = threads
}

// CommentThreadsFailed forgets the request so the count is fetched again next time.
func (m *PRListViewModel) CommentThreadsFailed(prKey string) {
	delete(m.commentsPending, prKey)
}

// AllPRs is every loaded pull request, before filtering.
func (m *PRListViewModel) AllPRs() []domain.PullRequest {
	return m.sourcePRs
}

func (m *PRListViewModel) TogglePreview() {
	m.split.Toggle()
}

func (m *PRListViewModel) IsPreviewOpen() bool {
	return m.split.IsOpen()
}

func (m *PRListViewModel) FocusNextPane() {
	m.split.FocusNext(len(m.detailPanes()))
}

func (m *PRListViewModel) FocusPrevPane() {
	m.split.FocusPrev()
}

func (m *PRListViewModel) IsPaneFocused() bool {
	return m.split.IsDetailFocused()
}

func (m *PRListViewModel) ScrollPane(delta int) {
	m.split.ScrollFocused(m.detailPanes(), delta, m.width, m.height)
}

func (m *PRListViewModel) columns() []kit.ListColumn {
	return prColumns(m.split.ListWidth(m.width), m.split.IsOpen(), m.ageColumnTitle())
}

func (m *PRListViewModel) ageColumnTitle() string {
	if m.showClosed {
		return prClosedColumnTitle
	}
	return prAgeColumnTitle
}

// prColumns lays out pull request rows: compact leaves out the repository and author.
func prColumns(listWidth int, compact bool, ageTitle string) []kit.ListColumn {
	const (
		approvalWidth = 1
		repoWidth     = 40
		numberWidth   = 7
		authorWidth   = 15
		ageWidth      = 14
		minTitleWidth = 20
	)
	if compact {
		const columnSpacing = 3
		return []kit.ListColumn{
			{Title: "", Width: approvalWidth},
			{Title: "Title", Width: kit.FlexColumnWidth(listWidth, approvalWidth+numberWidth+ageWidth+columnSpacing, minTitleWidth)},
			{Title: "#", Width: numberWidth},
			{Title: ageTitle, Width: ageWidth},
		}
	}
	const columnSpacing = 5
	fixed := approvalWidth + repoWidth + numberWidth + authorWidth + ageWidth + columnSpacing
	return []kit.ListColumn{
		{Title: "", Width: approvalWidth},
		{Title: "Title", Width: kit.FlexColumnWidth(listWidth, fixed, minTitleWidth)},
		{Title: "Repo", Width: repoWidth},
		{Title: "#", Width: numberWidth},
		{Title: "Author", Width: authorWidth},
		{Title: ageTitle, Width: ageWidth},
	}
}

func (m *PRListViewModel) View() string {
	var b strings.Builder
	b.WriteString(m.title())
	b.WriteString("\n\n")

	switch {
	case len(m.visiblePRs) == 0 && m.favoritesOnly && m.filter.Text() == "":
		b.WriteString(listMutedStyle.Render(noFavoritePRsText))
		b.WriteString("\n")
	case len(m.visiblePRs) == 0 && m.filter.Text() != "":
		b.WriteString(listMutedStyle.Render("No pull requests match the filter."))
		b.WriteString("\n")
	case len(m.visiblePRs) == 0:
		b.WriteString(listMutedStyle.Render("No pull requests loaded."))
		b.WriteString("\n")
	default:
		columns := m.columns()
		b.WriteString(listStyles.RenderRows(columns, len(m.visiblePRs), m.cursor, func(i int) kit.ListRow {
			pr := m.visiblePRs[i]
			marks := newPRMarks(pr, m.repoLinks, m.metadata)
			if m.showClosed {
				return closedPRRow(pr, m.split.IsOpen(), marks)
			}
			return prRow(pr, m.split.IsOpen(), marks)
		}))
	}

	if m.filter.IsActive() {
		b.WriteString("\n")
		b.WriteString(m.filter.View())
	}

	return m.split.Render(splitStyles, b.String(), m.detailPanes(), m.width, m.height)
}

func (m *PRListViewModel) title() string {
	title := listStyles.RenderTitle(prListTitle)
	if m.showClosed {
		title = listStyles.RenderTitle(prListTitle, closedPRListTitle)
	}
	if m.sortMode != domain.PRSortDefault {
		title += listMutedStyle.Render("  sorted by " + PRSortModeLabel(m.sortMode))
	}
	if m.favoritesOnly {
		title += listMutedStyle.Render(favoritesOnlyHint)
	}
	return title
}

func prRow(pr domain.PullRequest, compact bool, marks prMarks) kit.ListRow {
	return prRowWith(pr, compact, marks, prApprovalBadges[pr.ApprovalStatus], kit.FormatAge(pr.CreatedAt))
}

// closedPRRow badges whether the pull request was merged or abandoned and dates it by its closing.
func closedPRRow(pr domain.PullRequest, compact bool, marks prMarks) kit.ListRow {
	return prRowWith(pr, compact, marks, prClosedStatusBadges[pr.Status], kit.FormatOptionalAge(pr.ClosedAt))
}

func prRowWith(pr domain.PullRequest, compact bool, marks prMarks, badge, age string) kit.ListRow {
	appearance := prCategoryAppearanceFor(pr.Category)
	number := fmt.Sprintf("#%d", pr.Number)

	title := prTitle(pr, marks)
	values := []string{badge, title, pr.Repository.FullName, number, pr.Author.Username, age}
	if compact {
		values = []string{badge, title, number, age}
	}
	return kit.ListRow{
		Icon:   kit.RenderListIcon(appearance.icon, appearance.color),
		Values: values,
		Style:  appearance.rowStyle,
		Accent: marks.accent,
	}
}

// prTitle marks a favorite, the clone state and a draft in front of the title, where they survive
// truncation.
func prTitle(pr domain.PullRequest, marks prMarks) string {
	title := pr.Title
	if pr.IsDraft {
		title = draftTitlePrefix + title
	}
	title = cloneTitlePrefixes[marks.clone] + title
	if marks.favorite {
		title = favoriteMarker + title
	}
	return title
}

func (m *PRListViewModel) detailPanes() []kit.DetailPane {
	pr := m.GetSelectedPR()
	if pr == nil {
		empty := []string{listMutedStyle.Render(noPRSelectedText)}
		return []kit.DetailPane{{Title: prInfoPaneTitle, Lines: empty, FitContent: true}, {Title: prDescriptionTitle, Lines: empty}}
	}
	return []kit.DetailPane{
		{Title: fmt.Sprintf("#%d %s", pr.Number, pr.Title), Lines: m.prInfoLines(*pr), FitContent: true},
		{Title: prDescriptionTitle, Lines: m.descriptionLines()},
	}
}

type prDetail struct {
	label string
	value string
}

// prInfoLines puts what a closed PR closed and merged as right after its status, where it stays in
// view when the pane is short.
func (m *PRListViewModel) prInfoLines(pr domain.PullRequest) []string {
	status := string(pr.Status)
	if pr.IsDraft {
		status += " (draft)"
	}
	details := []prDetail{
		{"Repo", pr.Repository.FullName},
		{"Author", pr.Author.Username},
		{"Branch", fmt.Sprintf("%s → %s", kit.ValueOrPlaceholder(pr.SourceBranch), kit.ValueOrPlaceholder(pr.TargetBranch))},
		{"Status", status},
	}
	if pr.IsClosed() {
		details = append(details, m.closedDetails(pr)...)
	}
	details = append(details,
		prDetail{"Review", kit.ValueOrPlaceholder(prApprovalLabels[pr.ApprovalStatus])},
		prDetail{"Category", string(pr.Category)},
		prDetail{"Created", kit.FormatOptionalAge(pr.CreatedAt)},
		prDetail{"Updated", kit.FormatOptionalAge(pr.UpdatedAt)},
		prDetail{"Comments", m.commentThreadsText(pr)},
	)
	if ids, loaded := m.workItemIDs[pr.Key()]; loaded {
		details = append(details, prDetail{workItemsPaneTitle, formatWorkItemIDs(ids)})
	}
	if local, linked := m.repoLinks.localDetail(pr); linked {
		details = append(details, prDetail{prLocalCloneLabel, local})
	}

	lines := make([]string, 0, len(details))
	for _, detail := range details {
		lines = append(lines, listStyles.RenderDetailLabel(detail.label, prDetailLabelWidth)+detailValueStyle.Render(kit.ValueOrPlaceholder(detail.value)))
	}
	return lines
}

func (m *PRListViewModel) closedDetails(pr domain.PullRequest) []prDetail {
	details := []prDetail{
		{"Closed", kit.FormatOptionalAge(pr.ClosedAt)},
		{"Merged as", pr.MergeCommitID},
	}
	if _, merged := pr.MergeCommit(); merged {
		details = append(details, prDetail{"Runs", m.mergeRunsText(pr)})
	}
	return details
}

// descriptionLines wraps the selected PR's description to the pane so it scrolls by visual line.
func (m *PRListViewModel) descriptionLines() []string {
	description := strings.TrimSpace(m.GetSelectedPR().Description)
	if description == "" {
		return []string{listMutedStyle.Render(noDescriptionText)}
	}
	_, width := kit.SplitWidths(m.width)
	wrapped := lipgloss.NewStyle().Width(width).Render(description)
	return strings.Split(wrapped, "\n")
}

func flattenGroups(groups []domain.PRGroup) []domain.PullRequest {
	var out []domain.PullRequest
	for _, g := range groups {
		out = append(out, g.PRs...)
	}
	return out
}

func (m *PRListViewModel) commentThreadsText(pr domain.PullRequest) string {
	if threads, loaded := m.commentThreads[pr.Key()]; loaded {
		return "💬 " + threads.Describe()
	}
	return loadingCommentsText
}

func formatWorkItemIDs(ids []int) string {
	if len(ids) == 0 {
		return noLinkedWorkItemIDs
	}
	formatted := make([]string, len(ids))
	for i, id := range ids {
		formatted[i] = fmt.Sprintf("#%d", id)
	}
	return strings.Join(formatted, ", ")
}
