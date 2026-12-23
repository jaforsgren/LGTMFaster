package views

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/ui/kit"
)

const (
	newsTitle            = "News"
	newsLoadingText      = "Reading pull request activity and pipeline runs..."
	newsEmptyText        = "Nothing new."
	newsNoMatchText      = "No news matches the filter."
	newsFilterHint       = "Filter by title, pipeline, repository, author or branch..."
	newsNothingSelected  = "No news selected."
	newsActivityTitle    = "What happened"
	newsRunDetailsTitle  = "Run"
	newsDetailLabelWidth = 14
)

// NewsViewModel lists the news feed it shares with the dashboard's News pane, with the selected
// entry's details beside it: everything that happened on a pull request, or the run.
type NewsViewModel struct {
	feed      *NewsFeed
	version   int
	built     bool
	items     []NewsItem
	visible   []NewsItem
	repoLinks RepositoryLinks
	metadata  PRMetadata
	cursor    kit.ListCursor
	filter    kit.ListFilter
	split     kit.SplitView
	width     int
	height    int
}

func NewNewsView(feed *NewsFeed) *NewsViewModel {
	return &NewsViewModel{
		feed:   feed,
		cursor: kit.NewListCursor(),
		filter: kit.NewListFilter(fieldStyles, newsFilterHint),
	}
}

func (m *NewsViewModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.cursor.SetVisibleRows(height - listChromeRows)
}

func (m *NewsViewModel) SetRepositoryLinks(links RepositoryLinks) {
	m.repoLinks = links
}

func (m *NewsViewModel) SetMetadata(metadata PRMetadata) {
	m.metadata = metadata
}

// sync rebuilds the list when the feed changed since it was last built.
func (m *NewsViewModel) sync() {
	if m.built && m.version == m.feed.Version() {
		return
	}
	m.built = true
	m.version = m.feed.Version()
	m.items = m.feed.Items()
	m.rebuild()
}

func (m *NewsViewModel) rebuild() {
	selectedKey := ""
	if index := m.cursor.Index(); index >= 0 && index < len(m.visible) {
		selectedKey = m.visible[index].Key()
	}
	var visible []NewsItem
	for _, item := range m.items {
		if m.filter.Matches(newsFilterFields(item)...) {
			visible = append(visible, item)
		}
	}
	m.visible = visible
	selectNewsItem(&m.cursor, m.visible, selectedKey)
}

func newsFilterFields(item NewsItem) []string {
	if item.Run != nil {
		run := item.Run
		return []string{run.PipelineName, run.Project, run.Number, run.SourceBranch, run.RequestedBy.Username}
	}
	pr := item.PR
	fields := []string{pr.Title, pr.Repository.FullName, fmt.Sprintf("%d", pr.Number), pr.SourceBranch, pr.Author.Username}
	for _, activity := range item.Activity {
		fields = append(fields, activity.Author.Username)
	}
	return fields
}

// Selected is the entry under the cursor.
func (m *NewsViewModel) Selected() *NewsItem {
	m.sync()
	index := m.cursor.Index()
	if index < 0 || index >= len(m.visible) {
		return nil
	}
	return &m.visible[index]
}

// GetSelectedPR is the selected pull request, nil while a run is selected.
func (m *NewsViewModel) GetSelectedPR() *domain.PullRequest {
	if item := m.Selected(); item != nil {
		return item.PR
	}
	return nil
}

// GetSelectedRun is the selected run, nil while a pull request is selected.
func (m *NewsViewModel) GetSelectedRun() *domain.PipelineRun {
	if item := m.Selected(); item != nil {
		return item.Run
	}
	return nil
}

func (m *NewsViewModel) MoveUp() {
	m.sync()
	m.cursor.MoveUp()
	m.split.ResetScroll()
}

func (m *NewsViewModel) MoveDown() {
	m.sync()
	m.cursor.MoveDown(len(m.visible))
	m.split.ResetScroll()
}

func (m *NewsViewModel) TogglePreview() {
	m.split.Toggle()
}

