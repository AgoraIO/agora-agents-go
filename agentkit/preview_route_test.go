package agentkit

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
	agentcore "github.com/AgoraIO/agora-agents-go/v2/agentkit/core"
	"github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v2/option"
	"github.com/stretchr/testify/require"
)

func TestPreviewRequestOptionsRouteStatelessStopToPreviewHost(t *testing.T) {
	rec := &recordingClient{}
	client := newTestPreviewClient(rec)
	opts := append(
		[]option.RequestOption{option.WithHTTPHeader(http.Header{"X-Caller": {"1"}, PreviewFeatureHeader: {""}})},
		client.PreviewRequestOptions(PreviewFeatureGemini)...,
	)
	err := client.Agents.Stop(context.Background(), &Agora.StopAgentsRequest{Appid: client.AppID(), AgentID: "agent-1"}, opts...)
	if err != nil {
		t.Fatal(err)
	}

	// The client's custom HTTPClient still carries the request.
	if len(rec.requests) != 1 {
		t.Fatalf("custom HTTPClient captured %d requests, want 1", len(rec.requests))
	}
	req := rec.requests[0]
	if want := PreviewAPIBaseURL + "/v2/projects/" + client.AppID() + "/agents/agent-1/leave"; req.URL.String() != want {
		t.Fatalf("stop used %s, want %s", req.URL, want)
	}
	if req.Method != http.MethodPost || !strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/") {
		t.Fatalf("stop = %s %s, want POST on preview host", req.Method, req.URL)
	}
	// A per-call header map cannot drop or blank the gate.
	if got := req.Header.Get(PreviewFeatureHeader); got != PreviewFeatureGemini {
		t.Fatalf("%s = %q, want %q", PreviewFeatureHeader, got, PreviewFeatureGemini)
	}
	if req.Header.Get("X-Caller") != "1" {
		t.Fatal("per-call header was dropped")
	}
}

func TestPreviewRequestOptionsWithoutFeaturesStayOnProduction(t *testing.T) {
	if opts := newTestPreviewClient(&recordingClient{}).PreviewRequestOptions(); opts != nil {
		t.Fatalf("PreviewRequestOptions() = %v, want nil", opts)
	}
}

// geminiPreviewModels lists every Gemini Live preview model.
var geminiPreviewModels = []string{
	vendors.GeminiLiveModel4Live,
	vendors.GeminiLiveModel4LiveTranslate,
	vendors.GeminiLiveModelLive1,
}

// startGeminiLive starts a session with a fixed name and returns the captured
// start request and its decoded body.
func startGeminiLive(t *testing.T, agent func(*Agent) *Agent, opts vendors.GeminiLiveOptions) (*recordingClient, map[string]interface{}) {
	t.Helper()
	rec := &recordingClient{}
	opts.APIKey = previewAPIKey
	a := NewAgent(newTestPreviewClient(rec)).WithMllm(vendors.NewGeminiLive(opts))
	if agent != nil {
		a = agent(a)
	}
	session := a.CreateSession(CreateSessionOptions{Name: "preview-test", Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}})
	if _, err := session.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(rec.requests) != 1 {
		t.Fatalf("captured %d requests, want 1", len(rec.requests))
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.bodies[0], &body); err != nil {
		t.Fatal(err)
	}
	// The token is time-dependent; it is checked for presence and then dropped.
	properties := body["properties"].(map[string]interface{})
	if token, _ := properties["token"].(string); token == "" {
		t.Fatal("start body has no token")
	}
	delete(properties, "token")
	return rec, body
}

func setGeminiModel(body map[string]interface{}, model string) {
	properties := body["properties"].(map[string]interface{})
	properties["mllm"].(map[string]interface{})["params"].(map[string]interface{})["model"] = model
}

