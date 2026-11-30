package main

import (
	"encoding/json"
	"testing"
)

func TestTranslationRequestPassesTranslateGemmaLanguageCodesToTemplate(t *testing.T) {
	for _, pair := range [][2]string{{"zh", "ja"}, {"ja", "zh"}, {"en", "zh"}, {"zh", "en"}, {"en", "ja"}, {"ja", "en"}} {
		req := translationRequest("sample text", pair[0], pair[1])
		if len(req.Messages) != 1 || req.Messages[0].Role != "user" || req.Messages[0].Content != "sample text" {
			t.Fatalf("unexpected TranslateGemma message: %+v", req.Messages)
		}
		if req.ChatTemplateKwargs["source_lang_code"] != pair[0] || req.ChatTemplateKwargs["target_lang_code"] != pair[1] {
			t.Fatalf("wrong template language codes: %+v", req.ChatTemplateKwargs)
		}
		encoded, err := json.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(encoded, &decoded); err != nil {
			t.Fatal(err)
		}
		if _, ok := decoded["chat_template_kwargs"]; !ok {
			t.Fatalf("request did not serialize chat_template_kwargs: %s", encoded)
		}
	}
}
