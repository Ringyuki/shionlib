package hikarinagi

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/Ringyuki/shionlib/apps/api/internal/catalog"
)

const (
	machineTranslationMark = "（机器翻译）"
	websiteName            = "website"
	websiteLabel           = "官网"
	locationLabel          = "所在地"
	foundedLabel           = "成立时间"
)

var organizationCredits = []string{"DEVELOPER", "PUBLISHER", "LOCALIZER"}

var staffRoles = map[string]string{
	"ORIGINAL_WORK":         "原作",
	"ORIGINAL_CONCEPT":      "原案",
	"PLANNING":              "企画",
	"DIRECTOR":              "导演",
	"PRODUCER":              "制作人",
	"SCENARIO":              "剧本",
	"ORIGINAL_ART":          "原画",
	"CHARACTER_DESIGN":      "人物设定",
	"SD_ART":                "SD原画",
	"BACKGROUND":            "背景",
	"ART":                   "美术",
	"PROGRAM":               "程序",
	"STAGING":               "演出",
	"MOVIE":                 "动画",
	"MUSIC":                 "音乐",
	"LYRICS":                "作词",
	"COMPOSITION":           "作曲",
	"ARRANGEMENT":           "编曲",
	"VOCALS":                "演唱",
	"SOUND":                 "音响",
	"SUPERVISION":           "监修",
	"COOPERATION":           "协力",
	"TRANSLATION":           "翻译",
	"UNOFFICIAL_TRANSLATOR": "非官方翻译",
	"OTHER":                 "其他",
}

var songKinds = map[string]string{
	"THEME":  "主题歌",
	"INSERT": "插入歌",
}

var storeLabels = map[string]string{
	"STEAM":             "Steam",
	"DLSITE":            "DLsite",
	"FANZA":             "FANZA",
	"GETCHU":            "Getchu",
	"DIGIKET":           "DiGiket",
	"GYUTTO":            "Gyutto",
	"TORANOANA":         "とらのあな",
	"PLAYSTATION_STORE": "PlayStation Store",
	"NINTENDO_ESHOP":    "ニンテンドーeショップ",
	"GOOGLE_PLAY":       "Google Play",
	"APP_STORE":         "App Store",
	"MELONBOOKS":        "メロンブックス",
	"BOOTH":             "BOOTH",
	"FREEM":             "ふりーむ！",
	"NOVELGAME":         "ノベルゲームコレクション",
	"FREEGAME_MUGEN":    "フリーゲーム夢現",
	"ITCH":              "itch.io",
	"GOG":               "GOG",
	"MANGAGAMER":        "MangaGamer",
	"DENPASOFT":         "Denpasoft",
	"ANIMATE_GAMES":     "アニメイトゲームス",
	"NUTAKU":            "Nutaku",
	"JOHREN":            "Johren",
	"FAKKU":             "FAKKU",
	"KAGURA_GAMES":      "Kagura Games",
}

func toGameSnapshot(line galgameLineDTO) catalog.GameSnapshot {
	originLang := deref(line.OriginalLanguage)
	snapshot := catalog.GameSnapshot{
		ExternalID:     itoa(line.ID),
		Title:          catalog.Localized{Origin: line.Title.Original, OriginLang: originLang, Translated: line.Title.Chinese, English: line.Title.English},
		Intro:          toIntro(line.Intro, originLang),
		Aliases:        line.Aliases,
		ReleaseDate:    startOf(line.Release.Date),
		ReleaseDateTBD: deref(line.Release.Date) == "" && deref(line.Release.Status) == "PLANNED",
		Type:           line.Genre,
		Platforms:      line.Platforms,
		NSFW:           line.NSFW,
		Links:          toLinks(line),
		Staff:          toStaff(line.Credits),
		Developers:     toDevelopers(line),
		External:       toExternalIDs(line.ExternalIDs),
	}
	for _, cover := range line.Covers {
		snapshot.Covers = append(snapshot.Covers, catalog.Cover{Media: toMedia(cover.imageDTO), Votes: cover.Votes, Language: deref(cover.Language), Kind: deref(cover.Kind)})
	}
	for _, image := range line.Screenshots {
		snapshot.Images = append(snapshot.Images, toMedia(image))
	}
	for _, tag := range line.Tags {
		snapshot.Tags = append(snapshot.Tags, tag.Name)
	}
	for _, cast := range line.Characters {
		snapshot.Characters = append(snapshot.Characters, toCharacterCredit(cast))
	}
	for _, relation := range line.Relations {
		if relation.Work.Type == resourceTypes[catalog.EntityGame] {
			snapshot.Relations = append(snapshot.Relations, catalog.Relation{ExternalID: itoa(relation.Work.ID), Type: relation.Relation})
		}
	}
	return snapshot
}

