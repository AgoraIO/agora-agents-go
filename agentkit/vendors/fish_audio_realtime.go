package vendors

import (
	Agora "github.com/AgoraIO/agora-agents-go/v3"
	"github.com/AgoraIO/agora-agents-go/v3/internal/preview"
)

// Fish Audio Realtime defaults.
const (
	// FishAudioRealtimeURL is the Fish Audio Realtime WebSocket endpoint.
	FishAudioRealtimeURL = "wss://api.fish.audio/v1/realtime"
	// FishAudioRealtimeModelMini is the Fish Realtime-1 Mini model ID.
	FishAudioRealtimeModelMini = "realtime-1-mini"
)

// IsFishAudioRealtimePreviewModel reports whether the model is an early access Fish Audio model.
func IsFishAudioRealtimePreviewModel(model string) bool {
	return preview.IsModel("mllm", "openai", model)
}

// FishAudioRealtimeOptions configures Fish Realtime-1 Mini, an early
// access provider for ephemeral RTC sessions. Set instructions, messages and
// the greeting on the agent.
type FishAudioRealtimeOptions struct {
	// APIKey is the Fish Audio API key (required).
	APIKey string
	// Voice is the Fish voice ID (required).
	Voice string
	// Model defaults to FishAudioRealtimeModelMini.
	Model string
	// URL defaults to FishAudioRealtimeURL.
	URL              string
	InputModalities  []string
	OutputModalities []string
	Params           map[string]interface{}
	Tools            []*Agora.LlmTool
	McpServers       []*Agora.McpServer
	TurnDetection    *Agora.MllmTurnDetection
}

// FishAudioRealtime is the Fish Realtime-1 Mini MLLM vendor. It speaks the
// OpenAI Realtime protocol and is sent as mllm.vendor "openai".
type FishAudioRealtime struct {
	inner *OpenAIRealtime
}

// NewFishAudioRealtime creates a Fish Realtime-1 Mini MLLM configuration.
// It panics if APIKey or Voice is empty.
func NewFishAudioRealtime(opts FishAudioRealtimeOptions) *FishAudioRealtime {
	if opts.APIKey == "" {
		panic("FishAudioRealtime requires APIKey")
	}
	if opts.Voice == "" {
		panic("FishAudioRealtime requires Voice")
	}
	if opts.Model == "" {
		opts.Model = FishAudioRealtimeModelMini
	}
	if opts.URL == "" {
		opts.URL = FishAudioRealtimeURL
	}
	// An empty input_audio_transcription object turns caller transcripts on.
	// Fish uses its own transcription model, so no model is sent. The Agora
	// start request needs the object present until product makes transcription
	// on by default. A value the caller supplies through Params is left alone.
	var transcription map[string]interface{}
	if _, ok := opts.Params["input_audio_transcription"]; !ok {
		transcription = map[string]interface{}{}
	}
	return &FishAudioRealtime{inner: NewOpenAIRealtime(OpenAIRealtimeOptions{
		APIKey:                  opts.APIKey,
		Model:                   opts.Model,
		Voice:                   opts.Voice,
		InputAudioTranscription: transcription,
		URL:                     opts.URL,
		InputModalities:         opts.InputModalities,
		OutputModalities:        opts.OutputModalities,
		Params:                  opts.Params,
		Tools:                   opts.Tools,
		McpServers:              opts.McpServers,
		TurnDetection:           opts.TurnDetection,
	})}
}

// ToConfig returns the OpenAI Realtime body (vendor "openai") for Fish.
func (f *FishAudioRealtime) ToConfig() map[string]interface{} {
	return f.inner.ToConfig()
}
