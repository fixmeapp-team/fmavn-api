package system

import (
	"slices"

	"go.laravel.com/web"
	"golang.org/x/text/language"
)

// DEFAULT_LANGUAGE is used when a caller asks for no supported language
// (contracts ADR 0012).
const DEFAULT_LANGUAGE = "vi"

// supportedLanguages starts with the default: the matcher falls back to it.
var supportedLanguages = []string{DEFAULT_LANGUAGE, "en"}

var languageMatcher = buildLanguageMatcher()

// IsSupportedLanguage reports whether the API can answer in this language.
func IsSupportedLanguage(languageCode string) bool {
	return slices.Contains(supportedLanguages, languageCode)
}

// ChooseLanguage returns the supported language that fits the request's
// Accept-Language best.
func ChooseLanguage(webRequest *web.Request) string {
	wantedTags, _, err := language.ParseAcceptLanguage(webRequest.Header.Get("Accept-Language"))
	if err != nil {
		return DEFAULT_LANGUAGE
	}
	_, languageIndex, _ := languageMatcher.Match(wantedTags...)

	return supportedLanguages[languageIndex]
}

func buildLanguageMatcher() language.Matcher {
	var languageTags []language.Tag
	for _, languageCode := range supportedLanguages {
		languageTags = append(languageTags, language.MustParse(languageCode))
	}

	return language.NewMatcher(languageTags)
}
