package views

import (
	"sort"
	"time"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

// NewsItem is one entry of the news: a pull request others acted on, or one of the user's pipeline
// runs.
type NewsItem struct {
	PR  *domain.PullRequest
	Run *domain.PipelineRun
	// Activity is what others did on the pull request since the user last opened it, newest first.
	Activity []domain.Activity
	At       time.Time
}

func (i NewsItem) Key() string {
	if i.Run != nil {
		return i.Run.FavoriteKey()
	}
	return i.PR.Key()
}

// NewsFeed holds what the news is made of, shared by the dashboard's News pane and the News view:
// the activity of the pull requests the user authored or reviews, and the user's recent pipeline
// runs, each with when the user last opened it. News reaches at most the window back.
type NewsFeed struct {
	prs             []domain.PullRequest
	activity        map[string][]domain.Activity
	activityPending map[string]bool
	// prLastViewed maps PullRequest.Key to when the user last opened it.
	prLastViewed map[string]time.Time
	runs         []domain.PipelineRun
	runsLoaded   bool
	// runLastViewed maps PipelineRun.FavoriteKey to when the user last opened it.
	runLastViewed map[string]time.Time
	window        time.Duration
	// version counts the changes, so the views showing the feed know when to rebuild.
	version int
}

func NewNewsFeed() *NewsFeed {
	return &NewsFeed{
		activity:        make(map[string][]domain.Activity),
		activityPending: make(map[string]bool),
		prLastViewed:    make(map[string]time.Time),
		runLastViewed:   make(map[string]time.Time),
		window:          domain.Settings{}.NewsWindow(),
	}
}

func (f *NewsFeed) Version() int {
	return f.version
}

func (f *NewsFeed) changed() {
	f.version++
}

func (f *NewsFeed) SetPRs(prs []domain.PullRequest) {
	f.prs = prs
	f.changed()
}

// followsPR reports whether the user authored or reviews the open pull request, whose activity the
// news follows.
func followsPR(pr domain.PullRequest) bool {
	return pr.Status == domain.PRStatusOpen && (pr.Category == domain.PRCategoryAuthored || pr.Category == domain.PRCategoryAssigned)
}

// PendingActivity returns the followed pull requests whose activity is not fetched yet, and marks
// them in flight.
func (f *NewsFeed) PendingActivity() []domain.PullRequest {
	return f.markActivityPending(func(key string) bool {
		_, loaded := f.activity[key]
		return !loaded
	})
}

// StaleActivity returns every followed pull request whose activity is not already being fetched,
// and marks them in flight. The activity already read stays shown until the new one arrives.
func (f *NewsFeed) StaleActivity() []domain.PullRequest {
	return f.markActivityPending(func(string) bool { return true })
}

func (f *NewsFeed) markActivityPending(needsFetch func(key string) bool) []domain.PullRequest {
	var pending []domain.PullRequest
	for _, pr := range f.prs {
		key := pr.Key()
		if f.activityPending[key] || !followsPR(pr) || !needsFetch(key) {
			continue
		}
		f.activityPending[key] = true
		pending = append(pending, pr)
	}
	return pending
}

func (f *NewsFeed) SetActivity(prKey string, activity []domain.Activity) {
	delete(f.activityPending, prKey)
	f.activity[prKey] = activity
	f.changed()
}

// ActivityFailed forgets the request; the pull request keeps the activity it had, if any.
func (f *NewsFeed) ActivityFailed(prKey string) {
	delete(f.activityPending, prKey)
	f.changed()
}

func (f *NewsFeed) PendingActivityCount() int {
	return len(f.activityPending)
}

// ResetActivity makes every pull request's activity be fetched again, for a refresh.
func (f *NewsFeed) ResetActivity() {
	f.activity = make(map[string][]domain.Activity)
	f.activityPending = make(map[string]bool)
	f.changed()
}

// SetPRLastViewed takes when each pull request was last opened, keeping its own copy since
// MarkPRViewed adds to it.
func (f *NewsFeed) SetPRLastViewed(lastViewed map[string]time.Time) {
	f.prLastViewed = copyViewTimes(lastViewed)
	f.changed()
}

// MarkPRViewed takes the pull request out of the news until something new happens on it.
func (f *NewsFeed) MarkPRViewed(prKey string, viewedAt time.Time) {
	f.prLastViewed[prKey] = viewedAt
	f.changed()
}

// SetRunLastViewed takes when each run was last opened, keeping its own copy since MarkRunViewed
// adds to it.
func (f *NewsFeed) SetRunLastViewed(lastViewed map[string]time.Time) {
	f.runLastViewed = copyViewTimes(lastViewed)
	f.changed()
}

// MarkRunViewed takes the run out of the news until it changes, unless it is its pipeline's latest
// failed run.
func (f *NewsFeed) MarkRunViewed(runKey string, viewedAt time.Time) {
	f.runLastViewed[runKey] = viewedAt
	f.changed()
}

func copyViewTimes(viewTimes map[string]time.Time) map[string]time.Time {
	copied := make(map[string]time.Time, len(viewTimes))
	for key, viewedAt := range viewTimes {
		copied[key] = viewedAt
	}
	return copied
}

// SetRuns takes the user's runs queued within the window, finished or not.
func (f *NewsFeed) SetRuns(runs []domain.PipelineRun) {
	f.runs = runs
	f.runsLoaded = true
	f.changed()
}

func (f *NewsFeed) RunsLoaded() bool {
	return f.runsLoaded
}

func (f *NewsFeed) SetWindow(window time.Duration) {
	f.window = window
	f.changed()
}

// Since is the oldest time news reaches back to.
func (f *NewsFeed) Since() time.Time {
	return time.Now().Add(-f.window)
}

// PRNews is what others did on the pull request since the user last opened it, but at most the
// window back, so a pull request opened long ago does not stay in the news for good. Its opening
// counts before the rest of its activity has loaded.
func (f *NewsFeed) PRNews(pr domain.PullRequest) []domain.Activity {
	activity := append([]domain.Activity{pr.OpenedActivity()}, f.activity[pr.Key()]...)
	since := f.Since()
	if viewedAt := f.prLastViewed[pr.Key()]; viewedAt.After(since) {
		since = viewedAt
	}
	return domain.ActivitySince(activity, since)
}

// Items is the news, newest first.
func (f *NewsFeed) Items() []NewsItem {
	var items []NewsItem
	for i := range f.prs {
		pr := f.prs[i]
		if !followsPR(pr) {
			continue
		}
		if news := f.PRNews(pr); len(news) > 0 {
			items = append(items, NewsItem{PR: &pr, Activity: news, At: news[0].At})
		}
	}
	for _, run := range domain.RunNews(f.runs, f.runLastViewed, f.Since()) {
		items = append(items, NewsItem{Run: &run, At: run.ChangedAt()})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].At.After(items[j].At) })
	return items
}
