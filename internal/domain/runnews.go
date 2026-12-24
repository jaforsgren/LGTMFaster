package domain

import (
	"fmt"
	"sort"
	"time"
)

// ChangedAt is when the run last changed state: when it finished, else started, else was queued.
func (r PipelineRun) ChangedAt() time.Time {
	switch {
	case !r.FinishedAt.IsZero():
		return r.FinishedAt
	case !r.StartedAt.IsZero():
		return r.StartedAt
	default:
		return r.QueuedAt
	}
}

func (r PipelineRun) pipelineKey() string {
	return fmt.Sprintf("%s:%s:%d", r.AccountID, r.Project, r.PipelineID)
}

// RunNews picks the user's runs worth telling about, newest change first: those that changed after
// since and were not opened since they changed, and the latest run of each pipeline when it failed,
// opened or not, since the pipeline stays broken until a later run. lastViewed maps
// PipelineRun.FavoriteKey to when the run was last opened.
func RunNews(runs []PipelineRun, lastViewed map[string]time.Time, since time.Time) []PipelineRun {
	latest := latestRunPerPipeline(runs)
	var news []PipelineRun
	for _, run := range runs {
		changedAt := run.ChangedAt()
		if !changedAt.After(since) {
			continue
		}
		unseen := lastViewed[run.FavoriteKey()].Before(changedAt)
		latestFailed := run.Status == PipelineStatusFailed && latest[run.pipelineKey()].FavoriteKey() == run.FavoriteKey()
		if unseen || latestFailed {
			news = append(news, run)
		}
	}
	sort.SliceStable(news, func(i, j int) bool { return news[i].ChangedAt().After(news[j].ChangedAt()) })
	return news
}

func latestRunPerPipeline(runs []PipelineRun) map[string]PipelineRun {
	latest := make(map[string]PipelineRun)
	for _, run := range runs {
		key := run.pipelineKey()
		if current, ok := latest[key]; !ok || run.QueuedAt.After(current.QueuedAt) {
			latest[key] = run
		}
	}
	return latest
}
