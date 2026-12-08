package catalogtest

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/Ringyuki/shionlib/apps/api/internal/catalog"
)

type LinkState struct {
	LocalID    int
	SyncedAt   *time.Time
	MissingAt  *time.Time
	Excluded   *time.Time
	Exclusion  catalog.Exclusion
	Failures   int
	LastError  string
	ScreenedAt *time.Time
	order      int
}

type Store struct {
	mu         sync.Mutex
	seq        int
	links      map[catalog.Ref]*LinkState
	cursors    map[string]string
	syncs      map[string]catalog.SyncState
	Games      map[int]catalog.GameRecord
	Developers map[int]catalog.DeveloperRecord
	Characters map[int]catalog.CharacterRecord
	Hidden     map[int]bool
	Resources  map[int]bool
	ApplyErr   error
}

func NewStore() *Store {
	return &Store{
		links:      map[catalog.Ref]*LinkState{},
		cursors:    map[string]string{},
		syncs:      map[string]catalog.SyncState{},
		Games:      map[int]catalog.GameRecord{},
		Developers: map[int]catalog.DeveloperRecord{},
		Characters: map[int]catalog.CharacterRecord{},
		Hidden:     map[int]bool{},
		Resources:  map[int]bool{},
	}
}

func (s *Store) Link(ref catalog.Ref) (LinkState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.links[ref]
	if !ok {
		return LinkState{}, false
	}
	return *state, true
}

func (s *Store) Seed(ref catalog.Ref, syncedAt *time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.claim(ref)
	state.SyncedAt = syncedAt
	return state.LocalID
}

func (s *Store) Screen(ref catalog.Ref, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.claim(ref).ScreenedAt = &at
}

func (s *Store) claim(ref catalog.Ref) *LinkState {
	if state, ok := s.links[ref]; ok {
		return state
	}
	s.seq++
	state := &LinkState{LocalID: s.seq, order: s.seq}
	s.links[ref] = state
	return state
}

func (s *Store) synced(state *LinkState, at time.Time) {
	state.SyncedAt = &at
	state.MissingAt = nil
	state.Failures = 0
	state.LastError = ""
}

func (s *Store) ApplyGame(_ context.Context, source string, record catalog.GameRecord, _ int, at time.Time) (int, []catalog.Ref, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ApplyErr != nil {
		return 0, nil, s.ApplyErr
	}
	state := s.claim(catalog.Ref{Source: source, Entity: catalog.EntityGame, ExternalID: record.ExternalID})
	s.Games[state.LocalID] = record
	var related []catalog.Ref
	seen := map[catalog.Ref]bool{}
	for _, credit := range record.Developers {
		ref := catalog.Ref{Source: source, Entity: catalog.EntityDeveloper, ExternalID: credit.ExternalID}
		linked := s.claim(ref)
		if _, ok := s.Developers[linked.LocalID]; !ok {
			s.Developers[linked.LocalID] = catalog.DeveloperRecord{ExternalID: credit.ExternalID, Name: credit.Name}
		}
		if linked.SyncedAt == nil && !seen[ref] {
			seen[ref] = true
			related = append(related, ref)
		}
	}
	for _, credit := range record.Characters {
		ref := catalog.Ref{Source: source, Entity: catalog.EntityCharacter, ExternalID: credit.ExternalID}
		linked := s.claim(ref)
		if _, ok := s.Characters[linked.LocalID]; !ok {
			s.Characters[linked.LocalID] = catalog.CharacterRecord{ExternalID: credit.ExternalID, NameJP: credit.NameJP}
		}
		if linked.SyncedAt == nil && !seen[ref] {
			seen[ref] = true
			related = append(related, ref)
		}
	}
	s.synced(state, at)
	return state.LocalID, related, nil
}

func (s *Store) ApplyDeveloper(_ context.Context, source string, record catalog.DeveloperRecord, at time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ApplyErr != nil {
		return 0, s.ApplyErr
	}
	state := s.claim(catalog.Ref{Source: source, Entity: catalog.EntityDeveloper, ExternalID: record.ExternalID})
	s.Developers[state.LocalID] = record
	s.synced(state, at)
	return state.LocalID, nil
}