// TestGeminiPreviewModelsUsePreviewHostWithGABody proves each preview model goes to the
// preview host with agora-feature: gemini, and that its body is the GA
// gemini-3.8-live body with only params.model changed.
func TestGeminiPreviewModelsUsePreviewHostWithGABody(t *testing.T) {
	scenarios := map[string]func(*Agent) *Agent{
		"minimal": nil,
		"configured": func(a *Agent) *Agent {
			enableRTM := true
			return a.WithGreeting("Hello").WithAdvancedFeatures(&AdvancedFeatures{EnableRtm: &enableRTM})
		},
	}
	for scenario, agent := range scenarios {
		gaRec, gaBody := startGeminiLive(t, agent, vendors.GeminiLiveOptions{Model: vendors.GeminiLiveModel38Live, Instructions: "Be brief."})
		if got := gaRec.requests[0].Header.Get(PreviewFeatureHeader); got != "" {
			t.Fatalf("GA request sent %s = %q", PreviewFeatureHeader, got)
		}
		if strings.HasPrefix(gaRec.requests[0].URL.String(), PreviewAPIBaseURL) {
			t.Fatalf("GA request used preview host: %s", gaRec.requests[0].URL)
		}
		for _, model := range geminiPreviewModels {
			t.Run(scenario+"/"+model, func(t *testing.T) {
				rec, body := startGeminiLive(t, agent, vendors.GeminiLiveOptions{Model: model, Instructions: "Be brief."})
				req := rec.requests[0]
				if got := req.Header.Get(PreviewFeatureHeader); got != PreviewFeatureGemini {
					t.Fatalf("%s = %q, want %q", PreviewFeatureHeader, got, PreviewFeatureGemini)
				}
				if want := PreviewAPIBaseURL + "/v2/projects/" + newTestPreviewClient(rec).AppID() + "/join"; req.URL.String() != want {
					t.Fatalf("start used %s, want %s", req.URL, want)
				}
				if got := body["properties"].(map[string]interface{})["mllm"].(map[string]interface{})["params"].(map[string]interface{})["model"]; got != model {
					t.Fatalf("params.model = %v, want %q", got, model)
				}
				setGeminiModel(body, vendors.GeminiLiveModel38Live)
				if !reflect.DeepEqual(body, gaBody) {
					gotJSON, _ := json.Marshal(body)
					wantJSON, _ := json.Marshal(gaBody)
					t.Fatalf("preview body differs from GA body beyond model:\n got %s\nwant %s", gotJSON, wantJSON)
				}
			})
		}
	}
}

func TestGeminiPreviewBodyUsesGADefaults(t *testing.T) {
	_, body := startGeminiLive(t, nil, vendors.GeminiLiveOptions{Model: vendors.GeminiLiveModel4Live})
	properties := body["properties"].(map[string]interface{})
	if got := properties["advanced_features"]; !reflect.DeepEqual(got, map[string]interface{}{"enable_mllm": true}) {
		t.Fatalf("advanced_features = %#v, want only enable_mllm", got)
	}
	if got := properties["parameters"]; !reflect.DeepEqual(got, map[string]interface{}{"audio_scenario": "default"}) {
		t.Fatalf("parameters = %#v", got)
	}
	want := map[string]interface{}{
		"vendor":  "gemini",
		"url":     vendors.GeminiLiveURL,
		"api_key": previewAPIKey,
		"params":  map[string]interface{}{"model": vendors.GeminiLiveModel4Live, "voice": "Puck"},
	}
	if got := properties["mllm"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("mllm = %#v, want %#v", got, want)
	}
}

func TestGeminiTranslationOptionsAreSentForAnyModel(t *testing.T) {
	echo := false
	for _, model := range []string{vendors.GeminiLiveModel4LiveTranslate, vendors.GeminiLiveModel38Live, "future-live-model"} {
		config := vendors.NewGeminiLive(vendors.GeminiLiveOptions{
			APIKey: previewAPIKey, Model: model, TranslateTo: "es", EchoTargetLanguage: &echo,
		}).ToConfig()
		params := config["params"].(map[string]interface{})
		if params["translate_to"] != "es" || params["echo_target_language"] != false {
			t.Fatalf("%s params = %#v", model, params)
		}
	}
	config := vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: previewAPIKey, Model: vendors.GeminiLiveModel4LiveTranslate}).ToConfig()
	params := config["params"].(map[string]interface{})
	for _, key := range []string{"translate_to", "echo_target_language"} {
		if _, exists := params[key]; exists {
			t.Fatalf("unset option %s was sent", key)
		}
	}
}

