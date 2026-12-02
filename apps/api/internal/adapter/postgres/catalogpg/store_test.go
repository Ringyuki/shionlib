package catalogpg_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres"
	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/catalogpg"
	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/ent"
	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/ent/catalogsourcelink"
	entgame "github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/ent/game"
	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/ent/gamecharacterrelation"
	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/ent/gamecover"
	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/ent/gamedeveloper"
	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/ent/gamedeveloperrelation"
	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/ent/gamerelation"
	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/ent/tag"
	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/postgres/pgtest"
	"github.com/Ringyuki/shionlib/apps/api/internal/catalog"
	"github.com/Ringyuki/shionlib/apps/api/internal/catalog/catalogtest"
)

var syncedAt = time.Date(2026, 10, 3, 8, 0, 0, 0, time.UTC)

func ptr[T any](value T) *T {
	return &value
}

func fullGame() catalog.GameRecord {
	release := time.Date(2020, 4, 24, 0, 0, 0, 0, time.UTC)
	return catalog.GameRecord{
		ExternalID:   "77",
		HikarinagiID: ptr(77),
		VID:          ptr("v4242"),
		BID:          ptr("1234"),
		TitleJP:      "サクラノ詩",
		TitleZH:      "樱之诗",
		TitleEN:      "Sakura no Uta",
		IntroJP:      "あらすじ",
		IntroZH:      "简介",
		Aliases:      []string{"sakuuta"},
		ReleaseDate:  &release,
		Type:         ptr("ADV"),
		Platforms:    []string{"win"},
		NSFW:         true,
		Staffs:       []catalog.Staff{{Name: "すかぢ", Role: "剧本"}},
		Covers: []catalog.CoverRecord{
			{Language: "jp", Type: "pkgfront", URL: "https://cdn.test/a.webp", Dims: []int{800, 1200}, ThumbHash: ptr("cover-hash"), SourceKey: "0"},
			{Language: "zh", Type: "dig", URL: "https://cdn.test/b.webp", Sexual: 2, SourceKey: "1"},
		},
		Images:     []catalog.ImageRecord{{URL: "https://cdn.test/s1.webp", Dims: []int{1280, 720}, ThumbHash: ptr("image-hash"), SourceKey: "0"}},
		Links:      []catalog.Link{{Name: "official", Label: "官网", URL: "https://example.test"}},
		Tags:       []string{"纯爱", "艺术"},
		Developers: []catalog.DeveloperLink{{ExternalID: "5", HikarinagiID: ptr(5), Name: "枕", LogoThumbHash: ptr("logo-hash"), Role: "开发"}},
		Characters: []catalog.CharacterLink{{ExternalID: "9", HikarinagiID: ptr(9), NameJP: "御桜稟", NameZH: ptr("御樱禀"), Image: ptr("https://cdn.test/c.webp"), ImageThumbHash: ptr("character-hash"), Role: "main", Actor: ptr("有栖川みや美")}},
		Revision:   "2026-09-01T00:00:00Z",
	}
}

