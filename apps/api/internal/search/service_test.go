package search_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/Ringyuki/shionlib/apps/api/internal/actor"
	"github.com/Ringyuki/shionlib/apps/api/internal/catalog"
	"github.com/Ringyuki/shionlib/apps/api/internal/character"
	"github.com/Ringyuki/shionlib/apps/api/internal/game"
	"github.com/Ringyuki/shionlib/apps/api/internal/game/gametest"
	"github.com/Ringyuki/shionlib/apps/api/internal/search"
	"github.com/Ringyuki/shionlib/apps/api/internal/search/searchtest"
)

var (
	guest      = actor.Guest()
	permissive = actor.Actor{UserID: 2, Role: actor.RoleUser, ContentLimit: actor.ContentLimitShowSpoiler}
	strict     = actor.Actor{UserID: 3, Role: actor.RoleUser, ContentLimit: actor.ContentLimitNeverShow}
)

type fixture struct {
	prefs     gametest.Preferences
	catalog   *searchtest.Catalog
	titles    *searchtest.Titles
	cache     *gametest.Cache
	queue     *searchtest.Queue
	analytics *searchtest.Analytics
	service   *search.Service
}

func newFixture(entries ...gametest.Entry) fixture {
	games := gametest.NewCatalog(entries...)
	f := fixture{
		prefs:     gametest.Preferences{},
		catalog:   searchtest.NewCatalog(),
		titles:    &searchtest.Titles{Known: []string{"サクラノ詩", "サクラノ刻", "千恋＊万花"}},
		cache:     gametest.NewCache(),
		queue:     &searchtest.Queue{},
		analytics: searchtest.NewAnalytics(),
	}
	f.service = search.NewService(search.Deps{
		Source:      catalog.SourceHikarinagi,
		Catalog:     f.catalog,
		Games:       games,
		Cards:       game.NewCardService(games, gametest.Masker{}),
		Preferences: f.prefs,
		Developers:  searchtest.Developers{50: {ID: 50, Name: "枕", WorksCount: 3}, 51: {ID: 51, Name: "ノベル専門"}},
		Characters:  searchtest.Characters{90: {ID: 90, NameJP: "御桜稟", Game: &character.GameRef{ID: 1, TitleJP: "サクラノ詩"}}, 91: {ID: 91, NameJP: "アニメだけ"}},
		Titles:      f.titles,
		Tags:        searchtest.Tags{{ID: 1, Name: "school", Count: 5, Aliases: []string{"学园", "School Life"}}, {ID: 2, Name: "fantasy", Count: 9}},
		Cache:       f.cache,
		Queue:       f.queue,
		Analytics:   f.analytics,
	})
	return f
}

func entry(id int, rated, resources bool) gametest.Entry {
	covers := []game.Cover{{URL: "a.webp"}}
	if rated {
		covers = append(covers, game.Cover{URL: "b.webp", Sexual: 1})
	}
	return gametest.Entry{HasResources: resources, Detail: game.Detail{ID: id, TitleJP: "t", Covers: covers}}
}

func hits(ids ...string) []catalog.SearchHit {
	out := make([]catalog.SearchHit, len(ids))
	for i, id := range ids {
		out[i] = catalog.SearchHit{ExternalID: id, Title: id}
	}
	return out
}

func gameIDs(cards []game.Card) []int {
	ids := make([]int, len(cards))
	for i, card := range cards {
		ids[i] = card.ID
	}
	return ids
}

func everything(q string) search.Query {
	return search.Query{Q: q, Kinds: search.Kinds, Page: 1, Size: 10}
}

func anyResource(q string) search.Query {
	query := everything(q)
	query.Resources = game.ResourcesAny
	return query
}

func gameQuery(q string, page, size int) search.Query {
	return search.Query{Q: q, Kinds: []catalog.Entity{catalog.EntityGame}, Page: page, Size: size}
}

