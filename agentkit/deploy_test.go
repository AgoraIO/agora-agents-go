package agentkit

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v3"
	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/option"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

func TestV3ReplaceInitialMessages(t *testing.T) {
	history := []Message{{Role: "user", Content: "First"}}
	original := NewAgent(testAgoraClient()).WithInstructions("Help").WithMessages(history)
	history[0].Content = "Changed"
	original.Messages()[0].Content = "Also changed"
	next := original.WithMessages([]Message{{Role: "assistant", Content: "Second"}})
	for _, tc := range []struct {
		agent *Agent
		want  string
	}{{original, "First"}, {next, "Second"}} {
		body, err := tc.agent.toV3("Test")
		if err != nil || len(body.Messages) != 1 || body.Messages[0].Content != tc.want {
			t.Fatalf("history = %v, err = %v", body.Messages, err)
		}
	}
	cleared, err := next.WithMessages([]Message{}).toV3("Test")
	if err != nil || cleared.Instructions == nil || *cleared.Instructions != "Help" {
		t.Fatal(cleared, err)
	}
	patch, err := savePatch(platform.Agent{Messages: history}, cleared)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, patch["messages"], "[]")
}

func TestSaveMappingAndStrictFields(t *testing.T) {
	a := NewAgent(NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token"}), WithInstructions("Help"), WithMessages([]Message{{Role: "user", Content: "Hi"}}), WithVariable("result", VariableDefinition{Type: "bool", Extract: true, Description: "Resolved?"}))
	a.base.LLM = map[string]interface{}{"vendor": "openai", "api_key": SecretRef("prod", "openai"), "params": map[string]interface{}{"model": "gpt-4o"}}
	a.base.TTS = map[string]interface{}{"vendor": "elevenlabs", "params": map[string]interface{}{"key": "tts-key", "voice_id": "v1"}}
	body, err := a.toV3("Support")
	if err != nil {
		t.Fatal(err)
	}
	if body.Instructions == nil || *body.Instructions != "Help" || len(body.Messages) != 1 {
		t.Fatalf("missing agent history: %#v", body)
	}
	if body.Pipeline.LLM["model"] != "gpt-4o" {
		t.Fatalf("model missing: %#v", body.Pipeline.LLM)
	}
	credential := body.Pipeline.LLM["credential"].(map[string]any)
	if credential["fields"].(map[string]string)["api_key"] != "$secrets.prod.openai" {
		t.Fatalf("credential missing: %#v", credential)
	}
	if _, ok := body.Pipeline.LLM["api_key"]; ok {
		t.Fatal("v2 api_key leaked")
	}
	if body.Variables["result"].Description != "Resolved?" {
		t.Fatal("variable missing")
	}
	_, err = a.WithSal(&SalConfig{}).toV3("Support")
	if !errors.Is(err, ErrUnsupportedField) || !strings.Contains(err.Error(), "sal") {
		t.Fatalf("strict mapping: %v", err)
	}
}

func TestVariableImmutableAndV2SecretGuard(t *testing.T) {
	def := VariableDefinition{Type: "str", Options: []any{"one"}}
	a := NewAgent(NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token"}))
	b := a.WithVariable("choice", def)
	def.Options[0] = "other"
	if len(a.base.Variables) != 0 || b.base.Variables["choice"].Options[0] != "one" {
		t.Fatal("variable option mutated original")
	}
	b.base.LLM = map[string]interface{}{"api_key": SecretRef("prod", "openai")}
	_, err := b.ToPropertiesMap(ToPropertiesOptions{})
	if !errors.Is(err, ErrSecretRefNotSupported) {
		t.Fatalf("v2 guard: %v", err)
	}
}

func TestV3AvatarCredentialsLeaveParams(t *testing.T) {
	for _, tc := range []struct {
		vendor string
		key    string
	}{
		{vendor: "sensetime", key: "app_key"},
		{vendor: "spatius", key: "spatius_api_key"},
	} {
		t.Run(tc.vendor, func(t *testing.T) {
			secret := "provider-secret"
			converted, _ := convertModule("avatar", map[string]interface{}{
				"vendor": tc.vendor,
				"params": map[string]interface{}{tc.key: secret},
			})
			params, _ := converted["params"].(map[string]interface{})
			if _, leaked := params[tc.key]; leaked {
				t.Fatalf("provider credential remained in params: %#v", params)
			}
			credential, _ := converted["credential"].(map[string]any)
			if credential["fields"].(map[string]string)[tc.key] != secret {
				t.Fatalf("provider credential was not extracted: %#v", credential)
			}

			a := NewAgent(NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token"}))
			a.base.Avatar = map[string]interface{}{"vendor": tc.vendor, "params": map[string]interface{}{tc.key: secret}}
			body, err := a.toV3("supported avatar")
			if err != nil {
				t.Fatalf("supported v3 avatar vendor should map: %v", err)
			}
			avatar := body.Pipeline.Avatar
			if avatar["vendor"] != tc.vendor || avatar["credential"].(map[string]any)["fields"].(map[string]string)[tc.key] != secret {
				t.Fatalf("avatar credentials were not mapped: %#v", avatar)
			}
			if params, _ := avatar["params"].(map[string]any); params != nil {
				if _, leaked := params[tc.key]; leaked {
					t.Fatalf("provider credential leaked into v3 params: %#v", params)
				}
			}
		})
	}
}

func TestV3CredentialFieldsUseProviderNames(t *testing.T) {
	cases := []struct {
		module, vendor, source, want string
	}{
		{"asr", "microsoft", "api_key", "key"},
		{"asr", "google", "api_key", "adc_credentials_string"},
		{"tts", "elevenlabs", "api_key", "key"},
		{"tts", "google", "api_key", "credentials"},
		{"tts", "sarvam", "api_key", "api_subscription_key"},
	}
	for _, tc := range cases {
		t.Run(tc.module+"/"+tc.vendor, func(t *testing.T) {
			converted, bad := convertModule(tc.module, map[string]interface{}{"vendor": tc.vendor, "api_key": "provider-secret"})
			if len(bad) > 0 {
				t.Fatalf("conversion rejected: %v", bad)
			}
			credential := converted["credential"].(map[string]any)
			fields := credential["fields"].(map[string]string)
			if fields[tc.want] != "provider-secret" {
				t.Fatalf("wrong credential field: %#v", fields)
			}
			if _, exists := fields[tc.source]; tc.source != tc.want && exists {
				t.Fatalf("generic key leaked: %#v", fields)
			}
		})
	}
}

func TestAmazonBedrockV3MappingUsesAmazonCredentialsAndRegionParam(t *testing.T) {
	config := vendors.NewAmazonBedrock(vendors.AmazonBedrockOptions{AccessKey: "access", SecretKey: "secret", Region: "us-east-1", Model: "foundation-model"})
	a := NewAgent(NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token"})).WithLlm(config)
	body, err := a.toV3("Bedrock")
	if err != nil {
		t.Fatal(err)
	}
	llm := body.Pipeline.LLM
	if llm["vendor"] != "amazon" || llm["style"] != "bedrock" {
		t.Fatalf("Bedrock provider mapping: %#v", llm)
	}
	fields := llm["credential"].(map[string]any)["fields"].(map[string]string)
	if fields["access_key"] != "access" || fields["secret_key"] != "secret" {
		t.Fatalf("Bedrock credentials: %#v", fields)
	}
	if llm["params"].(map[string]any)["region"] != "us-east-1" {
		t.Fatalf("Bedrock region missing: %#v", llm["params"])
	}
}

func TestUpdateClearsOnlyOldVendorCredentialFields(t *testing.T) {
	old := platform.Agent{AgentID: "id", AgentName: "Old", Pipeline: []byte(`{"mode":"cascaded","llm":{"vendor":"openai","credential":{"mode":"byok"}}}`)}
	next := platform.AgentCreate{AgentName: "New", Pipeline: &platform.Pipeline{Mode: "cascaded", LLM: map[string]any{"vendor": "amazon", "credential": map[string]any{"mode": "byok", "fields": map[string]string{"access_key": "$secrets.prod.access", "secret_key": "$secrets.prod.secret"}}}}}
	patch, err := savePatch(old, next)
	if err != nil {
		t.Fatal(err)
	}
	fields := patch["pipeline"].(map[string]any)["llm"].(map[string]any)["credential"].(map[string]any)["fields"].(map[string]any)
	if fields["api_key"] != nil || fields["access_key"] != "$secrets.prod.access" || fields["secret_key"] != "$secrets.prod.secret" || len(fields) != 3 {
		t.Fatalf("credential patch has stale or unnecessary fields: %#v", fields)
	}
}

func TestCredentialMergePatchManagedOmitsFields(t *testing.T) {
	for _, module := range []string{"asr", "llm", "tts", "mllm", "avatar"} {
		for _, input := range []map[string]any{
			{"mode": "managed"},
			{"mode": "managed", "fields": nil},
			{"mode": "managed", "fields": map[string]any{"api_key": "$secrets.prod.stale"}},
		} {
			got, ok := credentialMergePatch(input, module, "openai").(map[string]any)
			if !ok {
				t.Fatalf("%s: unexpected type %T", module, got)
			}
			encoded, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			if string(encoded) != `{"mode":"managed"}` {
				t.Fatalf("%s: managed credential = %s, want {\"mode\":\"managed\"}", module, encoded)
			}
		}
	}
}

func TestCredentialMergePatchBYOKClearsStaleVendorFields(t *testing.T) {
	got := credentialMergePatch(map[string]any{"mode": "byok", "fields": map[string]string{"key": "$secrets.prod.azure"}}, "asr", "deepgram").(map[string]any)
	fields := got["fields"].(map[string]any)
	if got["mode"] != "byok" || fields["key"] != "$secrets.prod.azure" || len(fields) != 2 {
		t.Fatalf("byok fields: %#v", got)
	}
	if value, ok := fields["api_key"]; !ok || value != nil {
		t.Fatalf("stale deepgram api_key not cleared: %#v", fields)
	}
}

func TestSavePatchManagedASRLLMTTSWire(t *testing.T) {
	old := platform.Agent{AgentID: "id", AgentName: "Old", Pipeline: []byte(`{"mode":"cascaded","asr":{"vendor":"deepgram","credential":{"mode":"byok"}},"llm":{"vendor":"openai","credential":{"mode":"managed"}},"tts":{"vendor":"minimax","credential":{"mode":"managed"}}}`)}
	managed := map[string]any{"mode": "managed"}
	next := platform.AgentCreate{AgentName: "Old", Pipeline: &platform.Pipeline{Mode: "cascaded",
		ASR: map[string]any{"vendor": "deepgram", "credential": managed},
		LLM: map[string]any{"vendor": "openai", "credential": map[string]any{"mode": "managed"}},
		TTS: map[string]any{"vendor": "minimax", "credential": map[string]any{"mode": "managed"}}}}
	patch, err := savePatch(old, next)
	if err != nil {
		t.Fatal(err)
	}
	pipeline := patch["pipeline"].(map[string]any)
	for _, module := range []string{"asr", "llm", "tts"} {
		encoded, _ := json.Marshal(pipeline[module].(map[string]any)["credential"])
		if string(encoded) != `{"mode":"managed"}` {
			t.Fatalf("%s credential wire = %s", module, encoded)
		}
	}
}

func TestUpdateClearsNestedStaleFieldsAndKeepsMetadataOut(t *testing.T) {
	old := platform.Agent{AgentID: "id", AgentName: "Old", Pipeline: []byte(`{"mode":"cascaded","llm":{"vendor":"openai","params":{"old":1,"keep":2},"credential":{"mode":"byok","resolved_key_id":"server"}}}`)}
	next := platform.AgentCreate{AgentName: "New", Pipeline: &platform.Pipeline{Mode: "cascaded", LLM: map[string]any{"vendor": "openai", "params": map[string]any{"keep": 2}, "credential": map[string]any{"mode": "managed"}}}}
	patch, err := savePatch(old, next)
	if err != nil {
		t.Fatal(err)
	}
	pipeline := patch["pipeline"].(map[string]any)
	llm := pipeline["llm"].(map[string]any)
	params := llm["params"].(map[string]any)
	if value, ok := params["old"]; !ok || value != nil {
		t.Fatalf("stale param not cleared: %#v", params)
	}
	cred := llm["credential"].(map[string]any)
	if _, ok := cred["fields"]; ok || cred["mode"] != "managed" || len(cred) != 1 {
		t.Fatalf("managed credential must serialize as {\"mode\":\"managed\"}: %#v", cred)
	}
	if _, ok := cred["resolved_key_id"]; ok {
		t.Fatal("server metadata leaked")
	}
	if _, ok := patch["agent_id"]; ok {
		t.Fatal("server ID leaked")
	}
}

func TestActualRealtimeVendorTurnDetection(t *testing.T) {
	mode := Agora.MllmTurnDetectionMode("server_vad")
	startHigh := Agora.MllmTurnDetectionServerVadConfigStartOfSpeechSensitivityStartSensitivityHigh
	endLow := Agora.MllmTurnDetectionServerVadConfigEndOfSpeechSensitivityEndSensitivityLow
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token"})
	a := NewAgent(c).
		WithInstructions("vendor instruction").
		WithSilence(SilenceConfig{TimeoutMs: 5000, Action: SilenceActionSpeak, Content: "Still there?"}).
		WithMllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{
			APIKey:     "key",
			Headers:    map[string]string{"X-App": "demo"},
			MaxHistory: Int(16),
			TurnDetection: &Agora.MllmTurnDetection{
				Mode: &mode,
				ServerVadConfig: &Agora.MllmTurnDetectionServerVadConfig{
					StartOfSpeechSensitivity: &startHigh,
					EndOfSpeechSensitivity:   &endLow,
				},
			},
		}))
	created, err := a.toV3("Realtime")
	if err != nil {
		t.Fatalf("realtime VAD: %v", err)
	}
	if _, nested := created.Pipeline.MLLM["turn_detection"]; nested {
		t.Fatalf("turn_detection must not be nested under mllm: %#v", created.Pipeline.MLLM)
	}
	if created.Pipeline.MLLM["max_history"] != 16 || created.Pipeline.MLLM["headers"].(map[string]string)["X-App"] != "demo" {
		t.Fatalf("mllm headers/max_history: %#v", created.Pipeline.MLLM)
	}
	if created.Pipeline.TurnDetection["type"] != "server_vad" ||
		created.Pipeline.TurnDetection["start_of_speech_sensitivity"] != "high" ||
		created.Pipeline.TurnDetection["end_of_speech_sensitivity"] != "low" {
		t.Fatalf("realtime pipeline turn_detection: %#v", created.Pipeline.TurnDetection)
	}
	if created.Pipeline.SilenceConfig["enabled"] != true || created.Pipeline.SilenceConfig["timeout_ms"] != float64(5000) {
		t.Fatalf("realtime pipeline silence_config: %#v", created.Pipeline.SilenceConfig)
	}
	// Typed WithRealtimeTurnDetection with AgoraVad.SpeakingInterruptDurationMs + Gemini HttpOptions
	rt := NewAgent(c).
		WithMllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{
			APIKey:      "key",
			MaxHistory:  Int(10),
			HttpOptions: map[string]interface{}{"api_version": "v1beta"},
		})).
		WithRealtimeTurnDetection(&RealtimeTurnDetection{
			Type:                        "agora_vad",
			SpeakingInterruptDurationMs: Int(240),
		})
	rtCreated, err := rt.toV3("GeminiRT")
	if err != nil {
		t.Fatalf("typed realtime turn detection: %v", err)
	}
	if rtCreated.Pipeline.TurnDetection["type"] != "agora_vad" || rtCreated.Pipeline.TurnDetection["speaking_interrupt_duration_ms"] != float64(240) {
		t.Fatalf("agora_vad speaking_interrupt_duration_ms: %#v", rtCreated.Pipeline.TurnDetection)
	}
	if rtCreated.Pipeline.MLLM["params"].(map[string]any)["http_options"].(map[string]any)["api_version"] != "v1beta" {
		t.Fatalf("gemini http_options: %#v", rtCreated.Pipeline.MLLM)
	}
	b := NewAgent(c).WithTurnDetection(&TurnDetectionConfig{StartOfSpeech: &StartOfSpeechConfig{Type: StartOfSpeechModeSemantic}})
	if _, err = b.toV3("Default turn"); err != nil {
		t.Fatalf("modern default turn mode: %v", err)
	}
}

