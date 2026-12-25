package geo

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// simplifyText makes "Đà Nẵng" and "da nang" the same: lower case, no accents,
// single spaces.
func simplifyText(originalText string) string {
	var simplifiedText strings.Builder
	for _, textRune := range norm.NFD.String(strings.ToLower(originalText)) {
		switch {
		case unicode.Is(unicode.Mn, textRune):
		case textRune == 'đ':
			simplifiedText.WriteRune('d')
		default:
			simplifiedText.WriteRune(textRune)
		}
	}

	return strings.Join(strings.Fields(simplifiedText.String()), " ")
}
