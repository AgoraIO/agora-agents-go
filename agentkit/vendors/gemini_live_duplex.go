package vendors

import (
	"strings"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
)

// Gemini Live Duplex defaults.
const (
	// MllmVendorGeminiDuplex is the mllm.vendor value for Gemini Live Duplex.
	// The generated MllmVendor enum does not list it, so the agent kit defines
	// it here.
	MllmVendorGeminiDuplex Agora.MllmVendor = "gemini_duplex"
	// GeminiLiveDuplexURL is the Gemini Interactions live endpoint. The engine
	// requires mllm.url, so it is always sent.
	GeminiLiveDuplexURL = "wss://generativelanguage.googleapis.com/v1beta/interactions/live"
	// GeminiLiveDuplexModelLiveDuplex1 is the Gemini Live Duplex 1 preview
	// voice model ID (default).
	GeminiLiveDuplexModelLiveDuplex1 = "models/gemini-live-duplex-1"
)

// GeminiLiveDuplexOptions configures the Gemini Live Duplex 1 full-duplex
// voice model. Agora serves it through its preview endpoint.
//
// Limits: English (en-US) only, server VAD only (turn_detection.mode is always
// server_vad), no conversation history or text input, and prebuilt voices
// only.
type GeminiLiveDuplexOptions struct {
	// APIKey is the Google API key (required).
	APIKey string
	// Model defaults to GeminiLiveDuplexModelLiveDuplex1 when empty or
	// whitespace-only. Any other string is sent as written.
	Model string
	// URL defaults to GeminiLiveDuplexURL when empty or whitespace-only.
	URL string
	// Voice is a prebuilt voice name, sent as params.voice when set.
	Voice string
	// Language is sent as params.language when set.
	Language string
	// Instructions is sent as params.instructions when set.
	Instructions string
	// ThinkingLevel is low, medium or high, sent as params.thinking_level when
	// set.
	ThinkingLevel string
	// GoogleSearch is sent as params.google_search when non-nil.
	GoogleSearch    *bool
	GreetingMessage string
	FailureMessage  string
	// AdditionalParams holds extra mllm.params entries; typed options win.
	AdditionalParams map[string]interface{}
	// Tools configures inline REST tools.
	Tools []*Agora.LlmTool
	// McpServers configures MCP servers.
	McpServers []*Agora.McpServer
	// TurnDetection is optional. The only accepted mode is server_vad (or an
	// unset mode); server_vad_config is passed through. Any other mode panics.
	TurnDetection *Agora.MllmTurnDetection
}

// GeminiLiveDuplex is the Gemini Live Duplex MLLM vendor, sent as mllm.vendor
// "gemini_duplex".
type GeminiLiveDuplex struct {
	options GeminiLiveDuplexOptions
}

// NewGeminiLiveDuplex creates a Gemini Live Duplex MLLM configuration. It
// panics if APIKey is empty, ThinkingLevel is invalid, or TurnDetection uses a
// mode other than server_vad.
func NewGeminiLiveDuplex(opts GeminiLiveDuplexOptions) *GeminiLiveDuplex {
	opts.APIKey = strings.TrimSpace(opts.APIKey)
	if opts.APIKey == "" {
		panic("GeminiLiveDuplex requires APIKey")
	}
	if strings.TrimSpace(opts.Model) == "" {
		opts.Model = GeminiLiveDuplexModelLiveDuplex1
	}
	opts.Model = strings.TrimSpace(opts.Model)
	if strings.TrimSpace(opts.URL) == "" {
		opts.URL = GeminiLiveDuplexURL
	}
	switch opts.ThinkingLevel {
	case "", GeminiThinkingLevelLow, GeminiThinkingLevelMedium, GeminiThinkingLevelHigh:
	default:
		panic("GeminiLiveDuplex ThinkingLevel must be low, medium, or high")
	}
	if td := opts.TurnDetection; td != nil && td.Mode != nil && *td.Mode != Agora.MllmTurnDetectionModeServerVad {
		panic("GeminiLiveDuplex supports only turn_detection.mode server_vad")
	}
	return &GeminiLiveDuplex{options: opts}
}

// ToConfig returns the Gemini Live Duplex mllm body (vendor "gemini_duplex").
func (g *GeminiLiveDuplex) ToConfig() map[string]interface{} {
	o := g.options
	params := map[string]interface{}{}
	for k, v := range o.AdditionalParams {
		params[k] = v
	}
	params["model"] = o.Model
	if o.Voice != "" {
		params["voice"] = o.Voice
	}
	if o.Language != "" {
		params["language"] = o.Language
	}
	if o.Instructions != "" {
		params["instructions"] = o.Instructions
	}
	if o.ThinkingLevel != "" {
		params["thinking_level"] = o.ThinkingLevel
	}
	if o.GoogleSearch != nil {
		params["google_search"] = *o.GoogleSearch
	}

	config := map[string]interface{}{
		"vendor":  string(MllmVendorGeminiDuplex),
		"api_key": o.APIKey,
		"url":     o.URL,
		"params":  params,
	}
	// Always server VAD. A caller-supplied server_vad_config is kept.
	td := &Agora.MllmTurnDetection{}
	if o.TurnDetection != nil {
		copied := *o.TurnDetection
		td = &copied
	}
	mode := Agora.MllmTurnDetectionModeServerVad
	td.Mode = &mode
	config["turn_detection"] = td
	if o.GreetingMessage != "" {
		config["greeting_message"] = o.GreetingMessage
	}
	if o.FailureMessage != "" {
		config["failure_message"] = o.FailureMessage
	}
	addMllmTools(config, o.Tools, o.McpServers)
	return config
}
