package hikarinagi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Ringyuki/shionlib/apps/api/internal/catalog"
)

func TestGameCombinesDetailAndSubresources(t *testing.T) {
	source, api := setup(t, map[string]string{
		"/galgames/77":            "{" + galgameDetail + "}",
		"/galgames/77/releases":   `{"items": ` + galgameReleases + `}`,
		"/galgames/77/credits":    `{"items": ` + galgameCredits + `}`,
		"/galgames/77/characters": `{"items": ` + galgameCharacters + `}`,
		"/galgames/77/relations":  `{"items": ` + galgameRelations + `}`,
	})
	snapshot, err := source.Game(context.Background(), "77")
	if err != nil {
		t.Fatal(err)
	}
	checkGame(t, snapshot)
	if api.tokens != 1 || len(api.paths) != 5 {
		t.Fatalf("one token and five requests, got %d and %v", api.tokens, api.paths)
	}
}

func TestDeveloperAndCharacterDetails(t *testing.T) {
	source, _ := setup(t, map[string]string{"/producers/5": producerDetail, "/characters/9": characterDetail})
	developer, err := source.Developer(context.Background(), "5")
	if err != nil {
		t.Fatal(err)
	}
	checkDeveloper(t, developer)
	character, err := source.Character(context.Background(), "9")
	if err != nil {
		t.Fatal(err)
	}
	checkCharacter(t, character)
}

func TestOnlyAnEntryTheSourceNamesAsGoneIsMissing(t *testing.T) {
	source, api := setup(t, map[string]string{})
	for path, code := range map[string]string{"/galgames/1": "GALGAME_NOT_FOUND", "/producers/1": "PRODUCER_NOT_FOUND", "/characters/1": "CHARACTER_NOT_FOUND", "/galgames/2": "WIKI_RESOURCE_MERGED", "/galgames/3": "COMMON_NOT_FOUND"} {
		api.fail(path, http.StatusNotFound, code)
	}
	if _, err := source.Game(context.Background(), "1"); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("game: %v", err)
	}
	if _, err := source.Developer(context.Background(), "1"); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("developer: %v", err)
	}
	if _, err := source.Character(context.Background(), "1"); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("character: %v", err)
	}
	if _, err := source.Game(context.Background(), "2"); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("merged: %v", err)
	}
	if _, err := source.Game(context.Background(), "not-a-number"); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("invalid id: %v", err)
	}
	for _, id := range []string{"3", "4"} {
		if _, err := source.Game(context.Background(), id); err == nil || errors.Is(err, catalog.ErrNotFound) || !strings.Contains(err.Error(), "status 404") {
			t.Fatalf("an address that does not exist never removes an entry: %v", err)
		}
	}
}

func TestErrorsMapToCatalogSentinels(t *testing.T) {
	source, api := setup(t, map[string]string{})
	api.fail("/producers/1", http.StatusTooManyRequests, "COMMON_RATE_LIMITED")
	if _, err := source.Developer(context.Background(), "1"); !errors.Is(err, catalog.ErrRateLimited) {
		t.Fatalf("429: %v", err)
	}
	api.fail("/characters/1", http.StatusBadGateway, "X")
	if _, err := source.Character(context.Background(), "1"); err == nil || errors.Is(err, catalog.ErrNotFound) || !strings.Contains(err.Error(), "status 502") {
		t.Fatalf("502: %v", err)
	}
	api.routes["/characters/2"] = `null`
	if _, err := source.Character(context.Background(), "2"); err == nil || errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("null data: %v", err)
	}
}