func TestGeminiPreviewSessionLifecycleStaysOnPreviewRoute(t *testing.T) {
	rec := &recordingClient{}
	session := NewAgent(newTestPreviewClient(rec)).
		WithMllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: previewAPIKey, Model: vendors.GeminiLiveModel4Live})).
		CreateSession(CreateSessionOptions{Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}})
	ctx := context.Background()
	if _, err := session.Start(ctx); err != nil {
		t.Fatal(err)
	}
	_ = session.Say(ctx, "hello", nil, nil)
	_ = session.Interrupt(ctx)
	_ = session.Update(ctx, &Agora.UpdateAgentsRequestProperties{})
	_, _ = session.GetHistory(ctx)
	_, _ = session.GetInfo(ctx)
	_ = session.Stop(ctx)

	if len(rec.requests) != 7 {
		t.Fatalf("captured %d requests, want 7", len(rec.requests))
	}
	for i, req := range rec.requests {
		if got := req.Header.Get(PreviewFeatureHeader); got != PreviewFeatureGemini {
			t.Errorf("request %d: %s = %q", i, PreviewFeatureHeader, got)
		}
		if !strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/") {
			t.Errorf("request %d left the preview host: %s", i, req.URL)
		}
	}
}

func TestGeminiPreviewRoutingIsDerivedFromTheModelName(t *testing.T) {
	gemini := func(model string) map[string]interface{} {
		return map[string]interface{}{"mllm": map[string]interface{}{"vendor": "gemini", "params": map[string]interface{}{"model": model}}}
	}
	for _, model := range geminiPreviewModels {
		if got := RequiredPreviewFeatures(gemini(model)); !reflect.DeepEqual(got, []string{PreviewFeatureGemini}) {
			t.Fatalf("hand-written %s config features = %v", model, got)
		}
	}
	for _, model := range []string{vendors.GeminiLiveModel38Live, vendors.GeminiLiveModel38LiveExtendedThinking, "future-live-model", "models/gemini-4-live", "gemini-live-1", "models/gemini-live-duplex-1"} {
		if got := RequiredPreviewFeatures(gemini(model)); len(got) != 0 {
			t.Fatalf("%s features = %v", model, got)
		}
	}
	other := map[string]interface{}{"mllm": map[string]interface{}{"vendor": "openai", "params": map[string]interface{}{"model": vendors.GeminiLiveModel4LiveTranslate}}}
	if got := RequiredPreviewFeatures(other); len(got) != 0 {
		t.Fatalf("non-Gemini vendor features = %v", got)
	}
}

func TestFishAudioRealtimeSessionLifecycle(t *testing.T) {
	const fishURL = "wss://api.fish.audio/v1/realtime"
	const fishModel = "realtime-1-mini"
	transcription := map[string]interface{}{}

	tests := []struct {
		name          string
		configure     func(*Agent) *Agent
		transcription bool
	}{
		{
			name: "OpenAI Realtime builder",
			configure: func(a *Agent) *Agent {
				return a.WithMllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{
					APIKey: "fish-key", URL: fishURL, Model: fishModel, Voice: "fish-voice",
					InputAudioTranscription: transcription,
				}))
			},
			transcription: true,
		},
		{
			name: "hand-written config without transcription",
			configure: func(a *Agent) *Agent {
				return a.WithMllm(rawMLLM{
					"vendor": "openai", "api_key": "fish-key", "url": fishURL,
					"params": map[string]interface{}{"model": fishModel, "voice": "fish-voice"},
				})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &recordingClient{}
			client := newTestPreviewClient(rec)
			session := tt.configure(NewAgent(client)).CreateSession(CreateSessionOptions{
				Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"},
			})
			ctx := context.Background()
			_, err := session.Start(ctx)
			require.NoError(t, err)
			require.NoError(t, session.Say(ctx, "hello", nil, nil))
			require.NoError(t, session.Interrupt(ctx))
			_, err = session.ThinkWithOptions(ctx, "hello", nil)
			require.NoError(t, err)
			require.NoError(t, session.Update(ctx, &Agora.UpdateAgentsRequestProperties{}))
			_, err = session.GetHistory(ctx)
			require.NoError(t, err)
			_, err = session.GetInfo(ctx)
			require.NoError(t, err)
			_, err = session.GetTurns(ctx)
			require.NoError(t, err)
			require.NoError(t, session.Stop(ctx))

			require.Len(t, rec.requests, 9)
			for _, req := range rec.requests {
				require.True(t, strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/"), "URL: %s", req.URL)
				require.Equal(t, "fish-audio", req.Header.Get(PreviewFeatureHeader))
			}
			require.Equal(t, PreviewAPIBaseURL+"/v2/projects/"+client.AppID()+"/join", rec.requests[0].URL.String())

			var body struct {
				Properties map[string]interface{} `json:"properties"`
			}
			require.NoError(t, json.Unmarshal(rec.bodies[0], &body))
			assertMLLMEnabledViaAdvancedFeatures(t, body.Properties, map[string]interface{}{"enable_mllm": true})
			params := map[string]interface{}{"model": fishModel, "voice": "fish-voice"}
			if tt.transcription {
				params["input_audio_transcription"] = transcription
			}
			require.Equal(t, map[string]interface{}{
				"vendor": "openai", "api_key": "fish-key", "url": fishURL, "params": params,
			}, body.Properties["mllm"])
		})
	}
}

