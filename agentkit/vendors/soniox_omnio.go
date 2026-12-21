package vendors

import (
	"strings"

	Agora "github.com/AgoraIO/agora-agents-go/v3"
)

// Soniox Omnio defaults.
const (
	// MllmVendorSoniox is the mllm.vendor value for Soniox Omnio. The generated
	// MllmVendor enum does not list it yet, so the agent kit defines it here.
	MllmVendorSoniox Agora.MllmVendor = "soniox"
	// SonioxOmnioURL is the Soniox Omnio WebSocket endpoint.
	SonioxOmnioURL = "wss://interactions-rt.soniox.com/v1/interactions-websocket"
	// SonioxOmnioModelV1 is the Soniox Omnio v1 model ID (default).
	SonioxOmnioModelV1 = "omnio-v1"
	// SonioxOmnioDefaultVoice is the voice used when Voice is empty.
	SonioxOmnioDefaultVoice = "Emma"
)

// SonioxOmnioOptions configures the Soniox Omnio speech-to-speech MLLM, an
// early access provider for ephemeral RTC sessions. Set instructions, messages
// and the greeting on the agent.
//
// Omnio decides the end of each turn itself, so there is no TurnDetection or
// InputAudioTranscription option, and Params must not contain
// turn_detection or input_audio_transcription.
type SonioxOmnioOptions struct {
	// APIKey is the Soniox API key (required).
	APIKey string
	// Voice defaults to SonioxOmnioDefaultVoice ("Emma") when empty or
	// whitespace-only.
	Voice string
	// Model defaults to SonioxOmnioModelV1 ("omnio-v1") when empty or
	// whitespace-only.
	Model string
	// URL defaults to SonioxOmnioURL when empty or whitespace-only.
	URL string
	// SingleLanguage keeps the whole call in the initial language.
	SingleLanguage *bool
	// InitialLanguage is the language code the call starts in, for example "en".
	InitialLanguage string
	// LanguageHints lists language codes the caller is expected to speak.
	LanguageHints []string
	// Speed sets the speaking rate. Soniox accepts 0.7 to 1.3 and rejects other
	// values; the SDK does not check the range.
	Speed *float64
	// Params holds extra provider parameters, sent unchanged. Typed options win
	// on conflict. Use it for other Soniox Omnio session fields, for example
	// timezone, recognition_context, max_duration_ms or
	// voice_isolation_enabled. Soniox ignores fields it does not recognise.
	Params map[string]interface{}
	// Tools configures inline REST tools exposed to Soniox Omnio.
	Tools []*Agora.LlmTool
	// McpServers configures MCP servers available to Soniox Omnio.
	McpServers []*Agora.McpServer
}

// SonioxOmnio is the Soniox Omnio speech-to-speech MLLM vendor, sent as
// mllm.vendor "soniox".
type SonioxOmnio struct {
	options SonioxOmnioOptions
}

// NewSonioxOmnio creates a Soniox Omnio MLLM configuration.
// It panics if APIKey is empty or whitespace-only, or if Params contains
// turn_detection or input_audio_transcription.
func NewSonioxOmnio(opts SonioxOmnioOptions) *SonioxOmnio {
	if strings.TrimSpace(opts.APIKey) == "" {
		panic("SonioxOmnio requires APIKey")
	}
	if _, ok := opts.Params["turn_detection"]; ok {
		panic("SonioxOmnio does not support params.turn_detection; Omnio handles turn-taking itself")
	}
	if _, ok := opts.Params["input_audio_transcription"]; ok {
		panic("SonioxOmnio does not support params.input_audio_transcription; Omnio transcribes the caller with its own model")
	}
	if strings.TrimSpace(opts.Voice) == "" {
		opts.Voice = SonioxOmnioDefaultVoice
	}
	if strings.TrimSpace(opts.Model) == "" {
		opts.Model = SonioxOmnioModelV1
	}
	if strings.TrimSpace(opts.URL) == "" {
		opts.URL = SonioxOmnioURL
	}
	return &SonioxOmnio{options: opts}
}

// ToConfig returns the Soniox Omnio configuration.
func (s *SonioxOmnio) ToConfig() map[string]interface{} {
	o := s.options
	params := make(map[string]interface{}, len(o.Params)+6)
	for k, v := range o.Params {
		params[k] = v
	}
	params["model"] = o.Model
	params["voice"] = o.Voice
	if o.SingleLanguage != nil {
		params["single_language"] = *o.SingleLanguage
	}
	if o.InitialLanguage != "" {
		params["initial_language"] = o.InitialLanguage
	}
	if o.LanguageHints != nil {
		params["language_hints"] = o.LanguageHints
	}
	if o.Speed != nil {
		params["speed"] = *o.Speed
	}

	config := map[string]interface{}{
		"vendor":  string(MllmVendorSoniox),
		"api_key": o.APIKey,
		"url":     o.URL,
		"params":  params,
	}
	addMllmTools(config, o.Tools, o.McpServers)
	return config
}
