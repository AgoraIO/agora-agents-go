package agentkit

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v3"
	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/option"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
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
	pipeline := patchBody["pipeline"].(map[string]any)
	ttsPatch := pipeline["tts"].(map[string]any)
	if _, hasModel := ttsPatch["model"]; hasModel {
		t.Fatalf("pipeline.tts patch must omit read-only model field: %#v", ttsPatch)
	}
	// Only the read-only field is dropped: every writable model setting is still sent.
	if got := ttsPatch["params"].(map[string]any)["model"]; got != "speech-2.6-turbo" {
		t.Fatalf("pipeline.tts.params.model = %#v, want speech-2.6-turbo", got)
	}
	for stage, want := range map[string]string{"asr": "nova-3", "llm": "gpt-4.1-mini"} {
		if got := pipeline[stage].(map[string]any)["model"]; got != want {
			t.Fatalf("pipeline.%s.model = %#v, want %s; patch: %#v", stage, got, want, pipeline[stage])
		}
	}
}

func TestMcpServersPreserveEmptyAllowedToolsAndDefaultTransport(t *testing.T) {
	explicitTransport := "streamable_http"
	servers := []*Agora.McpServer{
		{
			Name:         "denyall",
			Endpoint:     "https://mcp-deny.example.com/mcp",
			AllowedTools: []string{},
		},
		{
			Name:         "allowall",
			Endpoint:     "https://mcp-allow.example.com/mcp",
			Transport:    &explicitTransport,
			AllowedTools: nil,
		},
	}

	assertMcpPayload := func(t *testing.T, label string, mllm map[string]any) {
		t.Helper()
		rawServers, ok := mllm["mcp_servers"].([]any)
		if !ok || len(rawServers) != 2 {
			t.Fatalf("%s: mcp_servers = %#v", label, mllm["mcp_servers"])
		}
		first := rawServers[0].(map[string]any)
		if first["transport"] != "streamable_http" {
			t.Fatalf("%s: first.transport = %#v, want streamable_http", label, first["transport"])
		}
		allowed, exists := first["allowed_tools"]
		if !exists {
			t.Fatalf("%s: empty AllowedTools was omitted from JSON: %#v", label, first)
		}
		slice, ok := allowed.([]any)
		if !ok || len(slice) != 0 {
			t.Fatalf("%s: first.allowed_tools = %#v, want empty []", label, allowed)
		}

		second := rawServers[1].(map[string]any)
		if second["transport"] != "streamable_http" {
			t.Fatalf("%s: second.transport = %#v, want streamable_http", label, second["transport"])
		}
		if _, exists := second["allowed_tools"]; exists {
			t.Fatalf("%s: nil AllowedTools must be omitted from JSON: %#v", label, second)
		}
	}

	var savedRaw, ephemeralRaw []byte
	client := NewAgoraClient(AgoraClientOptions{
		Area:  option.AreaUS,
		AppID: "app",
		Token: "token",
		HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
			raw, _ := io.ReadAll(r.Body)
			if r.URL.Path == "/v1/projects/app/agents" {
				savedRaw = raw
				return v3Reply(201, `{"agent_id":"a1","agent_name":"MCP Agent","create_ts":1,"update_ts":1,"pipeline":{"mode":"realtime","mllm":{"vendor":"openai_gpt_live","model":"gpt-4o-realtime-preview","credential":{"mode":"byok"}}}}`, `"1"`), nil
			}
			ephemeralRaw = raw
			return v3Reply(201, `{"agent_session_id":"s1","status":"running","create_ts":1}`, ""), nil
		}),
	})

	savedAgent := NewAgent(client).
		WithInstructions("Help").
		WithMllm(vendors.NewOpenAIGPTLive(vendors.OpenAIGPTLiveOptions{
			APIKey:           SecretRef("prod", "openai_api_key"),
			McpServerConfigs: servers,
		}))

	ctx := context.Background()
	if _, err := savedAgent.Save(ctx, SaveOptions{Name: "MCP Agent"}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	var savedBody map[string]any
	if err := json.Unmarshal(savedRaw, &savedBody); err != nil {
		t.Fatal(err)
	}
	assertMcpPayload(t, "saved", savedBody["pipeline"].(map[string]any)["mllm"].(map[string]any))

	ephemeralAgent := NewAgent(client).
		WithInstructions("Help").
		WithMllm(vendors.NewOpenAIGPTLive(vendors.OpenAIGPTLiveOptions{
			APIKey:           "sk-test",
			McpServerConfigs: servers,
		}))
	sess := ephemeralAgent.CreateSession(CreateSessionOptions{
		Channel:    "mcp-ch",
		AgentUID:   "100",
		RemoteUIDs: []string{"101"},
		Token:      "rtc-tok",
	})
	if _, err := sess.Start(ctx); err != nil {
		t.Fatalf("Ephemeral Start: %v", err)
	}
	var ephemeralBody map[string]any
	if err := json.Unmarshal(ephemeralRaw, &ephemeralBody); err != nil {
		t.Fatal(err)
	}
	assertMcpPayload(t, "ephemeral", ephemeralBody["agent"].(map[string]any)["pipeline"].(map[string]any)["mllm"].(map[string]any))
}