func TestFishAudioRealtimePreviewMatchesVendorModelAndURL(t *testing.T) {
	const fishURL = "wss://api.fish.audio/v1/realtime"
	const fishModel = "realtime-1-mini"
	tests := []struct {
		name, vendor, url, model string
		features                 []string
	}{
		{name: "Fish Realtime", vendor: "openai", url: fishURL, model: fishModel, features: []string{PreviewFeatureFishAudio}},
		{name: "different vendor", vendor: "azure", url: fishURL, model: fishModel},
		{name: "omitted vendor", url: fishURL, model: fishModel},
		{name: "different endpoint", vendor: "openai", url: "wss://api.openai.com/v1/realtime", model: fishModel},
		{name: "omitted endpoint", vendor: "openai", model: fishModel},
		{name: "different model", vendor: "openai", url: fishURL, model: "gpt-realtime"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mllm := map[string]interface{}{
				"params": map[string]interface{}{"model": tt.model},
			}
			if tt.vendor != "" {
				mllm["vendor"] = tt.vendor
			}
			if tt.url != "" {
				mllm["url"] = tt.url
			}
			properties := map[string]interface{}{"mllm": mllm}
			require.Equal(t, tt.features, RequiredPreviewFeatures(properties))
		})
	}
}

func TestFishAudioPreviewKeepsOtherSessionsOnProduction(t *testing.T) {
	tests := []struct {
		name      string
		configure func(*Agent) *Agent
	}{
		{name: "OpenAI Realtime", configure: func(a *Agent) *Agent {
			return a.WithMllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{APIKey: "openai-key"}))
		}},
		{name: "Fish model with a different endpoint", configure: func(a *Agent) *Agent {
			return a.WithMllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{
				APIKey: "openai-key", Model: "realtime-1-mini", URL: "wss://api.openai.com/v1/realtime",
			}))
		}},
		{name: "Fish Audio ASR and TTS", configure: func(a *Agent) *Agent {
			return a.WithStt(vendors.NewFishAudioSTT(vendors.FishAudioSTTOptions{APIKey: "fish-key"})).
				WithLlm(stubLLM).
				WithTts(vendors.NewFishAudioTTS(vendors.FishAudioTTSOptions{
					Key: "fish-key", ReferenceID: "fish-reference", Backend: "speech-1.5",
				}))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &recordingClient{}
			session := tt.configure(NewAgent(newTestPreviewClient(rec))).CreateSession(CreateSessionOptions{
				Channel: "production", AgentUID: "1", RemoteUIDs: []string{"100"},
			})
			_, err := session.Start(context.Background())
			require.NoError(t, err)
			require.Len(t, rec.requests, 1)
			require.Equal(t, "api-us-west-1.agora.io", rec.requests[0].URL.Host)
			require.Empty(t, rec.requests[0].Header.Get(PreviewFeatureHeader))
		})
	}
}

func mllmParams(body map[string]interface{}) map[string]interface{} {
	return body["properties"].(map[string]interface{})["mllm"].(map[string]interface{})["params"].(map[string]interface{})
}

