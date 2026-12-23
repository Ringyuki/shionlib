package hikarinagi_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Ringyuki/shionlib/apps/api/internal/adapter/hikarinagi"
	"github.com/Ringyuki/shionlib/apps/api/internal/catalog"
)

const galgameDetail = `
  "type": "GALGAME", "id": 77, "url": "https://www.test/galgames/77",
  "title": {"original": "サクラノ詩", "reading": "さくらのうた", "chinese": "樱之诗", "english": null},
  "aliases": ["sakuuta"], "intro": {"original": "あらすじ", "chinese": "简介", "chinese_machine_translated": true},
  "genre": "ADV", "release": {"date": "2015-10", "precision": "MONTH", "status": "RELEASED"}, "platforms": ["win"], "original_language": "ja", "nsfw": true,
  "developers": [{"name": "枕", "person_id": null, "producer_id": 5}, {"name": "未収録", "person_id": null, "producer_id": null}],
  "covers": [{"url": "https://cdn.test/c.webp", "width": 800, "height": 1200, "thumb_hash": "1QcSHQRnh493V4dIh4eXh1h4kJUI", "sexual": 0, "violence": 0, "votes": 3, "language": "ja", "kind": "PKGFRONT", "release_id": 1}],
  "screenshots": [{"url": "https://cdn.test/s.webp", "width": null, "height": null, "thumb_hash": null, "sexual": 1, "violence": null}],
  "website": "https://makura.test/sakura",
  "external_ids": [{"site": "VNDB", "value": "v4242", "url": "u"}, {"site": "BANGUMI", "value": "1234", "url": "u"}, {"site": "BANGUMI", "value": "5678", "url": "u"}],
  "tags": [{"id": 1, "name": "纯爱", "likes": 3}], "rating": {"average": 9.1, "count": 3}, "revised_at": "2026-09-01T00:00:00.000Z"`

const galgameReleases = `[
  {"type": "RELEASE", "id": 1, "bundle": true, "stores": [{"channel": "DLSITE", "code": "VJ1", "url": "https://dlsite.test/bundle"}, {"channel": "NEW_STORE", "code": "9", "url": "https://new.test/9"}]},
  {"type": "RELEASE", "id": 2, "bundle": false, "stores": [{"channel": "DLSITE", "code": "VJ2", "url": "https://dlsite.test/single"}, {"channel": "GETCHU", "code": "3", "url": null}]},
  {"type": "RELEASE", "id": 3, "bundle": false, "stores": [{"channel": "DLSITE", "code": "VJ3", "url": "https://dlsite.test/later"}]}
]`

const galgameCredits = `[
  {"name": "枕", "person_id": null, "producer_id": 5, "code": "DEVELOPER", "role": null, "image": {"url": "https://cdn.test/logo.webp", "width": 10, "height": 10, "sexual": 0, "violence": 0}},
  {"name": "ムーンフェイズ", "person_id": null, "producer_id": 6, "code": "PUBLISHER", "role": null, "image": null},
  {"name": "すかぢ", "person_id": 1, "producer_id": null, "code": "SCENARIO", "role": "シナリオ", "part": "I章", "image": null},
  {"name": "すかぢ", "person_id": 1, "producer_id": null, "code": "SCENARIO", "role": "シナリオ", "part": "II章", "image": null},
  {"name": "はな", "person_id": 2, "producer_id": null, "code": "VOCALS", "role": "歌", "song": "櫻ノ詩", "song_kind": "THEME", "image": null},
  {"name": "謎", "person_id": null, "producer_id": null, "code": "OTHER", "role": "スペシャルサンクス", "image": null},
  {"name": "無", "person_id": null, "producer_id": null, "code": "OTHER", "role": null, "image": null},
  {"name": "新", "person_id": null, "producer_id": null, "code": "NEW_CODE", "role": null, "image": null}
]`

