package catalog_test

import (
	"testing"

	"github.com/Ringyuki/shionlib/apps/api/internal/catalog"
)

func TestHiddenOriginShowsListedAndUnknownLanguages(t *testing.T) {
	shown := "ja\n zh-Hans \n\n"
	cases := map[string]bool{"ja": false, "": false, " ": false, "zh-hans": false, "zh-Hant": true, "en": true, "ko": true}
	for lang, want := range cases {
		if got := catalog.HiddenOrigin(lang, shown); got != want {
			t.Fatalf("lang %q: hidden %v, want %v", lang, got, want)
		}
	}
	if !catalog.HiddenOrigin("ja", "") || catalog.HiddenOrigin("", "") {
		t.Fatal("with no shown language only games of unknown origin are shown")
	}
	for lang, want := range map[string]bool{"ja": false, "zh-Hans": false, "zh-Hant": false, "en": true, "ko": true} {
		if got := catalog.HiddenOrigin(lang, catalog.ShownLanguages.Default()); got != want {
			t.Fatalf("by default %q: hidden %v, want %v", lang, got, want)
		}
	}
}

func TestScreeningHidesOnlyGamesWithoutResources(t *testing.T) {
	if !(catalog.Screening{}).Hides("en", "ja") {
		t.Fatal("a game of another origin without resources is hidden")
	}
	if (catalog.Screening{HasResources: true}).Hides("en", "ja") {
		t.Fatal("a game with resources stays as it is")
	}
	if (catalog.Screening{}).Hides("ja", "ja") || (catalog.Screening{}).Hides("", "ja") {
		t.Fatal("shown and unknown origins stay as they are")
	}
}
