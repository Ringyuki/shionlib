package catalogjobs

import (
	"context"
	"errors"
	"time"

	"github.com/riverqueue/river"

	"github.com/Ringyuki/shionlib/apps/api/internal/catalog"
)

const (
	importTimeout  = 2 * time.Minute
	rateLimitPause = time.Minute
)

type Importer interface {
	Import(ctx context.Context, ref catalog.Ref) (int, error)
}

type ImportWorker struct {
	river.WorkerDefaults[catalog.ImportJob]
	importer Importer
}

func NewImportWorker(importer Importer) *ImportWorker {
	return &ImportWorker{importer: importer}
}

func (w *ImportWorker) Timeout(*river.Job[catalog.ImportJob]) time.Duration {
	return importTimeout
}

func (w *ImportWorker) Work(ctx context.Context, job *river.Job[catalog.ImportJob]) error {
	_, err := w.importer.Import(ctx, catalog.Ref(job.Args))
	switch {
	case err == nil, errors.Is(err, catalog.ErrEntryNotFound), errors.Is(err, catalog.ErrExcluded):
		return nil
	case errors.Is(err, catalog.ErrUnknownSource):
		return river.JobCancel(err)
	case errors.Is(err, catalog.ErrRateLimited):
		return river.JobSnooze(rateLimitPause)
	default:
		return err
	}
}