func TestSearchReadsEachTypeOfSummary(t *testing.T) {
	source, api := setup(t, map[string]string{
		"/search": `{"items": [
			{"type": "GALGAME", "id": 77, "title": {"original": "サクラノ詩", "chinese": "樱之诗"}, "makers": [{"name": "枕", "person_id": null, "producer_id": 5}], "cover": {"url": "https://cdn.test/c.webp", "width": 1, "height": 1, "sexual": 0, "violence": 0}},
			{"type": "CHARACTER", "id": 3, "name": {"original": "御桜稟", "chinese": null}, "image": null},
			{"type": "PRODUCER", "id": 5, "name": {"original": "枕"}, "image": {"url": "https://cdn.test/l.webp"}}
		], "meta": {"page": 2, "page_size": 5, "total_items": 6, "item_count": 3, "total_pages": 2}}`,
	})
	hits, total, err := source.Search(context.Background(), catalog.EntityGame, "サクラ", 2, 5)
	if err != nil {
		t.Fatal(err)
	}
	if total != 6 || len(hits) != 1 || hits[0].ExternalID != "77" || hits[0].Title != "サクラノ詩" || *hits[0].Subtitle != "樱之诗" || *hits[0].Developer != "枕" || *hits[0].CoverURL != "https://cdn.test/c.webp" {
		t.Fatalf("hits %+v total %d", hits, total)
	}
	characters, _, err := source.Search(context.Background(), catalog.EntityCharacter, "サクラ", 2, 5)
	if err != nil || len(characters) != 1 || characters[0].ExternalID != "3" || characters[0].Title != "御桜稟" || characters[0].Subtitle != nil || characters[0].CoverURL != nil {
		t.Fatalf("characters %+v %v", characters, err)
	}
	developers, _, err := source.Search(context.Background(), catalog.EntityDeveloper, "サクラ", 2, 5)
	if err != nil || len(developers) != 1 || developers[0].Title != "枕" || *developers[0].CoverURL != "https://cdn.test/l.webp" {
		t.Fatalf("developers %+v %v", developers, err)
	}
	if _, _, err := source.Search(context.Background(), "tag", "サクラ", 1, 5); err == nil {
		t.Fatal("unsupported entities must be rejected")
	}
	if api.paths[0] != "/v4/search?page=2&page_size=5&q=%E3%82%B5%E3%82%AF%E3%83%A9&types=GALGAME" {
		t.Fatalf("paths %v", api.paths)
	}
}

func TestChangesKeepTheEntriesHeldHere(t *testing.T) {
	source, api := setup(t, map[string]string{
		"/catalog/changes": `{"items": [{"id": 14, "type": "GALGAME", "resource_id": 77, "kind": "UPSERT", "merged_into": null, "series_id": null, "created_at": "t"}, {"id": 11, "type": "LIGHT_NOVEL", "resource_id": 1, "kind": "UPSERT", "merged_into": null, "series_id": null, "created_at": "t"}, {"id": 12, "type": "LIGHT_NOVEL_VOLUME", "resource_id": 31, "kind": "UPSERT", "merged_into": null, "series_id": 1, "created_at": "t"}, {"id": 13, "type": "PRODUCER", "resource_id": 5, "kind": "MERGE", "merged_into": 6, "series_id": null, "created_at": "t"}, {"id": 15, "type": "CHARACTER", "resource_id": 9, "kind": "DELETE", "merged_into": null, "series_id": null, "created_at": "t"}], "cursor": "734120-14026721", "has_more": true}`,
	})
	batch, err := source.Changes(context.Background(), "", 50)
	if err != nil {
		t.Fatal(err)
	}
	want := []catalog.Change{
		{Entity: catalog.EntityGame, ExternalID: "77", Kind: catalog.ChangeUpsert},
		{Entity: catalog.EntityDeveloper, ExternalID: "5", Kind: catalog.ChangeMerge, MergedInto: "6"},
		{Entity: catalog.EntityCharacter, ExternalID: "9", Kind: catalog.ChangeDelete},
	}
	if !slices.Equal(batch.Changes, want) || batch.Cursor != "734120-14026721" || !batch.HasMore {
		t.Fatalf("volumes and other works are skipped, the cursor is the page's own: %+v", batch)
	}
	if _, err := source.Changes(context.Background(), "734120-14026721", 50); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(api.paths, []string{"/v4/catalog/changes?limit=50", "/v4/catalog/changes?cursor=734120-14026721&limit=50"}) {
		t.Fatalf("paths %v", api.paths)
	}
	api.fail("/catalog/changes", http.StatusGone, "CATALOG_CURSOR_EXPIRED")
	if _, err := source.Changes(context.Background(), "1-1", 100); !errors.Is(err, catalog.ErrCursorExpired) {
		t.Fatalf("410: %v", err)
	}
}

func TestAnEmptyPageHandsBackTheSameCursor(t *testing.T) {
	source, _ := setup(t, map[string]string{"/catalog/changes": `{"items": [], "cursor": "734120-14026721", "has_more": false}`})
	batch, err := source.Changes(context.Background(), "734120-14026721", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Changes) != 0 || batch.Cursor != "734120-14026721" || batch.HasMore {
		t.Fatalf("batch %+v", batch)
	}
}