func toDeveloperSnapshot(detail producerDTO) catalog.DeveloperSnapshot {
	snapshot := catalog.DeveloperSnapshot{
		ExternalID: itoa(detail.ID),
		Name:       detail.Name.Original,
		Aliases:    detail.Aliases,
		Intro:      toIntro(detail.Intro, "ja"),
		Logo:       optionalMedia(detail.Image),
		External:   toExternalIDs(detail.ExternalIDs),
	}
	if official := slices.IndexFunc(detail.Websites, func(site websiteDTO) bool { return site.Kind == "OFFICIAL_SITE" }); official >= 0 {
		snapshot.Website = &detail.Websites[official].URL
	}
	for _, fact := range []catalog.KeyValue{{Key: locationLabel, Value: deref(detail.Location)}, {Key: foundedLabel, Value: deref(detail.Founded.Date)}} {
		if fact.Value != "" {
			snapshot.Extra = append(snapshot.Extra, fact)
		}
	}
	return snapshot
}

func toCharacterSnapshot(detail characterDTO) catalog.CharacterSnapshot {
	snapshot := catalog.CharacterSnapshot{
		ExternalID: itoa(detail.ID),
		Name:       catalog.Localized{Origin: detail.Name.Original, OriginLang: "ja", Translated: detail.Name.Chinese, English: detail.Name.English},
		Aliases:    detail.Aliases,
		Intro:      toIntro(detail.Intro, "ja"),
		Image:      optionalMedia(detail.Image),
		BloodType:  detail.BloodType,
		External:   toExternalIDs(detail.ExternalIDs),
	}
	if detail.Gender != nil {
		snapshot.Gender = []string{detail.Gender.Code}
	}
	if detail.Age != nil {
		snapshot.Age = whole(detail.Age.Value)
	}
	if detail.Height != nil {
		snapshot.Height = whole(detail.Height.Value)
	}
	if detail.Weight != nil {
		snapshot.Weight = whole(detail.Weight.Value)
	}
	if size := detail.Measurements; size != nil {
		snapshot.Bust, snapshot.Waist, snapshot.Hips, snapshot.Cup = whole(size.Bust), whole(size.Waist), whole(size.Hips), size.Cup
	}
	if day := detail.Birthday; day != nil && day.Month != nil && day.Day != nil {
		snapshot.Birthday = []int{*day.Month, *day.Day}
	}
	return snapshot
}

func toSearchHit(item searchHitDTO) catalog.SearchHit {
	hit := catalog.SearchHit{ExternalID: itoa(item.ID)}
	if name := cmp.Or(item.Title, item.Name); name != nil {
		hit.Title, hit.Subtitle = name.Original, name.Chinese
	}
	if cover := cmp.Or(item.Cover, item.Image); cover != nil {
		hit.CoverURL = &cover.URL
	}
	if len(item.Makers) > 0 {
		hit.Developer = &item.Makers[0].Name
	}
	return hit
}

func toIntro(intro introDTO, originLang string) catalog.Localized {
	translated := intro.Chinese
	if translated != nil && intro.MachineTranslated {
		marked := machineTranslationMark + *translated
		translated = &marked
	}
	return catalog.Localized{Origin: deref(intro.Original), OriginLang: originLang, Translated: translated, English: intro.English}
}