// TestGemini4LiveThinkingLevel proves gemini-4-live sends ThinkingLevel as
// mllm.params.thinking_level on the preview route, and omits the field when
// no level is set.
func TestGemini4LiveThinkingLevel(t *testing.T) {
	for _, level := range []string{vendors.GeminiThinkingLevelLow, vendors.GeminiThinkingLevelMedium, vendors.GeminiThinkingLevelHigh} {
		rec, body := startGeminiLive(t, nil, vendors.GeminiLiveOptions{Model: vendors.GeminiLiveModel4Live, ThinkingLevel: level})
		req := rec.requests[0]
		if got := req.Header.Get(PreviewFeatureHeader); got != PreviewFeatureGemini || !strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/") {
			t.Fatalf("%s: start = %s with %s = %q, want preview route", level, req.URL, PreviewFeatureHeader, got)
		}
		if got := mllmParams(body)["thinking_level"]; got != level {
			t.Fatalf("thinking_level = %v, want %q", got, level)
		}
	}

	_, body := startGeminiLive(t, nil, vendors.GeminiLiveOptions{Model: vendors.GeminiLiveModel4Live})
	if v, exists := mllmParams(body)["thinking_level"]; exists {
		t.Fatalf("thinking_level = %v sent without ThinkingLevel", v)
	}

	for _, model := range []string{vendors.GeminiLiveModelLive1} {
		for _, level := range []string{vendors.GeminiThinkingLevelLow, vendors.GeminiThinkingLevelMedium, vendors.GeminiThinkingLevelHigh} {
			rec, body := startGeminiLive(t, nil, vendors.GeminiLiveOptions{Model: model, ThinkingLevel: level})
			req := rec.requests[0]
			if got := req.Header.Get(PreviewFeatureHeader); got != PreviewFeatureGemini || !strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/") {
				t.Fatalf("%s: start = %s with %s = %q, want preview route", model, req.URL, PreviewFeatureHeader, got)
			}
			if got := mllmParams(body)["model"]; got != model {
				t.Fatalf("model = %v, want %q", got, model)
			}
			if got := mllmParams(body)["thinking_level"]; got != level {
				t.Fatalf("%s thinking_level = %v, want %q", model, got, level)
			}
		}
		_, body := startGeminiLive(t, nil, vendors.GeminiLiveOptions{Model: model})
		if v, exists := mllmParams(body)["thinking_level"]; exists {
			t.Fatalf("%s sent thinking_level = %v without ThinkingLevel", model, v)
		}
	}

	// Models without the extended-thinking flag never send thinking_level.
	_, body = startGeminiLive(t, nil, vendors.GeminiLiveOptions{Model: vendors.GeminiLiveModel4LiveTranslate, ThinkingLevel: vendors.GeminiThinkingLevelHigh})
	if v, exists := mllmParams(body)["thinking_level"]; exists {
		t.Fatalf("gemini-4-live-translate sent thinking_level = %v", v)
	}
}

// TestGemini4LiveTranslateWireBody proves gemini-4-live-translate sends the
// translation options on the preview route.
func TestGemini4LiveTranslateWireBody(t *testing.T) {
	echo := true
	rec, body := startGeminiLive(t, nil, vendors.GeminiLiveOptions{
		Model: vendors.GeminiLiveModel4LiveTranslate, TranslateTo: "pt-BR", EchoTargetLanguage: &echo,
	})
	req := rec.requests[0]
	if got := req.Header.Get(PreviewFeatureHeader); got != PreviewFeatureGemini || !strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/") {
		t.Fatalf("start = %s with %s = %q, want preview route", req.URL, PreviewFeatureHeader, got)
	}
	want := map[string]interface{}{
		"model": vendors.GeminiLiveModel4LiveTranslate, "voice": "Puck", "translate_to": "pt-BR", "echo_target_language": true,
	}
	if got := mllmParams(body); !reflect.DeepEqual(got, want) {
		t.Fatalf("mllm.params = %#v, want %#v", got, want)
	}
}

func TestFishAudioRealtimeVendorSessionRouting(t *testing.T) {
	rec := &recordingClient{}
	client := newTestPreviewClient(rec)
	session := NewAgent(client).
		WithMllm(vendors.NewFishAudioRealtime(vendors.FishAudioRealtimeOptions{APIKey: "fish-key", Voice: "fish-voice"})).
		CreateSession(CreateSessionOptions{Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}})
	ctx := context.Background()
	_, err := session.Start(ctx)
	require.NoError(t, err)
	require.NoError(t, session.Stop(ctx))
	require.Len(t, rec.requests, 2)
	for _, req := range rec.requests {
		require.True(t, strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/"), "URL: %s", req.URL)
		require.Equal(t, PreviewFeatureFishAudio, req.Header.Get(PreviewFeatureHeader))
	}
	var body struct {
		Properties map[string]interface{} `json:"properties"`
	}
	require.NoError(t, json.Unmarshal(rec.bodies[0], &body))
	require.Equal(t, map[string]interface{}{
		"vendor": "openai", "api_key": "fish-key", "url": vendors.FishAudioRealtimeURL,
		"params": map[string]interface{}{
			"model": vendors.FishAudioRealtimeModelMini, "voice": "fish-voice",
			"input_audio_transcription": map[string]interface{}{},
		},
	}, body.Properties["mllm"])
}