func (m *NewsViewModel) IsPreviewOpen() bool {
	return m.split.IsOpen()
}

func (m *NewsViewModel) FocusNextPane() {
	m.split.FocusNext(len(m.detailPanes()))
}

func (m *NewsViewModel) FocusPrevPane() {
	m.split.FocusPrev()
}

func (m *NewsViewModel) IsPaneFocused() bool {
	return m.split.IsDetailFocused()
}

func (m *NewsViewModel) ScrollPane(delta int) {
	m.split.ScrollFocused(m.detailPanes(), delta, m.width, m.height)
}

func (m *NewsViewModel) ActivateFilter() {
	m.filter.Activate()
}

func (m *NewsViewModel) DeactivateFilter() {
	m.filter.Deactivate()
}

func (m *NewsViewModel) ClearFilter() {
	m.filter.Clear()
	m.rebuild()
}

func (m *NewsViewModel) IsFiltering() bool {
	return m.filter.IsActive()
}

func (m *NewsViewModel) GetFilterText() string {
	return m.filter.Text()
}

func (m *NewsViewModel) UpdateFilter(msg tea.Msg) tea.Cmd {
	m.sync()
	cmd := m.filter.Update(msg)
	m.rebuild()
	m.cursor.Reset()
	return cmd
}

func (m *NewsViewModel) loading() bool {
	return !m.feed.RunsLoaded() || m.feed.PendingActivityCount() > 0
}

func (m *NewsViewModel) title() string {
	title := listStyles.RenderTitle(newsTitle) + listMutedStyle.Render(fmt.Sprintf(" (%d)", len(m.visible)))
	if m.feed.PendingActivityCount() > 0 {
		title += listMutedStyle.Render(fmt.Sprintf(dashboardActivityLoading, m.feed.PendingActivityCount()))
	} else if !m.feed.RunsLoaded() {
		title += listMutedStyle.Render(dashboardRunsNewsLoading)
	}
	return title
}

func (m *NewsViewModel) columns() []kit.ListColumn {
	const (
		whereWidth    = 30
		numberWidth   = 12
		byWidth       = 18
		whenWidth     = 14
		minWhatWidth  = 20
		columnSpacing = 4
	)
	listWidth := m.split.ListWidth(m.width)
	if m.split.IsOpen() {
		return []kit.ListColumn{
			{Title: "What", Width: kit.FlexColumnWidth(listWidth, whenWidth+1, minWhatWidth)},
			{Title: "When", Width: whenWidth},
		}
	}
	return []kit.ListColumn{
		{Title: "What", Width: kit.FlexColumnWidth(listWidth, whereWidth+numberWidth+byWidth+whenWidth+columnSpacing, minWhatWidth)},
		{Title: "Where", Width: whereWidth},
		{Title: "#", Width: numberWidth},
		{Title: "By", Width: byWidth},
		{Title: "When", Width: whenWidth},
	}
}

func (m *NewsViewModel) View() string {
	m.sync()
	var b strings.Builder
	b.WriteString(m.title())
	b.WriteString("\n\n")

	switch {
	case len(m.visible) == 0 && m.filter.Text() != "":
		b.WriteString(listMutedStyle.Render(newsNoMatchText))
		b.WriteString("\n")
	case len(m.visible) == 0 && m.loading():
		b.WriteString(listMutedStyle.Render(newsLoadingText))
		b.WriteString("\n")
	case len(m.visible) == 0:
		b.WriteString(listMutedStyle.Render(newsEmptyText))
		b.WriteString("\n")
	default:
		columns := m.columns()
		b.WriteString(listStyles.RenderRows(columns, len(m.visible), m.cursor, func(i int) kit.ListRow {
			row := m.row(m.visible[i])
			if m.split.IsOpen() {
				row.Values = []string{row.Values[0], row.Values[len(row.Values)-1]}
			}
			return row
		}))
	}

	if m.filter.IsActive() {
		b.WriteString("\n")
		b.WriteString(m.filter.View())
	}

	return m.split.Render(splitStyles, b.String(), m.detailPanes(), m.width, m.height)
}