func TestVariableOptionsRequireJSONSemanticUniqueness(t *testing.T) {
	cases := []struct {
		name    string
		options []any
		invalid bool
	}{
		{"strings", []any{"same", "same"}, true},
		{"booleans", []any{true, true}, true},
		{"integer and float", []any{1, float64(1)}, true},
		{"integer widths", []any{int8(1), uint64(1)}, true},
		{"signed zero", []any{0, math.Copysign(0, -1)}, true},
		{"serialized floats", []any{float32(0.1), float64(0.1)}, true},
		{"different JSON types", []any{"1", 1, true}, false},
		{"distinct large integers", []any{uint64(9007199254740993), float64(9007199254740992)}, false},
		{"scientific notation", []any{1e-7, 2e-7}, false},
		{"nonfinite", []any{math.NaN()}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			def := VariableDefinition{Type: "str", Options: tc.options}
			for _, build := range []func(){
				func() { WithVariable("choice", def) },
				func() {
					NewAgent(NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token"})).WithVariable("choice", def)
				},
			} {
				panicked := false
				func() {
					defer func() { panicked = recover() != nil }()
					build()
				}()
				if panicked != tc.invalid {
					t.Fatalf("constructor panic = %t, want %t", panicked, tc.invalid)
				}
			}
			// A custom option or externally constructed configuration can bypass
			// the fluent validator. Save must apply the same validation.
			calls := 0
			client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				return v3Reply(201, `{"agent_id":"id","agent_name":"Choice","create_ts":1,"update_ts":1}`, "e1"), nil
			})})
			agent := NewAgent(client)
			agent.base.Variables = map[string]VariableDefinition{"choice": def}
			_, err := agent.Save(context.Background(), SaveOptions{Name: "Choice"})
			if tc.invalid {
				if !errors.Is(err, ErrUnsupportedField) || !strings.Contains(err.Error(), "variables.choice") || calls != 0 {
					t.Fatalf("save err=%v calls=%d", err, calls)
				}
			} else if err != nil || calls != 1 {
				t.Fatalf("valid save err=%v calls=%d", err, calls)
			}
		})
	}
}

