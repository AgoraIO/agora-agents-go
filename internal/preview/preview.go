// Package preview decides which early access features a session start needs.
package preview

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
)

// Header tells the API which early access features a new session uses.
const Header = "agora-feature"

// Feature values accepted in Header.
const (
	FeatureGemini        = "gemini"
	FeatureFishAudio     = "fish-audio"
	FeatureAvatarActions = "avatar-actions"
)

// featureOrder is the order features are sent in.
var featureOrder = []string{FeatureGemini, FeatureFishAudio, FeatureAvatarActions}

type rule struct {
	stage, vendor string
	// models limits the rule to these exact model IDs. Empty matches any model.
	models []string
	// url limits the rule to this exact endpoint. Empty matches any endpoint.
	url string
	// listParam limits the rule to configs where this parameter is a nonempty list.
	listParam string
	feature   string
	// name describes the provider in error messages. Empty uses the model ID.
	name string
}

// rules lists every early access provider. Matching is exact, so unknown
// vendors and models never get a feature. Delete a row when its provider
// becomes generally available.
var rules = []rule{
	{stage: "asr", vendor: "gemini", models: []string{"gemini-transcribe-live-1", "gemini-transcribe-1"}, feature: FeatureGemini},
	{stage: "mllm", vendor: "gemini", models: []string{"gemini-4-live", "gemini-4-live-translate", "models/gemini-live-1"}, feature: FeatureGemini},
	{stage: "mllm", vendor: "gemini_duplex", feature: FeatureGemini, name: "Gemini Live Duplex"},
	{stage: "mllm", vendor: "openai", url: "wss://api.fish.audio/v1/realtime", models: []string{"realtime-1-mini"}, feature: FeatureFishAudio, name: "Fish Audio Realtime-1 Mini"},
	{stage: "mllm", vendor: "rime", feature: FeatureAvatarActions, name: "Rime Prism"},
	{stage: "mllm", vendor: "soniox", feature: FeatureAvatarActions, name: "Soniox Omnio"},
	{stage: "tts", vendor: "gradium", listParam: "speakers", feature: FeatureAvatarActions, name: "Gradium multi-speaker TTS"},
}

// Requirement is one early access provider used by a pipeline.
type Requirement struct {
	Feature string
	// Name is the provider or model, for error messages.
	Name string
}

// Requirements returns the early access providers in pipeline, which can be any
// value that encodes to a JSON object with asr, mllm and tts stages.
func Requirements(pipeline any) []Requirement {
	data, err := json.Marshal(pipeline)
	if err != nil {
		return nil
	}
	var stages map[string]any
	if json.Unmarshal(data, &stages) != nil {
		return nil
	}
	var found []Requirement
	for _, r := range rules {
		stage, _ := stages[r.stage].(map[string]any)
		params, _ := stage["params"].(map[string]any)
		model, _ := stage["model"].(string)
		if model == "" {
			model, _ = params["model"].(string)
		}
		if stage["vendor"] != r.vendor ||
			(len(r.models) > 0 && !slices.Contains(r.models, model)) ||
			(r.url != "" && stage["url"] != r.url) {
			continue
		}
		if r.listParam != "" {
			if list, _ := params[r.listParam].([]any); len(list) == 0 {
				continue
			}
		}
		name := r.name
		if name == "" {
			name = model
		}
		found = append(found, Requirement{Feature: r.feature, Name: name})
	}
	return found
}

// Features returns the distinct features pipeline needs, in sending order.
func Features(pipeline any) []string {
	var needed []string
	for _, r := range Requirements(pipeline) {
		needed = append(needed, r.Feature)
	}
	var out []string
	for _, feature := range featureOrder {
		if slices.Contains(needed, feature) {
			out = append(out, feature)
		}
	}
	return out
}

// IsModel reports whether a stage's vendor has a rule for this exact model ID.
func IsModel(stage, vendor, model string) bool {
	return slices.ContainsFunc(rules, func(r rule) bool {
		return r.stage == stage && r.vendor == vendor && slices.Contains(r.models, model)
	})
}

// SetHeader adds the features pipeline needs to headers. Features the caller
// already set are kept after the detected ones.
func SetHeader(headers http.Header, pipeline any) {
	features := Features(pipeline)
	if len(features) == 0 {
		return
	}
	for name, values := range headers {
		if !strings.EqualFold(name, Header) {
			continue
		}
		for _, value := range values {
			for _, feature := range strings.Split(value, ",") {
				if feature = strings.TrimSpace(feature); feature != "" && !slices.Contains(features, feature) {
					features = append(features, feature)
				}
			}
		}
		delete(headers, name)
	}
	headers.Set(Header, strings.Join(features, ","))
}