func (m *NewsViewModel) row(item NewsItem) kit.ListRow {
	if item.Run != nil {
		run := *item.Run
		return kit.ListRow{
			Icon: renderPipelineStatusIcon(run.Status),
			Values: []string{
				runNewsTitle(run),
				kit.ValueOrPlaceholder(run.Project),
				kit.ValueOrPlaceholder(run.Number),
				kit.ValueOrPlaceholder(run.RequestedBy.Username),
				kit.FormatOptionalAge(item.At),
			},
			Style: listRowStyle,
		}
	}

	pr := *item.PR
	marks := newPRMarks(pr, m.repoLinks, m.metadata)
	appearance := activityAppearances[item.Activity[0].Kind]
	return kit.ListRow{
		Icon: kit.RenderListIcon(appearance.icon, appearance.color),
		Values: []string{
			prNewsTitle(pr, marks, item.Activity),
			pr.Repository.FullName,
			fmt.Sprintf("#%d", pr.Number),
			kit.ValueOrPlaceholder(item.Activity[0].Author.Username),
			kit.FormatAge(item.At),
		},
		Style:  listRowStyle,
		Accent: marks.accent,
	}
}

func (m *NewsViewModel) detailPanes() []kit.DetailPane {
	item := m.Selected()
	switch {
	case item == nil:
		return []kit.DetailPane{{Title: newsActivityTitle, Lines: []string{listMutedStyle.Render(newsNothingSelected)}}}
	case item.Run != nil:
		return []kit.DetailPane{{Title: newsRunDetailsTitle + " " + kit.ValueOrPlaceholder(item.Run.Number), Lines: runNewsDetails(*item.Run)}}
	default:
		pr := item.PR
		return []kit.DetailPane{
			{Title: fmt.Sprintf("#%d %s", pr.Number, pr.Title), Lines: prNewsDetails(*pr), FitContent: true},
			{Title: newsActivityTitle, Lines: activityLines(item.Activity)},
		}
	}
}

func prNewsDetails(pr domain.PullRequest) []string {
	return detailLines([]prDetail{
		{"Repo", pr.Repository.FullName},
		{"Author", pr.Author.Username},
		{"Branch", fmt.Sprintf("%s → %s", kit.ValueOrPlaceholder(pr.SourceBranch), kit.ValueOrPlaceholder(pr.TargetBranch))},
		{"Review", prApprovalLabels[pr.ApprovalStatus]},
	})
}

func runNewsDetails(run domain.PipelineRun) []string {
	return detailLines([]prDetail{
		{"Pipeline", run.PipelineName},
		{"Project", run.Project},
		{"Status", run.Status.Label()},
		{"Stage", run.CurrentStage},
		{"Branch", run.SourceBranch},
		{"Requested by", run.RequestedBy.Username},
		{"Queued", kit.FormatOptionalAge(run.QueuedAt)},
		{"Duration", formatElapsed(run.StartedAt, run.FinishedAt)},
		{"Commit", run.CommitMessage},
	})
}

func detailLines(details []prDetail) []string {
	lines := make([]string, 0, len(details))
	for _, detail := range details {
		lines = append(lines, listStyles.RenderDetailLabel(detail.label, newsDetailLabelWidth)+detailValueStyle.Render(kit.ValueOrPlaceholder(detail.value)))
	}
	return lines
}

// activityLines lists what happened, newest first, each with its kind's icon and age.
func activityLines(activity []domain.Activity) []string {
	lines := make([]string, 0, len(activity))
	for _, item := range activity {
		appearance := activityAppearances[item.Kind]
		lines = append(lines, kit.RenderListIcon(appearance.icon, appearance.color)+" "+
			listMutedStyle.Render(kit.FormatAge(item.At))+"  "+listRowStyle.Render(describeActivity(item)))
	}
	return lines
}