func TestApplyGameWritesTheWholeCatalogEntry(t *testing.T) {
	ctx := context.Background()
	db := pgtest.New(t)
	store := catalogpg.NewStore(db.Ent)
	creator := db.User(t)

	id, related, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, fullGame(), creator, syncedAt)
	if err != nil {
		t.Fatal(err)
	}
	wantRelated := []catalog.Ref{
		{Source: catalog.SourceHikarinagi, Entity: catalog.EntityDeveloper, ExternalID: "5"},
		{Source: catalog.SourceHikarinagi, Entity: catalog.EntityCharacter, ExternalID: "9"},
	}
	if !slices.Equal(related, wantRelated) {
		t.Fatalf("related %v", related)
	}

	row, err := db.Ent.Game.Query().Where(entgame.ID(id)).
		WithCovers(func(q *ent.GameCoverQuery) { q.Order(ent.Asc(gamecover.FieldID)) }).
		WithImages().WithLink().WithTags().
		WithDevelopers(func(q *ent.GameDeveloperRelationQuery) { q.WithDeveloper() }).
		WithCharacters(func(q *ent.GameCharacterRelationQuery) { q.WithCharacter() }).
		Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if row.CreatorID != creator || row.HID == nil || *row.HID != 77 || *row.VID != "v4242" || *row.BID != "1234" || row.Status != 1 {
		t.Fatalf("identity columns %+v", row)
	}
	if row.TitleJp != "サクラノ詩" || row.TitleZh != "樱之诗" || row.TitleEn != "Sakura no Uta" || row.IntroZh != "简介" || !row.Nsfw || *row.Type != "ADV" {
		t.Fatalf("metadata columns %+v", row)
	}
	if !slices.Equal([]string(row.Aliases), []string{"sakuuta"}) || !slices.Equal([]string(row.Platform), []string{"win"}) || row.ReleaseDate == nil || !row.ReleaseDate.Equal(time.Date(2020, 4, 24, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("list columns %+v", row)
	}
	var staffs []map[string]string
	if err := json.Unmarshal(row.Staffs, &staffs); err != nil || len(staffs) != 1 || staffs[0]["name"] != "すかぢ" || staffs[0]["role"] != "剧本" {
		t.Fatalf("staffs %s %v", row.Staffs, err)
	}
	covers := row.Edges.Covers
	if len(covers) != 2 || covers[0].URL != "https://cdn.test/a.webp" || covers[0].Language != "jp" || covers[0].Type != "pkgfront" || !slices.Equal([]int(covers[0].Dims), []int{800, 1200}) || covers[1].Sexual != 2 {
		t.Fatalf("covers %+v", covers)
	}
	if covers[0].Source == nil || *covers[0].Source != catalog.SourceHikarinagi || covers[0].SourceKey == nil || *covers[0].SourceKey != "0" {
		t.Fatalf("cover provenance %+v", covers[0])
	}
	if len(row.Edges.Images) != 1 || len(row.Edges.Link) != 1 || row.Edges.Link[0].Label != "官网" {
		t.Fatalf("images/links %+v %+v", row.Edges.Images, row.Edges.Link)
	}
	if *covers[0].ThumbHash != "cover-hash" || covers[1].ThumbHash != nil || *row.Edges.Images[0].ThumbHash != "image-hash" {
		t.Fatalf("thumbhashes %+v %+v", covers, row.Edges.Images)
	}
	if len(row.Edges.Tags) != 2 {
		t.Fatalf("tags %+v", row.Edges.Tags)
	}
	developers := row.Edges.Developers
	if len(developers) != 1 || *developers[0].Role != "开发" || developers[0].Edges.Developer.Name != "枕" || *developers[0].Edges.Developer.HID != 5 || *developers[0].Edges.Developer.LogoThumbHash != "logo-hash" {
		t.Fatalf("developers %+v", developers)
	}
	characters := row.Edges.Characters
	if len(characters) != 1 || *characters[0].Role != gamecharacterrelation.RoleMain || *characters[0].Actor != "有栖川みや美" || *characters[0].Image != "https://cdn.test/c.webp" || *characters[0].ImageThumbHash != "character-hash" {
		t.Fatalf("characters %+v", characters)
	}
	if character := characters[0].Edges.Character; character.NameJp != "御桜稟" || *character.NameZh != "御樱禀" || *character.HID != 9 || *character.ImageThumbHash != "character-hash" {
		t.Fatalf("character placeholder %+v", character)
	}
	link, err := db.Ent.CatalogSourceLink.Query().Where(catalogsourcelink.Entity("game"), catalogsourcelink.ExternalID("77")).Only(ctx)
	if err != nil || link.LocalID != id || link.SyncedAt == nil || !link.SyncedAt.Equal(syncedAt) || link.Revision == nil || *link.Revision != "2026-09-01T00:00:00Z" {
		t.Fatalf("link %+v %v", link, err)
	}
	counts, err := db.Ent.Tag.Query().Where(tag.NameIn("纯爱", "艺术")).Select(tag.FieldCount).Ints(ctx)
	if err != nil || !slices.Equal(counts, []int{1, 1}) {
		t.Fatalf("tag counts %v %v", counts, err)
	}
}

