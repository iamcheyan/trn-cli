package main

import (
	"fmt"
	"strings"
	"unicode"
)

// Keep words from the same script together. Clause boundaries allow Han-only
// phrases beside Japanese kana to retain their own source interpretation.
type autoSpan struct{ text, source string }

func autoSpans(text string) []autoSpan {
	var spans []autoSpan
	start := 0
	script := ""
	flush := func(end int) {
		if end == start {
			return
		}
		part := text[start:end]
		core := strings.TrimSpace(part)
		if script == "" || core == "" {
			spans = append(spans, autoSpan{part, ""})
		} else {
			before, after, _ := strings.Cut(part, core)
			source := script
			if script == "cjk" {
				hasKana := detect(core) == "ja"
				hasChinese := strings.ContainsAny(core, "这這们們吗嗎请謝谢么麼你您让說说话发还没过帮给")
				switch {
				case hasKana && hasChinese:
					source = "zh/ja"
				case hasKana:
					source = "ja"
				case hasChinese:
					source = "zh"
				default:
					source = "zh/ja"
				}
			}
			if before != "" {
				spans = append(spans, autoSpan{before, ""})
			}
			spans = append(spans, autoSpan{core, source})
			if after != "" {
				spans = append(spans, autoSpan{after, ""})
			}
		}
		start = end
		script = ""
	}
	for i, r := range text {
		next := ""
		switch {
		case unicode.IsLetter(r) && unicode.In(r, unicode.Han, unicode.Katakana, unicode.Hiragana):
			next = "cjk"
		case unicode.IsLetter(r) && unicode.Is(unicode.Latin, r):
			next = "en"
		case strings.ContainsRune("，。！？；,!?;\n", r):
			flush(i)
			flush(i + len(string(r)))
			continue
		default:
			continue
		}
		if next != script {
			flush(i)
			script = next
		}
	}
	flush(len(text))
	// Keep context when every recognized span has the same language.
	language := ""
	for _, span := range spans {
		if span.source == "" {
			continue
		}
		if language != "" && language != span.source {
			return spans
		}
		language = span.source
	}
	return []autoSpan{{text, language}}
}

func autoTranslate(text, override string, translate func(string, string, string) (string, error), kana bool) (string, error) {
	spans := autoSpans(text)
	if override != "" {
		spans = []autoSpan{{text, override}}
	}
	var versions []string
	for _, target := range []string{"zh", "ja", "en"} {
		changed := false
		var output strings.Builder
		for _, span := range spans {
			if span.source == "" || span.source == target {
				output.WriteString(span.text)
				continue
			}
			var alternatives []string
			for _, source := range strings.Split(span.source, "/") {
				if source == target {
					continue
				}
				result, err := translate(span.text, source, target)
				if err != nil {
					return "", fmt.Errorf("%s → %s: %w", source, target, err)
				}
				result = strings.TrimSpace(result)
				if span.source == "zh/ja" && target == "en" {
					result = source + ": " + result
				}
				alternatives = append(alternatives, result)
			}
			result := strings.Join(alternatives, " | ")
			if len(alternatives) > 1 {
				result = "[" + result + "]"
			}
			output.WriteString(result)
			changed = true
		}
		if changed {
			result := output.String()
			if target == "ja" && kana {
				result = addKana(result, false)
			}
			versions = append(versions, "["+target+"] "+result)
		}
	}
	if len(versions) == 0 {
		return text, nil
	}
	return strings.Join(versions, "\n"), nil
}
