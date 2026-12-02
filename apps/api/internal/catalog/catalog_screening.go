package catalog

import "strings"

type Screening struct {
	Screened     bool
	HasResources bool
}

func (s Screening) Hides(originLang, shownLanguages string) bool {
	return !s.HasResources && HiddenOrigin(originLang, shownLanguages)
}

func HiddenOrigin(originLang, shownLanguages string) bool {
	origin := strings.TrimSpace(originLang)
	if origin == "" {
		return false
	}
	for line := range strings.Lines(shownLanguages) {
		if strings.EqualFold(strings.TrimSpace(line), origin) {
			return false
		}
	}
	return true
}
