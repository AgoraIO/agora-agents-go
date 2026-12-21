package vendors

import (
	"strings"

	Agora "github.com/AgoraIO/agora-agents-go/v3"
)

// Rime Prism defaults.
const (
	// MllmVendorRime is the mllm.vendor value for Rime Prism. The generated
	// MllmVendor enum does not list it, so the agent kit defines it here. It is
	// unrelated to the Rime TTS vendor.
	MllmVendorRime Agora.MllmVendor = "rime"
	// RimePrismURL is the Rime Prism realtime WebSocket endpoint. It is
	// the default URL.
	RimePrismURL = "wss://prism.api.rime.ai/v1/realtime"
	// RimePrismDefaultVoice is the voice used when neither Voice nor
	// Params["voice"] is set.
	RimePrismDefaultVoice = "aurora"
)

// RimePrismOptions configures the Rime Prism speech-to-speech MLLM, an early
// access provider for ephemeral RTC sessions. Set instructions, messages and
// the greeting on the agent.
//
// Prism waits for the caller to finish speaking. Short backchannels such as
// "mm-hm" do not cut its reply, while an explicit interruption such as "wait,
// stop" does.
type RimePrismOptions struct {
	// APIKey is the Rime API key (required).
	APIKey string
	// URL defaults to RimePrismURL when empty or whitespace-only.
	URL string
	// Voice is sent as params.voice and wins over Params["voice"]. When
	// empty or whitespace-only, a non-blank string Params["voice"] is used;
	// otherwise it defaults to RimePrismDefaultVoice ("aurora").
	Voice string
	// TurnDetection defaults to server_vad. Agent.WithRealtimeTurnDetection
	// replaces the default.
	TurnDetection *Agora.MllmTurnDetection
	// Params holds extra provider parameters, sent unchanged. Typed options win
	// on conflict.
	Params map[string]interface{}
	// Tools configures inline REST tools exposed to Rime Prism.
	Tools []*Agora.LlmTool
	// McpServers configures MCP servers available to Rime Prism.
	McpServers []*Agora.McpServer
}

// RimePrism is the Rime Prism speech-to-speech MLLM vendor, sent as
// mllm.vendor "rime".
type RimePrism struct {
	options RimePrismOptions
}

// NewRimePrism creates a Rime Prism MLLM configuration. It panics if APIKey is
// empty or whitespace-only.
func NewRimePrism(opts RimePrismOptions) *RimePrism {
	if strings.TrimSpace(opts.APIKey) == "" {
		panic("RimePrism requires APIKey")
	}
	if strings.TrimSpace(opts.URL) == "" {
		opts.URL = RimePrismURL
	}
	return &RimePrism{options: opts}
}

// ToConfig returns the Rime Prism configuration.
func (r *RimePrism) ToConfig() map[string]interface{} {
	o := r.options
	params := make(map[string]interface{}, len(o.Params)+1)
	for k, v := range o.Params {
		params[k] = v
	}
	if strings.TrimSpace(o.Voice) != "" {
		params["voice"] = o.Voice
	} else if v, ok := o.Params["voice"].(string); !ok || strings.TrimSpace(v) == "" {
		params["voice"] = RimePrismDefaultVoice
	}

	turnDetection := o.TurnDetection
	if turnDetection == nil {
		mode := Agora.MllmTurnDetectionModeServerVad
		turnDetection = &Agora.MllmTurnDetection{Mode: &mode}
	}

	config := map[string]interface{}{
		"vendor":         string(MllmVendorRime),
		"api_key":        o.APIKey,
		"url":            o.URL,
		"params":         params,
		"turn_detection": turnDetection,
	}
	addMllmTools(config, o.Tools, o.McpServers)
	return config
}
