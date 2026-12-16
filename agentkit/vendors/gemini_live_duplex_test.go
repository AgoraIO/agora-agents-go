package vendors

import (
	"encoding/json"
	"reflect"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
)

func duplexJSON(t *testing.T, v interface{}) map[string]interface{} {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestGeminiLiveDuplexDefaultBody(t *testing.T) {
	if GeminiLiveDuplexModelLiveDuplex1 != "models/gemini-live-duplex-1" {
		t.Fatalf("model = %q", GeminiLiveDuplexModelLiveDuplex1)
	}
	got := duplexJSON(t, NewGeminiLiveDuplex(GeminiLiveDuplexOptions{APIKey: "k"}).ToConfig())
	want := map[string]interface{}{
		"vendor":         "gemini_duplex",
		"url":            "wss://generativelanguage.googleapis.com/v1beta/interactions/live",
		"api_key":        "k",
		"params":         map[string]interface{}{"model": "models/gemini-live-duplex-1"},
		"turn_detection": map[string]interface{}{"mode": "server_vad"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("body = %#v, want %#v", got, want)
	}
}

func TestGeminiLiveDuplexOptions(t *testing.T) {
	search := false
	got := duplexJSON(t, NewGeminiLiveDuplex(GeminiLiveDuplexOptions{
		APIKey: " k ", Model: "custom-model", URL: "wss://example.test/live", Voice: "Puck", Language: "en-US",
		Instructions: "be brief", ThinkingLevel: GeminiThinkingLevelHigh, GoogleSearch: &search, GreetingMessage: "hi",
	}).ToConfig())
	params := got["params"].(map[string]interface{})
	want := map[string]interface{}{
		"model": "custom-model", "voice": "Puck", "language": "en-US", "instructions": "be brief",
		"thinking_level": "high", "google_search": false,
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("params = %#v, want %#v", params, want)
	}
	if got["api_key"] != "k" || got["url"] != "wss://example.test/live" || got["greeting_message"] != "hi" {
		t.Fatalf("body = %#v", got)
	}
	// google_search and thinking_level are omitted when unset.
	params = duplexJSON(t, NewGeminiLiveDuplex(GeminiLiveDuplexOptions{APIKey: "k"}).ToConfig())["params"].(map[string]interface{})
	for _, key := range []string{"google_search", "thinking_level", "voice", "language", "instructions"} {
		if _, ok := params[key]; ok {
			t.Fatalf("%s sent while unset", key)
		}
	}
}

func TestGeminiLiveDuplexTurnDetectionIsAlwaysServerVAD(t *testing.T) {
	mode := Agora.MllmTurnDetectionModeServerVad
	silence := 700
	cfg := NewGeminiLiveDuplex(GeminiLiveDuplexOptions{APIKey: "k", TurnDetection: &Agora.MllmTurnDetection{
		Mode: &mode, ServerVadConfig: &Agora.MllmTurnDetectionServerVadConfig{SilenceDurationMs: &silence},
	}}).ToConfig()
	td := duplexJSON(t, cfg)["turn_detection"].(map[string]interface{})
	if td["mode"] != "server_vad" || td["server_vad_config"].(map[string]interface{})["silence_duration_ms"] != float64(700) {
		t.Fatalf("turn_detection = %#v", td)
	}
	// Unset mode still sends server_vad.
	cfg = NewGeminiLiveDuplex(GeminiLiveDuplexOptions{APIKey: "k", TurnDetection: &Agora.MllmTurnDetection{}}).ToConfig()
	if duplexJSON(t, cfg)["turn_detection"].(map[string]interface{})["mode"] != "server_vad" {
		t.Fatal("mode not forced to server_vad")
	}
}

func TestGeminiLiveDuplexRejectsInvalidConfig(t *testing.T) {
	agora, semantic := Agora.MllmTurnDetectionModeAgoraVad, Agora.MllmTurnDetectionModeSemanticVad
	cases := map[string]GeminiLiveDuplexOptions{
		"missing key":      {},
		"agora_vad":        {APIKey: "k", TurnDetection: &Agora.MllmTurnDetection{Mode: &agora}},
		"semantic_vad":     {APIKey: "k", TurnDetection: &Agora.MllmTurnDetection{Mode: &semantic}},
		"bad thinking lvl": {APIKey: "k", ThinkingLevel: "extreme"},
	}
	for name, opts := range cases {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("%s: expected panic", name)
				}
			}()
			NewGeminiLiveDuplex(opts)
		}()
	}
}
