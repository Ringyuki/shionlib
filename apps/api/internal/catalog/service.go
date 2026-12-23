package catalog

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Ringyuki/shionlib/apps/api/internal/setting"
)

type Options struct {
	CreatorID int
}

type Deps struct {
	Sources   []Source
	Store     Store
	Tx        Transactor
	Queue     Queue
	Followers Followers
	Settings  setting.Source
	Now       func() time.Time
	Options   Options
}

type Service struct {
	sources   map[string]Source
	store     Store
	tx        Transactor
	queue     Queue
	followers Followers
	settings  setting.Source
	now       func() time.Time
	opts      Options
}

func NewService(deps Deps) *Service {
	byName := make(map[string]Source, len(deps.Sources))
	for _, source := range deps.Sources {
		byName[source.Name()] = source
	}
	return &Service{sources: byName, store: deps.Store, tx: deps.Tx, queue: deps.Queue, followers: deps.Followers, settings: deps.Settings, now: deps.Now, opts: deps.Options}
}

func (s *Service) source(name string) (Source, error) {
	source, ok := s.sources[name]
	if !ok {
		return nil, ErrUnknownSource.WithArgs(map[string]any{"source": name})
	}
	return source, nil
}

func (s *Service) Import(ctx context.Context, ref Ref) (int, error) {
	excluded, err := s.store.Excluded(ctx, ref)
	if err != nil {
		return 0, err
	}
	if excluded {
		return 0, ErrExcluded
	}
	return s.importEntry(ctx, ref, false)
}

func (s *Service) ImportNow(ctx context.Context, ref Ref) (int, error) {
	return s.importEntry(ctx, ref, true)
}

func (s *Service) importEntry(ctx context.Context, ref Ref, include bool) (int, error) {
	source, err := s.source(ref.Source)
	if err != nil {
		return 0, err
	}
	if !ref.Entity.Valid() || ref.ExternalID == "" {
		return 0, ErrEntryNotFound.New()
	}
	entry, err := fetch(ctx, source, ref)
	if errors.Is(err, ErrNotFound) {
		if err := s.store.MarkMissing(ctx, ref, ref.Entity == EntityGame, s.now()); err != nil {
			return 0, err
		}
		return 0, ErrEntryNotFound.New()
	}
	if errors.Is(err, ErrRateLimited) {
		return 0, ErrSourceUnavailable.Wrap(err)
	}
	if err != nil {
		return 0, ErrSourceUnavailable.Wrap(s.recorded(ctx, ref, err))
	}
	localID, related, err := s.apply(ctx, s.prepare(ref.Source, entry), include)
	if err != nil {
		return 0, s.recorded(ctx, ref, err)
	}
	for _, next := range related {
		if err := s.queue.Enqueue(ctx, ImportJob(next)); err != nil {
			return localID, err
		}
	}
	if ref.Entity == EntityGame {
		return localID, s.followers.GameImported(ctx, localID)
	}
	return localID, nil
}

func (s *Service) recorded(ctx context.Context, ref Ref, failure error) error {
	if err := s.store.RecordFailure(ctx, ref, failure.Error(), s.now()); err != nil {
		return errors.Join(failure, err)
	}
	return failure
}

func fetch(ctx context.Context, source Source, ref Ref) (Entry, error) {
	switch ref.Entity {
	case EntityGame:
		snapshot, err := source.Game(ctx, ref.ExternalID)
		return GameEntry(snapshot), err
	case EntityDeveloper:
		snapshot, err := source.Developer(ctx, ref.ExternalID)
		return DeveloperEntry(snapshot), err
	case EntityCharacter:
		snapshot, err := source.Character(ctx, ref.ExternalID)
		return CharacterEntry(snapshot), err
	default:
		return Entry{}, fmt.Errorf("unsupported catalog entity %q", ref.Entity)
	}
}

func (s *Service) prepare(source string, entry Entry) update {
	switch {
	case entry.Game != nil:
		record := ToGameRecord(source, *entry.Game)
		ref := Ref{Source: source, Entity: EntityGame, ExternalID: record.ExternalID}
		return update{ref: ref, revision: record.Revision, write: func(ctx context.Context) (int, []Ref, error) {
			id, related, err := s.store.ApplyGame(ctx, source, record, s.opts.CreatorID, s.now())
			if err != nil {
				return 0, nil, err
			}
			return id, related, s.screen(ctx, ref, id, entry.Game.Title.OriginLang)
		}}
	case entry.Developer != nil:
		record := ToDeveloperRecord(source, *entry.Developer)
		return update{ref: Ref{Source: source, Entity: EntityDeveloper, ExternalID: record.ExternalID}, revision: record.Revision, write: func(ctx context.Context) (int, []Ref, error) {
			id, err := s.store.ApplyDeveloper(ctx, source, record, s.now())
			return id, nil, err
		}}
	default:
		record := ToCharacterRecord(source, *entry.Character)
		return update{ref: Ref{Source: source, Entity: EntityCharacter, ExternalID: record.ExternalID}, revision: record.Revision, write: func(ctx context.Context) (int, []Ref, error) {
			id, err := s.store.ApplyCharacter(ctx, source, record, s.now())
			return id, nil, err
		}}
	}
}

