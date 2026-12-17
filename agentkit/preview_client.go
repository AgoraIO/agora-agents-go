package agentkit

import (
	"net/http"
	"reflect"
	"strings"

	"github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v2/core"
	"github.com/AgoraIO/agora-agents-go/v2/option"
)

// Preview endpoint support.
//
// Preview providers are detected from the resolved start body. AgentSession
// then pins their gate header and base URL to every request in that session.
//
// Preview registrations are temporary. When a provider ships on the production
// gateway, remove its registration and move its implementation into the
// corresponding production vendor module.

// PreviewAPIBaseURL is the base URL that serves the preview providers.
const PreviewAPIBaseURL = "https://us-west-1-preview.ai.agora.io/api/conversational-ai-agent"

// PreviewFeatureHeader opts a request into a preview provider family.
//
// This is the header the preview gateway routes on. A request that reaches the
// gateway without it is not rejected — it is routed to the production
// environment, where the preview providers do not exist.
const PreviewFeatureHeader = "agora-feature"

// PreviewFeatureGemini gates the Gemini ASR and Gemini Live MLLM preview models.
const PreviewFeatureGemini = "gemini"

// PreviewFeatureFishAudio gates Fish Realtime-1 Mini MLLM sessions.
const PreviewFeatureFishAudio = "fish-audio"

// PreviewFeatureSonioxOmnio gates Soniox Omnio MLLM sessions, which Agora
// serves through its preview endpoint.
const PreviewFeatureSonioxOmnio = "avatar-actions"

// PreviewFeatureRimePrism gates Rime Prism MLLM sessions (mllm.vendor "rime").
// It does not apply to Rime TTS, which uses the production endpoint.
const PreviewFeatureRimePrism = "avatar-actions"

// PreviewFeatureGradiumSpeakers gates Gradium two-voice TTS sessions
// (tts.vendor "gradium" with a non-empty tts.params.speakers list).
// Single-voice Gradium uses the production endpoint.
// The header value is provisional and needs confirming with Agora.
const PreviewFeatureGradiumSpeakers = "avatar-actions"

// PreviewFeatureGeminiLive is retained for source compatibility with former
// Gemini preview integrations. Gemini ASR, Live, and TTS use production routing
// and no longer request this feature.
const PreviewFeatureGeminiLive = "gemini-live"

// PreviewFeatureLiveModels is retained for source compatibility with the
// former OpenAI GPT Live preview integration. GPT Live uses production
// routing and no longer requests this feature.
const PreviewFeatureLiveModels = "live-models"

// previewGateClient pins the gate header onto every request.
//
// The header is applied here rather than via option.WithHTTPHeader because that
// option replaces the entire header map: a per-call option.WithHTTPHeader would
// otherwise silently drop the gate and route the request to production.
type previewGateClient struct {
	inner    core.HTTPClient
	features string
}

func (p *previewGateClient) Do(req *http.Request) (*http.Response, error) {
	req.Header.Set(PreviewFeatureHeader, p.features)
	return p.inner.Do(req)
}

func previewRequestOptions(features []string, inner core.HTTPClient, debug bool) []option.RequestOption {
	if len(features) == 0 && !debug {
		return nil
	}
	if inner == nil {
		inner = http.DefaultClient
	}
	if debug {
		inner = &debugHTTPClient{inner: inner}
	}
	if len(features) == 0 {
		return []option.RequestOption{option.WithHTTPClient(inner)}
	}
	return []option.RequestOption{
		option.WithBaseURL(PreviewAPIBaseURL),
		option.WithHTTPClient(&previewGateClient{inner: inner, features: strings.Join(features, ",")}),
	}
}

// previewASRVendors maps ASR vendors to their preview features.
var previewASRVendors = map[string]string{
	"gemini": PreviewFeatureGemini,
}

// ApplyPreviewShape is retained for source compatibility with the former
// Gemini preview integration. Gemini Live requests now keep the production
// greeting shape and are never rewritten for preview routing.
func ApplyPreviewShape(properties map[string]interface{}) {
	_ = properties
}

// RequiredPreviewFeatures returns the preview features a start request needs.
//
// Derived from the request body rather than from the vendor types, so
// hand-written configs are covered too.
func RequiredPreviewFeatures(properties map[string]interface{}) []string {
	return requiredPreviewFeatures(properties, previewASRVendors)
}

func requiredPreviewFeatures(properties map[string]interface{}, previewVendors map[string]string) []string {
	var features []string
	add := func(feature string) {
		for _, existing := range features {
			if existing == feature {
				return
			}
		}
		features = append(features, feature)
	}

	asr, _ := properties["asr"].(map[string]interface{})
	if vendor, ok := asr["vendor"].(string); ok {
		if feature, found := previewVendors[vendor]; found {
			params, _ := asr["params"].(map[string]interface{})
			model, _ := params["model"].(string)
			if vendor != "gemini" || vendors.IsGeminiASRPreviewModel(model) {
				add(feature)
			}
		}
	}
	mllm, _ := properties["mllm"].(map[string]interface{})
	vendor, _ := mllm["vendor"].(string)
	params, _ := mllm["params"].(map[string]interface{})
	model, _ := params["model"].(string)
	if vendor == "gemini" && vendors.IsGeminiLivePreviewModel(model) {
		add(PreviewFeatureGemini)
	} else if vendor == "openai" && mllm["url"] == "wss://api.fish.audio/v1/realtime" &&
		vendors.IsFishAudioRealtimePreviewModel(model) {
		add(PreviewFeatureFishAudio)
	} else if vendor == string(vendors.MllmVendorGeminiDuplex) {
		// Every Gemini Live Duplex session uses the preview endpoint.
		add(PreviewFeatureGemini)
	} else if vendor == string(vendors.MllmVendorSoniox) {
		// Route every Soniox MLLM through the preview endpoint, whatever the
		// model, until Agora serves Soniox in production.
		add(PreviewFeatureSonioxOmnio)
	} else if vendor == string(vendors.MllmVendorRime) {
		// Route every Rime Prism MLLM through the preview endpoint. Only
		// mllm.vendor is checked, so tts.vendor "rime" is unaffected.
		add(PreviewFeatureRimePrism)
	}
	if hasGradiumSpeakers(properties) {
		// Two-voice Gradium is served only by the preview endpoint.
		add(PreviewFeatureGradiumSpeakers)
	}
	return features
}

// hasGradiumSpeakers reports whether tts.vendor is "gradium" and
// tts.params.speakers is a non-empty list of any element type, so
// hand-written configs are matched as well as GradiumTTS output.
func hasGradiumSpeakers(properties map[string]interface{}) bool {
	tts, _ := properties["tts"].(map[string]interface{})
	if vendor, _ := tts["vendor"].(string); vendor != "gradium" {
		return false
	}
	params, _ := tts["params"].(map[string]interface{})
	speakers := reflect.ValueOf(params["speakers"])
	kind := speakers.Kind()
	return (kind == reflect.Slice || kind == reflect.Array) && speakers.Len() > 0
}