func TestSnapshotLinesReadLikeTheDetails(t *testing.T) {
	source, api := setup(t, map[string]string{})
	line := "{" + galgameDetail + `, "releases": ` + galgameReleases + `, "credits": ` + galgameCredits + `, "characters": ` + galgameCharacters + `, "relations": ` + galgameRelations + "}"
	api.take(t, map[string][]string{"GALGAME": {oneLine(line), `{"id": 78, "title": {"original": "続"}}`}, "PRODUCER": {oneLine(producerDetail)}, "CHARACTER": {oneLine(characterDetail)}})
	taken, err := source.Snapshot(context.Background())
	if err != nil || taken.Cursor != "734120-14026721" || !taken.TakenAt.Equal(time.Date(2026, 12, 23, 4, 27, 0, 0, time.UTC)) {
		t.Fatalf("snapshot %+v %v", taken, err)
	}
	for _, encoded := range []bool{false, true} {
		api.encoded = encoded
		games := entriesOf(t, source, catalog.EntityGame)
		if len(games) != 2 || games[0].ExternalID != "77" || games[1].ExternalID != "78" {
			t.Fatalf("encoded %v: games %+v", encoded, games)
		}
		checkGame(t, *games[0].Game)
	}
	checkDeveloper(t, *entriesOf(t, source, catalog.EntityDeveloper)[0].Developer)
	checkCharacter(t, *entriesOf(t, source, catalog.EntityCharacter)[0].Character)
	stop := errors.New("stop")
	read := 0
	if err := source.SnapshotEntries(context.Background(), catalog.EntityGame, func(catalog.Entry) error { read++; return stop }); !errors.Is(err, stop) || read != 1 {
		t.Fatalf("a reader can stop: %v after %d", err, read)
	}
	if err := source.SnapshotEntries(context.Background(), "tag", nil); err == nil {
		t.Fatal("unsupported entities must be rejected")
	}
}

func TestSnapshotFailures(t *testing.T) {
	source, api := setup(t, map[string]string{})
	skip := func(catalog.Entry) error { return nil }
	api.fail("/catalog/snapshot", http.StatusNotFound, "COMMON_NOT_FOUND")
	if _, err := source.Snapshot(context.Background()); err == nil || errors.Is(err, catalog.ErrNotFound) {
		t.Fatalf("no snapshot taken yet: %v", err)
	}
	delete(api.failures, "/catalog/snapshot")
	api.take(t, map[string][]string{"GALGAME": {`{"id": 1}`, `{"id": 2}`}})
	if err := source.SnapshotEntries(context.Background(), catalog.EntityDeveloper, skip); err == nil || !strings.Contains(err.Error(), "no PRODUCER file") {
		t.Fatalf("a type the manifest lacks: %v", err)
	}
	complete := api.files["/files/GALGAME.ndjson.gz"]
	cases := map[string]struct {
		file []byte
		want string
	}{
		"a file with fewer entries than listed": {file: gzipped(t, `{"id": 1}`), want: "1 of 2 GALGAME entries"},
		"a cut line":                            {file: gzipped(t, `{"id": 1}`, `{"id": `), want: "decode"},
		"a cut file":                            {file: complete[:len(complete)-8], want: "decode"},
		"a file that is not gzip":               {file: []byte("a page that is not gzip"), want: "gzip"},
	}
	for name, tc := range cases {
		api.files["/files/GALGAME.ndjson.gz"] = tc.file
		if err := source.SnapshotEntries(context.Background(), catalog.EntityGame, skip); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	api.fail("/files/GALGAME.ndjson.gz", http.StatusForbidden, "")
	if err := source.SnapshotEntries(context.Background(), catalog.EntityGame, skip); err == nil || !strings.Contains(err.Error(), "status 403") || strings.Contains(err.Error(), "X-Amz-Signature") {
		t.Fatalf("an expired file address is reported without its signature: %v", err)
	}
	server := httptest.NewServer(http.NotFoundHandler())
	closed := server.URL
	server.Close()
	api.routes["/catalog/snapshot"] = `{"cursor": "1-1", "created_at": "2026-12-23T04:27:00.000Z", "files": [{"type": "GALGAME", "url": "` + closed + `/f.gz?X-Amz-Signature=s", "count": 1, "bytes": 8}]}`
	if err := source.SnapshotEntries(context.Background(), catalog.EntityGame, skip); err == nil || strings.Contains(err.Error(), "X-Amz-Signature") {
		t.Fatalf("a failed download is reported without its signed address: %v", err)
	}
}

func TestARejectedTokenIsReplacedOnce(t *testing.T) {
	source, api := setup(t, map[string]string{"/producers/5": producerDetail})
	if _, err := source.Developer(context.Background(), "5"); err != nil {
		t.Fatal(err)
	}
	api.revoked = 1
	if _, err := source.Developer(context.Background(), "5"); err != nil {
		t.Fatalf("a revoked token must be replaced: %v", err)
	}
	if api.tokens != 2 {
		t.Fatalf("expected a second token, minted %d", api.tokens)
	}
	api.revoked = 2
	if _, err := source.Developer(context.Background(), "5"); err == nil || !strings.Contains(err.Error(), "status 401") {
		t.Fatalf("a second rejection is reported: %v", err)
	}
}