func (s *Service) apply(ctx context.Context, change update, include bool) (int, []Ref, error) {
	var localID int
	var related []Ref
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		if include {
			if err := s.store.Include(ctx, change.ref); err != nil {
				return err
			}
		}
		var err error
		localID, related, err = change.write(ctx)
		return err
	})
	return localID, related, err
}

func (s *Service) screen(ctx context.Context, ref Ref, gameID int, originLang string) error {
	screening, err := s.store.GameScreening(ctx, ref, gameID)
	if err != nil || screening.Screened {
		return err
	}
	return s.store.ScreenGame(ctx, ref, gameID, screening.Hides(originLang, ShownLanguages.Read(s.settings)), s.now())
}

func (s *Service) Request(ctx context.Context, ref Ref) error {
	if _, err := s.source(ref.Source); err != nil {
		return err
	}
	if !ref.Entity.Valid() || ref.ExternalID == "" {
		return ErrEntryNotFound
	}
	if err := s.store.Include(ctx, ref); err != nil {
		return err
	}
	return s.queue.Enqueue(ctx, ImportJob(ref))
}

func (s *Service) Exclude(ctx context.Context, entity Entity, localID int, by Exclusion) error {
	return s.store.Exclude(ctx, entity, localID, by, s.now())
}

func (s *Service) ExcludedEntries(ctx context.Context, page, size int) ([]ExcludedEntry, int, error) {
	return s.store.ExcludedEntries(ctx, (max(page, 1)-1)*size, size)
}

func (s *Service) PullChanges(ctx context.Context) error {
	var errs []error
	for _, name := range s.Sources() {
		feed, ok := s.sources[name].(ChangeFeed)
		if !ok {
			continue
		}
		errs = append(errs, s.pull(ctx, name, feed))
	}
	return errors.Join(errs...)
}

func (s *Service) Sync(ctx context.Context, name string) (SourceStatus, error) {
	source, err := s.source(name)
	if err != nil {
		return SourceStatus{}, err
	}
	feed, ok := source.(ChangeFeed)
	if !ok {
		return SourceStatus{}, ErrNoChangeFeed.WithArgs(map[string]any{"source": name})
	}
	if err := s.pull(ctx, name, feed); err != nil {
		return SourceStatus{}, err
	}
	return s.status(ctx, name)
}

func (s *Service) Status(ctx context.Context) ([]SourceStatus, error) {
	names := s.Sources()
	statuses := make([]SourceStatus, len(names))
	for i, name := range names {
		status, err := s.status(ctx, name)
		if err != nil {
			return nil, err
		}
		statuses[i] = status
	}
	return statuses, nil
}

func (s *Service) status(ctx context.Context, name string) (SourceStatus, error) {
	counts, err := s.store.LinkCounts(ctx, name)
	if err != nil {
		return SourceStatus{}, err
	}
	state, err := s.store.SyncState(ctx, name)
	if err != nil {
		return SourceStatus{}, err
	}
	_, incremental := s.sources[name].(ChangeFeed)
	return SourceStatus{Name: name, Incremental: incremental, Counts: counts, Sync: state}, nil
}

func (s *Service) pull(ctx context.Context, name string, feed ChangeFeed) error {
	cursor, err := s.store.Cursor(ctx, name)
	if err != nil {
		return err
	}
	if cursor == "" {
		return s.queue.Enqueue(ctx, SnapshotJob{Source: name})
	}
	applied, err := s.follow(ctx, name, feed, cursor, func(cursor string) error {
		return s.store.SaveCursor(ctx, name, cursor)
	})
	if errors.Is(err, ErrCursorExpired) {
		if err := s.store.SaveCursor(ctx, name, ""); err != nil {
			return err
		}
		return s.queue.Enqueue(ctx, SnapshotJob{Source: name})
	}
	if err != nil {
		return err
	}
	return s.store.RecordPull(ctx, name, applied, s.now())
}

