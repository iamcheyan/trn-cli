package main

import "testing"

func TestAutoTranslation(t *testing.T) {
	echo := func(text, src, dst string) (string, error) { return src + ">" + dst + "(" + text + ")", nil }
	for _, tc := range []struct{ text, source, want string }{
		{"手紙", "", "[zh] ja>zh(手紙)\n[ja] zh>ja(手紙)\n[en] [zh: zh>en(手紙) | ja: ja>en(手紙)]"},
		{"请确认，ready? また明日！", "", "[zh] 请确认，en>zh(ready)? ja>zh(また明日)！\n[ja] zh>ja(请确认)，en>ja(ready)? また明日！\n[en] zh>en(请确认)，ready? ja>en(また明日)！"},
		{"手紙", "ja", "[zh] ja>zh(手紙)\n[en] ja>en(手紙)"},
		{"123 🎉", "", "123 🎉"},
	} {
		got, err := autoTranslate(tc.text, tc.source, echo, false)
		if err != nil || got != tc.want {
			t.Errorf("%q: got %q, err %v", tc.text, got, err)
		}
	}
}