func TestSearchMapsUpstreamHitsToLocalEntriesInUpstreamOrder(t *testing.T) {
	hidden := entry(4, false, true)
	hidden.Hidden = true
	f := newFixture(entry(1, false, true), entry(2, true, true), entry(3, false, false), hidden)
	f.catalog.Hits[catalog.EntityGame] = hits("c", "b", "a", "d", "x", "a2")
	f.catalog.Hits[catalog.EntityDeveloper] = hits("5", "7", "6")
	f.catalog.Hits[catalog.EntityCharacter] = hits("9", "8")
	f.catalog.Links[catalog.EntityGame] = map[string]int{"a": 1, "a2": 1, "b": 2, "c": 3, "d": 4}
	f.catalog.Links[catalog.EntityDeveloper] = map[string]int{"5": 50, "7": 51}
	f.catalog.Links[catalog.EntityCharacter] = map[string]int{"9": 90, "8": 91}

	results, err := f.service.Search(context.Background(), strict, anyResource(" サクラ "))
	if err != nil {
		t.Fatal(err)
	}
	if ids := gameIDs(results.Games.Items); !slices.Equal(ids, []int{3, 1}) || results.Games.Total != 6 {
		t.Fatalf("viewers who hide adult games skip rated and hidden ones, duplicates collapse, games without resources stay: %v total %d", ids, results.Games.Total)
	}
	if len(results.Developers.Items) != 1 || results.Developers.Items[0].Name != "枕" || results.Developers.Total != 3 {
		t.Fatalf("developers without a visible game are left out: %+v", results.Developers)
	}
	if len(results.Characters.Items) != 1 || results.Characters.Items[0].NameJP != "御桜稟" || results.Characters.Total != 2 {
		t.Fatalf("characters outside any visible game are left out: %+v", results.Characters)
	}
	wantUnknown := []catalog.Ref{
		{Source: catalog.SourceHikarinagi, Entity: catalog.EntityGame, ExternalID: "x"},
		{Source: catalog.SourceHikarinagi, Entity: catalog.EntityDeveloper, ExternalID: "6"},
	}
	for _, ref := range wantUnknown {
		if !slices.Contains(f.catalog.Unknown, ref) {
			t.Fatalf("unknown entries are handed to the catalog: %v", f.catalog.Unknown)
		}
	}
	if !slices.Contains(f.catalog.Searches, "hikarinagi:game:サクラ:1:10") {
		t.Fatalf("the query is trimmed before reaching the source: %v", f.catalog.Searches)
	}

	for _, viewer := range []actor.Actor{guest, permissive} {
		permitted, err := f.service.Search(context.Background(), viewer, anyResource("サクラ"))
		if err != nil || !slices.Equal(gameIDs(permitted.Games.Items), []int{3, 2, 1}) {
			t.Fatalf("guests and permissive viewers find rated games: %v %v", gameIDs(permitted.Games.Items), err)
		}
	}
}

func TestSearchFindsGamesByReferenceWithoutTheSource(t *testing.T) {
	vndb, bangumi := "v17", "42"
	hikarinagi := 9
	referenced := entry(1, false, true)
	referenced.Detail.VID, referenced.Detail.BID, referenced.Detail.HID = &vndb, &bangumi, &hikarinagi
	rated := entry(2, true, true)
	rated.Detail.VID = &vndb
	f := newFixture(referenced, rated, entry(3, false, true))

	for _, q := range []string{"vid:17", "v17"} {
		results, err := f.service.Search(context.Background(), strict, everything(q))
		if err != nil || !slices.Equal(gameIDs(results.Games.Items), []int{1}) || results.Games.Total != 1 {
			t.Fatalf("%s: viewers who hide adult games see the safe one of the two games sharing the VNDB id: %v total %d %v", q, gameIDs(results.Games.Items), results.Games.Total, err)
		}
		if len(results.Developers.Items) != 0 || len(results.Characters.Items) != 0 {
			t.Fatalf("%s: references only name games: %+v %+v", q, results.Developers, results.Characters)
		}
	}
	for _, q := range []string{"hid:9", "bid:42"} {
		results, err := f.service.Search(context.Background(), guest, everything(q))
		if err != nil || !slices.Equal(gameIDs(results.Games.Items), []int{1}) {
			t.Fatalf("%s: %v %v", q, gameIDs(results.Games.Items), err)
		}
	}
	paged, err := f.service.Search(context.Background(), permissive, search.Query{Q: "v17", Kinds: search.Kinds, Page: 2, Size: 1})
	if err != nil || !slices.Equal(gameIDs(paged.Games.Items), []int{2}) || paged.Games.Total != 2 {
		t.Fatalf("references page like any other result: %v %v", gameIDs(paged.Games.Items), err)
	}
	if len(f.catalog.Searches) != 0 {
		t.Fatalf("references never reach the source: %v", f.catalog.Searches)
	}
}

