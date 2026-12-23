package catalogjobs

import (
	"context"
	"errors"
	"time"

	"github.com/riverqueue/river"

	"github.com/Ringyuki/shionlib/apps/api/internal/catalog"
)

const snapshotTimeout = 4 * time.Hour

type SnapshotApplier interface {
	ApplySnapshot(ctx context.Context, source string) error
}

type SnapshotWorker struct {
	river.WorkerDefaults[catalog.SnapshotJob]
	applier SnapshotApplier
}

func NewSnapshotWorker(applier SnapshotApplier) *SnapshotWorker {
	return &SnapshotWorker{applier: applier}
}

func (w *SnapshotWorker) Timeout(*river.Job[catalog.SnapshotJob]) time.Duration {
	return snapshotTimeout
}

func (w *SnapshotWorker) Work(ctx context.Context, job *river.Job[catalog.SnapshotJob]) error {
	err := w.applier.ApplySnapshot(ctx, job.Args.Source)
	switch {
	case errors.Is(err, catalog.ErrUnknownSource), errors.Is(err, catalog.ErrNoChangeFeed):
		return river.JobCancel(err)
	case errors.Is(err, catalog.ErrRateLimited):
		return river.JobSnooze(rateLimitPause)
	default:
		return err
	}
}