func TestReapplyReplacesChildRowsAndRecountsTags(t *testing.T) {
	ctx := context.Background()
	db := pgtest.New(t)
	store := catalogpg.NewStore(db.Ent)
	creator := db.User(t)
	first := fullGame()
	id, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, first, creator, syncedAt)
	if err != nil {
		t.Fatal(err)
	}
	second := fullGame()
	second.Tags = []string{"纯爱"}
	second.Covers = second.Covers[:1]
	second.Developers = nil
	second.ReleaseDate = nil
	second.Type = nil
	again, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, second, creator, syncedAt.Add(time.Hour))
	if err != nil || again != id {
		t.Fatalf("reapply %d %v", again, err)
	}
	row, err := db.Ent.Game.Query().Where(entgame.ID(id)).WithCovers().WithTags().WithDevelopers().Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(row.Edges.Covers) != 1 || len(row.Edges.Tags) != 1 || len(row.Edges.Developers) != 0 || row.ReleaseDate != nil || row.Type != nil {
		t.Fatalf("children were not replaced: %+v", row)
	}
	art, err := db.Ent.Tag.Query().Where(tag.Name("艺术")).Only(ctx)
	if err != nil || art.Count != 0 {
		t.Fatalf("dropped tag must be recounted: %+v %v", art, err)
	}
	if games, err := db.Ent.Game.Query().Count(ctx); err != nil || games != 1 {
		t.Fatalf("reapply must not create games: %d %v", games, err)
	}
	if developers, err := db.Ent.GameDeveloper.Query().Count(ctx); err != nil || developers != 1 {
		t.Fatalf("developer placeholders are kept: %d %v", developers, err)
	}
}