func TestFishAudioRealtimeCustomURLStaysOnProduction(t *testing.T) {
	rec := &recordingClient{}
	session := NewAgent(newTestPreviewClient(rec)).
		WithMllm(vendors.NewFishAudioRealtime(vendors.FishAudioRealtimeOptions{
			APIKey: "fish-key", Voice: "fish-voice", URL: "wss://proxy.example.com/v1/realtime",
		})).
		CreateSession(CreateSessionOptions{Channel: "production", AgentUID: "1", RemoteUIDs: []string{"100"}})
	_, err := session.Start(context.Background())
	require.NoError(t, err)
	require.Len(t, rec.requests, 1)
	require.Equal(t, "api-us-west-1.agora.io", rec.requests[0].URL.Host)
	require.Empty(t, rec.requests[0].Header.Get(PreviewFeatureHeader))
}

func TestPreviewRequestOptionsRouteFishAudioStopByID(t *testing.T) {
	rec := &recordingClient{}
	client := newTestPreviewClient(rec)
	err := client.Agents.Stop(context.Background(),
		&Agora.StopAgentsRequest{Appid: client.AppID(), AgentID: "agent-1"},
		client.PreviewRequestOptions(PreviewFeatureFishAudio)...)
	require.NoError(t, err)
	require.Len(t, rec.requests, 1)
	req := rec.requests[0]
	require.Equal(t, PreviewAPIBaseURL+"/v2/projects/"+client.AppID()+"/agents/agent-1/leave", req.URL.String())
	require.Equal(t, http.MethodPost, req.Method)
	require.Equal(t, "fish-audio", req.Header.Get(PreviewFeatureHeader))
}

func TestSonioxOmnioSessionLifecycle(t *testing.T) {
	sonioxBody := map[string]interface{}{
		"vendor": "soniox", "api_key": "soniox-key", "url": vendors.SonioxOmnioURL,
		"greeting_message": "Hi, I'm Emma. How can I help?",
		"messages": []interface{}{
			map[string]interface{}{"role": "system", "content": "system prompt"},
		},
		"params": map[string]interface{}{"model": "omnio-v1", "voice": "Emma"},
	}
	tests := []struct {
		name      string
		configure func(*Agent) *Agent
	}{
		{name: "SonioxOmnio vendor", configure: func(a *Agent) *Agent {
			return a.WithMllm(vendors.NewSonioxOmnio(vendors.SonioxOmnioOptions{
				APIKey: "soniox-key", Instructions: "system prompt",
				GreetingMessage: "Hi, I'm Emma. How can I help?",
			}))
		}},
		{name: "hand-written config", configure: func(a *Agent) *Agent {
			return a.WithMllm(rawMLLM{
				"vendor": "soniox", "api_key": "soniox-key", "url": vendors.SonioxOmnioURL,
				"greeting_message": "Hi, I'm Emma. How can I help?",
				"messages": []interface{}{
					map[string]interface{}{"role": "system", "content": "system prompt"},
				},
				"params": map[string]interface{}{"model": "omnio-v1", "voice": "Emma"},
			})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &recordingClient{}
			client := newTestPreviewClient(rec)
			enableRTM := true
			session := tt.configure(NewAgent(client)).
				WithAdvancedFeatures(&AdvancedFeatures{EnableRtm: &enableRTM}).
				CreateSession(CreateSessionOptions{Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}})
			ctx := context.Background()
			_, err := session.Start(ctx)
			require.NoError(t, err)
			require.NoError(t, session.Say(ctx, "hello", nil, nil))
			require.NoError(t, session.Interrupt(ctx))
			_, err = session.ThinkWithOptions(ctx, "hello", nil)
			require.NoError(t, err)
			require.NoError(t, session.Update(ctx, &Agora.UpdateAgentsRequestProperties{}))
			_, err = session.GetHistory(ctx)
			require.NoError(t, err)
			_, err = session.GetInfo(ctx)
			require.NoError(t, err)
			_, err = session.GetTurns(ctx)
			require.NoError(t, err)
			require.NoError(t, session.Stop(ctx))

			require.Len(t, rec.requests, 9)
			for _, req := range rec.requests {
				require.True(t, strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/"), "URL: %s", req.URL)
				require.Equal(t, "avatar-actions", req.Header.Get(PreviewFeatureHeader))
			}
			require.Equal(t, "https://us-west-1-preview.ai.agora.io/api/conversational-ai-agent/v2/projects/"+client.AppID()+"/join",
				rec.requests[0].URL.String())

			var body struct {
				Properties map[string]interface{} `json:"properties"`
			}
			require.NoError(t, json.Unmarshal(rec.bodies[0], &body))
			assertMLLMEnabledViaAdvancedFeatures(t, body.Properties, map[string]interface{}{"enable_rtm": true, "enable_mllm": true})
			require.Equal(t, sonioxBody, body.Properties["mllm"])
			for _, key := range []string{"asr", "llm", "tts", "turn_detection"} {
				require.NotContains(t, body.Properties, key)
			}
		})
	}
}