func (s *Store) ApplyCharacter(_ context.Context, source string, record catalog.CharacterRecord, at time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ApplyErr != nil {
		return 0, s.ApplyErr
	}
	state := s.claim(catalog.Ref{Source: source, Entity: catalog.EntityCharacter, ExternalID: record.ExternalID})
	s.Characters[state.LocalID] = record
	s.synced(state, at)
	return state.LocalID, nil
}

func (s *Store) MarkMissing(_ context.Context, ref catalog.Ref, hide bool, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.links[ref]
	if !ok {
		return nil
	}
	state.MissingAt = &at
	if hide && ref.Entity == catalog.EntityGame {
		s.Hidden[state.LocalID] = true
	}
	return nil
}

func (s *Store) Exclude(_ context.Context, entity catalog.Entity, localID int, by catalog.Exclusion, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ref, state := range s.links {
		if ref.Entity == entity && state.LocalID == localID {
			state.Excluded = &at
			state.Exclusion = by
		}
	}
	return nil
}

func (s *Store) Include(_ context.Context, ref catalog.Ref) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if state, ok := s.links[ref]; ok {
		state.Excluded = nil
		state.Exclusion = catalog.Exclusion{}
	}
	return nil
}

func (s *Store) ExcludedEntries(_ context.Context, offset, limit int) ([]catalog.ExcludedEntry, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	type excluded struct {
		entry catalog.ExcludedEntry
		order int
	}
	var all []excluded
	for ref, state := range s.links {
		if state.Excluded == nil {
			continue
		}
		entry := catalog.ExcludedEntry{Ref: ref, ExcludedAt: *state.Excluded}
		if state.Exclusion.Title != "" {
			title := state.Exclusion.Title
			entry.Title = &title
		}
		if state.Exclusion.UserID != 0 {
			entry.ExcludedBy = &catalog.Remover{ID: state.Exclusion.UserID}
		}
		all = append(all, excluded{entry: entry, order: state.order})
	}
	slices.SortFunc(all, func(a, b excluded) int {
		return cmp.Or(b.entry.ExcludedAt.Compare(a.entry.ExcludedAt), cmp.Compare(b.order, a.order))
	})
	entries := make([]catalog.ExcludedEntry, 0, limit)
	for i := offset; i < len(all) && len(entries) < limit; i++ {
		entries = append(entries, all[i].entry)
	}
	return entries, len(all), nil
}

func (s *Store) LinkCounts(_ context.Context, source string) (catalog.LinkCounts, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var counts catalog.LinkCounts
	for ref, state := range s.links {
		if ref.Source != source || state.Excluded != nil {
			continue
		}
		switch ref.Entity {
		case catalog.EntityGame:
			counts.Games++
		case catalog.EntityDeveloper:
			counts.Developers++
		case catalog.EntityCharacter:
			counts.Characters++
		}
	}
	return counts, nil
}

func (s *Store) Excluded(_ context.Context, ref catalog.Ref) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.links[ref]
	return ok && state.Excluded != nil, nil
}

func (s *Store) Links(_ context.Context, source string, entity catalog.Entity, externalIDs []string) (map[string]catalog.SourceLink, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	links := map[string]catalog.SourceLink{}
	for _, externalID := range externalIDs {
		if state, ok := s.links[catalog.Ref{Source: source, Entity: entity, ExternalID: externalID}]; ok {
			links[externalID] = catalog.SourceLink{LocalID: state.LocalID, Excluded: state.Excluded != nil, Missing: state.MissingAt != nil}
		}
	}
	return links, nil
}

func (s *Store) RecordFailure(_ context.Context, ref catalog.Ref, reason string, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if state, ok := s.links[ref]; ok {
		state.Failures++
		state.LastError = reason
	}
	return nil
}

