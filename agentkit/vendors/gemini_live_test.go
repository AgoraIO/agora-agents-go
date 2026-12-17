package vendors

import (
	"reflect"
	"strings"
	"testing"
)

func TestGeminiLiveModelTable(t *testing.T) {
	want := map[string]geminiLiveModel{
		GeminiLiveModel38Live:                 {},
		GeminiLiveModel38LiveExtendedThinking: {extendedThinking: true},
		GeminiLiveModel4Live:                  {preview: true, extendedThinking: true},
		GeminiLiveModel4LiveTranslate:         {preview: true},
		GeminiLiveModelLive1:                  {preview: true, extendedThinking: true},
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
	if GeminiLiveModelLive1 != "models/gemini-live-1" {
		t.Fatalf("preview model string changed: %q", GeminiLiveModelLive1)
	}
	// Prefixed variants of the preview names are not in the table.
	for _, model := range []string{"", "future-live-model", "gemini-2.0-flash-live", "models/gemini-4-live", "models/gemini-4-live-translate", "gemini-live-1", "models/gemini-live-duplex-1", "gemini-live-duplex-1"} {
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
	for _, model := range []string{GeminiLiveModel4Live, GeminiLiveModel4LiveTranslate, GeminiLiveModelLive1, "models/gemini-3.8-live", ""} {
		if IsGeminiLiveEAPModel(model) != IsGeminiLivePreviewModel(model) {
			t.Fatalf("deprecated wrapper disagrees for %q", model)
		}
	}
}

func TestGeminiLiveDuplexModelsAreNotGeminiModels(t *testing.T) {
	for _, model := range []string{"models/gemini-live-duplex-1", "gemini-live-duplex-1", " models/gemini-live-duplex-1 "} {
		if !IsGeminiLiveDuplexModel(model) {
			t.Fatalf("%q should be a duplex model", model)
		}
		if _, ok := lookupGeminiLiveModel(model); ok || IsGeminiLivePreviewModel(model) {
			t.Fatalf("%q must not be in the gemini model table", model)
		}
		func() {
			defer func() {
				msg, _ := recover().(string)
				if !strings.Contains(msg, "NewGeminiLiveDuplex") {
					t.Fatalf("%q: panic = %q, want a pointer to NewGeminiLiveDuplex", model, msg)
				}
			}()
			NewGeminiLive(GeminiLiveOptions{APIKey: "k", Model: model})
		}()
	}
	if IsGeminiLiveDuplexModel(GeminiLiveModelLive1) {
		t.Fatal("Live 1 is not a duplex model")
	}
}