func (s *Service) follow(ctx context.Context, name string, feed ChangeFeed, cursor string, reached func(cursor string) error) (int, error) {
	applied := 0
	for {
		batch, err := feed.Changes(ctx, cursor, ChangesBatch.Read(s.settings))
		if errors.Is(err, ErrCursorExpired) {
			return applied, err
		}
		if err != nil {
			return applied, s.pullFailed(ctx, name, err)
		}
		for _, change := range batch.Changes {
			if err := s.applyChange(ctx, name, change); err != nil {
				return applied, err
			}
			applied++
		}
		advanced := batch.Cursor != "" && batch.Cursor != cursor
		if advanced {
			cursor = batch.Cursor
			if err := reached(cursor); err != nil {
				return applied, err
			}
		}
		if !batch.HasMore || !advanced {
			return applied, nil
		}
	}
}

func (s *Service) pullFailed(ctx context.Context, name string, failure error) error {
	if err := s.store.RecordPullFailure(ctx, name, failure.Error(), s.now()); err != nil {
		return errors.Join(failure, err)
	}
	return ErrSourceUnavailable.Wrap(failure)
}

func (s *Service) applyChange(ctx context.Context, source string, change Change) error {
	ref := Ref{Source: source, Entity: change.Entity, ExternalID: change.ExternalID}
	switch change.Kind {
	case ChangeUpsert:
		if change.Entity != EntityGame {
			if _, linked, err := s.store.LocalID(ctx, ref); err != nil || !linked {
				return err
			}
		}
		return s.queue.Enqueue(ctx, ImportJob{Source: source, Entity: change.Entity, ExternalID: change.ExternalID})
	case ChangeDelete:
		return s.store.MarkMissing(ctx, ref, change.Entity == EntityGame, s.now())
	case ChangeMerge:
		if err := s.store.MarkMissing(ctx, ref, false, s.now()); err != nil {
			return err
		}
		if change.MergedInto == "" {
			return nil
		}
		return s.queue.Enqueue(ctx, ImportJob{Source: source, Entity: change.Entity, ExternalID: change.MergedInto})
	default:
		return nil
	}
}

func (s *Service) Search(ctx context.Context, sourceName string, entity Entity, query string, page, size int) (SearchResult, error) {
	source, err := s.source(sourceName)
	if err != nil {
		return SearchResult{}, err
	}
	hits, total, err := source.Search(ctx, entity, query, page, size)
	if err != nil {
		return SearchResult{}, ErrSourceUnavailable.Wrap(err)
	}
	externalIDs := make([]string, len(hits))
	for i, hit := range hits {
		externalIDs[i] = hit.ExternalID
	}
	links, err := s.store.Links(ctx, sourceName, entity, externalIDs)
	if err != nil {
		return SearchResult{}, err
	}
	annotated := slices.Clone(hits)
	for i := range annotated {
		if link, known := links[annotated[i].ExternalID]; known {
			annotated[i].Link = &link
		}
	}
	return SearchResult{Hits: annotated, Total: total}, nil
}

func (s *Service) Find(ctx context.Context, sourceName string, entity Entity, query string, page, size int) (SearchResult, error) {
	result, err := s.Search(ctx, sourceName, entity, query, page, size)
	if err != nil {
		return SearchResult{}, err
	}
	number := strings.TrimSpace(query)
	listed := slices.ContainsFunc(result.Hits, func(hit SearchHit) bool { return hit.ExternalID == number })
	if page > 1 || listed || !isNumber(number) {
		return result, nil
	}
	links, err := s.store.Links(ctx, sourceName, entity, []string{number})
	if err != nil {
		return SearchResult{}, err
	}
	numbered := SearchHit{ExternalID: number}
	if link, known := links[number]; known {
		numbered.Link = &link
	}
	result.Hits = append([]SearchHit{numbered}, result.Hits...)
	return result, nil
}

