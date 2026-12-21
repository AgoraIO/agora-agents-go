package agentkit

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v2/option"
)

func TestManagedOpenAIGpt56LunaPresetAndV3Save(t *testing.T) {
	if AgentPresets.Llm.OpenAIGpt56Luna != "openai_gpt_5_6_luna" {
		t.Fatalf("unexpected preset constant: %q", AgentPresets.Llm.OpenAIGpt56Luna)
	}
	llm := vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-5.6-luna"})
	preset, ok := inferLLMPreset(llm.ToConfig())
	if !ok || preset != "openai_gpt_5_6_luna" {
		t.Fatalf("inferLLMPreset(gpt-5.6-luna) = (%q, %v), want (openai_gpt_5_6_luna, true)", preset, ok)
	}

	var gotBody map[string]any
	client := NewAgoraClient(AgoraClientOptions{
		Area:  option.AreaUS,
		AppID: "app",
		Token: "token",
		HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
			raw, _ := io.ReadAll(r.Body)
			if err := json.Unmarshal(raw, &gotBody); err != nil {
				t.Fatal(err)
			}
			return v3Reply(201, `{"agent_id":"3f6c2a9e-8d1b-4e7a-9c55-0b2f7d1e4a10","agent_name":"Luna agent"}`, `"v1"`), nil
		}),
	})

	saved, err := NewAgent(client).
		WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{Model: "nova-3", Language: "en-US"})).
		WithLlm(llm).
		WithInstructions("Help concisely.").
		WithTts(vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{Model: "speech-2.6-turbo", VoiceID: "English_captivating_female1"})).
		Save(context.Background(), SaveOptions{Name: "Luna agent"})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Name != "Luna agent" {
		t.Fatalf("saved name = %q", saved.Name)
	}
	pipeline := gotBody["pipeline"].(map[string]any)
	llmBody := pipeline["llm"].(map[string]any)
	if cred := llmBody["credential"].(map[string]any); cred["mode"] != "managed" {
		t.Fatalf("llm credential = %#v", cred)
	}
	if llmBody["model"] != "gpt-5.6-luna" {
		t.Fatalf("llm model = %#v", llmBody["model"])
	}
	if _, hasURL := llmBody["url"]; hasURL {
		t.Fatalf("managed llm should omit url: %#v", llmBody)
	}
}

func TestManagedCartesiaAndFishAudioTTSSave(t *testing.T) {
	cases := []struct {
		vendor string
		tts    vendors.TTS
	}{
		{
			vendor: "cartesia",
			tts: vendors.NewCartesiaTTS(vendors.CartesiaTTSOptions{
				CredentialMode: CredentialModeManaged,
				VoiceID:        "voice-123",
				ModelID:        "sonic-2",
			}),
		},
		{
			vendor: "fishaudio",
			tts: vendors.NewFishAudioTTS(vendors.FishAudioTTSOptions{
				CredentialMode: CredentialModeManaged,
				ReferenceID:    "ref-123",
				Backend:        "speech-1.5",
			}),
		},
	}

	for _, tc := range cases {
		t.Run(tc.vendor, func(t *testing.T) {
			var gotBody map[string]any
			client := NewAgoraClient(AgoraClientOptions{
				Area:  option.AreaUS,
				AppID: "app",
				Token: "token",
				HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
					raw, _ := io.ReadAll(r.Body)
					if err := json.Unmarshal(raw, &gotBody); err != nil {
						t.Fatal(err)
					}
					return v3Reply(201, `{"agent_id":"3f6c2a9e-8d1b-4e7a-9c55-0b2f7d1e4a10","agent_name":"Managed TTS"}`, `"v1"`), nil
				}),
			})

			_, err := NewAgent(client).
				WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{Model: "nova-3", Language: "en-US"})).
				WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-5.6-luna"})).
				WithInstructions("Help concisely.").
				WithTts(tc.tts).
				Save(context.Background(), SaveOptions{Name: "Managed TTS"})
			if err != nil {
				t.Fatal(err)
			}
			ttsBody := gotBody["pipeline"].(map[string]any)["tts"].(map[string]any)
			if ttsBody["vendor"] != tc.vendor {
				t.Fatalf("vendor = %#v, want %q", ttsBody["vendor"], tc.vendor)
			}
			if cred := ttsBody["credential"].(map[string]any); cred["mode"] != "managed" {
				t.Fatalf("credential = %#v", cred)
			}
			if _, hasURL := ttsBody["url"]; hasURL {
				t.Fatalf("managed tts should omit url: %#v", ttsBody)
			}
		})
	}
}

func TestSavedAgentUpdateOmitsReadOnlyTTSModel(t *testing.T) {
	storedJSON := `{
		"agent_id": "3f6c2a9e-8d1b-4e7a-9c55-0b2f7d1e4a10",
		"agent_name": "Support agent",
		"instructions": "Old instructions",
		"pipeline": {
			"mode": "cascaded",
			"asr": {"credential": {"mode": "managed"}, "vendor": "deepgram", "model": "nova-3", "language": "en-US"},
			"llm": {"credential": {"mode": "managed"}, "vendor": "openai", "style": "openai", "model": "gpt-4.1-mini"},
			"tts": {
				"credential": {"mode": "managed"},
				"vendor": "minimax",
				"model": "speech-2.6-turbo",
				"params": {"model": "speech-2.6-turbo", "voice_setting": {"voice_id": "English_captivating_female1", "speed": 1}}
			}
		}
	}`
	var patchBody map[string]any
	client := NewAgoraClient(AgoraClientOptions{
		Area:  option.AreaUS,
		AppID: "app",
		Token: "token",
		HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
			switch r.Method {
			case http.MethodGet:
				return v3Reply(200, storedJSON, `"v1"`), nil
			case http.MethodPatch:
				raw, _ := io.ReadAll(r.Body)
				if err := json.Unmarshal(raw, &patchBody); err != nil {
					t.Fatal(err)
				}
				return v3Reply(200, storedJSON, `"v2"`), nil
			default:
				t.Fatalf("unexpected method: %s", r.Method)
				return nil, nil
			}
		}),
	})

	ctx := context.Background()
	saved, err := GetSavedAgent(ctx, client, "3f6c2a9e-8d1b-4e7a-9c55-0b2f7d1e4a10")
	if err != nil {
		t.Fatal(err)
	}
	updated, err := saved.Update(ctx, NewAgent(client).
		WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{Model: "nova-3", Language: "en-US"})).
		WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-4.1-mini"})).
		WithInstructions("New instructions").
		WithTts(vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{Model: "speech-2.6-turbo", VoiceID: "English_captivating_female1"})))
	if err != nil {
		t.Fatal(err)
	}
	if updated.ETag != `"v2"` {
		t.Fatalf("etag = %q", updated.ETag)
	}
	ttsPatch := patchBody["pipeline"].(map[string]any)["tts"].(map[string]any)
	if _, hasModel := ttsPatch["model"]; hasModel {
		t.Fatalf("pipeline.tts patch must omit read-only model field: %#v", ttsPatch)
	}
}