func TestUnassignNumberStopsWhenReassignedToAnotherAgent(t *testing.T) {
	// Case 1: 412 retry sees the number moved from agent-a to agent-b; must not issue a second PATCH.
	gets := 0
	patches := 0
	client := NewAgoraClient(AgoraClientOptions{
		Area:           option.AreaUS,
		AppID:          "app",
		CustomerID:     "cid",
		CustomerSecret: "csec",
		HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
			switch r.Method {
			case http.MethodGet:
				gets++
				if gets == 1 {
					return v3Reply(200, `{"number_id":"n1","number":"+12025550123","create_ts":1,"inbound":{"agent_id":"agent-a"}}`, `"e1"`), nil
				}
				return v3Reply(200, `{"number_id":"n1","number":"+12025550123","create_ts":1,"inbound":{"agent_id":"agent-b"}}`, `"e2"`), nil
			case http.MethodPatch:
				patches++
				return v3Reply(412, `{"reason":"PreconditionFailed","detail":"stale etag"}`, ""), nil
			default:
				t.Fatalf("unexpected method: %s", r.Method)
				return nil, nil
			}
		}),
	})
	agentA := &SavedAgent{ID: "agent-a", Raw: client.Agents, client: client}
	_, err := agentA.UnassignNumber(context.Background(), "n1")
	if err == nil {
		t.Fatal("expected conflict error when number moved to agent-b")
	}
	if !errors.Is(err, platform.ErrPreconditionFailed) || !errors.Is(err, ErrPreconditionFailed) {
		t.Fatalf("expected precondition error, got %v", err)
	}
	if gets != 2 || patches != 1 {
		t.Fatalf("expected 2 GETs and 1 PATCH (no second PATCH), got gets=%d patches=%d", gets, patches)
	}

	// Case 2: first GET already shows agent-b; must issue 0 PATCHes.
	patchesInitial := 0
	clientInitial := NewAgoraClient(AgoraClientOptions{
		Area:           option.AreaUS,
		AppID:          "app",
		CustomerID:     "cid",
		CustomerSecret: "csec",
		HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method == http.MethodPatch {
				patchesInitial++
			}
			return v3Reply(200, `{"number_id":"n1","number":"+12025550123","create_ts":1,"inbound":{"agent_id":"agent-b"}}`, `"e2"`), nil
		}),
	})
	agentAInitial := &SavedAgent{ID: "agent-a", Raw: clientInitial.Agents, client: clientInitial}
	_, err = agentAInitial.UnassignNumber(context.Background(), "n1")
	if !errors.Is(err, platform.ErrPreconditionFailed) {
		t.Fatalf("expected precondition error on initial mismatch, got %v", err)
	}
	if patchesInitial != 0 {
		t.Fatalf("expected 0 PATCHes when another agent already owns number, got %d", patchesInitial)
	}
}
