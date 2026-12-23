package catalog

import "time"

var snapshotEntities = []Entity{EntityGame, EntityDeveloper, EntityCharacter}

type SyncState struct {
	Cursor          string
	PulledAt        *time.Time
	Changes         int
	SnapshotAt      *time.Time
	SnapshotChanges int
	FailedAt        *time.Time
	LastError       *string
}

func (s SyncState) Covers(snapshot Snapshot) bool {
	return s.Cursor != "" && s.SnapshotAt != nil && !snapshot.TakenAt.After(*s.SnapshotAt)
}

type LinkCounts struct {
	Games      int
	Developers int
	Characters int
}

type SourceStatus struct {
	Name        string
	Incremental bool
	Counts      LinkCounts
	Sync        SyncState
}

type Exclusion struct {
	Title  string
	UserID int
}

type Remover struct {
	ID   int
	Name string
}

type ExcludedEntry struct {
	Ref        Ref
	Title      *string
	ExcludedAt time.Time
	ExcludedBy *Remover
}