func TestScreeningAGameHidesItOnceAndMarksTheLink(t *testing.T) {
	ctx := context.Background()
	db := pgtest.New(t)
	store := catalogpg.NewStore(db.Ent)
	creator := db.User(t)
	id, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, fullGame(), creator, syncedAt)
	if err != nil {
		t.Fatal(err)
	}
	ref := catalog.Ref{Source: catalog.SourceHikarinagi, Entity: catalog.EntityGame, ExternalID: "77"}
	if screening, err := store.GameScreening(ctx, ref, id); err != nil || screening != (catalog.Screening{}) {
		t.Fatalf("a fresh game is unscreened and holds nothing: %+v %v", screening, err)
	}
	if err := store.ScreenGame(ctx, ref, id, true, syncedAt.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if row, err := db.Ent.Game.Get(ctx, id); err != nil || row.Status != 2 {
		t.Fatalf("screened game %+v %v", row, err)
	}
	link, err := db.Ent.CatalogSourceLink.Query().Where(catalogsourcelink.LocalID(id), catalogsourcelink.Entity("game")).Only(ctx)
	if err != nil || link.ScreenedAt == nil || !link.ScreenedAt.Equal(syncedAt.Add(time.Minute)) {
		t.Fatalf("link %+v %v", link, err)
	}
	if screening, err := store.GameScreening(ctx, ref, id); err != nil || !screening.Screened {
		t.Fatalf("screening is remembered: %+v %v", screening, err)
	}
	if err := db.Ent.Game.UpdateOneID(id).SetStatus(1).Exec(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, fullGame(), creator, syncedAt.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if row, err := db.Ent.Game.Get(ctx, id); err != nil || row.Status != 1 {
		t.Fatalf("syncing again keeps the status an admin gave: %+v %v", row, err)
	}
	if link, err := db.Ent.CatalogSourceLink.Get(ctx, link.ID); err != nil || !link.ScreenedAt.Equal(syncedAt.Add(time.Minute)) {
		t.Fatalf("syncing again keeps the screening: %+v %v", link, err)
	}
}

func TestGameScreeningSeesResourcesAndCompositions(t *testing.T) {
	ctx := context.Background()
	db := pgtest.New(t)
	store := catalogpg.NewStore(db.Ent)
	creator := db.User(t)
	ref := catalog.Ref{Source: catalog.SourceHikarinagi, Entity: catalog.EntityGame, ExternalID: "1"}
	withResource := db.Game(t)
	db.Ent.GameDownloadResource.Create().SetGameID(withResource).SetCreatorID(creator).ExecX(ctx)
	withComposition := db.Game(t)
	db.Ent.Composition.Create().SetGameID(withComposition).SetCreatorID(creator).SetBase(json.RawMessage(`{}`)).SetDetails(json.RawMessage(`{}`)).SetState("draft").ExecX(ctx)
	bare := db.Game(t)
	for game, want := range map[int]bool{withResource: true, withComposition: true, bare: false} {
		screening, err := store.GameScreening(ctx, ref, game)
		if err != nil || screening.Screened || screening.HasResources != want {
			t.Fatalf("game %d: %+v %v, want resources %v", game, screening, err, want)
		}
	}
	if err := store.ScreenGame(ctx, ref, bare, false, syncedAt); err != nil {
		t.Fatal(err)
	}
	if row, err := db.Ent.Game.Get(ctx, bare); err != nil || row.Status != 1 {
		t.Fatalf("screening without hiding keeps the game shown: %+v %v", row, err)
	}
}

func TestUnscreenedListsOnlyGameLinksStillToScreen(t *testing.T) {
	ctx := context.Background()
	db := pgtest.New(t)
	store := catalogpg.NewStore(db.Ent)
	link := func(entity catalog.Entity, externalID string, local int, mutate func(*ent.CatalogSourceLinkCreate)) {
		create := db.Ent.CatalogSourceLink.Create().SetSource(catalog.SourceHikarinagi).SetEntity(string(entity)).SetExternalID(externalID).SetLocalID(local).SetSyncedAt(syncedAt)
		if mutate != nil {
			mutate(create)
		}
		create.ExecX(ctx)
	}
	link(catalog.EntityGame, "1", db.Game(t), func(c *ent.CatalogSourceLinkCreate) { c.SetFailures(2) })
	link(catalog.EntityGame, "2", db.Game(t), nil)
	link(catalog.EntityGame, "3", db.Game(t), func(c *ent.CatalogSourceLinkCreate) { c.SetScreenedAt(syncedAt) })
	link(catalog.EntityGame, "4", db.Game(t), func(c *ent.CatalogSourceLinkCreate) { c.SetMissingAt(syncedAt) })
	link(catalog.EntityGame, "5", db.Game(t), func(c *ent.CatalogSourceLinkCreate) { c.SetExcludedAt(syncedAt) })
	link(catalog.EntityDeveloper, "6", 6, nil)
	link(catalog.EntityGame, "7", db.Game(t), nil)
	refs, err := store.Unscreened(ctx, catalog.SourceHikarinagi, 10)
	if err != nil {
		t.Fatal(err)
	}
	game := func(id string) catalog.Ref {
		return catalog.Ref{Source: catalog.SourceHikarinagi, Entity: catalog.EntityGame, ExternalID: id}
	}
	if want := []catalog.Ref{game("2"), game("7"), game("1")}; !slices.Equal(refs, want) {
		t.Fatalf("unscreened %v, want %v", refs, want)
	}
	if refs, err := store.Unscreened(ctx, catalog.SourceHikarinagi, 1); err != nil || len(refs) != 1 {
		t.Fatalf("limit %v %v", refs, err)
	}
}

func TestApplyGameAdoptsExistingRows(t *testing.T) {
	ctx := context.Background()

	t.Run("by hikarinagi id", func(t *testing.T) {
		db := pgtest.New(t)
		store := catalogpg.NewStore(db.Ent)
		existing := db.Game(t, func(c *ent.GameCreate) { c.SetHID(77).SetViews(12) })
		id, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, fullGame(), db.User(t), syncedAt)
		if err != nil || id != existing {
			t.Fatalf("adopted %d %v, want %d", id, err, existing)
		}
		row, err := db.Ent.Game.Get(ctx, id)
		if err != nil || row.Views != 12 || row.TitleZh != "樱之诗" {
			t.Fatalf("adopted row %+v %v", row, err)
		}
	})

	t.Run("by a unique unlinked vndb id", func(t *testing.T) {
		db := pgtest.New(t)
		store := catalogpg.NewStore(db.Ent)
		existing := db.Game(t, func(c *ent.GameCreate) { c.SetVID("v4242") })
		id, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, fullGame(), db.User(t), syncedAt)
		if err != nil || id != existing {
			t.Fatalf("adopted %d %v, want %d", id, err, existing)
		}
		row, err := db.Ent.Game.Get(ctx, id)
		if err != nil || row.HID == nil || *row.HID != 77 || *row.BID != "1234" {
			t.Fatalf("external ids were not filled in: %+v %v", row, err)
		}
	})

	t.Run("ambiguous external ids create a new row", func(t *testing.T) {
		db := pgtest.New(t)
		store := catalogpg.NewStore(db.Ent)
		first := db.Game(t, func(c *ent.GameCreate) { c.SetVID("v4242") })
		second := db.Game(t, func(c *ent.GameCreate) { c.SetBID("1234") })
		id, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, fullGame(), db.User(t), syncedAt)
		if err != nil || id == first || id == second {
			t.Fatalf("ambiguous match must not be adopted: %d %v", id, err)
		}
		row, err := db.Ent.Game.Get(ctx, id)
		if err != nil || row.HID == nil || *row.HID != 77 {
			t.Fatalf("new row %+v %v", row, err)
		}
	})

	t.Run("an external id pair owned by another game is left alone", func(t *testing.T) {
		db := pgtest.New(t)
		store := catalogpg.NewStore(db.Ent)
		owner := db.Game(t, func(c *ent.GameCreate) { c.SetBID("1234").SetVID("v4242") })
		if _, err := db.Ent.CatalogSourceLink.Create().SetSource(catalog.SourceHikarinagi).SetEntity("game").SetExternalID("12").SetLocalID(owner).Save(ctx); err != nil {
			t.Fatal(err)
		}
		id, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, fullGame(), db.User(t), syncedAt)
		if err != nil || id == owner {
			t.Fatalf("apply %d %v", id, err)
		}
		row, err := db.Ent.Game.Get(ctx, id)
		if err != nil || row.BID != nil || row.VID != nil {
			t.Fatalf("pair must stay with its owner: %+v %v", row, err)
		}
	})

	t.Run("a link to a deleted row is replaced", func(t *testing.T) {
		db := pgtest.New(t)
		store := catalogpg.NewStore(db.Ent)
		id, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, fullGame(), db.User(t), syncedAt)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Ent.Game.DeleteOneID(id).Exec(ctx); err != nil {
			t.Fatal(err)
		}
		recreated, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, fullGame(), db.User(t), syncedAt)
		if err != nil || recreated == id {
			t.Fatalf("recreate %d %v", recreated, err)
		}
	})
}

