package vendors

import (
	"reflect"
	"testing"
)

func TestGeminiLiveModelTable(t *testing.T) {
	want := map[string]geminiLiveModel{
		GeminiLiveModel38Live:                 {},
		GeminiLiveModel38LiveExtendedThinking: {extendedThinking: true},
		GeminiLiveModel4Live:                  {preview: true, extendedThinking: true},
		GeminiLiveModel4LiveTranslate:         {preview: true},
	}
	// The table holds exactly these entries; any other model name, including
	// retired preview names, falls back to the legacy builder and production.
	if !reflect.DeepEqual(geminiLiveModels, want) {
		t.Fatalf("geminiLiveModels = %+v, want exactly %+v", geminiLiveModels, want)
	}
	for model, want := range want {
		entry, ok := lookupGeminiLiveModel(model)
		if !ok || entry != want {
			t.Fatalf("%s = %+v, %v; want %+v", model, entry, ok, want)
		}
		if IsGeminiLivePreviewModel(model) != want.preview {
			t.Fatalf("IsGeminiLivePreviewModel(%s) != %v", model, want.preview)
		}
	}
	if GeminiLiveModel4Live != "gemini-4-live" || GeminiLiveModel4LiveTranslate != "gemini-4-live-translate" {
		t.Fatalf("preview model strings changed: %q, %q", GeminiLiveModel4Live, GeminiLiveModel4LiveTranslate)
	}
	// Prefixed variants of the preview names are not in the table.
	for _, model := range []string{"", "future-live-model", "gemini-2.0-flash-live", "models/gemini-4-live", "models/gemini-4-live-translate"} {
		if _, ok := lookupGeminiLiveModel(model); ok || IsGeminiLivePreviewModel(model) {
			t.Fatalf("%q must not be in the model table", model)
		}
	}
	for alias, target := range geminiLiveModelAliases {
		if _, ok := geminiLiveModels[target]; !ok {
			t.Fatalf("alias %q points at %q, which is not in geminiLiveModels", alias, target)
		}
	}
}

func TestDeprecatedIsGeminiLiveEAPModelMatchesPreviewName(t *testing.T) {
	for _, model := range []string{GeminiLiveModel4Live, GeminiLiveModel4LiveTranslate, "models/gemini-3.8-live", ""} {
		if IsGeminiLiveEAPModel(model) != IsGeminiLivePreviewModel(model) {
			t.Fatalf("deprecated wrapper disagrees for %q", model)
		}
	}
}