const galgameCharacters = `[
  {"appearance_id": 1, "character_id": 9, "name": {"original": "御桜稟", "chinese": "御樱禀"}, "image": {"url": "https://cdn.test/rin.webp", "width": 100, "height": 200, "sexual": 0, "violence": 0}, "cast_role": "MAIN", "protagonist": false, "capturable": true, "voices": [{"name": "有栖川みや美", "person_id": 4, "chinese_name": null, "release_ids": []}, {"name": "某", "person_id": 5, "chinese_name": "某某", "release_ids": [2]}, {"name": "某", "person_id": 5, "chinese_name": "某某", "release_ids": [3]}]},
  {"appearance_id": 2, "character_id": 10, "name": {"original": "草薙直哉", "chinese": null}, "image": null, "cast_role": "MAIN", "protagonist": true, "capturable": false, "voices": []},
  {"appearance_id": 3, "character_id": 11, "name": {"original": "客", "chinese": null}, "image": null, "cast_role": "CAMEO", "protagonist": false, "capturable": false, "voices": []},
  {"appearance_id": 4, "character_id": 12, "name": {"original": "友", "chinese": null}, "image": null, "cast_role": null, "protagonist": false, "capturable": false, "voices": []}
]`

const galgameRelations = `[
  {"relation": "SEQUEL", "work": {"type": "GALGAME", "id": 78}},
  {"relation": "ADAPTATION", "work": {"type": "MANGA", "id": 78}}
]`

const producerDetail = `{
  "type": "PRODUCER", "id": 5, "name": {"original": "枕"}, "aliases": ["Makura"], "organization_type": "BRAND",
  "intro": {"original": "紹介", "chinese": "介绍", "english": null}, "image": {"url": "https://cdn.test/logo.webp", "width": 10, "height": 10, "sexual": 0, "violence": 0},
  "location": "日本", "founded": {"date": "2004", "precision": "YEAR"}, "ended": {"date": null, "precision": null},
  "websites": [{"kind": "OFFICIAL_ACCOUNT", "url": "https://x.test/makura"}, {"kind": "OFFICIAL_SITE", "url": "https://makura.test"}],
  "external_ids": [{"site": "VNDB", "value": "p100", "url": "u"}]
}`

const characterDetail = `{
  "type": "CHARACTER", "id": 9, "name": {"original": "御桜稟", "reading": "みさくらりん", "chinese": "御樱禀"}, "aliases": ["稟"],
  "intro": {"original": "紹介", "chinese": null, "english": "Intro"}, "image": null, "gender": {"text": "女", "code": "FEMALE"},
  "age": {"text": "17歳", "value": 17}, "birthday": {"text": "4月1日", "month": 4, "day": 1}, "height": {"text": "157.6cm", "value": 157.6},
  "weight": {"text": "秘密", "value": null}, "measurements": {"text": "B88(E)", "bust": 88, "waist": null, "hips": null, "cup": "E"}, "blood_type": "A型", "external_ids": []
}`

type failure struct {
	status int
	code   string
}

type fakeAPI struct {
	t        *testing.T
	mu       sync.Mutex
	base     string
	tokens   int
	paths    []string
	routes   map[string]string
	failures map[string]failure
	files    map[string][]byte
	encoded  bool
	revoked  int
}

func (f *fakeAPI) fail(path string, status int, code string) {
	f.failures[path] = failure{status: status, code: code}
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/oidc/token" {
		f.token(w, r)
		return
	}
	if file, ok := f.files[r.URL.Path]; ok {
		f.file(w, r, file)
		return
	}
	f.mu.Lock()
	revoked := f.revoked > 0
	if revoked {
		f.revoked--
	}
	f.mu.Unlock()
	if revoked || r.Header.Get("Authorization") != "Bearer machine-token" {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"success":false,"error":{"code":"AUTH_TOKEN_INVALID","message":"no"}}`))
		return
	}
	f.mu.Lock()
	f.paths = append(f.paths, r.URL.RequestURI())
	f.mu.Unlock()
	path := strings.TrimPrefix(r.URL.Path, "/v4")
	if failed, ok := f.failures[path]; ok {
		w.WriteHeader(failed.status)
		_, _ = fmt.Fprintf(w, `{"success":false,"error":{"code":%q,"message":"x"}}`, failed.code)
		return
	}
	body, ok := f.routes[path]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`<html><h1>404 Not Found</h1></html>`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"success":true,"data":` + body + `,"request_id":"r","timestamp":"t"}`))
}

