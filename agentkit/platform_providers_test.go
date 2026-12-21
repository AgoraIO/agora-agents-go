package agentkit

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	cn "github.com/AgoraIO/agora-agents-go/v3/agentkit/cn/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/option"
)

func TestPlatformProviderCredentials(t *testing.T) {
	ref := SecretRef("prod", "key")
	for _, tc := range []struct {
		stage    string
		provider interface{ ToConfig() map[string]any }
		field    string
	}{
		{"asr", vendors.NewElevenLabsSTT(vendors.ElevenLabsSTTOptions{APIKey: ref}), "api_key"},
		{"asr", vendors.NewFishAudioSTT(vendors.FishAudioSTTOptions{APIKey: ref}), "api_key"},
		{"asr", vendors.NewSpekoSTT(vendors.SpekoSTTOptions{APIKey: ref}), "api_key"},
		{"asr", cn.NewQwenSTT(cn.QwenSTTOptions{APIKey: ref}), "api_key"},
		{"asr", cn.NewStepFunSTT(cn.StepFunSTTOptions{APIKey: ref}), "api_key"},
		{"llm", vendors.NewSpekoLLM(vendors.SpekoLLMOptions{APIKey: ref}), "api_key"},
		{"tts", vendors.NewSonioxTTS(vendors.SonioxTTSOptions{APIKey: ref}), "api_key"},
		{"tts", vendors.NewSpekoTTS(vendors.SpekoTTSOptions{APIKey: ref, SampleRate: 24000}), "api_key"},
		{"tts", cn.NewMiniMaxDuplexTTS(cn.MiniMaxDuplexTTSOptions{Key: ref, Model: "speech-2.8-turbo", VoiceSetting: &cn.MiniMaxDuplexVoiceSetting{VoiceID: "test"}}), "key"},
	} {
		got, bad := convertModule(tc.stage, tc.provider.ToConfig())
		if len(bad) > 0 {
			t.Fatalf("%T: %v", tc.provider, bad)
		}
		fields := got["credential"].(map[string]any)["fields"].(map[string]string)
		params, err := json.Marshal(got["params"])
		if err != nil || fields[tc.field] != ref || strings.Contains(string(params), ref) {
			t.Fatalf("credential mapping failed for %T", tc.provider)
		}
	}
}

func TestGeminiASRPreviewRouting(t *testing.T) {
	for _, model := range []string{vendors.GeminiSTTModelTranscribeLive1, vendors.GeminiSTTModelTranscribe1, vendors.GeminiSTTModel35Live} {
		features := RequiredPreviewFeatures(map[string]any{"asr": map[string]any{"vendor": "gemini", "params": map[string]any{"model": model}}})
		if model == vendors.GeminiSTTModel35Live && len(features) != 0 || model != vendors.GeminiSTTModel35Live && strings.Join(features, ",") != "gemini" {
			t.Errorf("%s: %v", model, features)
		}
	}
}

func TestTencentTTSKeepsSecretsOutOfParams(t *testing.T) {
	config := cn.NewTencentTTS(cn.TencentTTSOptions{AppID: "app", SecretID: SecretRef("cn", "id"), SecretKey: SecretRef("cn", "key")}).ToConfig()
	got, bad := convertModule("tts", config)
	if len(bad) > 0 {
		t.Fatal(bad)
	}
	fields := got["credential"].(map[string]any)["fields"].(map[string]string)
	if len(fields) != 2 || fields["secret_id"] != SecretRef("cn", "id") || fields["secret_key"] != SecretRef("cn", "key") {
		t.Fatalf("credential fields = %v", fields)
	}
	if params := got["params"].(map[string]any); len(params) != 1 || params["app_id"] != "app" {
		t.Fatalf("params = %v", params)
	}
}

func TestMainlandChinaTTSCredentialsReachTheAPI(t *testing.T) {
	for _, tt := range []struct {
		name   string
		tts    vendors.TTS
		fields string
	}{
		{"tencent", cn.NewTencentTTS(cn.TencentTTSOptions{AppID: "app", SecretID: SecretRef("cn", "id"), SecretKey: SecretRef("cn", "key")}), `{"secret_id":"$secrets.cn.id","secret_key":"$secrets.cn.key"}`},
		{"minimax_duplex", cn.NewMiniMaxDuplexTTS(cn.MiniMaxDuplexTTSOptions{Key: SecretRef("cn", "key"), Model: "speech-2.8-turbo", VoiceSetting: &cn.MiniMaxDuplexVoiceSetting{VoiceID: "voice"}}), `{"key":"$secrets.cn.key"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var pipelines []map[string]any
			client := NewAgoraClient(AgoraClientOptions{Area: option.AreaCN, V3: &V3Options{BaseURL: "https://gateway.example.test"}, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
				var body struct {
					Pipeline map[string]any
					Agent    struct{ Pipeline map[string]any }
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if body.Pipeline == nil {
					body.Pipeline = body.Agent.Pipeline
				}
				pipelines = append(pipelines, body.Pipeline)
				return v3Reply(201, `{"agent_id":"a1","agent_name":"a","agent_session_id":"s1","status":"running","create_ts":1}`, `"1"`), nil
			})})
			agent := NewAgent(client).WithLlm(managedLLM()).WithTts(tt.tts)
			if _, err := agent.Save(context.Background(), SaveOptions{Name: "a"}); err != nil {
				t.Fatal(err)
			}
			if _, err := agent.CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}}).Start(context.Background()); err != nil {
				t.Fatal(err)
			}
			if len(pipelines) != 2 {
				t.Fatalf("requests = %d", len(pipelines))
			}
			for _, p := range pipelines {
				stage := p["tts"].(map[string]any)
				assertJSONEqual(t, stage["credential"], `{"mode":"byok","fields":`+tt.fields+`}`)
				if params, _ := json.Marshal(stage["params"]); strings.Contains(string(params), "$secrets") {
					t.Fatalf("params = %s", params)
				}
			}
		})
	}
}