func TestSearchKeepsGamesWithResourcesAmongTheSourcesFirstHits(t *testing.T) {
	entries := make([]gametest.Entry, 0, 150)
	externalIDs := make([]string, 0, 150)
	links := map[string]int{}
	for id := 1; id <= 150; id++ {
		entries = append(entries, entry(id, false, id == 5 || id == 7 || id == 120))
		externalIDs = append(externalIDs, fmt.Sprintf("g%d", id))
		links[externalIDs[id-1]] = id
	}
	f := newFixture(entries...)
	f.catalog.Hits[catalog.EntityGame] = hits(externalIDs...)
	f.catalog.Links[catalog.EntityGame] = links
	ctx := context.Background()

	results, err := f.service.Search(ctx, guest, gameQuery("q", 1, 10))
	if err != nil || !slices.Equal(gameIDs(results.Games.Items), []int{5, 7}) || results.Games.Total != 2 {
		t.Fatalf("guests get the games with resources among the source's first hits, in its order: %v total %d %v", gameIDs(results.Games.Items), results.Games.Total, err)
	}
	if !slices.Equal(f.catalog.Searches, []string{fmt.Sprintf("hikarinagi:game:q:1:%d", search.ResourceWindow)}) {
		t.Fatalf("one source request covers the window: %v", f.catalog.Searches)
	}
	if second, err := f.service.Search(ctx, guest, gameQuery("q", 2, 1)); err != nil || !slices.Equal(gameIDs(second.Games.Items), []int{7}) || len(f.catalog.Searches) != 1 {
		t.Fatalf("the window is paged locally from the cached source page: %v %v %v", gameIDs(second.Games.Items), f.catalog.Searches, err)
	}

	f.prefs[permissive.UserID] = false
	if all, err := f.service.Search(ctx, permissive, gameQuery("q", 1, 10)); err != nil || len(all.Games.Items) != 10 || all.Games.Total != 150 {
		t.Fatalf("users who turned the setting off page the source directly: %d total %d %v", len(all.Games.Items), all.Games.Total, err)
	}
	picking := gameQuery("q", 1, 10)
	picking.Resources = game.ResourcesAny
	if picked, err := f.service.Search(ctx, guest, picking); err != nil || picked.Games.Total != 150 {
		t.Fatalf("picking a game to upload to ignores the setting: %d %v", picked.Games.Total, err)
	}
	narrowed := gameQuery("q", 1, 10)
	narrowed.Resources = game.ResourcesRequired
	if kept, err := f.service.Search(ctx, permissive, narrowed); err != nil || !slices.Equal(gameIDs(kept.Games.Items), []int{5, 7}) || kept.Games.Total != 2 {
		t.Fatalf("a search can require resources although the viewer turned the setting off: %v total %d %v", gameIDs(kept.Games.Items), kept.Games.Total, err)
	}
}

func TestSearchOnlyAsksForRequestedKinds(t *testing.T) {
	f := newFixture(entry(1, false, true))
	f.catalog.Hits[catalog.EntityGame] = hits("a")
	f.catalog.Links[catalog.EntityGame] = map[string]int{"a": 1}
	results, err := f.service.Search(context.Background(), guest, search.Query{Q: "a", Kinds: []catalog.Entity{catalog.EntityGame, catalog.EntityGame, "tag"}, Page: 1, Size: 5, Resources: game.ResourcesAny})
	if err != nil || len(results.Games.Items) != 1 {
		t.Fatalf("games %+v %v", results.Games, err)
	}
	if !slices.Equal(f.catalog.Searches, []string{"hikarinagi:game:a:1:5"}) {
		t.Fatalf("searches %v", f.catalog.Searches)
	}
	if results.Developers.Items == nil || results.Characters.Items == nil {
		t.Fatal("sections that were not requested are empty, not nil")
	}
}

func TestSearchCachesUpstreamPagesPerKeyword(t *testing.T) {
	f := newFixture(entry(1, false, true))
	f.catalog.Hits[catalog.EntityGame] = hits("a", "b")
	f.catalog.Links[catalog.EntityGame] = map[string]int{"a": 1}
	game := func(q string, page int) search.Results {
		t.Helper()
		results, err := f.service.Search(context.Background(), guest, search.Query{Q: q, Kinds: []catalog.Entity{catalog.EntityGame}, Page: page, Size: 1, Resources: game.ResourcesAny})
		if err != nil {
			t.Fatal(err)
		}
		return results
	}
	game("Sakura", 1)
	if again := game("  sakura ", 1); len(again.Games.Items) != 1 || again.Games.Total != 2 {
		t.Fatalf("cached page %+v", again.Games)
	}
	game("sakura", 2)
	if len(f.catalog.Searches) != 2 {
		t.Fatalf("one upstream call per keyword and page: %v", f.catalog.Searches)
	}
	f.catalog.Links[catalog.EntityGame]["b"] = 1
	if third := game("sakura", 2); len(third.Games.Items) != 1 {
		t.Fatalf("local ids are resolved on every call: %+v", third.Games)
	}
}

