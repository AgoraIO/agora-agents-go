package agentkit

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v3"
	cn "github.com/AgoraIO/agora-agents-go/v3/agentkit/cn/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

func previewSTT(model string) *vendors.GeminiSTT {
	return vendors.NewGeminiSTT(vendors.GeminiSTTOptions{APIKey: "k", Model: model})
}

func twoVoices() *vendors.GradiumTTS {
	return vendors.NewGradiumTTS(vendors.GradiumTTSOptions{APIKey: "k", Speakers: []vendors.GradiumSpeaker{{Name: "A", VoiceID: "v1"}, {Name: "B", VoiceID: "v2"}}})
}

func companionLLM() *vendors.OpenAI {
	return vendors.NewOpenAI(vendors.OpenAIOptions{APIKey: "k", BaseURL: "https://api.openai.com/v1/chat/completions", Model: "gpt-4o-mini"})
}

func companionTTS() *vendors.RimeTTS {
	return vendors.NewRimeTTS(vendors.RimeTTSOptions{Key: "k", Speaker: "astra", ModelID: "mistv2"})
}

// previewCases covers every early access provider and its production neighbours.
func previewCases(c *AgoraClient) []struct {
	name, feature, label string
	agent                *Agent
} {
	mllm := func(m vendors.MLLM) *Agent {
		return NewAgent(c).WithInstructions("Help.").WithGreeting("Hi").WithMllm(m)
	}
	return []struct {
		name, feature, label string
		agent                *Agent
	}{
		{"rime prism", "avatar-actions", "Rime Prism", mllm(vendors.NewRimePrism(vendors.RimePrismOptions{APIKey: "k"}))},
		{"soniox", "avatar-actions", "Soniox Omnio", mllm(vendors.NewSonioxOmnio(vendors.SonioxOmnioOptions{APIKey: "k"}))},
		{"duplex", "gemini", "Gemini Live Duplex", mllm(vendors.NewGeminiLiveDuplex(vendors.GeminiLiveDuplexOptions{APIKey: "k"}))},
		{"fish", "fish-audio", "Fish Audio Realtime-1 Mini", mllm(vendors.NewFishAudioRealtime(vendors.FishAudioRealtimeOptions{APIKey: "k", Voice: "v"}))},
		{"gemini 4", "gemini", "gemini-4-live", mllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "k", Model: vendors.GeminiLiveModel4Live}))},
		{"translate", "gemini", "gemini-4-live-translate", mllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "k", Model: vendors.GeminiLiveModel4LiveTranslate, TranslateTo: "es"}))},
		{"gemini live 1", "gemini", "models/gemini-live-1", mllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "k", Model: vendors.GeminiLiveModelLive1}))},
		{"gemini asr", "gemini", "gemini-transcribe-1", NewAgent(c).WithStt(previewSTT(vendors.GeminiSTTModelTranscribe1)).WithLlm(companionLLM()).WithTts(companionTTS())},
		{"gradium speakers", "avatar-actions", "Gradium multi-speaker TTS", NewAgent(c).WithLlm(companionLLM()).WithTts(twoVoices())},
		{"two features", "gemini,avatar-actions", "gemini-transcribe-live-1", NewAgent(c).WithStt(previewSTT(vendors.GeminiSTTModelTranscribeLive1)).WithLlm(companionLLM()).WithTts(twoVoices())},
		{"openai", "", "", mllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{APIKey: "k", Model: "gpt-realtime"}))},
		{"gemini 3.8", "", "", mllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "k"}))},
		{"qwen omni", "", "", mllm(cn.NewQwenOmni(cn.QwenOmniOptions{APIKey: "k", Model: "qwen3.5-omni-plus-realtime", URL: "wss://dashscope.aliyuncs.com/api-ws/v1/realtime"}))},
		{"tencent", "", "", NewAgent(c).WithLlm(companionLLM()).WithTts(cn.NewTencentTTS(cn.TencentTTSOptions{AppID: "app", SecretID: "i", SecretKey: "k"}))},
		{"minimax duplex", "", "", NewAgent(c).WithLlm(companionLLM()).WithTts(cn.NewMiniMaxDuplexTTS(cn.MiniMaxDuplexTTSOptions{Key: "k", Model: "speech-2.8-turbo", VoiceSetting: &cn.MiniMaxDuplexVoiceSetting{VoiceID: "v"}}))},
		{"rime tts", "", "", NewAgent(c).WithLlm(companionLLM()).WithTts(companionTTS())},
		{"gradium one voice", "", "", NewAgent(c).WithLlm(companionLLM()).WithTts(vendors.NewGradiumTTS(vendors.GradiumTTSOptions{APIKey: "k", VoiceID: "v1"}))},
	}
}

