package main

import (
	"regexp"
	"strings"
	"sync"
	"unicode"

	"github.com/ikawaha/kagome-dict/ipa"

	"github.com/ikawaha/kagome/v2/tokenizer"
)

var (
	jpTokenizer *tokenizer.Tokenizer
	kanaOnce sync.Once
)
func kanaTokenizer() *tokenizer.Tokenizer { kanaOnce.Do(func(){ jpTokenizer,_=tokenizer.New(ipa.Dict(),tokenizer.OmitBosEos()) }); return jpTokenizer }
var kanji = regexp.MustCompile(`[々〇㐀-鿿豈-﫿𠀀-𯿿]`)

func addKana(text string, gray bool) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		var out strings.Builder
		t := kanaTokenizer()
		if t == nil { lines[i] = line; continue }
		for _, tok := range t.Tokenize(line) {
			surface := tok.Surface
			out.WriteString(surface)
			reading, ok := tok.Reading()
			if !ok || !kanji.MatchString(surface) || reading == "*" { continue }
			hira := toHiragana(reading)
			if hira == "" { continue }
			if gray { out.WriteString("\x1b[90m") }
			out.WriteRune('（'); out.WriteString(hira); out.WriteRune('）')
			if gray { out.WriteString("\x1b[39m") }
		}
		lines[i] = out.String()
	}
	return strings.Join(lines, "\n")
}

func toHiragana(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'ァ' && r <= 'ヶ' { r -= 0x60 }
		if unicode.Is(unicode.Mn, r) { continue }
		b.WriteRune(r)
	}
	return b.String()
}