func TestRelationsPointOnlyAtLinkedGames(t *testing.T) {
	ctx := context.Background()
	db := pgtest.New(t)
	store := catalogpg.NewStore(db.Ent)
	creator := db.User(t)
	sequel := catalog.GameRecord{ExternalID: "2", TitleJP: "続編", Relations: []catalog.RelationLink{{ExternalID: "1", Type: "PREQUEL"}, {ExternalID: "404", Type: "SEQUEL"}}}
	sequelID, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, sequel, creator, syncedAt)
	if err != nil {
		t.Fatal(err)
	}
	if count, err := db.Ent.GameRelation.Query().Count(ctx); err != nil || count != 0 {
		t.Fatalf("unlinked targets are skipped: %d %v", count, err)
	}
	original := catalog.GameRecord{ExternalID: "1", TitleJP: "本編", Relations: []catalog.RelationLink{{ExternalID: "2", Type: "SEQUEL"}}}
	originalID, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, original, creator, syncedAt)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, sequel, creator, syncedAt); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Ent.GameRelation.Query().Order(ent.Asc(gamerelation.FieldFromGameID)).All(ctx)
	if err != nil || len(rows) != 2 {
		t.Fatalf("relations %+v %v", rows, err)
	}
	for _, row := range rows {
		switch row.FromGameID {
		case originalID:
			if row.ToGameID != sequelID || row.Relation != gamerelation.RelationSEQUEL {
				t.Fatalf("original relation %+v", row)
			}
		case sequelID:
			if row.ToGameID != originalID || row.Relation != gamerelation.RelationPREQUEL {
				t.Fatalf("sequel relation %+v", row)
			}
		default:
			t.Fatalf("unexpected relation %+v", row)
		}
	}
}

