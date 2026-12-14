package agentkit

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
	"github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v2/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Wire-shape expectations are copied from the TypeScript suite so the three
// SDKs stay byte-identical on the wire.

const previewAPIKey = "test-google-api-key"

func TestUnifiedGeminiLiveModelNames(t *testing.T) {
	t.Run("rejects blank API key", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("expected blank API key to panic")
			}
		}()
		vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "  "})
	})
	defaultConfig := vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: previewAPIKey, Model: "  "}).ToConfig()
	if got := defaultConfig["params"].(map[string]interface{})["model"]; got != vendors.GeminiLiveDefaultModel {
		t.Fatalf("blank model = %v, want default %q", got, vendors.GeminiLiveDefaultModel)
	}
	tests := []struct {
		model    string
		thinking string
	}{
		{vendors.GeminiLiveModel38Live, vendors.GeminiThinkingLevelMedium},
		{vendors.GeminiLiveModel38LiveExtendedThinking, vendors.GeminiThinkingLevelMedium},
	}
	for _, tt := range tests {
		t.Run(tt.model, func(t *testing.T) {
			config := vendors.NewGeminiLive(vendors.GeminiLiveOptions{
				APIKey: previewAPIKey, Model: tt.model,
				ThinkingLevel:    tt.thinking,
				AdditionalParams: map[string]interface{}{"thinking_level": vendors.GeminiThinkingLevelHigh, "api_key": "ignored-key"},
			}).ToConfig()
			params := config["params"].(map[string]interface{})
			if config["api_key"] != previewAPIKey {
				t.Fatalf("mllm.api_key = %v, want %q", config["api_key"], previewAPIKey)
			}
			if _, exists := params["api_key"]; exists {
				t.Fatal("Gemini MLLM must not send params.api_key")
			}
			if params["model"] != tt.model {
				t.Fatalf("model = %v, want %q", params["model"], tt.model)
			}
			reasoning := tt.model == vendors.GeminiLiveModel38LiveExtendedThinking
			if reasoning && params["thinking_level"] != tt.thinking {
				t.Fatalf("thinking_level = %v, want %q", params["thinking_level"], tt.thinking)
			}
			if !reasoning {
				if _, exists := params["thinking_level"]; exists {
					t.Fatal("non-thinking Gemini model must omit thinking_level")
				}
			}
			features := requiredPreviewFeatures(map[string]interface{}{"mllm": config}, nil)
			if len(features) != 0 {
				t.Fatalf("features = %v, want production routing", features)
			}
			manual := map[string]interface{}{"mllm": map[string]interface{}{
				"vendor": "gemini", "api_key": previewAPIKey, "url": vendors.GeminiLivePreviewURL,
				"params": map[string]interface{}{"model": tt.model},
			}}
			features = requiredPreviewFeatures(manual, nil)
			if len(features) != 0 {
				t.Fatalf("manual features = %v, want production routing", features)
			}
		})
	}
}

func TestGeminiUnknownModelUsesProductionRouting(t *testing.T) {
	config := vendors.NewGeminiLive(vendors.GeminiLiveOptions{
		APIKey: previewAPIKey, Model: "future-live-model", URL: vendors.GeminiLivePreviewURL,
	}).ToConfig()
	config["greeting_message"] = "Hello"
	properties := map[string]interface{}{"mllm": config}
	ApplyPreviewShape(properties)
	if got := RequiredPreviewFeatures(properties); len(got) != 0 {
		t.Fatalf("legacy Gemini production features = %v", got)
	}
	if config["greeting_message"] != "Hello" {
		t.Fatalf("unknown production model greeting_message = %v", config["greeting_message"])
	}
	if _, exists := config["greeting"]; exists {
		t.Fatal("preview greeting field was added to production request")
	}
}

// recordingClient captures every outgoing request and answers with a generic
// success body.
type recordingClient struct {
	mu       sync.Mutex
	requests []*http.Request
	bodies   [][]byte
}

