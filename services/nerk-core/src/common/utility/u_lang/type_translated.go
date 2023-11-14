package u_lang

import "strings"

// Translated is the value counter-part to Translatable key.
// This contains keys (ie: "{key}") that need to be replaced.
// ie: "Hi {name}, how are you?!"
type Translated string

func (t Translated) String() string {
	return string(t)
}

// Deprecated: TODO: reidenzon - Implement properly...
// https://phrase.com/blog/posts/internationalization-i18n-go/
func (t Translated) With(keys Keys) string {
	out := t.String()
	for key, value := range keys {
		out = strings.ReplaceAll(out, "{"+key+"}", value)
	}
	return out
}