func TestV3TurnDetection(t *testing.T) {
	zero, enabled := 0, false
	td := &TurnDetectionConfig{
		StartOfSpeech: &StartOfSpeechConfig{Type: "semantic", PrefixPaddingMs: &zero},
		EndOfSpeech:   &EndOfSpeechConfig{Type: "semantic", PauseStateEnabled: &enabled},
		Interruption:  &TurnInterruption{Mode: "off", WhenOff: "ignore"},
	}
	out, bad := convertTurnDetection(td)
	if len(bad) > 0 {
		t.Fatal(bad)
	}
	assertJSONEqual(t, out, `{"start_of_speech":{"type":"semantic","prefix_padding_ms":0},"end_of_speech":{"type":"semantic","pause_state_enabled":false},"interruption":{"mode":"off","when_off":"ignore"}}`)
	for _, threshold := range []float64{0, 1} {
		td.SpeechThreshold = &threshold
		if _, bad := convertTurnDetection(td); len(bad) == 0 {
			t.Fatal("expected exclusive threshold bounds")
		}
	}
	td.SpeechThreshold = nil
	td.StartOfSpeech.Type = "manual"
	if _, bad = convertTurnDetection(td); len(bad) == 0 {
		t.Fatal("manual accepted timing settings")
	}
}