func (r *recordingClient) Do(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var body []byte
	if req.Body != nil {
		body, _ = io.ReadAll(req.Body)
	}
	r.requests = append(r.requests, req.Clone(req.Context()))
	r.bodies = append(r.bodies, body)
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"agent_id":"agent-1","data":{"list":[]}}`)),
		Header:     make(http.Header),
	}, nil
}

func newTestPreviewClient(rec *recordingClient) *AgoraClient {
	return NewAgoraClient(AgoraClientOptions{
		Area:           option.AreaUS,
		AppID:          "81190c52971d4004b7244bdcd93e2f34",
		AppCertificate: "0123456789abcdef0123456789abcdef",
		HTTPClient:     rec,
	})
}

// --- Vendor wire shapes -----------------------------------------------------

func TestGeminiSTTSerialisesDocumentedASRShape(t *testing.T) {
	config := vendors.NewGeminiSTT(vendors.GeminiSTTOptions{
		APIKey:        previewAPIKey,
		LanguageCodes: []string{"en-US"},
	}).ToConfig()

	assertJSONEqual(t, config, `{
		"vendor": "gemini",
		"params": {
			"api_key": "test-google-api-key",
			"model": "gemini-3.5-transcribe-live",
			"sample_rate": 16000,
			"language_hints": ["en-US"]
		}
	}`)
}

func TestEmitsNoTopLevelLanguageOfItsOwn(t *testing.T) {
	// Every STT vendor leaves asr.language to the Agent, which derives it from
	// the turn detection language. A vendor-level copy would be a no-op the
	// builder overwrites, so this one does not offer the option at all.
	config := vendors.NewGeminiSTT(vendors.GeminiSTTOptions{
		APIKey: previewAPIKey,
	}).ToConfig()

	if _, found := config["language"]; found {
		t.Error("asr.language is the Agent's to set, not the vendor's")
	}
	params := config["params"].(map[string]interface{})
	if _, found := params["language"]; found {
		t.Error("params.language should not be sent; language_codes replaced it")
	}
	// Nor does it invent language_codes — absent means auto-detect.
	if _, found := params["language_codes"]; found {
		t.Error("language_codes should be omitted unless the caller sets it")
	}
}

func TestLegacyLanguageCodesMapToGALanguageHints(t *testing.T) {
	single := vendors.NewGeminiSTT(vendors.GeminiSTTOptions{
		APIKey:        previewAPIKey,
		LanguageCodes: []string{"es-ES"},
	}).ToConfig()
	assertJSONEqual(t, single["params"].(map[string]interface{})["language_hints"], `["es-ES"]`)

	multiple := vendors.NewGeminiSTT(vendors.GeminiSTTOptions{
		APIKey:        previewAPIKey,
		LanguageCodes: []string{"en-US", "es-ES"},
	}).ToConfig()
	assertJSONEqual(t, multiple["params"].(map[string]interface{})["language_hints"], `["en-US","es-ES"]`)
}

func TestExplicitEmptyLanguageCodesStillReachesTheWire(t *testing.T) {
	// `[]` is the caller spelling auto-detect outright. Nil versus empty is the
	// distinction: nil omits the field, empty-non-nil sends [].
	config := vendors.NewGeminiSTT(vendors.GeminiSTTOptions{
		APIKey:        previewAPIKey,
		LanguageCodes: []string{},
	}).ToConfig()

	assertJSONEqual(t, config["params"].(map[string]interface{})["language_hints"], `[]`)
}

func TestCustomVocabularyIsSentOnlyWhenSupplied(t *testing.T) {
	withVocab := vendors.NewGeminiSTT(vendors.GeminiSTTOptions{
		APIKey:           previewAPIKey,
		CustomVocabulary: []string{"Agora", "Kubernetes"},
	}).ToConfig()
	assertJSONEqual(t, withVocab["params"].(map[string]interface{})["custom_vocabulary"], `["Agora","Kubernetes"]`)
	if _, found := withVocab["params"].(map[string]interface{})["word_timestamp"]; found {
		t.Error("word_timestamp should be omitted unless explicitly supplied")
	}

	withoutVocab := vendors.NewGeminiSTT(vendors.GeminiSTTOptions{
		APIKey: previewAPIKey,
	}).ToConfig()
	if _, found := withoutVocab["params"].(map[string]interface{})["custom_vocabulary"]; found {
		t.Error("custom_vocabulary should be omitted when not supplied")
	}
}

func TestWordTimestampIsSentOnlyWhenExplicitlySupplied(t *testing.T) {
	withoutTimestamp := vendors.NewGeminiSTT(vendors.GeminiSTTOptions{APIKey: previewAPIKey}).ToConfig()
	if _, found := withoutTimestamp["params"].(map[string]interface{})["word_timestamp"]; found {
		t.Error("word_timestamp should be omitted unless explicitly supplied")
	}

	explicitTrue := true
	withTimestamp := vendors.NewGeminiSTT(vendors.GeminiSTTOptions{
		APIKey:        previewAPIKey,
		WordTimestamp: &explicitTrue,
	}).ToConfig()
	if got := withTimestamp["params"].(map[string]interface{})["word_timestamp"]; got != true {
		t.Fatalf("word_timestamp = %v, want true", got)
	}
}

func TestCustomVocabularyRejectsEnabledWordTimestamps(t *testing.T) {
	explicitTrue := true
	tests := map[string]vendors.GeminiSTTOptions{
		"typed options": {
			APIKey:           previewAPIKey,
			CustomVocabulary: []string{"Agora"},
			WordTimestamp:    &explicitTrue,
		},
	}

	for name, options := range tests {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if got := recover(); got != "CustomVocabulary cannot be used with WordTimestamp=true" {
					t.Fatalf("panic = %v, want incompatible-parameter error", got)
				}
			}()
			vendors.NewGeminiSTT(options).ToConfig()
		})
	}
}

func TestCustomVocabularyAllowsExplicitlyDisabledWordTimestamps(t *testing.T) {
	explicitFalse := false
	config := vendors.NewGeminiSTT(vendors.GeminiSTTOptions{
		APIKey:           previewAPIKey,
		CustomVocabulary: []string{"Agora"},
		WordTimestamp:    &explicitFalse,
	}).ToConfig()
	params := config["params"].(map[string]interface{})

	assertJSONEqual(t, params["custom_vocabulary"], `["Agora"]`)
	if got := params["word_timestamp"]; got != false {
		t.Fatalf("word_timestamp = %v, want false", got)
	}
}

// --- Routing ----------------------------------------------------------------

func newGeminiASRSession(rec *recordingClient, model string) *AgentSession {
	client := newTestPreviewClient(rec)
	agent := NewAgent(client).
		WithStt(vendors.NewGeminiSTT(vendors.GeminiSTTOptions{APIKey: previewAPIKey, Model: model})).
		WithLlm(vendors.NewGemini(vendors.GeminiOptions{
			APIKey: previewAPIKey,
			Model:  "gemini-2.0-flash",
		})).
		WithTts(vendors.NewGoogleTTS(vendors.GoogleTTSOptions{
			Key:          previewAPIKey,
			VoiceName:    "en-US-Chirp3-HD-Charon",
			LanguageCode: "en-US",
		}))
	return agent.CreateSession(CreateSessionOptions{
		Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"},
	})
}

func TestGeminiASRSessionLifecycleUsesProductionRouting(t *testing.T) {
	rec := &recordingClient{}
	session := newGeminiASRSession(rec, "")
	ctx := context.Background()
	if _, err := session.Start(ctx); err != nil {
		t.Fatal(err)
	}
	var startBody map[string]interface{}
	if err := json.Unmarshal(rec.bodies[0], &startBody); err != nil {
		t.Fatalf("decode start body: %v", err)
	}
	if got := startBody["appid"]; got != "81190c52971d4004b7244bdcd93e2f34" {
		t.Errorf("start body appid = %v, want SDK app ID", got)
	}
	_ = session.Say(ctx, "hello", nil, nil)
	_ = session.Interrupt(ctx)
	_, _ = session.Think(ctx, "think", nil, nil, nil, nil, nil)
	_ = session.Update(ctx, &Agora.UpdateAgentsRequestProperties{})
	_, _ = session.GetHistory(ctx)
	_, _ = session.GetInfo(ctx)
	_, _ = session.GetTurns(ctx)
	_ = session.Stop(ctx)

	if len(rec.requests) != 9 {
		t.Fatalf("captured %d requests, want 9 lifecycle requests", len(rec.requests))
	}
	for i, req := range rec.requests {
		if got := req.Header.Get(PreviewFeatureHeader); got != "" {
			t.Errorf("request %d: %s = %q, want no preview gate", i, PreviewFeatureHeader, got)
		}
		if strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL) {
			t.Errorf("request %d unexpectedly used preview host: %s", i, req.URL)
		}
	}
}

var geminiASRPreviewTestModels = []string{"gemini-transcribe-live-1", "gemini-transcribe-1"}

func TestGeminiSTTPreviewModelConstantsRouteToPreview(t *testing.T) {
	assert.Equal(t, "gemini-transcribe-live-1", vendors.GeminiSTTModelTranscribeLive1)
	assert.Equal(t, "gemini-transcribe-1", vendors.GeminiSTTModelTranscribe1)
	for _, model := range []string{vendors.GeminiSTTModelTranscribeLive1, vendors.GeminiSTTModelTranscribe1} {
		rec := &recordingClient{}
		_, err := newGeminiASRSession(rec, model).Start(context.Background())
		require.NoError(t, err)
		require.NotEmpty(t, rec.requests)
		assert.Equal(t, "gemini", rec.requests[0].Header.Get(PreviewFeatureHeader), model)
	}
}

func TestGeminiASRPreviewModelsUsePreviewForSessionLifecycle(t *testing.T) {
	for _, model := range geminiASRPreviewTestModels {
		t.Run(model, func(t *testing.T) {
			is := assert.New(t)
			must := require.New(t)
			rec := &recordingClient{}
			session := newGeminiASRSession(rec, model)
			ctx := context.Background()

			_, err := session.Start(ctx)
			must.NoError(err)
			must.NoError(session.Stop(ctx))
			must.Len(rec.requests, 2)
			for _, request := range rec.requests {
				is.True(strings.HasPrefix(request.URL.String(), PreviewAPIBaseURL+"/"), "URL: %s", request.URL)
				is.Equal("gemini", request.Header.Get(PreviewFeatureHeader))
			}

			var startBody struct {
				Properties struct {
					ASR struct {
						Params map[string]any `json:"params"`
					} `json:"asr"`
				} `json:"properties"`
			}
			must.NoError(json.Unmarshal(rec.bodies[0], &startBody))
			is.Equal(model, startBody.Properties.ASR.Params["model"])
		})
	}
}

func TestGeminiASRSessionPreservesPerCallHeaders(t *testing.T) {
	rec := &recordingClient{}
	session := newGeminiASRSession(rec, "")
	if _, err := session.Start(context.Background()); err != nil {
		t.Fatal(err)
	}

	custom := make(http.Header)
	custom.Set("x-custom", "kept")
	reqOpts := append([]option.RequestOption(nil), session.routingOpts...)
	reqOpts = append(reqOpts, option.WithHTTPHeader(custom))
	_ = session.client.Stop(context.Background(), &Agora.StopAgentsRequest{
		Appid:   "81190c52971d4004b7244bdcd93e2f34",
		AgentID: "agent-1",
	}, reqOpts...)

	req := rec.requests[len(rec.requests)-1]
	if got := req.Header.Get(PreviewFeatureHeader); got != "" {
		t.Errorf("%s = %q, want no preview gate", PreviewFeatureHeader, got)
	}
	if got := req.Header.Get("x-custom"); got != "kept" {
		t.Errorf("x-custom = %q, want %q", got, "kept")
	}
}

func TestStopAgentRemainsProductionOnly(t *testing.T) {
	rec := &recordingClient{}
	client := newTestPreviewClient(rec)

	_ = client.StopAgent(context.Background(), "agent-1")

	if got := rec.requests[0].Header.Get(PreviewFeatureHeader); got != "" {
		t.Errorf("%s = %q, want no preview gate", PreviewFeatureHeader, got)
	}
	if strings.HasPrefix(rec.requests[0].URL.String(), PreviewAPIBaseURL) {
		t.Errorf("StopAgent unexpectedly used preview host: %s", rec.requests[0].URL)
	}
}

func TestGASessionRemainsOnProductionRouting(t *testing.T) {
	rec := &recordingClient{}
	client := newTestPreviewClient(rec)
	agent := NewAgent(client).WithMllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{
		APIKey: "ga-key", Model: "gemini-live-2.5-flash-preview-native-audio-09-2025",
	}))
	session := agent.CreateSession(CreateSessionOptions{
		Channel: "ga", AgentUID: "1", RemoteUIDs: []string{"100"},
	})
	if _, err := session.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := rec.requests[0].Header.Get(PreviewFeatureHeader); got != "" {
		t.Errorf("%s = %q, want no preview gate", PreviewFeatureHeader, got)
	}
	if strings.HasPrefix(rec.requests[0].URL.String(), PreviewAPIBaseURL) {
		t.Errorf("GA session unexpectedly used preview host: %s", rec.requests[0].URL)
	}
}

// --- Preview feature detection ---------------------------------------------

func TestRequiredPreviewFeaturesUsesSuppliedASRVendors(t *testing.T) {
	properties := map[string]any{"asr": map[string]any{"vendor": "test-asr"}}
	previewVendors := map[string]string{"test-asr": "test-feature"}

	assert.Equal(t, []string{"test-feature"}, requiredPreviewFeatures(properties, previewVendors))
	assert.Empty(t, RequiredPreviewFeatures(properties))
}

func TestRequiredPreviewFeaturesUsesSuppliedGeminiASRFeature(t *testing.T) {
	properties := map[string]any{
		"asr": map[string]any{
			"vendor": "gemini",
			"params": map[string]any{"model": "gemini-transcribe-live-1"},
		},
	}
	assert.Empty(t, requiredPreviewFeatures(properties, nil))
	assert.Equal(t, []string{"test-feature"}, requiredPreviewFeatures(properties, map[string]string{
		"gemini": "test-feature",
	}))
}

func TestRequiredPreviewFeaturesLeavesGeminiASROnGA(t *testing.T) {
	asr := map[string]interface{}{"asr": map[string]interface{}{"vendor": "gemini"}}
	if got := RequiredPreviewFeatures(asr); len(got) != 0 {
		t.Errorf("RequiredPreviewFeatures(gemini asr) = %v, want none", got)
	}
}

func TestRequiredPreviewFeaturesMatchesGeminiASRVendorAndModel(t *testing.T) {
	type testCase struct {
		vendor   string
		model    string
		features []string
	}
	tests := []testCase{
		{vendor: "gemini", model: "gemini-3.5-transcribe-live"},
		{vendor: "gemini", model: "gemini-3.7-transcribe-live"},
		{vendor: "gemini", model: "unknown-transcribe-model"},
	}
	for _, model := range geminiASRPreviewTestModels {
		tests = append(tests,
			testCase{vendor: "gemini", model: model, features: []string{"gemini"}},
			testCase{vendor: "gemini", model: "models/" + model},
			testCase{vendor: "microsoft", model: model},
		)
	}
	for _, tt := range tests {
		t.Run(tt.vendor+"/"+tt.model, func(t *testing.T) {
			properties := map[string]any{
				"asr": map[string]any{
					"vendor": tt.vendor,
					"params": map[string]any{"model": tt.model},
				},
			}
			assert.Equal(t, tt.features, RequiredPreviewFeatures(properties))
		})
	}
}

func TestRequiredPreviewFeaturesDeduplicatesGeminiPreviewFeature(t *testing.T) {
	properties := map[string]any{
		"asr": map[string]any{
			"vendor": "gemini",
			"params": map[string]any{"model": "gemini-transcribe-live-1"},
		},
		"mllm": map[string]any{
			"vendor": "gemini",
			"params": map[string]any{"model": vendors.GeminiLiveModel4Live},
		},
	}
	assert.Equal(t, []string{"gemini"}, RequiredPreviewFeatures(properties))
}

func TestRequiredPreviewFeaturesLeavesAGAPipelineAlone(t *testing.T) {
	ga := map[string]interface{}{"asr": map[string]interface{}{"vendor": "microsoft"}}

	if got := RequiredPreviewFeatures(ga); len(got) != 0 {
		t.Errorf("RequiredPreviewFeatures(GA asr) = %v, want none", got)
	}
}

func TestRequiredPreviewFeaturesLeavesGPTLiveOnGA(t *testing.T) {
	properties := map[string]interface{}{
		"mllm": map[string]interface{}{"vendor": "openai_gpt_live"},
	}

	if got := RequiredPreviewFeatures(properties); len(got) != 0 {
		t.Errorf("RequiredPreviewFeatures(openai_gpt_live) = %v, want none", got)
	}
}

func TestDebugHTTPClientLogsFinalRedactedRequest(t *testing.T) {
	// The debug client must be below the preview gate: users need to see the
	// actual endpoint and feature header, not the partial request assembled by
	// AgentSession before routing options run.
	recorder := &recordingClient{}
	client := &previewGateClient{
		features: PreviewFeatureLiveModels,
		inner:    &debugHTTPClient{inner: recorder},
	}
	body := `{"appid":"secret-app-id","properties":{"mllm":{"api_key":"secret-api-key"}}}`
	req, err := http.NewRequest(http.MethodPost, PreviewAPIBaseURL+"/v1/projects/apps/app-1/agents?key=url-secret", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer secret-token")
	req.Header.Set("X-Goog-Api-Key", "google-secret")
	req.Header.Set("X-Request-ID", "trace-123")

	var output bytes.Buffer
	previousOutput := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(previousOutput) })

	response, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()

	got := output.String()
	for _, secret := range []string{"secret-app-id", "secret-api-key", "secret-token", "google-secret", "url-secret", "app-1"} {
		if strings.Contains(got, secret) {
			t.Errorf("debug request log leaked %q: %s", secret, got)
		}
	}
	for _, want := range []string{
		`"method":"POST"`,
		PreviewAPIBaseURL + "/v1/projects/apps/%5BREDACTED%5D/agents",
		`"agora-feature":["live-models"]`,
		`"x-request-id":["trace-123"]`,
		`"api_key":"[REDACTED]"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("debug request log missing %q: %s", want, got)
		}
	}
	if len(recorder.bodies) != 1 || string(recorder.bodies[0]) != body {
		t.Errorf("debug logging changed body delivered to transport: %q", recorder.bodies)
	}
}