func (f *fakeAPI) token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		f.t.Errorf("token form: %v", err)
	}
	id, secret, _ := r.BasicAuth()
	if r.Form.Get("client_id") != "" {
		id, secret = r.Form.Get("client_id"), r.Form.Get("client_secret")
	}
	if id != "shionlib" || secret != "s3cret" || r.Form.Get("grant_type") != "client_credentials" || r.Form.Get("resource") != "https://api.hikarinagi.test/open" || r.Form.Get("scope") != "catalog:full catalog:sync" {
		f.t.Errorf("unexpected token request %v (client %q)", r.Form, id)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	f.mu.Lock()
	f.tokens++
	f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "machine-token", "token_type": "Bearer", "expires_in": 3600})
}

func (f *fakeAPI) file(w http.ResponseWriter, r *http.Request, file []byte) {
	if r.Header.Get("Authorization") != "" {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`<Error><Code>InvalidArgument</Code><Message>Only one auth mechanism allowed</Message></Error>`))
		return
	}
	if failed, ok := f.failures[r.URL.Path]; ok {
		w.WriteHeader(failed.status)
		return
	}
	if f.encoded {
		w.Header().Set("Content-Encoding", "gzip")
	}
	w.Header().Set("Content-Type", "application/gzip")
	_, _ = w.Write(file)
}

func (f *fakeAPI) take(t *testing.T, lines map[string][]string) {
	t.Helper()
	var files []string
	for kind, content := range lines {
		path := "/files/" + kind + ".ndjson.gz"
		f.files[path] = gzipped(t, content...)
		files = append(files, fmt.Sprintf(`{"type": %q, "url": %q, "count": %d, "bytes": 60}`, kind, f.base+path+"?X-Amz-Signature=s", len(content)))
	}
	f.routes["/catalog/snapshot"] = `{"cursor": "734120-14026721", "created_at": "2026-12-23T04:27:00.000Z", "files": [` + strings.Join(files, ", ") + `]}`
}