func TestApplyDeveloperAndCharacterFillPlaceholders(t *testing.T) {
	ctx := context.Background()
	db := pgtest.New(t)
	store := catalogpg.NewStore(db.Ent)
	gameID, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, fullGame(), db.User(t), syncedAt)
	if err != nil {
		t.Fatal(err)
	}
	placeholder, err := db.Ent.GameDeveloper.Query().Where(gamedeveloper.HID(5)).Only(ctx)
	if err != nil {
		t.Fatal(err)
	}
	developerID, err := store.ApplyDeveloper(ctx, catalog.SourceHikarinagi, catalog.DeveloperRecord{
		ExternalID:   "5",
		HikarinagiID: ptr(5),
		VID:          ptr("p100"),
		Name:         "枕",
		Aliases:      []string{"Makura"},
		IntroZH:      "开发商",
		Website:      ptr("https://makura.test"),
		Extra:        []catalog.KeyValue{{Key: "country", Value: "JP"}},
	}, syncedAt)
	if err != nil || developerID != placeholder.ID {
		t.Fatalf("developer %d %v, want %d", developerID, err, placeholder.ID)
	}
	developer, err := db.Ent.GameDeveloper.Get(ctx, developerID)
	if err != nil || *developer.VID != "p100" || *developer.Website != "https://makura.test" || developer.IntroZh != "开发商" || !slices.Equal([]string(developer.Aliases), []string{"Makura"}) {
		t.Fatalf("developer row %+v %v", developer, err)
	}
	if string(developer.ExtraInfo) != `[{"key": "country", "value": "JP"}]` {
		t.Fatalf("developer extra %s", developer.ExtraInfo)
	}

	characterID, err := store.ApplyCharacter(ctx, catalog.SourceHikarinagi, catalog.CharacterRecord{
		ExternalID:   "9",
		HikarinagiID: ptr(9),
		NameJP:       "御桜稟",
		NameEN:       ptr("Rin"),
		IntroJP:      "紹介",
		BloodType:    ptr("a"),
		Height:       ptr(158),
		Birthday:     []int{4, 1},
		Gender:       []string{"f"},
	}, syncedAt)
	if err != nil {
		t.Fatal(err)
	}
	relation, err := db.Ent.GameCharacterRelation.Query().Where(gamecharacterrelation.GameID(gameID)).Only(ctx)
	if err != nil || relation.CharacterID != characterID {
		t.Fatalf("character apply must reuse the placeholder: %+v %v", relation, err)
	}
	character, err := db.Ent.GameCharacter.Get(ctx, characterID)
	if err != nil {
		t.Fatal(err)
	}
	if character.NameZh != nil || *character.NameEn != "Rin" || *character.BloodType != "a" || *character.Height != 158 || !slices.Equal([]int(character.Birthday), []int{4, 1}) || !slices.Equal([]string(character.Gender), []string{"f"}) {
		t.Fatalf("character row %+v", character)
	}
	if relation, err := db.Ent.GameDeveloperRelation.Query().Where(gamedeveloperrelation.GameID(gameID)).Only(ctx); err != nil || relation.DeveloperID != developerID {
		t.Fatalf("developer relation %+v %v", relation, err)
	}
	refs, err := store.Stale(ctx, catalog.SourceHikarinagi, syncedAt.Add(time.Minute), 10)
	if err != nil || len(refs) != 3 {
		t.Fatalf("all synced links become stale after the interval: %v %v", refs, err)
	}
}