func toLinks(line galgameLineDTO) []catalog.Link {
	var links []catalog.Link
	if website := deref(line.Website); website != "" {
		links = append(links, catalog.Link{Name: websiteName, Label: websiteLabel, URL: website})
	}
	for _, bundled := range []bool{false, true} {
		for _, release := range line.Releases {
			if release.Bundle != bundled {
				continue
			}
			for _, store := range release.Stores {
				name, address := strings.ToLower(store.Channel), deref(store.URL)
				if address == "" || slices.ContainsFunc(links, func(link catalog.Link) bool { return link.Name == name }) {
					continue
				}
				links = append(links, catalog.Link{Name: name, Label: cmp.Or(storeLabels[store.Channel], store.Channel), URL: address})
			}
		}
	}
	return links
}

func toStaff(credits []creditDTO) []catalog.Staff {
	var staff []catalog.Staff
	for _, credit := range credits {
		if slices.Contains(organizationCredits, credit.Code) {
			continue
		}
		member := catalog.Staff{Name: credit.Name, Role: staffRole(credit)}
		if !slices.Contains(staff, member) {
			staff = append(staff, member)
		}
	}
	return staff
}

func staffRole(credit creditDTO) string {
	if printed := deref(credit.Role); credit.Code == "OTHER" && printed != "" {
		return printed
	}
	label, known := staffRoles[credit.Code]
	if !known {
		return cmp.Or(deref(credit.Role), credit.Code)
	}
	return songKinds[deref(credit.SongKind)] + label
}

func toDevelopers(line galgameLineDTO) []catalog.DeveloperCredit {
	var developers []catalog.DeveloperCredit
	for _, maker := range line.Developers {
		if maker.ProducerID == nil {
			continue
		}
		credit := catalog.DeveloperCredit{ExternalID: itoa(*maker.ProducerID), Name: maker.Name, Role: "DEVELOPER"}
		if pictured := slices.IndexFunc(line.Credits, func(credit creditDTO) bool {
			return credit.ProducerID != nil && *credit.ProducerID == *maker.ProducerID && credit.Image != nil
		}); pictured >= 0 {
			credit.Logo = optionalMedia(line.Credits[pictured].Image)
		}
		developers = append(developers, credit)
	}
	return developers
}

func toCharacterCredit(cast castDTO) catalog.CharacterCredit {
	credit := catalog.CharacterCredit{
		ExternalID: itoa(cast.CharacterID),
		Name:       cast.Name.Original,
		Translated: cast.Name.Chinese,
		Image:      optionalMedia(cast.Image),
		Role:       castRole(cast),
	}
	for _, voice := range cast.Voices {
		if name := cmp.Or(deref(voice.ChineseName), voice.Name); !slices.Contains(credit.Actors, name) {
			credit.Actors = append(credit.Actors, name)
		}
	}
	return credit
}

func castRole(cast castDTO) string {
	switch role := deref(cast.CastRole); {
	case cast.Protagonist:
		return catalog.CastProtagonist
	case role == "MAIN":
		return catalog.CastMain
	case role == "CAMEO":
		return catalog.CastCameo
	default:
		return catalog.CastSupporting
	}
}

func toExternalIDs(ids []externalIDDTO) catalog.ExternalIDs {
	var external catalog.ExternalIDs
	for i := range ids {
		switch id := &ids[i]; {
		case id.Site == "VNDB" && external.VNDB == nil:
			external.VNDB = &id.Value
		case id.Site == "BANGUMI" && external.Bangumi == nil:
			external.Bangumi = &id.Value
		}
	}
	return external
}

func toMedia(image imageDTO) catalog.Media {
	return catalog.Media{URL: image.URL, Width: image.Width, Height: image.Height, ThumbHash: image.ThumbHash, Sexual: rating(image.Sexual), Violence: rating(image.Violence)}
}

func optionalMedia(image *imageDTO) *catalog.Media {
	if image == nil || image.URL == "" {
		return nil
	}
	converted := toMedia(*image)
	return &converted
}

func rating(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func startOf(date *string) *time.Time {
	for _, layout := range []string{time.DateOnly, "2006-01", "2006"} {
		if parsed, err := time.Parse(layout, deref(date)); err == nil {
			return &parsed
		}
	}
	return nil
}

func whole(value *float64) *int {
	if value == nil {
		return nil
	}
	rounded := int(math.Round(*value))
	return &rounded
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
