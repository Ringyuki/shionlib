package catalogjobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Ringyuki/shionlib/apps/api/internal/catalog"
	"github.com/Ringyuki/shionlib/apps/api/internal/transport/jobs/catalogjobs"
)

type applierFunc func(ctx context.Context, source string) error

func (f applierFunc) ApplySnapshot(ctx context.Context, source string) error {
	return f(ctx, source)
}

func TestSnapshotWorkerMapsOutcomesToJobResults(t *testing.T) {
	job := &river.Job[catalog.SnapshotJob]{Args: catalog.SnapshotJob{Source: catalog.SourceHikarinagi}}
	run := func(outcome error) error {
		return catalogjobs.NewSnapshotWorker(applierFunc(func(_ context.Context, source string) error {
			if source != catalog.SourceHikarinagi {
				t.Fatalf("source %q", source)
			}
			return outcome
		})).Work(context.Background(), job)
	}
	if err := run(nil); err != nil {
		t.Fatal(err)
	}
	var cancel *rivertype.JobCancelError
	for _, outcome := range []error{catalog.ErrUnknownSource.New(), catalog.ErrNoChangeFeed.New()} {
		if err := run(outcome); !errors.As(err, &cancel) {
			t.Fatalf("expected cancel, got %v", err)
		}
	}
	var snooze *rivertype.JobSnoozeError
	if err := run(catalog.ErrSourceUnavailable.Wrap(catalog.ErrRateLimited)); !errors.As(err, &snooze) || snooze.Duration != time.Minute {
		t.Fatalf("expected snooze, got %v", err)
	}
	failure := errors.New("unexpected end")
	if err := run(failure); !errors.Is(err, failure) || errors.As(err, &cancel) {
		t.Fatalf("expected a retryable error, got %v", err)
	}
	if timeout := catalogjobs.NewSnapshotWorker(nil).Timeout(job); timeout < time.Hour {
		t.Fatalf("the first snapshot takes a while: %s", timeout)
	}
}
