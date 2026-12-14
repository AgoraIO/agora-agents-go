package agentkit

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors"
)

// MLLM mode is enabled with advanced_features.enable_mllm only. mllm.enable in
// the /join body, alone or next to enable_mllm, stops the agent from sending
// RTM message.metrics (TTFB) events, so the SDK must never send it.

func assertMLLMEnabledViaAdvancedFeatures(t *testing.T, properties map[string]interface{}, wantAdvanced map[string]interface{}) {
	t.Helper()
	mllm, ok := properties["mllm"].(map[string]interface{})
	if !ok {
		t.Fatalf("mllm missing: %#v", properties)
	}
	if _, exists := mllm["enable"]; exists {
		t.Fatalf("mllm.enable = %#v, want absent", mllm["enable"])
	}
	got, _ := properties["advanced_features"].(map[string]interface{})
	if !reflect.DeepEqual(got, wantAdvanced) {
		t.Fatalf("advanced_features = %#v, want %#v", got, wantAdvanced)
	}
}

func TestMLLMEnabledViaAdvancedFeaturesOnWire(t *testing.T) {
	cases := map[string]vendors.GeminiLiveOptions{
		"gemini-ga/" + vendors.GeminiLiveModel38Live:                 {Model: vendors.GeminiLiveModel38Live},
		"gemini-ga/" + vendors.GeminiLiveModel38LiveExtendedThinking: {Model: vendors.GeminiLiveModel38LiveExtendedThinking},
	}
	for _, model := range geminiPreviewModels {
		cases["gemini-preview/"+model] = vendors.GeminiLiveOptions{Model: model}
	}
	for name, opts := range cases {
		t.Run(name, func(t *testing.T) {
			_, body := startGeminiLive(t, nil, opts)
			properties := body["properties"].(map[string]interface{})
			assertMLLMEnabledViaAdvancedFeatures(t, properties, map[string]interface{}{"enable_mllm": true})
		})
	}

	t.Run("openai-realtime", func(t *testing.T) {
		agent := NewAgent(testAgoraClient()).WithMllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{
			APIKey: "rt-key", Model: "gpt-4o-realtime-preview", Voice: "coral",
		}))
		payload, err := startPresetValidationSession(t, agent, basePipelineSessionOptions())
		if err != nil {
			t.Fatal(err)
		}
		assertMLLMEnabledViaAdvancedFeatures(t, payload["properties"].(map[string]interface{}), map[string]interface{}{"enable_mllm": true})
	})

	t.Run("openai-gpt-live", func(t *testing.T) {
		agent := NewAgent(testAgoraClient()).WithMllm(vendors.NewOpenAIGPTLive(vendors.OpenAIGPTLiveOptions{APIKey: "live-key"}))
		props, err := agent.ToPropertiesMap(basePropertiesOpts())
		if err != nil {
			t.Fatal(err)
		}
		assertMLLMEnabledViaAdvancedFeatures(t, props, map[string]interface{}{"enable_mllm": true})
	})
}

func TestMLLMEnableFlagMergesWithCallerAdvancedFeatures(t *testing.T) {
	enableRTM := true
	enableSAL := false
	want := map[string]interface{}{"enable_mllm": true, "enable_rtm": true, "enable_sal": false}
	realtime := vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{APIKey: "rt-key", Model: "gpt-4o-realtime-preview"})

	orders := map[string]*Agent{
		"advanced features before mllm": NewAgent(testAgoraClient()).
			WithAdvancedFeatures(&AdvancedFeatures{EnableRtm: &enableRTM, EnableSal: &enableSAL}).
			WithMllm(realtime),
		"advanced features after mllm": NewAgent(testAgoraClient()).
			WithMllm(realtime).
			WithAdvancedFeatures(&AdvancedFeatures{EnableRtm: &enableRTM, EnableSal: &enableSAL}),
		"agent option": NewAgent(testAgoraClient(),
			WithAdvancedFeatures(&AdvancedFeatures{EnableRtm: &enableRTM, EnableSal: &enableSAL})).
			WithMllm(realtime),
	}
	for name, agent := range orders {
		t.Run(name, func(t *testing.T) {
			props, err := agent.ToPropertiesMap(basePropertiesOpts())
			if err != nil {
				t.Fatal(err)
			}
			assertMLLMEnabledViaAdvancedFeatures(t, props, want)
			// enable_rtm still selects the RTM data channel.
			if got := props["parameters"].(map[string]interface{})["data_channel"]; got != "rtm" {
				t.Fatalf("parameters.data_channel = %#v, want rtm", got)
			}
		})
	}

	t.Run("caller struct is not mutated", func(t *testing.T) {
		af := &AdvancedFeatures{EnableRtm: &enableRTM}
		agent := NewAgent(testAgoraClient()).WithAdvancedFeatures(af).WithMllm(realtime)
		if _, err := agent.ToPropertiesMap(basePropertiesOpts()); err != nil {
			t.Fatal(err)
		}
		if af.EnableMllm != nil {
			t.Fatalf("caller AdvancedFeatures.EnableMllm = %v, want nil", *af.EnableMllm)
		}
	})

	t.Run("caller enable_mllm false is overridden for an MLLM session", func(t *testing.T) {
		disabled := false
		agent := NewAgent(testAgoraClient()).
			WithAdvancedFeatures(&AdvancedFeatures{EnableMllm: &disabled, EnableRtm: &enableRTM}).
			WithMllm(realtime)
		props, err := agent.ToPropertiesMap(basePropertiesOpts())
		if err != nil {
			t.Fatal(err)
		}
		assertMLLMEnabledViaAdvancedFeatures(t, props, map[string]interface{}{"enable_mllm": true, "enable_rtm": true})
	})

	t.Run("gemini preview session keeps tools and rtm", func(t *testing.T) {
		_, body := startGeminiLive(t, func(a *Agent) *Agent {
			return a.WithAdvancedFeatures(&AdvancedFeatures{EnableRtm: &enableRTM}).WithTools(true)
		}, vendors.GeminiLiveOptions{Model: vendors.GeminiLiveModel4Live})
		assertMLLMEnabledViaAdvancedFeatures(t, body["properties"].(map[string]interface{}),
			map[string]interface{}{"enable_mllm": true, "enable_rtm": true, "enable_tools": true})
	})
}