func TestConvertTurnMapMaxWaitAcceptsNoTimeoutSentinel(t *testing.T) {
	build := func(wait float64) (map[string]any, []string) {
		ms := int(wait)
		return convertTurnDetection(&TurnDetectionConfig{EndOfSpeech: &EndOfSpeechConfig{Type: EndOfSpeechModeSemantic, MaxWaitMs: &ms}})
	}
	for _, wait := range []float64{-1, 500} {
		out, bad := build(wait)
		if len(bad) != 0 {
			t.Fatalf("max_wait_ms %v rejected: %v", wait, bad)
		}
		if got := out["end_of_speech"].(map[string]any)["max_wait_ms"]; got != wait {
			t.Fatalf("max_wait_ms = %v, want %v", got, wait)
		}
	}
	if _, bad := build(499); len(bad) != 1 || bad[0] != "turnDetection.end_of_speech.max_wait_ms" {
		t.Fatalf("max_wait_ms 499 should be rejected, got %v", bad)
	}
}

func TestV3SilenceLimits(t *testing.T) {
	base := NewAgent(testAgoraClient())
	for _, cfg := range []SilenceConfig{{TimeoutMs: -1, Action: "think"}, {TimeoutMs: 60001, Action: "speak"}, {Action: "invalid"}} {
		if _, err := base.WithSilence(cfg).toV3("Test"); !errors.Is(err, ErrUnsupportedField) {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if base.base.Silence != nil {
		t.Fatal("mutated original agent")
	}
}

func TestV3SwitchFillerMode(t *testing.T) {
	old := platform.Agent{FillerWords: []byte(`{"enabled":true,"content":{"mode":"static","phrases":["Wait"],"selection_rule":"round_robin"}}`)}
	next, err := NewAgent(testAgoraClient()).WithFillerWords(&FillerWordsConfig{
		Enabled: Agora.Bool(false), Content: &FillerWordsContent{Mode: "generated", Instructions: "Be brief."},
	}).toV3("Test")
	if err != nil {
		t.Fatal(err)
	}
	patch, err := savePatch(old, next)
	if err != nil {
		t.Fatal(err)
	}
	assertJSONEqual(t, patch["filler_words"], `{"enabled":false,"content":{"mode":"generated","instructions":"Be brief.","phrases":null,"selection_rule":null}}`)
}

func TestRealtimeVendorProfiles(t *testing.T) {
	key := SecretRef("prod", "key")
	for _, vendor := range []interface{ ToConfig() map[string]interface{} }{
		vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{APIKey: key}),
		vendors.NewAzureOpenAIRealtime(vendors.AzureOpenAIRealtimeOptions{APIKey: key, URL: "wss://example.com/realtime"}),
		vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: key}),
		vendors.NewVertexAI(vendors.VertexAIOptions{ProjectID: "p", APIKey: key}),
		vendors.NewVertexAI(vendors.VertexAIOptions{ProjectID: "p", ADCredentialsString: key}),
		vendors.NewOpenAIGPTLive(vendors.OpenAIGPTLiveOptions{APIKey: key}),
		vendors.NewXaiGrok(vendors.XaiGrokOptions{APIKey: key}),
	} {
		cfg := vendor.ToConfig()
		stage, bad := convertModule("mllm", cfg)
		if len(bad) > 0 || stage["vendor"] != cfg["vendor"] {
			t.Fatalf("%s: %v", cfg["vendor"], bad)
		}
		fields := stage["credential"].(map[string]any)["fields"].(map[string]string)
		if fields["api_key"] != key && fields["adc_credentials_string"] != key {
			t.Fatal(stage)
		}
		params, _ := stage["params"].(map[string]any)
		if params["model"] != nil || params["api_key"] != nil || params["adc_credentials_string"] != nil {
			t.Fatal(params)
		}
		if (stage["vendor"] == "gemini" || stage["vendor"] == "vertexai") && stage["url"] != nil {
			t.Fatal(stage)
		}
	}
	patch := clearMissing(map[string]any{"llm": map[string]any{}, "tts": map[string]any{}}, map[string]any{"mode": "realtime"}, "pipeline")
	if len(patch) != 1 {
		t.Fatal(patch)
	}
}

