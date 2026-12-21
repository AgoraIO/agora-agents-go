package agentkit

import (
	"encoding/json"
	cn "github.com/AgoraIO/agora-agents-go/v3/agentkit/cn/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
	"strings"
	"testing"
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
