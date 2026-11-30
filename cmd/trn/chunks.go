package main

import (
	"strings"
	"unicode/utf8"
)

// Keep paragraph boundaries and split oversized paragraphs at sentence boundaries.
// 700 Unicode code points leaves room below the 4096-token server context for CJK.
func translateLong(text, source, target string) (string, error) {
	paragraphs := strings.SplitAfter(text, "\n")
	var result strings.Builder
	for _, paragraph := range paragraphs {
		if strings.TrimSpace(paragraph) == "" { result.WriteString(paragraph); continue }
		body, suffix := paragraph, ""
		if strings.HasSuffix(body, "\n") { body = strings.TrimSuffix(body, "\n"); suffix = "\n" }
		parts := splitParagraph(body, 700)
		for i, part := range parts {
			translated, err := translate(part, source, target)
			if err != nil { return "", err }
			if i > 0 && target == "en" { result.WriteByte(' ') }
			result.WriteString(translated)
		}
		result.WriteString(suffix)
	}
	return result.String(), nil
}

func splitParagraph(text string, maxRunes int) []string {
	if utf8.RuneCountInString(text) <= maxRunes { return []string{text} }
	var out []string
	start := 0
	for start < len(text) {
		end := start
		count := 0
		for end < len(text) && count < maxRunes { _, size := utf8.DecodeRuneInString(text[end:]); end += size; count++ }
		if end < len(text) {
			window := text[start:end]
			cut := -1
			for _, mark := range []string{"。", "！", "？", ". ", "! ", "? ", "；", ";", "，", ", "} {
				if i := strings.LastIndex(window, mark); i > maxRunes/2 { cut = max(cut, i+len(mark)) }
			}
			if cut > 0 { end = start+cut }
		}
		out = append(out,text[start:end]); start=end
	}
	return out
}