func TestSavePatchClearsUnsetHeaders(t *testing.T) {
	stage := func(headers map[string]any) map[string]any {
		s := map[string]any{"vendor": "openai", "credential": map[string]any{"mode": "managed"}}
		if headers != nil {
			s["headers"] = headers
		}
		return s
	}
	old := platform.Agent{AgentID: "id", AgentName: "Agent", Pipeline: []byte(`{"mode":"cascaded","llm":{"vendor":"openai"},"tts":{"vendor":"openai"}}`)}
	patch, err := savePatch(old, platform.AgentCreate{AgentName: "Agent", Pipeline: &platform.Pipeline{Mode: "cascaded", LLM: stage(nil), TTS: stage(map[string]any{"X-Team": "voice"})}})
	if err != nil {
		t.Fatal(err)
	}
	pipeline := patch["pipeline"].(map[string]any)
	if headers, sent := pipeline["llm"].(map[string]any)["headers"]; !sent || headers != nil {
		t.Fatalf("llm = %v", pipeline["llm"])
	}
	if headers, _ := pipeline["tts"].(map[string]any)["headers"].(map[string]any); headers["X-Team"] != "voice" {
		t.Fatalf("tts = %v", pipeline["tts"])
	}
	// Switching modes doesn't touch the stages being left.
	patch, err = savePatch(old, platform.AgentCreate{AgentName: "Agent", Pipeline: &platform.Pipeline{Mode: "realtime", MLLM: stage(nil)}})
	if err != nil {
		t.Fatal(err)
	}
	pipeline = patch["pipeline"].(map[string]any)
	if _, sent := pipeline["mllm"].(map[string]any)["headers"]; !sent || pipeline["llm"] != nil || pipeline["tts"] != nil {
		t.Fatalf("pipeline = %v", pipeline)
	}
}