func (s *Store) Unscreened(_ context.Context, source string, limit int) ([]catalog.Ref, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	type candidate struct {
		ref   catalog.Ref
		state *LinkState
	}
	var candidates []candidate
	for ref, state := range s.links {
		if ref.Source == source && ref.Entity == catalog.EntityGame && state.ScreenedAt == nil && state.MissingAt == nil && state.Excluded == nil {
			candidates = append(candidates, candidate{ref: ref, state: state})
		}
	}
	slices.SortFunc(candidates, func(a, b candidate) int {
		if a.state.Failures != b.state.Failures {
			return cmp.Compare(a.state.Failures, b.state.Failures)
		}
		return cmp.Compare(a.state.order, b.state.order)
	})
	refs := make([]catalog.Ref, 0, min(limit, len(candidates)))
	for _, c := range candidates[:min(limit, len(candidates))] {
		refs = append(refs, c.ref)
	}
	return refs, nil
}

func (s *Store) GameScreening(_ context.Context, ref catalog.Ref, gameID int) (catalog.Screening, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if state, ok := s.links[ref]; ok && state.ScreenedAt != nil {
		return catalog.Screening{Screened: true}, nil
	}
	return catalog.Screening{HasResources: s.Resources[gameID]}, nil
}

func (s *Store) ScreenGame(_ context.Context, ref catalog.Ref, gameID int, hide bool, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if hide {
		s.Hidden[gameID] = true
	}
	s.claim(ref).ScreenedAt = &at
	return nil
}

func (s *Store) Stale(_ context.Context, source string, before time.Time, limit int) ([]catalog.Ref, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	type candidate struct {
		ref   catalog.Ref
		state *LinkState
	}
	var candidates []candidate
	for ref, state := range s.links {
		if ref.Source != source || state.MissingAt != nil || state.Excluded != nil {
			continue
		}
		if state.SyncedAt == nil || state.SyncedAt.Before(before) {
			candidates = append(candidates, candidate{ref: ref, state: state})
		}
	}
	slices.SortFunc(candidates, func(a, b candidate) int {
		switch {
		case a.state.SyncedAt == nil && b.state.SyncedAt != nil:
			return -1
		case a.state.SyncedAt != nil && b.state.SyncedAt == nil:
			return 1
		case a.state.SyncedAt != nil && !a.state.SyncedAt.Equal(*b.state.SyncedAt):
			return a.state.SyncedAt.Compare(*b.state.SyncedAt)
		}
		return cmp.Compare(a.state.order, b.state.order)
	})
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}
	refs := make([]catalog.Ref, len(candidates))
	for i, c := range candidates {
		refs[i] = c.ref
	}
	return refs, nil
}

func (s *Store) LocalID(_ context.Context, ref catalog.Ref) (int, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.links[ref]
	if !ok {
		return 0, false, nil
	}
	return state.LocalID, true, nil
}

func (s *Store) Cursor(_ context.Context, source string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cursors[source], nil
}

func (s *Store) SaveCursor(_ context.Context, source, cursor string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cursors[source] = cursor
	return nil
}

func (s *Store) SyncState(_ context.Context, source string) (catalog.SyncState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.syncs[source]
	state.Cursor = s.cursors[source]
	return state, nil
}

func (s *Store) RecordPull(_ context.Context, source string, changes int, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.syncs[source] = catalog.SyncState{PulledAt: &at, Changes: changes}
	return nil
}

func (s *Store) RecordPullFailure(_ context.Context, source, reason string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.syncs[source]
	state.FailedAt, state.LastError = &at, &reason
	s.syncs[source] = state
	return nil
}

type Source struct {
	SourceName string
	Games      map[string]catalog.GameSnapshot
	Developers map[string]catalog.DeveloperSnapshot
	Characters map[string]catalog.CharacterSnapshot
	Hits       map[catalog.Entity][]catalog.SearchHit
	Feed       map[string]catalog.ChangeBatch
	Expired    map[string]bool
	Snapshots  map[catalog.Entity]catalog.Snapshot
	Err        error
	mu         sync.Mutex
	Requests   []string
}