func TestMarkMissingHidesGamesAndRecordFailureCountsErrors(t *testing.T) {
	ctx := context.Background()
	db := pgtest.New(t)
	store := catalogpg.NewStore(db.Ent)
	id, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, fullGame(), db.User(t), syncedAt)
	if err != nil {
		t.Fatal(err)
	}
	ref := catalog.Ref{Source: catalog.SourceHikarinagi, Entity: catalog.EntityGame, ExternalID: "77"}
	if err := store.RecordFailure(ctx, ref, "x"+strings.Repeat("错", 900), syncedAt); err != nil {
		t.Fatalf("a long error is cut between characters, never inside one: %v", err)
	}
	truncated, err := db.Ent.CatalogSourceLink.Query().Where(catalogsourcelink.LocalID(id), catalogsourcelink.Entity("game")).Only(ctx)
	if err != nil || *truncated.LastError != "x"+strings.Repeat("错", 499) {
		t.Fatalf("errors are truncated to 500 characters: %+v %v", truncated, err)
	}
	if err := store.RecordFailure(ctx, ref, "boom", syncedAt); err != nil {
		t.Fatal(err)
	}
	if err := store.MarkMissing(ctx, ref, true, syncedAt); err != nil {
		t.Fatal(err)
	}
	link, err := db.Ent.CatalogSourceLink.Query().Where(catalogsourcelink.LocalID(id), catalogsourcelink.Entity("game")).Only(ctx)
	if err != nil || link.Failures != 2 || *link.LastError != "boom" || link.MissingAt == nil {
		t.Fatalf("link %+v %v", link, err)
	}
	row, err := db.Ent.Game.Get(ctx, id)
	if err != nil || row.Status != 2 {
		t.Fatalf("game must be hidden: %+v %v", row, err)
	}
}

func TestStoreContract(t *testing.T) {
	catalogtest.StoreContract(t, func(t *testing.T) catalogtest.Env {
		db := pgtest.New(t)
		return catalogtest.Env{Store: catalogpg.NewStore(db.Ent), CreatorID: db.User}
	})
}

func TestConcurrentImportsSharingTagsCommitWithExactCounts(t *testing.T) {
	ctx := context.Background()
	db := pgtest.New(t)
	store := catalogpg.NewStore(db.Ent)
	tx := postgres.NewTransactor(db.Ent)
	creator := db.User(t)
	names := make([]string, 12)
	for i := range names {
		names[i] = fmt.Sprintf("tag-%02d", i)
	}
	const games = 24
	var group errgroup.Group
	for n := range games {
		group.Go(func() error {
			record := fullGame()
			record.ExternalID = fmt.Sprint(1000 + n)
			record.HikarinagiID = ptr(1000 + n)
			record.VID, record.BID = nil, nil
			record.Relations = nil
			record.Tags = slices.Clone(names)
			record.Developers = []catalog.DeveloperLink{
				{ExternalID: "501", HikarinagiID: ptr(501), Name: "枕", Role: "开发"},
				{ExternalID: "502", HikarinagiID: ptr(502), Name: "八月", Role: "开发"},
			}
			record.Characters = []catalog.CharacterLink{
				{ExternalID: "901", HikarinagiID: ptr(901), NameJP: "御桜稟", Role: "main"},
				{ExternalID: "902", HikarinagiID: ptr(902), NameJP: "夏目藍", Role: "main"},
			}
			if n%2 == 1 {
				slices.Reverse(record.Tags)
				slices.Reverse(record.Developers)
				slices.Reverse(record.Characters)
			}
			return tx.WithinTransaction(ctx, func(ctx context.Context) error {
				_, _, err := store.ApplyGame(ctx, catalog.SourceHikarinagi, record, creator, syncedAt)
				return err
			})
		})
	}
	if err := group.Wait(); err != nil {
		t.Fatalf("concurrent imports must not deadlock: %v", err)
	}
	if developers, err := db.Ent.GameDeveloper.Query().Count(ctx); err != nil || developers != 2 {
		t.Fatalf("shared developers must be created once: %d %v", developers, err)
	}
	if links, err := db.Ent.CatalogSourceLink.Query().Where(catalogsourcelink.Entity(string(catalog.EntityCharacter))).Count(ctx); err != nil || links != 2 {
		t.Fatalf("shared characters must be linked once: %d %v", links, err)
	}
	counts, err := db.Ent.Tag.Query().Where(tag.NameIn(names...)).All(ctx)
	if err != nil || len(counts) != len(names) {
		t.Fatalf("tags %v %v", counts, err)
	}
	for _, row := range counts {
		if row.Count != games {
			t.Fatalf("tag %s counted %d, want %d", row.Name, row.Count, games)
		}
	}
}