// rawMLLM is a hand-written MLLM vendor config that still carries the legacy
// mllm.enable key.
type rawMLLM map[string]interface{}

func (r rawMLLM) ToConfig() map[string]interface{} { return r }

func TestRawMLLMEnableIsDropped(t *testing.T) {
	agent := NewAgent(testAgoraClient()).WithMllm(rawMLLM{
		"enable":  true,
		"vendor":  "openai",
		"api_key": "rt-key",
		"params":  map[string]interface{}{"model": "gpt-4o-realtime-preview"},
	})
	if _, exists := agent.MllmConfig()["enable"]; exists {
		t.Fatal("stored MLLM config kept mllm.enable")
	}
	payload, err := startPresetValidationSession(t, agent, basePipelineSessionOptions())
	if err != nil {
		t.Fatal(err)
	}
	assertMLLMEnabledViaAdvancedFeatures(t, payload["properties"].(map[string]interface{}), map[string]interface{}{"enable_mllm": true})
}

func TestCascadingSessionHasNoEnableMLLM(t *testing.T) {
	enableRTM := true
	enabled := true
	cascading := func() *Agent {
		return NewAgent(testAgoraClient()).WithStt(stubASR).WithLlm(stubLLM).WithTts(stubTTS)
	}

	t.Run("no advanced features", func(t *testing.T) {
		payload, err := startPresetValidationSession(t, cascading(), basePipelineSessionOptions())
		if err != nil {
			t.Fatal(err)
		}
		properties := payload["properties"].(map[string]interface{})
		if _, exists := properties["advanced_features"]; exists {
			t.Fatalf("advanced_features = %#v, want absent", properties["advanced_features"])
		}
		if _, exists := properties["mllm"]; exists {
			t.Fatal("cascading body has mllm")
		}
	})

	t.Run("caller advanced features are kept without enable_mllm", func(t *testing.T) {
		agent := cascading().WithAdvancedFeatures(&AdvancedFeatures{EnableRtm: &enableRTM, EnableMllm: &enabled})
		props, err := agent.ToPropertiesMap(basePropertiesOpts())
		if err != nil {
			t.Fatal(err)
		}
		if got := props["advanced_features"]; !reflect.DeepEqual(got, map[string]interface{}{"enable_rtm": true}) {
			t.Fatalf("advanced_features = %#v, want only enable_rtm", got)
		}
	})

	t.Run("only enable_mllm set removes advanced features", func(t *testing.T) {
		agent := cascading().WithAdvancedFeatures(&AdvancedFeatures{EnableMllm: &enabled})
		props, err := agent.ToPropertiesMap(basePropertiesOpts())
		if err != nil {
			t.Fatal(err)
		}
		if _, exists := props["advanced_features"]; exists {
			t.Fatalf("advanced_features = %#v, want absent", props["advanced_features"])
		}
	})
}

// TestGeminiPreviewRoutingWithEnableMLLM checks that the preview models still go to the
// preview host with agora-feature: gemini, and that their body, including
// advanced_features.enable_mllm, equals the GA body apart from params.model.
func TestGeminiPreviewRoutingWithEnableMLLM(t *testing.T) {
	enableRTM := true
	configure := func(a *Agent) *Agent {
		return a.WithAdvancedFeatures(&AdvancedFeatures{EnableRtm: &enableRTM})
	}
	gaRec, gaBody := startGeminiLive(t, configure, vendors.GeminiLiveOptions{Model: vendors.GeminiLiveModel38Live})
	if got := gaRec.requests[0].Header.Get(PreviewFeatureHeader); got != "" {
		t.Fatalf("GA request sent %s = %q", PreviewFeatureHeader, got)
	}
	for _, model := range geminiPreviewModels {
		t.Run(model, func(t *testing.T) {
			rec, body := startGeminiLive(t, configure, vendors.GeminiLiveOptions{Model: model})
			req := rec.requests[0]
			if got := req.Header.Get(PreviewFeatureHeader); got != PreviewFeatureGemini {
				t.Fatalf("%s = %q, want %q", PreviewFeatureHeader, got, PreviewFeatureGemini)
			}
			if !strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/") {
				t.Fatalf("start used %s, want preview host", req.URL)
			}
			assertMLLMEnabledViaAdvancedFeatures(t, body["properties"].(map[string]interface{}),
				map[string]interface{}{"enable_mllm": true, "enable_rtm": true})
			setGeminiModel(body, vendors.GeminiLiveModel38Live)
			if !reflect.DeepEqual(body, gaBody) {
				gotJSON, _ := json.Marshal(body)
				wantJSON, _ := json.Marshal(gaBody)
				t.Fatalf("preview body differs from GA body beyond model:\n got %s\nwant %s", gotJSON, wantJSON)
			}
		})
	}
}