func NewSource(name string) *Source {
	return &Source{
		SourceName: name,
		Games:      map[string]catalog.GameSnapshot{},
		Developers: map[string]catalog.DeveloperSnapshot{},
		Characters: map[string]catalog.CharacterSnapshot{},
		Hits:       map[catalog.Entity][]catalog.SearchHit{},
		Feed:       map[string]catalog.ChangeBatch{},
		Expired:    map[string]bool{},
		Snapshots:  map[catalog.Entity]catalog.Snapshot{},
	}
}

func (s *Source) Name() string {
	return s.SourceName
}

func (s *Source) record(request string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Requests = append(s.Requests, request)
}

func (s *Source) Game(_ context.Context, externalID string) (catalog.GameSnapshot, error) {
	s.record("game:" + externalID)
	if s.Err != nil {
		return catalog.GameSnapshot{}, s.Err
	}
	snapshot, ok := s.Games[externalID]
	if !ok {
		return catalog.GameSnapshot{}, catalog.ErrNotFound
	}
	return snapshot, nil
}

func (s *Source) Developer(_ context.Context, externalID string) (catalog.DeveloperSnapshot, error) {
	s.record("developer:" + externalID)
	if s.Err != nil {
		return catalog.DeveloperSnapshot{}, s.Err
	}
	snapshot, ok := s.Developers[externalID]
	if !ok {
		return catalog.DeveloperSnapshot{}, catalog.ErrNotFound
	}
	return snapshot, nil
}

func (s *Source) Character(_ context.Context, externalID string) (catalog.CharacterSnapshot, error) {
	s.record("character:" + externalID)
	if s.Err != nil {
		return catalog.CharacterSnapshot{}, s.Err
	}
	snapshot, ok := s.Characters[externalID]
	if !ok {
		return catalog.CharacterSnapshot{}, catalog.ErrNotFound
	}
	return snapshot, nil
}

func (s *Source) Search(_ context.Context, entity catalog.Entity, query string, page, size int) ([]catalog.SearchHit, int, error) {
	s.record("search:" + string(entity) + ":" + query)
	if s.Err != nil {
		return nil, 0, s.Err
	}
	hits := s.Hits[entity]
	start := min((page-1)*size, len(hits))
	end := min(start+size, len(hits))
	return hits[start:end], len(hits), nil
}

func (s *Source) Changes(_ context.Context, cursor string, _ int) (catalog.ChangeBatch, error) {
	s.record("changes:" + cursor)
	if s.Err != nil {
		return catalog.ChangeBatch{}, s.Err
	}
	if s.Expired[cursor] {
		return catalog.ChangeBatch{}, catalog.ErrCursorExpired
	}
	batch, ok := s.Feed[cursor]
	if !ok {
		return catalog.ChangeBatch{Cursor: cursor}, nil
	}
	return batch, nil
}

func (s *Source) Snapshot(_ context.Context, entity catalog.Entity) (catalog.Snapshot, error) {
	s.record("snapshot:" + string(entity))
	if s.Err != nil {
		return catalog.Snapshot{}, s.Err
	}
	snapshot, ok := s.Snapshots[entity]
	if !ok {
		return catalog.Snapshot{}, catalog.ErrNotFound
	}
	return snapshot, nil
}

type Queue struct {
	mu   sync.Mutex
	Jobs []catalog.ImportJob
	Err  error
}

func (q *Queue) Enqueue(_ context.Context, job interface{ Kind() string }) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.Err != nil {
		return q.Err
	}
	if imported, ok := job.(catalog.ImportJob); ok {
		q.Jobs = append(q.Jobs, imported)
	}
	return nil
}

func (q *Queue) Refs() []catalog.Ref {
	q.mu.Lock()
	defer q.mu.Unlock()
	refs := make([]catalog.Ref, len(q.Jobs))
	for i, job := range q.Jobs {
		refs[i] = catalog.Ref(job)
	}
	return refs
}

type Followers struct {
	Games []int
}

func (f *Followers) GameImported(_ context.Context, gameID int) error {
	f.Games = append(f.Games, gameID)
	return nil
}