// --- Preview wire-shape translation -----------------------------------------

func TestGPTLiveJSONHeadersAreRedacted(t *testing.T) {
	config := map[string]interface{}{"params": map[string]interface{}{"headers": `{"Authorization":"private-value"}`}}
	redacted := RedactSecrets(config).(map[string]interface{})
	if redacted["params"].(map[string]interface{})["headers"] != Redacted {
		t.Fatal("JSON headers leaked")
	}
	if config["params"].(map[string]interface{})["headers"] != `{"Authorization":"private-value"}` {
		t.Fatal("mutated headers")
	}
}

func TestDebugLoggerLeavesNonReplayableBodyUntouched(t *testing.T) {
	body := io.NopCloser(strings.NewReader(`{"test":true}`))
	req, err := http.NewRequest(http.MethodPost, "https://example.test", body)
	if err != nil {
		t.Fatal(err)
	}
	if req.GetBody != nil {
		t.Fatal("test requires a non-replayable body")
	}
	_, err = readRequestBody(req)
	if err == nil {
		t.Fatal("expected unavailable-body error")
	}
	got, err := io.ReadAll(req.Body)
	if err != nil || string(got) != `{"test":true}` {
		t.Fatalf("debug read consumed body: %s, %v", got, err)
	}
}

func TestGPTLiveV3SessionLifecycleUsesProductionRouting(t *testing.T) {
	rec := &recordingClient{}
	zero := 0
	tool := &Agora.LlmTool{
		Function: &Agora.LlmToolFunction{Name: "lookup"},
		Server: &Agora.LlmToolServer{
			Method: Agora.LlmToolServerMethodPost,
			URL:    "https://tools.example.com/lookup",
		},
	}
	mcpServer := &Agora.McpServer{
		Name:     "catalog",
		Endpoint: "https://mcp.example.com",
	}
	session := NewAgent(
		newTestPreviewClient(rec),
		WithTools(true),
	).WithMllm(vendors.NewOpenAIGPTLive(vendors.OpenAIGPTLiveOptions{
		APIKey:           "test",
		Prompt:           "Be brief",
		OutputIdleEndMs:  &zero,
		Tools:            []*Agora.LlmTool{tool},
		McpServerConfigs: []*Agora.McpServer{mcpServer},
	})).CreateSession(CreateSessionOptions{
		Channel:    "production",
		AgentUID:   "1",
		RemoteUIDs: []string{"100"},
	})
	ctx := context.Background()
	if _, err := session.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if err := session.Say(ctx, "hello", nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := session.Interrupt(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := session.GetHistory(ctx); err != nil {
		t.Fatal(err)
	}
	if err := session.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if len(rec.requests) != 5 {
		t.Fatalf("got %d requests", len(rec.requests))
	}
	for i, req := range rec.requests {
		if got := req.Header.Get(PreviewFeatureHeader); got != "" {
			t.Errorf("request %d: %s = %q, want no preview gate", i, PreviewFeatureHeader, got)
		}
		if strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL) {
			t.Errorf("request %d unexpectedly used preview host: %s", i, req.URL)
		}
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.bodies[0], &body); err != nil {
		t.Fatal(err)
	}
	mllm := body["properties"].(map[string]interface{})["mllm"].(map[string]interface{})
	advancedFeatures := body["properties"].(map[string]interface{})["advanced_features"].(map[string]interface{})
	if _, exists := mllm["enable"]; exists || mllm["url"] != "wss://api.openai.com/v1/live/sessions" {
		t.Fatalf("mllm = %#v", mllm)
	}
	if advancedFeatures["enable_tools"] != true || advancedFeatures["enable_mllm"] != true {
		t.Fatalf("advanced_features = %#v, want enable_tools and enable_mllm true", advancedFeatures)
	}
	assertJSONEqual(t, mllm["params"], `{"model":"gpt-live-1","prompt":"Be brief","output_idle_end_ms":0}`)
	assertJSONEqual(
		t,
		mllm["tools"],
		`[{"type":"function","function":{"name":"lookup","parameters":null},"server":{"method":"POST","url":"https://tools.example.com/lookup"}}]`,
	)
	assertJSONEqual(t, mllm["mcp_servers"], `[{"name":"catalog","endpoint":"https://mcp.example.com"}]`)
}

func TestGeminiLiveStartRequestUsesProduction(t *testing.T) {
	rec := &recordingClient{}
	session := NewAgent(newTestPreviewClient(rec)).WithMllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{
		APIKey: previewAPIKey, Model: vendors.GeminiLiveModel38LiveExtendedThinking,
		GreetingMessage:  "Hello",
		AdditionalParams: map[string]interface{}{"api_key": "ignored-key"},
	})).CreateSession(CreateSessionOptions{Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}})
	if _, err := session.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(rec.requests) != 1 {
		t.Fatalf("requests = %d, want one", len(rec.requests))
	}
	if got := rec.requests[0].Header.Get(PreviewFeatureHeader); got != "" {
		t.Fatalf("Gemini 3.8 preview feature = %q", got)
	}
	if strings.HasPrefix(rec.requests[0].URL.String(), PreviewAPIBaseURL) {
		t.Fatalf("Gemini 3.8 used preview host: %s", rec.requests[0].URL)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.bodies[0], &body); err != nil {
		t.Fatal(err)
	}
	mllm := body["properties"].(map[string]interface{})["mllm"].(map[string]interface{})
	if mllm["api_key"] != previewAPIKey {
		t.Fatalf("top-level mllm.api_key = %v", mllm["api_key"])
	}
	if _, exists := mllm["params"].(map[string]interface{})["api_key"]; exists {
		t.Fatal("Gemini start request contains params.api_key")
	}
	if mllm["greeting_message"] != "Hello" || mllm["greeting"] != nil {
		t.Fatalf("Gemini production greeting = %v", mllm)
	}
}

func TestLegacyGeminiModelUsesProductionRouting(t *testing.T) {
	rec := &recordingClient{}
	session := NewAgent(newTestPreviewClient(rec)).WithMllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{
		APIKey: previewAPIKey, Model: "future-live-model", URL: vendors.GeminiLivePreviewURL,
		GreetingMessage: "Hello",
	})).CreateSession(CreateSessionOptions{Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}})
	if _, err := session.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(rec.requests) != 1 {
		t.Fatalf("requests = %d, want one", len(rec.requests))
	}
	if got := rec.requests[0].Header.Get(PreviewFeatureHeader); got != "" {
		t.Fatalf("legacy Gemini production feature = %q", got)
	}
	if strings.HasPrefix(rec.requests[0].URL.String(), PreviewAPIBaseURL) {
		t.Fatalf("legacy Gemini unexpectedly used preview host: %s", rec.requests[0].URL)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.bodies[0], &body); err != nil {
		t.Fatal(err)
	}
	mllm := body["properties"].(map[string]interface{})["mllm"].(map[string]interface{})
	if mllm["greeting_message"] != "Hello" || mllm["greeting"] != nil {
		t.Fatalf("legacy Gemini production greeting = %v", mllm)
	}
}