func TestSonioxOmnioPreviewMatchesVendor(t *testing.T) {
	tests := []struct {
		name, vendor, model string
		features            []string
	}{
		{name: "omnio-v1", vendor: "soniox", model: "omnio-v1", features: []string{PreviewFeatureSonioxOmnio}},
		{name: "unknown model", vendor: "soniox", model: "omnio-v9", features: []string{PreviewFeatureSonioxOmnio}},
		{name: "omitted model", vendor: "soniox", features: []string{PreviewFeatureSonioxOmnio}},
		{name: "different vendor", vendor: "openai", model: "omnio-v1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := map[string]interface{}{}
			if tt.model != "" {
				params["model"] = tt.model
			}
			properties := map[string]interface{}{"mllm": map[string]interface{}{"vendor": tt.vendor, "params": params}}
			require.Equal(t, tt.features, RequiredPreviewFeatures(properties))
		})
	}
}

func TestSonioxOmnioRoutesToPreviewForAnyModel(t *testing.T) {
	tests := []struct {
		name string
		mllm agentcore.MLLMVendor
	}{
		{name: "unknown model", mllm: vendors.NewSonioxOmnio(vendors.SonioxOmnioOptions{APIKey: "soniox-key", Model: "omnio-v9"})},
		{name: "hand-written config without model", mllm: rawMLLM{
			"vendor": "soniox", "api_key": "soniox-key", "url": vendors.SonioxOmnioURL,
		}},
		{name: "hand-written config with unknown model", mllm: rawMLLM{
			"vendor": "soniox", "api_key": "soniox-key",
			"params": map[string]interface{}{"model": "future-model"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &recordingClient{}
			session := NewAgent(newTestPreviewClient(rec)).
				WithMllm(tt.mllm).
				CreateSession(CreateSessionOptions{Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}})
			ctx := context.Background()
			_, err := session.Start(ctx)
			require.NoError(t, err)
			require.NoError(t, session.Stop(ctx))
			require.Len(t, rec.requests, 2)
			for _, req := range rec.requests {
				require.True(t, strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/"), "URL: %s", req.URL)
				require.Equal(t, "avatar-actions", req.Header.Get(PreviewFeatureHeader))
			}
		})
	}
}

func TestOpenAIVendorWithOmnioModelStaysOnProduction(t *testing.T) {
	rec := &recordingClient{}
	session := NewAgent(newTestPreviewClient(rec)).
		WithMllm(rawMLLM{
			"vendor": "openai", "api_key": "key",
			"params": map[string]interface{}{"model": "omnio-v1"},
		}).
		CreateSession(CreateSessionOptions{Channel: "production", AgentUID: "1", RemoteUIDs: []string{"100"}})
	_, err := session.Start(context.Background())
	require.NoError(t, err)
	require.Len(t, rec.requests, 1)
	require.Equal(t, "api-us-west-1.agora.io", rec.requests[0].URL.Host)
	require.Empty(t, rec.requests[0].Header.Get(PreviewFeatureHeader))
}

func TestPreviewRequestOptionsRouteSonioxOmnioStopByID(t *testing.T) {
	rec := &recordingClient{}
	client := newTestPreviewClient(rec)
	err := client.Agents.Stop(context.Background(),
		&Agora.StopAgentsRequest{Appid: client.AppID(), AgentID: "agent-1"},
		client.PreviewRequestOptions(PreviewFeatureSonioxOmnio)...)
	require.NoError(t, err)
	require.Len(t, rec.requests, 1)
	req := rec.requests[0]
	require.Equal(t, PreviewAPIBaseURL+"/v2/projects/"+client.AppID()+"/agents/agent-1/leave", req.URL.String())
	require.Equal(t, "avatar-actions", req.Header.Get(PreviewFeatureHeader))
}

func TestSonioxOmnioDebugRedactsAPIKey(t *testing.T) {
	const key = "soniox-secret-key"
	config := vendors.NewSonioxOmnio(vendors.SonioxOmnioOptions{APIKey: key}).ToConfig()
	raw, err := json.Marshal(RedactSecrets(map[string]interface{}{"properties": map[string]interface{}{"mllm": config}}))
	require.NoError(t, err)
	require.NotContains(t, string(raw), key)
	require.Contains(t, string(raw), `"api_key":"[REDACTED]"`)
}

func TestGeminiLiveDuplexSessionLifecycleUsesPreviewRoute(t *testing.T) {
	tests := []struct {
		name string
		mllm agentcore.MLLMVendor
	}{
		{name: "GeminiLiveDuplex vendor", mllm: vendors.NewGeminiLiveDuplex(vendors.GeminiLiveDuplexOptions{APIKey: previewAPIKey})},
		{name: "hand-written config", mllm: rawMLLM{
			"vendor": "gemini_duplex", "api_key": previewAPIKey, "url": vendors.GeminiLiveDuplexURL,
			"params": map[string]interface{}{"model": "any-model"},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &recordingClient{}
			session := NewAgent(newTestPreviewClient(rec)).
				WithMllm(tt.mllm).
				CreateSession(CreateSessionOptions{Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}})
			ctx := context.Background()
			_, err := session.Start(ctx)
			require.NoError(t, err)
			_ = session.Say(ctx, "hello", nil, nil)
			_ = session.Interrupt(ctx)
			_ = session.Update(ctx, &Agora.UpdateAgentsRequestProperties{})
			_, _ = session.GetHistory(ctx)
			_, _ = session.GetInfo(ctx)
			require.NoError(t, session.Stop(ctx))
			require.Len(t, rec.requests, 7)
			for i, req := range rec.requests {
				require.Equal(t, PreviewFeatureGemini, req.Header.Get(PreviewFeatureHeader), "request %d", i)
				require.True(t, strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/"), "request %d URL: %s", i, req.URL)
			}
			var body struct {
				Properties map[string]interface{} `json:"properties"`
			}
			require.NoError(t, json.Unmarshal(rec.bodies[0], &body))
			mllm := body.Properties["mllm"].(map[string]interface{})
			require.Equal(t, "gemini_duplex", mllm["vendor"])
			require.Equal(t, vendors.GeminiLiveDuplexURL, mllm["url"])
		})
	}
}

func TestGeminiLiveDuplexBodyOnTheWire(t *testing.T) {
	rec := &recordingClient{}
	_, err := NewAgent(newTestPreviewClient(rec)).
		WithMllm(vendors.NewGeminiLiveDuplex(vendors.GeminiLiveDuplexOptions{APIKey: previewAPIKey})).
		CreateSession(CreateSessionOptions{Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}}).
		Start(context.Background())
	require.NoError(t, err)
	var body struct {
		Properties map[string]interface{} `json:"properties"`
	}
	require.NoError(t, json.Unmarshal(rec.bodies[0], &body))
	require.Equal(t, map[string]interface{}{
		"vendor":         "gemini_duplex",
		"url":            "wss://generativelanguage.googleapis.com/v1beta/interactions/live",
		"api_key":        previewAPIKey,
		"params":         map[string]interface{}{"model": "models/gemini-live-duplex-1"},
		"turn_detection": map[string]interface{}{"mode": "server_vad"},
	}, body.Properties["mllm"])
}

func TestGeminiDuplexVendorRoutesToGeminiFeature(t *testing.T) {
	mllm := func(vendor string) map[string]interface{} {
		return map[string]interface{}{"mllm": map[string]interface{}{"vendor": vendor}}
	}
	require.Equal(t, []string{PreviewFeatureGemini}, RequiredPreviewFeatures(mllm("gemini_duplex")))
	require.Empty(t, RequiredPreviewFeatures(mllm("gemini")))
}