func TestPreviewProvidersStartEphemeralSessions(t *testing.T) {
	rec := &recordingClient{}
	for _, tt := range previewCases(newTestPreviewClient(rec)) {
		t.Run(tt.name, func(t *testing.T) {
			rec.requests, rec.bodies = nil, nil
			ctx := context.Background()
			s := tt.agent.CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"100"}})
			if _, err := s.Start(ctx); err != nil {
				t.Fatal(err)
			}
			_ = s.Say(ctx, "hello", nil, nil)
			_ = s.Interrupt(ctx)
			_, _ = s.GetInfo(ctx)
			if err := s.Stop(ctx); err != nil {
				t.Fatal(err)
			}
			if len(rec.requests) != 5 {
				t.Fatalf("requests = %d", len(rec.requests))
			}
			for i, r := range rec.requests {
				want := ""
				if i == 0 {
					want = tt.feature
				}
				if got := r.Header.Get(PreviewFeatureHeader); got != want {
					t.Errorf("%s %s: feature = %q; want %q", r.Method, r.URL.Path, got, want)
				}
				if !strings.HasPrefix(r.URL.String(), "https://agents.api.agora.io/v1/projects/") {
					t.Errorf("unexpected host: %s", r.URL)
				}
			}
		})
	}
}

func TestPreviewProvidersCannotBeSaved(t *testing.T) {
	rec := &recordingClient{}
	client := newTestPreviewClient(rec)
	for _, tt := range previewCases(client) {
		if tt.feature == "" {
			continue
		}
		_, createErr := tt.agent.Save(context.Background(), SaveOptions{Name: "a"})
		_, updateErr := (&SavedAgent{ID: "a1", client: client}).Update(context.Background(), tt.agent)
		for _, err := range []error{createErr, updateErr} {
			if !errors.Is(err, platform.ErrValidation) || !strings.Contains(err.Error(), tt.label+" is currently available for ephemeral sessions only. Use agent.CreateSession(") {
				t.Errorf("%s: %v", tt.name, err)
			}
		}
	}
	if len(rec.requests) != 0 {
		t.Fatalf("sent %d requests", len(rec.requests))
	}
}

func startBody(t *testing.T, build func(*Agent) *Agent) map[string]any {
	t.Helper()
	rec := &recordingClient{}
	s := build(NewAgent(newTestPreviewClient(rec)).WithInstructions("Help.").WithGreeting("Hi")).CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"100"}})
	if _, err := s.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	var body struct{ Agent map[string]any }
	if err := json.Unmarshal(rec.bodies[0], &body); err != nil {
		t.Fatal(err)
	}
	return body.Agent
}