func TestBlankSearchSkipsTheSource(t *testing.T) {
	f := newFixture()
	results, err := f.service.Search(context.Background(), guest, everything("   "))
	if err != nil || len(results.Games.Items) != 0 || results.Games.Items == nil || len(f.catalog.Searches) != 0 {
		t.Fatalf("blank queries are empty: %+v %v %v", results, err, f.catalog.Searches)
	}
}

func TestSearchFailsWhenTheSourceIsUnavailable(t *testing.T) {
	f := newFixture()
	f.catalog.Err = catalog.ErrSourceUnavailable.New()
	if _, err := f.service.Search(context.Background(), guest, everything("a")); !errors.Is(err, catalog.ErrSourceUnavailable) {
		t.Fatalf("expected source unavailable, got %v", err)
	}
}

func TestSuggestMatchesLocalTitles(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	suggestions, err := f.service.Suggest(ctx, guest, " サクラ ", 10)
	if err != nil || !slices.Equal(suggestions, []string{"サクラノ詩", "サクラノ刻"}) {
		t.Fatalf("suggestions %v %v", suggestions, err)
	}
	if _, err := f.service.Suggest(ctx, permissive, "千", 1); err != nil {
		t.Fatal(err)
	}
	f.prefs[permissive.UserID] = false
	if _, err := f.service.Suggest(ctx, permissive, "千", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.Suggest(ctx, strict, "千", 1); err != nil {
		t.Fatal(err)
	}
	want := []game.Visibility{{OnlyWithResources: true}, {OnlyWithResources: true}, {}, {ExcludeRated: true, OnlyWithResources: true}}
	if !slices.Equal(f.titles.Visibility, want) {
		t.Fatalf("visibility follows the viewer's content limit and resource setting: %v", f.titles.Visibility)
	}
	if blank, err := f.service.Suggest(ctx, guest, "  ", 10); err != nil || blank == nil || len(blank) != 0 || len(f.titles.Visibility) != 4 {
		t.Fatalf("blank prefixes skip the store: %v %v", blank, err)
	}
}

func TestTagsPickDisplayNames(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	all, err := f.service.Tags(ctx, "", 10)
	if err != nil || len(all) != 2 || all[0].Name != "fantasy" || all[0].DisplayName != "fantasy" {
		t.Fatalf("all tags by count: %+v %v", all, err)
	}
	exact, _ := f.service.Tags(ctx, "  School   LIFE ", 10)
	if len(exact) != 1 || exact[0].DisplayName != "School Life" {
		t.Fatalf("exact alias wins: %+v", exact)
	}
	partial, _ := f.service.Tags(ctx, "学", 10)
	if len(partial) != 1 || partial[0].DisplayName != "学园" {
		t.Fatalf("containing alias: %+v", partial)
	}
	byName, _ := f.service.Tags(ctx, "scho", 10)
	if len(byName) != 1 || byName[0].DisplayName != "School Life" {
		t.Fatalf("aliases containing the query are preferred over the name: %+v", byName)
	}
	if none, _ := f.service.Tags(ctx, "", 0); len(none) != 0 {
		t.Fatalf("limit 0 returns nothing: %+v", none)
	}
}

func TestRecordingFeedsTrending(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	long := string(make([]rune, search.MaxRecordedQueryLength+1))
	for _, q := range []string{"  Sakura  No ", "  ", long, "vid:17"} {
		if err := f.service.Record(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(f.queue.Jobs, []search.RecordSearchJob{{Query: "sakura no"}}) {
		t.Fatalf("only meaningful queries are queued, normalized: %+v", f.queue.Jobs)
	}
	for _, q := range []string{"sakura no", "SAKURA  no", "さくら", " "} {
		if err := f.service.RecordSearch(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if f.analytics.Trends[search.WindowHour]["sakura no"] != 2 || len(f.analytics.Trends[search.WindowDay]) != 2 {
		t.Fatalf("unexpected trends %+v", f.analytics.Trends)
	}
	trending, err := f.service.Trending(ctx, 1, nil)
	if err != nil || len(trending) != 1 || trending[0] != (search.Term{Query: "sakura no", Score: 6}) {
		t.Fatalf("scores are summed across windows: %+v %v", trending, err)
	}
	window := search.WindowHour
	if single, _ := f.service.Trending(ctx, 10, &window); len(single) != 2 || single[0].Score != 2 {
		t.Fatalf("single window: %+v", single)
	}
	if err := f.service.DecayTrends(ctx); err != nil {
		t.Fatal(err)
	}
	if f.analytics.Trends[search.WindowHour]["sakura no"] != 2*search.DecayFactor {
		t.Fatalf("decay: %+v", f.analytics.Trends)
	}
}
