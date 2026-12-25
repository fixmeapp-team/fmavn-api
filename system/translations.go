package system

import "go.laravel.com/web"

// TranslatedText is a text for the caller by language code. It must have the
// default language.
type TranslatedText map[string]string

// ChooseText returns the text in the language that fits the request best.
func ChooseText(webRequest *web.Request, translatedText TranslatedText) string {
	if chosenText, isTranslated := translatedText[ChooseLanguage(webRequest)]; isTranslated {
		return chosenText
	}

	return translatedText[DEFAULT_LANGUAGE]
}