func isNumber(text string) bool {
	if text == "" {
		return false
	}
	for _, digit := range text {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}

func (s *Service) Resolve(ctx context.Context, sourceName string, entity Entity, externalIDs []string) (map[string]int, error) {
	if _, err := s.source(sourceName); err != nil {
		return nil, err
	}
	links, err := s.store.Links(ctx, sourceName, entity, externalIDs)
	if err != nil {
		return nil, err
	}
	resolved := make(map[string]int, len(links))
	for _, externalID := range externalIDs {
		link, known := links[externalID]
		switch {
		case !known:
			if err := s.queue.Enqueue(ctx, ImportJob{Source: sourceName, Entity: entity, ExternalID: externalID}); err != nil {
				return nil, err
			}
		case !link.Excluded:
			resolved[externalID] = link.LocalID
		}
	}
	return resolved, nil
}

func (s *Service) Sources() []string {
	names := make([]string, 0, len(s.sources))
	for name := range s.sources {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func (s *Service) CheckSnapshots(ctx context.Context) error {
	for _, name := range s.Sources() {
		if _, ok := s.sources[name].(ChangeFeed); !ok {
			continue
		}
		if err := s.queue.Enqueue(ctx, SnapshotJob{Source: name}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ApplySnapshot(ctx context.Context, name string) error {
	source, err := s.source(name)
	if err != nil {
		return err
	}
	feed, ok := source.(ChangeFeed)
	if !ok {
		return ErrNoChangeFeed.WithArgs(map[string]any{"source": name})
	}
	snapshot, err := feed.Snapshot(ctx)
	if err != nil {
		return s.pullFailed(ctx, name, err)
	}
	state, err := s.store.SyncState(ctx, name)
	if err != nil {
		return err
	}
	if state.Covers(snapshot) {
		return nil
	}
	changes := 0
	for _, entity := range snapshotEntities {
		applied, err := s.applyEntries(ctx, name, feed, snapshot, entity)
		if err != nil {
			return err
		}
		changes += applied
	}
	cursor := snapshot.Cursor
	_, err = s.follow(ctx, name, feed, cursor, func(reached string) error {
		cursor = reached
		return nil
	})
	if errors.Is(err, ErrCursorExpired) {
		return s.pullFailed(ctx, name, err)
	}
	if err != nil {
		return err
	}
	current, err := s.store.Cursor(ctx, name)
	if err != nil {
		return err
	}
	if current == "" {
		if err := s.store.SaveCursor(ctx, name, cursor); err != nil {
			return err
		}
	}
	return s.store.RecordSnapshot(ctx, name, snapshot.TakenAt, changes, s.now())
}

func (s *Service) applyEntries(ctx context.Context, name string, feed ChangeFeed, snapshot Snapshot, entity Entity) (int, error) {
	size := ChangesBatch.Read(s.settings)
	batch := make([]Entry, 0, size)
	listed := map[string]bool{}
	applied := 0
	var failure error
	flush := func() error {
		count, err := s.applyBatch(ctx, name, snapshot, entity, batch)
		applied += count
		batch = batch[:0]
		failure = err
		return err
	}
	err := feed.SnapshotEntries(ctx, entity, func(entry Entry) error {
		listed[entry.ExternalID] = true
		batch = append(batch, entry)
		if len(batch) < size {
			return nil
		}
		return flush()
	})
	if failure != nil {
		return applied, failure
	}
	if err != nil {
		return applied, s.pullFailed(ctx, name, err)
	}
	if err := flush(); err != nil {
		return applied, err
	}
	return applied, s.checkUnlisted(ctx, name, snapshot, entity, listed)
}

func (s *Service) applyBatch(ctx context.Context, name string, snapshot Snapshot, entity Entity, entries []Entry) (int, error) {
	externalIDs := make([]string, len(entries))
	for i, entry := range entries {
		externalIDs[i] = entry.ExternalID
	}
	links, err := s.store.Links(ctx, name, entity, externalIDs)
	if err != nil {
		return 0, err
	}
	applied := 0
	for _, entry := range entries {
		link, known := links[entry.ExternalID]
		if !known && entity != EntityGame || link.Excluded || link.CheckedSince(snapshot.TakenAt) {
			continue
		}
		change := s.prepare(name, entry)
		if known && link.MissingAt == nil && link.Revision == change.revision {
			continue
		}
		written, err := s.applyListed(ctx, change)
		if err != nil {
			return applied, err
		}
		if written {
			applied++
		}
	}
	return applied, nil
}

func (s *Service) applyListed(ctx context.Context, change update) (bool, error) {
	localID, _, err := s.apply(ctx, change, false)
	if err != nil {
		if ctx.Err() != nil {
			return false, err
		}
		return false, s.queue.Enqueue(ctx, ImportJob(change.ref))
	}
	if change.ref.Entity != EntityGame {
		return true, nil
	}
	return true, s.followers.GameImported(ctx, localID)
}

func (s *Service) checkUnlisted(ctx context.Context, name string, snapshot Snapshot, entity Entity, listed map[string]bool) error {
	linked, err := s.store.LinkedBefore(ctx, name, entity, snapshot.TakenAt)
	if err != nil {
		return err
	}
	for _, externalID := range linked {
		if listed[externalID] {
			continue
		}
		if err := s.queue.Enqueue(ctx, ImportJob{Source: name, Entity: entity, ExternalID: externalID}); err != nil {
			return err
		}
	}
	return nil
}
