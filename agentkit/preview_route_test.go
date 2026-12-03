package agentkit

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
	"github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v2/option"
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

// geminiEAPModels lists every Gemini Live EAP model.
var geminiEAPModels = []string{
	vendors.GeminiLiveModel4Live,
	vendors.GeminiLiveModel4LiveTranslate,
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
	session := a.CreateSession(CreateSessionOptions{Name: "eap-test", Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}})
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

// TestGeminiEAPModelsUsePreviewHostWithGABody proves each EAP model goes to the
// preview host with agora-feature: gemini, and that its body is the GA
// gemini-3.8-live body with only params.model changed.
func TestGeminiEAPModelsUsePreviewHostWithGABody(t *testing.T) {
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
		for _, model := range geminiEAPModels {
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
					t.Fatalf("EAP body differs from GA body beyond model:\n got %s\nwant %s", gotJSON, wantJSON)
				}
			})
		}
	}
}

func TestGeminiEAPBodyUsesGADefaults(t *testing.T) {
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

func TestGeminiEAPSessionLifecycleStaysOnPreviewRoute(t *testing.T) {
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

func TestGeminiEAPRoutingIsDerivedFromTheModelName(t *testing.T) {
	gemini := func(model string) map[string]interface{} {
		return map[string]interface{}{"mllm": map[string]interface{}{"vendor": "gemini", "params": map[string]interface{}{"model": model}}}
	}
	for _, model := range geminiEAPModels {
		if got := RequiredPreviewFeatures(gemini(model)); !reflect.DeepEqual(got, []string{PreviewFeatureGemini}) {
			t.Fatalf("hand-written %s config features = %v", model, got)
		}
	}
	for _, model := range []string{vendors.GeminiLiveModel38Live, vendors.GeminiLiveModel38LiveExtendedThinking, "future-live-model", "models/gemini-4-live"} {
		if got := RequiredPreviewFeatures(gemini(model)); len(got) != 0 {
			t.Fatalf("%s features = %v", model, got)
		}
	}
	other := map[string]interface{}{"mllm": map[string]interface{}{"vendor": "openai", "params": map[string]interface{}{"model": vendors.GeminiLiveModel4LiveTranslate}}}
	if got := RequiredPreviewFeatures(other); len(got) != 0 {
		t.Fatalf("non-Gemini vendor features = %v", got)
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