func gzipped(t *testing.T, lines ...string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	for _, line := range lines {
		if _, err := writer.Write([]byte(line + "\n")); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func oneLine(text string) string {
	return strings.ReplaceAll(text, "\n", " ")
}

func setup(t *testing.T, routes map[string]string) (*hikarinagi.Source, *fakeAPI) {
	t.Helper()
	api := &fakeAPI{t: t, routes: routes, failures: map[string]failure{}, files: map[string][]byte{}}
	server := httptest.NewServer(api)
	api.base = server.URL
	t.Cleanup(server.Close)
	client := hikarinagi.NewClient(hikarinagi.Options{
		BaseURL:      server.URL + "/v4/",
		TokenURL:     server.URL + "/oidc/token",
		ClientID:     "shionlib",
		ClientSecret: "s3cret",
		Resource:     "https://api.hikarinagi.test/open",
		Scopes:       []string{"catalog:full", "catalog:sync"},
		HTTPClient:   server.Client(),
	})
	return hikarinagi.NewSource(client), api
}

func entriesOf(t *testing.T, source *hikarinagi.Source, entity catalog.Entity) []catalog.Entry {
	t.Helper()
	var entries []catalog.Entry
	if err := source.SnapshotEntries(context.Background(), entity, func(entry catalog.Entry) error {
		entries = append(entries, entry)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return entries
}

func checkGame(t *testing.T, game catalog.GameSnapshot) {
	t.Helper()
	if game.ExternalID != "77" || game.Title.Origin != "サクラノ詩" || game.Title.OriginLang != "ja" || *game.Title.Translated != "樱之诗" || game.Title.English != nil {
		t.Fatalf("title %+v", game.Title)
	}
	if game.Intro.Origin != "あらすじ" || *game.Intro.Translated != "（机器翻译）简介" {
		t.Fatalf("a machine translation is marked: %+v", game.Intro)
	}
	if game.ReleaseDate == nil || !game.ReleaseDate.Equal(time.Date(2015, 10, 1, 0, 0, 0, 0, time.UTC)) || game.ReleaseDateTBD || *game.Type != "ADV" || !game.NSFW || !slices.Equal(game.Platforms, []string{"win"}) || !slices.Equal(game.Aliases, []string{"sakuuta"}) {
		t.Fatalf("scalars %+v", game)
	}
	if *game.External.VNDB != "v4242" || *game.External.Bangumi != "1234" {
		t.Fatalf("the first id of a site is kept: %+v", game.External)
	}
	if len(game.Covers) != 1 || game.Covers[0].Kind != "PKGFRONT" || game.Covers[0].Language != "ja" || *game.Covers[0].Width != 800 || *game.Covers[0].ThumbHash != "1QcSHQRnh493V4dIh4eXh1h4kJUI" || game.Covers[0].Votes != 3 {
		t.Fatalf("covers %+v", game.Covers)
	}
	if len(game.Images) != 1 || game.Images[0].Sexual != 1 || game.Images[0].Violence != 0 || game.Images[0].ThumbHash != nil || !slices.Equal(game.Tags, []string{"纯爱"}) {
		t.Fatalf("media %+v %+v", game.Images, game.Tags)
	}
	links := []catalog.Link{
		{Name: "website", Label: "官网", URL: "https://makura.test/sakura"},
		{Name: "dlsite", Label: "DLsite", URL: "https://dlsite.test/single"},
		{Name: "new_store", Label: "NEW_STORE", URL: "https://new.test/9"},
	}
	if !slices.Equal(game.Links, links) {
		t.Fatalf("one link per store, its own release before a bundle: %+v", game.Links)
	}
	staff := []catalog.Staff{{Name: "すかぢ", Role: "剧本"}, {Name: "はな", Role: "主题歌演唱"}, {Name: "謎", Role: "スペシャルサンクス"}, {Name: "無", Role: "其他"}, {Name: "新", Role: "NEW_CODE"}}
	if !slices.Equal(game.Staff, staff) {
		t.Fatalf("staff %+v", game.Staff)
	}
	if len(game.Developers) != 1 || game.Developers[0].ExternalID != "5" || game.Developers[0].Name != "枕" || game.Developers[0].Role != "DEVELOPER" || game.Developers[0].Logo.URL != "https://cdn.test/logo.webp" {
		t.Fatalf("developers %+v", game.Developers)
	}
	roles := map[string]string{}
	for _, character := range game.Characters {
		roles[character.ExternalID] = character.Role
	}
	if len(roles) != 4 || roles["9"] != catalog.CastMain || roles["10"] != catalog.CastProtagonist || roles["11"] != catalog.CastCameo || roles["12"] != catalog.CastSupporting {
		t.Fatalf("cast %+v", roles)
	}
	if heroine := game.Characters[0]; heroine.Name != "御桜稟" || *heroine.Translated != "御樱禀" || heroine.Image.URL != "https://cdn.test/rin.webp" || !slices.Equal(heroine.Actors, []string{"有栖川みや美", "某某"}) {
		t.Fatalf("character %+v", heroine)
	}
	if !slices.Equal(game.Relations, []catalog.Relation{{ExternalID: "78", Type: "SEQUEL"}}) {
		t.Fatalf("only games are related: %+v", game.Relations)
	}
}

func checkDeveloper(t *testing.T, developer catalog.DeveloperSnapshot) {
	t.Helper()
	if developer.ExternalID != "5" || developer.Name != "枕" || developer.Intro.Origin != "紹介" || *developer.Intro.Translated != "介绍" || developer.Logo.URL != "https://cdn.test/logo.webp" || *developer.Website != "https://makura.test" || *developer.External.VNDB != "p100" || developer.External.Bangumi != nil {
		t.Fatalf("developer %+v", developer)
	}
	if !slices.Equal(developer.Extra, []catalog.KeyValue{{Key: "所在地", Value: "日本"}, {Key: "成立时间", Value: "2004"}}) {
		t.Fatalf("facts %+v", developer.Extra)
	}
}

func checkCharacter(t *testing.T, character catalog.CharacterSnapshot) {
	t.Helper()
	if character.ExternalID != "9" || character.Name.Origin != "御桜稟" || *character.Name.Translated != "御樱禀" || character.Name.English != nil || character.Image != nil || *character.Intro.English != "Intro" || character.External.VNDB != nil {
		t.Fatalf("character %+v", character)
	}
	if !slices.Equal(character.Gender, []string{"FEMALE"}) || *character.BloodType != "A型" || *character.Age != 17 || *character.Height != 158 || character.Weight != nil || *character.Bust != 88 || character.Waist != nil || *character.Cup != "E" || !slices.Equal(character.Birthday, []int{4, 1}) {
		t.Fatalf("profile %+v", character)
	}
}
