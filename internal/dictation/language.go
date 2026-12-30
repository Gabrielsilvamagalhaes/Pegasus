package dictation

import (
	"fmt"
	"slices"
)

// Language is the ISO 639-1 code of a language that Whisper understands.
//
//	const spoken dictation.Language = "pt"
type Language string

// Languages returns the languages to choose from. Whisper knows more of them, with more
// mistakes the less it was taught.
//
//	for _, language := range dictation.Languages() { offer(language) }
func Languages() []Language {
	return []Language{
		"ar", "zh", "nl", "en", "fr", "de", "hi", "id", "it", "ja", "ko", "pl", "pt", "ru", "es", "sv", "tr", "uk", "vi",
	}
}

func (l Language) check() error {
	if !slices.Contains(Languages(), l) {
		return fmt.Errorf("invalid language %q: expected one of %v", l, Languages())
	}
	return nil
}