func TestPreviewProviderRequestShapes(t *testing.T) {
	no, zero, slow := false, 0, 0.7
	extra := func() map[string]interface{} {
		return map[string]interface{}{"flag": false, "n": 0, "list": []any{}, "nested": map[string]any{}}
	}
	const cred = `"credential":{"mode":"byok","fields":{"api_key":"k"}}`
	vad := `{"type":"server_vad"}`
	for name, tt := range map[string]struct {
		vendor     vendors.MLLM
		mllm, turn string
	}{
		"rime": {vendors.NewRimePrism(vendors.RimePrismOptions{APIKey: "k", Params: extra()}),
			`{"vendor":"rime","url":"wss://prism.api.rime.ai/v1/realtime",` + cred + `,"params":{"voice":"aurora","flag":false,"n":0,"list":[],"nested":{}}}`, vad},
		"soniox": {vendors.NewSonioxOmnio(vendors.SonioxOmnioOptions{APIKey: "k", SingleLanguage: &no, InitialLanguage: "en", LanguageHints: []string{}, Speed: &slow, Params: extra()}),
			`{"vendor":"soniox","model":"omnio-v1","url":"wss://interactions-rt.soniox.com/v1/interactions-websocket",` + cred + `,"params":{"voice":"Emma","single_language":false,"initial_language":"en","language_hints":[],"speed":0.7,"flag":false,"n":0,"list":[],"nested":{}}}`, ""},
		"duplex": {vendors.NewGeminiLiveDuplex(vendors.GeminiLiveDuplexOptions{APIKey: "k", Voice: "Puck", Language: "en-US", ThinkingLevel: "low", GoogleSearch: &no,
			TurnDetection: &Agora.MllmTurnDetection{ServerVadConfig: &Agora.MllmTurnDetectionServerVadConfig{PrefixPaddingMs: &zero}}}),
			`{"vendor":"gemini_duplex","model":"models/gemini-live-duplex-1","url":"wss://generativelanguage.googleapis.com/v1beta/interactions/live",` + cred + `,"params":{"voice":"Puck","language":"en-US","thinking_level":"low","google_search":false}}`, `{"type":"server_vad","prefix_padding_ms":0}`},
		"fish": {vendors.NewFishAudioRealtime(vendors.FishAudioRealtimeOptions{APIKey: "k", Voice: "v"}),
			`{"vendor":"openai","model":"realtime-1-mini","url":"wss://api.fish.audio/v1/realtime",` + cred + `,"params":{"voice":"v","input_audio_transcription":{}}}`, ""},
		"translate": {vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "k", Model: vendors.GeminiLiveModel4LiveTranslate, TranslateTo: "es", EchoTargetLanguage: &no, ThinkingLevel: "low"}),
			`{"vendor":"gemini","model":"gemini-4-live-translate",` + cred + `,"params":{"voice":"Puck","translate_to":"es","echo_target_language":false}}`, ""},
		"gemini 4": {vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "k", Model: vendors.GeminiLiveModel4Live, ThinkingLevel: "low"}),
			`{"vendor":"gemini","model":"gemini-4-live",` + cred + `,"params":{"voice":"Puck","thinking_level":"low"}}`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			agent := startBody(t, func(a *Agent) *Agent { return a.WithMllm(tt.vendor) })
			pipeline := agent["pipeline"].(map[string]any)
			assertJSONEqual(t, pipeline["mllm"], tt.mllm)
			if tt.turn != "" {
				assertJSONEqual(t, pipeline["turn_detection"], tt.turn)
			} else if pipeline["turn_detection"] != nil {
				t.Fatalf("turn_detection = %v", pipeline["turn_detection"])
			}
			if agent["instructions"] != "Help." || agent["greeting"].(map[string]any)["text"] != "Hi" {
				t.Fatalf("agent = %v", agent)
			}
		})
	}
}

func TestPreviewDefaultTurnDetectionCanBeReplaced(t *testing.T) {
	silence := 300
	vad := &RealtimeTurnDetection{Type: "server_vad", SilenceDurationMS: &silence}
	agent := startBody(t, func(a *Agent) *Agent {
		return a.WithMllm(vendors.NewRimePrism(vendors.RimePrismOptions{APIKey: "k"})).WithRealtimeTurnDetection(vad)
	})
	assertJSONEqual(t, agent["pipeline"].(map[string]any)["turn_detection"], `{"type":"server_vad","silence_duration_ms":300}`)
	_, err := NewAgent(newTestPreviewClient(&recordingClient{})).WithMllm(vendors.NewGeminiLiveDuplex(vendors.GeminiLiveDuplexOptions{APIKey: "k"})).WithRealtimeTurnDetection(&RealtimeTurnDetection{Type: "semantic_vad"}).toV3("")
	if !errors.Is(err, ErrUnsupportedField) {
		t.Fatalf("duplex accepted semantic_vad: %v", err)
	}
}

func TestPreviewBuilderValidation(t *testing.T) {
	semantic := Agora.MllmTurnDetectionModeSemanticVad
	for name, build := range map[string]func(){
		"rime key":   func() { vendors.NewRimePrism(vendors.RimePrismOptions{APIKey: " "}) },
		"soniox key": func() { vendors.NewSonioxOmnio(vendors.SonioxOmnioOptions{}) },
		"soniox turn": func() {
			vendors.NewSonioxOmnio(vendors.SonioxOmnioOptions{APIKey: "k", Params: map[string]interface{}{"turn_detection": 1}})
		},
		"duplex key":      func() { vendors.NewGeminiLiveDuplex(vendors.GeminiLiveDuplexOptions{}) },
		"duplex thinking": func() { vendors.NewGeminiLiveDuplex(vendors.GeminiLiveDuplexOptions{APIKey: "k", ThinkingLevel: "x"}) },
		"duplex turn": func() {
			vendors.NewGeminiLiveDuplex(vendors.GeminiLiveDuplexOptions{APIKey: "k", TurnDetection: &Agora.MllmTurnDetection{Mode: &semantic}})
		},
		"fish voice":           func() { vendors.NewFishAudioRealtime(vendors.FishAudioRealtimeOptions{APIKey: "k"}) },
		"duplex model, gemini": func() { vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "k", Model: "gemini-live-duplex-1"}) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: expected a panic", name)
				}
			}()
			build()
		}()
	}
}
