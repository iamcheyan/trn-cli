package main

import "unicode"

// detect uses script evidence, not Unicode block ranges: a block can contain
// punctuation and marks as well as letters. Han alone is ambiguous and keeps
// the CLI's established Chinese default; callers can override it with --from.
func detect(text string) string {
	var han, latin bool
	for _, r := range text {
		switch {
		case unicode.Is(unicode.Lo, r) && unicode.In(r, unicode.Hiragana, unicode.Katakana):
			// Only kana letters count, not middle dots, prolonged sound marks,
			// voicing marks, or iteration marks (even when script-specific).
			return "ja"
		case unicode.Is(unicode.Lo, r) && unicode.Is(unicode.Han, r):
			han = true
		case unicode.IsLetter(r) && unicode.Is(unicode.Latin, r):
			latin = true
		}
	}
	if latin && !han {
		return "en"
	}
	return "zh"
}
