// Package textrules checks texts that people type, beyond their length.
package textrules

import (
	"context"
	"strings"
	"unicode"

	"go.laravel.com/validation"
)

// ReadableText refuses empty text, which the other rules skip, and control
// characters, which PostgreSQL or an app may not be able to show. Null passes.
type ReadableText struct {
	// AllowLines accepts line breaks, for notes.
	AllowLines bool
}

// Implicit makes the framework run this rule on empty values too.
func (ReadableText) Implicit() bool { return true }

func (textRule ReadableText) Validate(ctx context.Context, checkedField validation.Field) error {
	if checkedField.Value == nil {
		return nil
	}
	fieldText := checkedField.String()
	if strings.TrimSpace(fieldText) == "" {
		return checkedField.Fail("The :attribute must not be empty. Send null to clear it.")
	}
	if strings.ContainsFunc(fieldText, textRule.isForbidden) {
		return checkedField.Fail("The :attribute has characters that are not allowed.")
	}

	return nil
}

func (textRule ReadableText) isForbidden(textCharacter rune) bool {
	if textRule.AllowLines && (textCharacter == '\n' || textCharacter == '\r') {
		return false
	}

	return unicode.IsControl(textCharacter)
}
