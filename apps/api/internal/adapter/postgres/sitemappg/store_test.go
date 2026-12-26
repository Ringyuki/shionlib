package sitemappg_test

import (
	"context"
	"testing"
	"time"

	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/ent"
	entwalkthrough "github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/ent/walkthrough"
	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/pgtest"
	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/sitemappg"
	"github.com/Ringyuki/shionlib/apps/api/internal/download"
	"github.com/Ringyuki/shionlib/apps/api/internal/sitemap"
)

type fixture struct {
	db  *pgtest.DB
	ctx context.Context
}

var (
	published = time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	edited    = time.Date(2026, 10, 2, 3, 4, 5, 0, time.UTC)
)

func (f fixture) resource(t *testing.T, gameID int, check download.CheckStatus) int {
	t.Helper()
	creator := f.db.User(t)
	resource := f.db.Ent.GameDownloadResource.Create().SetGameID(gameID).SetCreatorID(creator).SetPublishedAt(published).SaveX(f.ctx)
	f.db.Ent.GameDownloadResourceFile.Create().
		SetGameDownloadResourceID(resource.ID).
		SetType(download.FileTypeObjectStore).
		SetFileName("game.7z").
		SetFileSize(1).
		SetFileHash("hash").
		SetFileStatus(download.FileInObjectStore).
		SetFileCheckStatus(int(check)).
		SetCreatorID(creator).
		SaveX(f.ctx)
	return resource.ID
}

func (f fixture) credit(t *testing.T, name string, resourceID int) int {
	t.Helper()
	translator := f.db.Ent.Translator.Create().SetName(name).SetNameKey(name).SaveX(f.ctx).ID
	f.db.Ent.GameDownloadResourceTranslator.Create().SetResourceID(resourceID).SetTranslatorID(translator).ExecX(f.ctx)
	return translator
}

func (f fixture) developer(t *testing.T, name string, gameIDs ...int) int {
	t.Helper()
	developer := f.db.Ent.GameDeveloper.Create().SetName(name).SaveX(f.ctx).ID
	for _, gameID := range gameIDs {
		f.db.Ent.GameDeveloperRelation.Create().SetGameID(gameID).SetDeveloperID(developer).SetRole("开发").ExecX(f.ctx)
	}
	return developer
}

func (f fixture) expect(t *testing.T, section sitemap.Section, ids ...int) []sitemap.Entry {
	t.Helper()
	store := sitemappg.NewStore(f.db.Ent)
	count, err := store.Count(f.ctx, section)
	if err != nil || count != len(ids) {
		t.Fatalf("%s count: %d %v, want %d", section, count, err, len(ids))
	}
	entries, err := store.Entries(f.ctx, section, 0, 10)
	if err != nil || len(entries) != len(ids) {
		t.Fatalf("%s entries: %+v %v, want %v", section, entries, err, ids)
	}
	for i, id := range ids {
		if entries[i].ID != id {
			t.Fatalf("%s entries: %+v, want %v", section, entries, ids)
		}
	}
	return entries
}

func TestStoreListsPublicEntriesWithTheirLastChange(t *testing.T) {
	db := pgtest.New(t)
	f := fixture{db: db, ctx: context.Background()}
	bare := db.Game(t)
	safe := db.Game(t)
	adult := db.Game(t, func(c *ent.GameCreate) { c.SetNsfw(true) })
	f.resource(t, db.Game(t, func(c *ent.GameCreate) { c.SetStatus(2) }), download.CheckOK)
	f.resource(t, db.Game(t), download.CheckHarmfulPendingReview)
	plain := f.resource(t, safe, download.CheckOK)
	resource := f.resource(t, adult, download.CheckOK)
	f.resource(t, adult, download.CheckHarmfulPendingReview)
	db.Ent.GameDownloadResourceEvent.Create().SetResourceID(resource).SetKind("edited").SetCreated(edited).ExecX(f.ctx)
	walkthrough := db.Ent.Walkthrough.Create().SetGameID(bare).SetCreatorID(db.User(t)).SetText("guide").SetStatus(entwalkthrough.StatusPUBLISHED).SetUpdated(published).SaveX(f.ctx).ID
	db.Ent.Walkthrough.Create().SetGameID(bare).SetCreatorID(db.User(t)).SetText("draft").SetStatus(entwalkthrough.StatusDRAFT).ExecX(f.ctx)

	games := f.expect(t, sitemap.SectionGame, safe, adult)
	if !games[0].Modified.Equal(published) || !games[1].Modified.Equal(edited) {
		t.Fatalf("games: %+v", games)
	}
	if second, err := sitemappg.NewStore(db.Ent).Entries(f.ctx, sitemap.SectionGame, 1, 10); err != nil || len(second) != 1 || second[0].ID != adult {
		t.Fatalf("offset: %+v %v", second, err)
	}
	resources := f.expect(t, sitemap.SectionResource, plain, resource)
	if resources[1].GameID != adult || !resources[1].Modified.Equal(edited) {
		t.Fatalf("resources: %+v", resources)
	}
	walkthroughs := f.expect(t, sitemap.SectionWalkthrough, walkthrough)
	if walkthroughs[0].GameID != bare || !walkthroughs[0].Modified.Equal(published) {
		t.Fatalf("walkthroughs: %+v", walkthroughs)
	}
}

func TestStoreLeavesOutCreditsWhosePagesAreEmpty(t *testing.T) {
	db := pgtest.New(t)
	f := fixture{db: db, ctx: context.Background()}
	adult := db.Game(t, func(c *ent.GameCreate) { c.SetNsfw(true) })
	hidden := db.Game(t, func(c *ent.GameCreate) { c.SetStatus(2) })

	known := f.developer(t, "known", adult, hidden)
	f.developer(t, "unseen", hidden)
	f.developer(t, "without works")
	if developers := f.expect(t, sitemap.SectionDeveloper, known); developers[0].Modified != nil {
		t.Fatalf("developers: %+v", developers)
	}

	credited := f.credit(t, "组", f.resource(t, adult, download.CheckOK))
	f.credit(t, "隐藏", f.resource(t, hidden, download.CheckOK))
	db.Ent.Translator.Create().SetName("空").SetNameKey("空").ExecX(f.ctx)
	f.expect(t, sitemap.SectionTranslator, credited)
}
