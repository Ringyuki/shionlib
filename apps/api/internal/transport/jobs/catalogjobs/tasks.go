package catalogjobs

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/Ringyuki/shionlib/apps/api/internal/platform/jobs"
)

const (
	changesTimeout   = 9 * time.Minute
	changesSchedule  = "*/10 * * * *"
	snapshotsTimeout = time.Minute
	snapshotSchedule = "15 * * * *"
)

type Syncer interface {
	PullChanges(ctx context.Context) error
	CheckSnapshots(ctx context.Context) error
}

func Register(importer Importer, applier SnapshotApplier) func(workers *river.Workers) {
	return func(workers *river.Workers) {
		river.AddWorker(workers, NewImportWorker(importer))
		river.AddWorker(workers, NewSnapshotWorker(applier))
	}
}

func Tasks(syncer Syncer) []jobs.Task {
	return []jobs.Task{
		{Name: "catalog_changes", Schedule: changesSchedule, Timeout: changesTimeout, Run: syncer.PullChanges},
		{Name: "catalog_snapshots", Schedule: snapshotSchedule, Timeout: snapshotsTimeout, Run: syncer.CheckSnapshots},
	}
}
