package domain

import (
	"testing"
	"time"
)

var runNewsNow = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)

func newsRun(id, pipelineID int, status PipelineStatus, queuedAgo, finishedAgo time.Duration) PipelineRun {
	run := PipelineRun{ID: id, PipelineID: pipelineID, Project: "proj", AccountID: "pat", Status: status, QueuedAt: runNewsNow.Add(-queuedAgo)}
	if finishedAgo > 0 {
		run.StartedAt = run.QueuedAt
		run.FinishedAt = runNewsNow.Add(-finishedAgo)
	}
	return run
}

func runIDs(runs []PipelineRun) []int {
	ids := make([]int, len(runs))
	for i, run := range runs {
		ids[i] = run.ID
	}
	return ids
}

func TestPipelineRunChangedAt(t *testing.T) {
	queued := runNewsNow.Add(-3 * time.Hour)
	started := runNewsNow.Add(-2 * time.Hour)
	finished := runNewsNow.Add(-time.Hour)

	tests := []struct {
		name string
		run  PipelineRun
		want time.Time
	}{
		{"queued", PipelineRun{QueuedAt: queued}, queued},
		{"running", PipelineRun{QueuedAt: queued, StartedAt: started}, started},
		{"finished", PipelineRun{QueuedAt: queued, StartedAt: started, FinishedAt: finished}, finished},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.run.ChangedAt(); !got.Equal(tt.want) {
				t.Errorf("ChangedAt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRunNews_ListsUnseenRunsNewestChangeFirst(t *testing.T) {
	older := newsRun(1, 10, PipelineStatusSucceeded, 3*time.Hour, 2*time.Hour)
	newer := newsRun(2, 20, PipelineStatusRunning, time.Hour, 0)

	news := RunNews([]PipelineRun{older, newer}, nil, runNewsNow.Add(-24*time.Hour))

	if ids := runIDs(news); len(ids) != 2 || ids[0] != 2 || ids[1] != 1 {
		t.Errorf("expected runs 2 then 1, got %v", ids)
	}
}

func TestRunNews_LeavesOutRunsOpenedSinceTheyChanged(t *testing.T) {
	seen := newsRun(1, 10, PipelineStatusSucceeded, 3*time.Hour, 2*time.Hour)
	changedSinceSeen := newsRun(2, 20, PipelineStatusSucceeded, 3*time.Hour, time.Hour)
	lastViewed := map[string]time.Time{
		seen.FavoriteKey():             runNewsNow.Add(-90 * time.Minute),
		changedSinceSeen.FavoriteKey(): runNewsNow.Add(-90 * time.Minute),
	}

	news := RunNews([]PipelineRun{seen, changedSinceSeen}, lastViewed, runNewsNow.Add(-24*time.Hour))

	if ids := runIDs(news); len(ids) != 1 || ids[0] != 2 {
		t.Errorf("expected only run 2, got %v", ids)
	}
}

func TestRunNews_KeepsTheLatestFailedRunOfAPipelineEvenWhenSeen(t *testing.T) {
	failed := newsRun(1, 10, PipelineStatusFailed, 3*time.Hour, 2*time.Hour)
	lastViewed := map[string]time.Time{failed.FavoriteKey(): runNewsNow}

	news := RunNews([]PipelineRun{failed}, lastViewed, runNewsNow.Add(-24*time.Hour))

	if ids := runIDs(news); len(ids) != 1 || ids[0] != 1 {
		t.Errorf("expected the failed run, got %v", ids)
	}
}

func TestRunNews_DropsASeenFailedRunOnceALaterRunOfThePipelineExists(t *testing.T) {
	failed := newsRun(1, 10, PipelineStatusFailed, 3*time.Hour, 2*time.Hour)
	fixed := newsRun(2, 10, PipelineStatusSucceeded, time.Hour, 30*time.Minute)
	lastViewed := map[string]time.Time{failed.FavoriteKey(): runNewsNow, fixed.FavoriteKey(): runNewsNow}

	news := RunNews([]PipelineRun{failed, fixed}, lastViewed, runNewsNow.Add(-24*time.Hour))

	if len(news) != 0 {
		t.Errorf("expected no news, got %v", runIDs(news))
	}
}

func TestRunNews_LeavesOutRunsThatChangedBeforeSince(t *testing.T) {
	old := newsRun(1, 10, PipelineStatusFailed, 30*time.Hour, 29*time.Hour)

	news := RunNews([]PipelineRun{old}, nil, runNewsNow.Add(-24*time.Hour))

	if len(news) != 0 {
		t.Errorf("expected no news, got %v", runIDs(news))
	}
}
