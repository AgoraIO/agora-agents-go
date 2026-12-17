package vendors

import (
	"encoding/json"
	"log"
	"net/url"
	"strings"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
)

type OpenAIRealtimeOptions struct {
	APIKey                  string
	Model                   string
	Voice                   string
	Instructions            string
	InputAudioTranscription map[string]interface{}
	URL                     string
	GreetingMessage         string
	FailureMessage          string
	InputModalities         []string
	OutputModalities        []string
	Messages                []map[string]interface{}
	Params                  map[string]interface{}
	// Tools configures inline REST tools exposed to OpenAI Realtime.
	Tools []*Agora.LlmTool
	// McpServers configures MCP servers available to OpenAI Realtime.
	McpServers    []*Agora.McpServer
	TurnDetection *Agora.MllmTurnDetection
}

type OpenAIRealtime struct {
	options OpenAIRealtimeOptions
}

// Fish Audio Realtime defaults.
const (
	// FishAudioRealtimeURL is the Fish Audio Realtime WebSocket endpoint.
	FishAudioRealtimeURL = "wss://api.fish.audio/v1/realtime"
	// FishAudioRealtimeModelMini is the Fish Realtime-1 Mini model ID.
	FishAudioRealtimeModelMini = "realtime-1-mini"
)

// IsFishAudioRealtimePreviewModel reports whether the model requires the Fish Audio preview endpoint.
func IsFishAudioRealtimePreviewModel(model string) bool {
	return model == FishAudioRealtimeModelMini
}

// FishAudioRealtimeOptions configures Fish Realtime-1 Mini (preview).
type FishAudioRealtimeOptions struct {
	// APIKey is the Fish Audio API key (required).
	APIKey string
	// Voice is the Fish voice ID (required).
	Voice string
	// Model defaults to FishAudioRealtimeModelMini.
	Model string
	// URL defaults to FishAudioRealtimeURL.
	URL              string
	Instructions     string
	GreetingMessage  string
	FailureMessage   string
	InputModalities  []string
	OutputModalities []string
	Messages         []map[string]interface{}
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
		Instructions:            opts.Instructions,
		InputAudioTranscription: transcription,
		URL:                     opts.URL,
		GreetingMessage:         opts.GreetingMessage,
		FailureMessage:          opts.FailureMessage,
		InputModalities:         opts.InputModalities,
		OutputModalities:        opts.OutputModalities,
		Messages:                opts.Messages,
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

// SonioxOmnioOptions configures the Soniox Omnio speech-to-speech MLLM.
// Agora serves Soniox Omnio through its preview endpoint.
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
	// Instructions is optional and is sent as a leading system message in
	// mllm.messages.
	Instructions    string
	GreetingMessage string
	FailureMessage  string
	// Messages is sent as mllm.messages, after the Instructions system message.
	// mllm.messages is omitted when both are empty.
	Messages []map[string]interface{}
	// SingleLanguage keeps the whole call in the initial language.
	SingleLanguage *bool
	// InitialLanguage is the language code the call starts in, for example "en".
	InitialLanguage string
	// LanguageHints lists language codes the caller is expected to speak.
	LanguageHints []string
	// Speed sets the speaking rate. Soniox accepts 0.7 to 1.3 and rejects other
	// values; the SDK does not check the range.
	Speed *float64
	// Params holds extra mllm.params entries, sent unchanged. Typed options win
	// on conflict. Use it for other Soniox Omnio session fields, for example
	// timezone, recognition_context, max_duration_ms or
	// voice_isolation_enabled. Soniox ignores fields it does not recognise.
	Params map[string]interface{}
	// Tools configures inline REST tools exposed to Soniox Omnio.
	Tools []*Agora.LlmTool
	// McpServers configures MCP servers available to Soniox Omnio.
	McpServers []*Agora.McpServer
}

// SonioxOmnio is the Soniox Omnio speech-to-speech MLLM vendor, served through
// Agora's preview endpoint. It is sent as mllm.vendor "soniox".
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

// ToConfig returns the Soniox Omnio mllm body (vendor "soniox").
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
	if o.GreetingMessage != "" {
		config["greeting_message"] = o.GreetingMessage
	}
	if o.FailureMessage != "" {
		config["failure_message"] = o.FailureMessage
	}
	var messages []map[string]interface{}
	if o.Instructions != "" {
		messages = append(messages, map[string]interface{}{"role": "system", "content": o.Instructions})
	}
	messages = append(messages, o.Messages...)
	if len(messages) > 0 {
		config["messages"] = messages
	}
	addMllmTools(config, o.Tools, o.McpServers)
	return config
}

func NewOpenAIRealtime(opts OpenAIRealtimeOptions) *OpenAIRealtime {
	if opts.APIKey == "" {
		panic("OpenAIRealtime requires APIKey")
	}
	if opts.Model == "" {
		opts.Model = "gpt-4o-realtime-preview"
	}
	if opts.URL == "" {
		opts.URL = "wss://api.openai.com/v1/realtime"
	}
	return &OpenAIRealtime{options: opts}
}

func (o *OpenAIRealtime) ToConfig() map[string]interface{} {
	// Match TS: build params when any nested field is set; explicit Params entries override.
	var params map[string]interface{}
	if o.options.Model != "" ||
		o.options.Params != nil ||
		o.options.Voice != "" ||
		o.options.Instructions != "" ||
		o.options.InputAudioTranscription != nil {
		params = map[string]interface{}{}
		if o.options.Model != "" {
			params["model"] = o.options.Model
		}
		for k, v := range o.options.Params {
			params[k] = v
		}
		if o.options.Voice != "" {
			params["voice"] = o.options.Voice
		}
		if o.options.Instructions != "" {
			params["instructions"] = o.options.Instructions
		}
		if o.options.InputAudioTranscription != nil {
			params["input_audio_transcription"] = o.options.InputAudioTranscription
		}
	}

	config := map[string]interface{}{
		"vendor":  "openai",
		"api_key": o.options.APIKey,
		"url":     o.options.URL,
	}
	if params != nil {
		config["params"] = params
	}

	if o.options.GreetingMessage != "" {
		config["greeting_message"] = o.options.GreetingMessage
	}
	if o.options.FailureMessage != "" {
		config["failure_message"] = o.options.FailureMessage
	}
	if o.options.InputModalities != nil {
		config["input_modalities"] = o.options.InputModalities
	}
	if o.options.OutputModalities != nil {
		config["output_modalities"] = o.options.OutputModalities
	}
	if o.options.Messages != nil {
		config["messages"] = o.options.Messages
	}
	addMllmTools(config, o.options.Tools, o.options.McpServers)
	if o.options.TurnDetection != nil {
		config["turn_detection"] = o.options.TurnDetection
	}

	return config
}

// OpenAIGPTLiveOptions configures GPT Live v3.
// Explicit options override Params. Unset tuning options retain provider defaults.
type OpenAIGPTLiveOptions struct {
	APIKey string
	URL    string
	// Deprecated: Use Prompt. Serialized as prompt; an explicit Prompt wins.
	Instructions     string
	GreetingMessage  string
	FailureMessage   string
	InputModalities  []string
	OutputModalities []string
	Messages         []map[string]interface{}
	// Tools configures inline REST tools exposed to GPT Live.
	Tools []*Agora.LlmTool
	// Deprecated: Use McpServerConfigs.
	McpServers []map[string]interface{}
	// McpServerConfigs configures typed MCP servers and takes precedence over McpServers.
	McpServerConfigs []*Agora.McpServer
	Params           map[string]interface{}
	// Deprecated: Unsupported in v3; setting this panics during ToConfig.
	InputAudioTranscription map[string]interface{}
	// Deprecated: Ignored with a warning; v3 performs endpointing internally.
	TurnDetection *Agora.MllmTurnDetection
	// Defaults to gpt-live-1.
	Model string
	// Output voice; provider default marin. Custom voice objects require PR #1522; use params after rollout.
	Voice string
	// Session instructions.
	Prompt string
	// Host when url is omitted; default wss://api.openai.com.
	BaseURL string
	// WebSocket path; default /v1/live/sessions.
	Path string
	// Optional OpenAI-Alpha selector for preview contracts. Omitted when empty.
	AlphaSelector string
	// Extra provider request headers as a JSON string; protocol headers win.
	Headers string
	// Assistant silence boundary in ms; provider default 600. Zero disables inference.
	OutputIdleEndMs *int
	// Caller silence boundary in ms; provider default 1500.
	InputIdleEndMs *int
	// Speech amplitude threshold on the 16-bit scale; provider default 50.
	OutputSilencePeak *int
	// Graph PCM sample rate; provider default 24000.
	OutputSampleRate *int
	// Initial audio cushion; provider default 0. Negative disables pacing.
	OutputBufferMs *int
	// Mic append batching in ms. Join default 0; extension class default 100.
	InputBatchMs *int
	// Advertise graph tools; provider default false. Does not control delegate built-ins.
	ToolEnabled *bool
	// Tool delegation mode; provider default responses. Fixed for the session.
	Delegation string
	// Tool delegate model; provider default gpt-5.6-sol.
	ResponsesModel string
	// Interrupt playback on caller speech; provider default false.
	InterruptOnUserTurn *bool
	// Unmodelled v3 session fields. Cannot override model, delegation, audio, instructions or input.
	SessionParams map[string]interface{}
}

// OpenAIGPTLive is the GPT Live v3 MLLM vendor.
type OpenAIGPTLive struct{ options OpenAIGPTLiveOptions }

func NewOpenAIGPTLive(opts OpenAIGPTLiveOptions) *OpenAIGPTLive {
	if opts.APIKey == "" {
		panic("OpenAIGPTLive requires APIKey")
	}
	return &OpenAIGPTLive{options: opts}
}

func (o *OpenAIGPTLive) ToConfig() map[string]interface{} {
	opts := o.options
	params := map[string]interface{}{
		"model": "gpt-live-1",
	}
	for k, v := range opts.Params {
		params[k] = v
	}
	if opts.Instructions != "" {
		params["prompt"] = opts.Instructions
	}
	if opts.Model != "" {
		params["model"] = opts.Model
	}
	if opts.Voice != "" {
		params["voice"] = opts.Voice
	}
	if opts.Prompt != "" {
		params["prompt"] = opts.Prompt
	}
	if opts.BaseURL != "" {
		params["base_url"] = opts.BaseURL
	}
	if opts.Path != "" {
		params["path"] = opts.Path
	}
	if opts.AlphaSelector != "" {
		params["alpha_selector"] = opts.AlphaSelector
	}
	if opts.Headers != "" {
		params["headers"] = opts.Headers
	}
	if opts.OutputIdleEndMs != nil {
		params["output_idle_end_ms"] = *opts.OutputIdleEndMs
	}
	if opts.InputIdleEndMs != nil {
		params["input_idle_end_ms"] = *opts.InputIdleEndMs
	}
	if opts.OutputSilencePeak != nil {
		params["output_silence_peak"] = *opts.OutputSilencePeak
	}
	if opts.OutputSampleRate != nil {
		params["output_sample_rate"] = *opts.OutputSampleRate
	}
	if opts.OutputBufferMs != nil {
		params["output_buffer_ms"] = *opts.OutputBufferMs
	}
	if opts.InputBatchMs != nil {
		params["input_batch_ms"] = *opts.InputBatchMs
	}
	if opts.ToolEnabled != nil {
		params["tool_enabled"] = *opts.ToolEnabled
	}
	if opts.Delegation != "" {
		params["delegation"] = opts.Delegation
	}
	if opts.ResponsesModel != "" {
		params["responses_model"] = opts.ResponsesModel
	}
	if opts.InterruptOnUserTurn != nil {
		params["interrupt_on_user_turn"] = *opts.InterruptOnUserTurn
	}
	if opts.SessionParams != nil {
		params["session_params"] = opts.SessionParams
	}
	if _, ok := params["input_audio_transcription"]; ok || opts.InputAudioTranscription != nil {
		panic("GPT Live v3 does not support input_audio_transcription")
	}
	if _, ok := params["turn_detection"]; ok || opts.TurnDetection != nil {
		log.Print("GPT Live v3 ignores turn_detection; endpointing is internal")
		delete(params, "turn_detection")
	}
	if mode, ok := params["delegation"]; ok && mode != "client" && mode != "responses" {
		panic("GPT Live delegation must be client or responses")
	}
	if raw, ok := params["headers"]; ok {
		value, ok := raw.(string)
		var headers map[string]interface{}
		if !ok || json.Unmarshal([]byte(value), &headers) != nil || headers == nil {
			panic("GPT Live headers must be a JSON object string")
		}
	}
	if raw, exists := params["session_params"]; exists {
		session, ok := raw.(map[string]interface{})
		if !ok {
			panic("GPT Live session_params must be an object")
		}
		for _, key := range []string{"model", "delegation", "audio", "instructions", "input"} {
			if _, ok := session[key]; ok {
				panic("GPT Live session_params cannot override " + key)
			}
		}
	}
	endpoint := opts.URL
	if endpoint == "" {
		base, path := "wss://api.openai.com", "/v1/live/sessions"
		if v, ok := params["base_url"].(string); ok {
			base = v
		}
		if v, ok := params["path"].(string); ok {
			path = v
		}
		endpoint = strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/")
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || (parsed.Scheme != "ws" && parsed.Scheme != "wss") || parsed.Hostname() == "" {
		panic("GPT Live url must be a full ws:// or wss:// endpoint")
	}
	if parsed.Hostname() == "api.openai.com" && parsed.Path == "/v1/live" {
		parsed.Path = "/v1/live/sessions"
		endpoint = parsed.String()
	}
	config := map[string]interface{}{
		"vendor":  "openai_gpt_live",
		"api_key": opts.APIKey,
		"url":     endpoint,
		"params":  params,
	}
	if opts.GreetingMessage != "" {
		config["greeting_message"] = opts.GreetingMessage
	}
	if opts.FailureMessage != "" {
		config["failure_message"] = opts.FailureMessage
	}
	if opts.InputModalities != nil {
		config["input_modalities"] = opts.InputModalities
	}
	if opts.OutputModalities != nil {
		config["output_modalities"] = opts.OutputModalities
	}
	if opts.Messages != nil {
		config["messages"] = opts.Messages
	}
	addMllmTools(config, opts.Tools, opts.McpServerConfigs)
	if opts.McpServerConfigs == nil && opts.McpServers != nil {
		config["mcp_servers"] = ensureMcpTransport(opts.McpServers)
	}
	return config
}

// AzureOpenAIRealtimeOptions configures Azure OpenAI Realtime MLLM.
type AzureOpenAIRealtimeOptions struct {
	APIKey           string
	URL              string
	Messages         []map[string]interface{}
	Instructions     string
	Model            string
	Voice            string
	OutputModalities []string
	MaxHistory       *int
	GreetingMessage  string
	// Tools configures inline REST tools exposed to Azure OpenAI Realtime.
	Tools []*Agora.LlmTool
	// McpServers configures MCP servers available to Azure OpenAI Realtime.
	McpServers    []*Agora.McpServer
	TurnDetection *Agora.MllmTurnDetection
}

// AzureOpenAIRealtime is the global Azure OpenAI Realtime MLLM vendor.
type AzureOpenAIRealtime struct {
	options AzureOpenAIRealtimeOptions
}

// NewAzureOpenAIRealtime creates an Azure OpenAI Realtime MLLM configuration.
func NewAzureOpenAIRealtime(opts AzureOpenAIRealtimeOptions) *AzureOpenAIRealtime {
	if opts.APIKey == "" {
		panic("AzureOpenAIRealtime requires APIKey")
	}
	if opts.URL == "" {
		panic("AzureOpenAIRealtime requires URL")
	}
	if opts.TurnDetection == nil {
		panic("AzureOpenAIRealtime requires TurnDetection")
	}
	return &AzureOpenAIRealtime{options: opts}
}

// ToConfig returns the Azure OpenAI Realtime configuration expected by the API.
func (a *AzureOpenAIRealtime) ToConfig() map[string]interface{} {
	var params map[string]interface{}
	if a.options.Model != "" || a.options.Voice != "" || a.options.Instructions != "" {
		params = map[string]interface{}{}
		if a.options.Model != "" {
			params["model"] = a.options.Model
		}
		if a.options.Voice != "" {
			params["voice"] = a.options.Voice
		}
		if a.options.Instructions != "" {
			params["instructions"] = a.options.Instructions
		}
	}

	config := map[string]interface{}{
		"vendor":         "azure",
		"api_key":        a.options.APIKey,
		"url":            a.options.URL,
		"turn_detection": a.options.TurnDetection,
	}
	if params != nil {
		config["params"] = params
	}
	if a.options.MaxHistory != nil {
		config["max_history"] = *a.options.MaxHistory
	}
	if a.options.GreetingMessage != "" {
		config["greeting_message"] = a.options.GreetingMessage
	}
	if a.options.OutputModalities != nil {
		config["output_modalities"] = a.options.OutputModalities
	}
	if a.options.Messages != nil {
		config["messages"] = a.options.Messages
	}
	addMllmTools(config, a.options.Tools, a.options.McpServers)
	return config
}

// XaiGrokOptions configures the xAI Grok MLLM vendor (mllm.vendor "xai").
// Future xAI ASR/TTS wrappers should be named XaiSTT and XaiTTS, not XaiRealtime.
type XaiGrokOptions struct {
	APIKey           string
	URL              string
	Voice            string
	Language         string
	SampleRate       *int
	GreetingMessage  string
	FailureMessage   string
	InputModalities  []string
	OutputModalities []string
	Messages         []map[string]interface{}
	Params           map[string]interface{}
	// Tools configures inline REST tools exposed to xAI Grok.
	Tools []*Agora.LlmTool
	// McpServers configures MCP servers available to xAI Grok.
	McpServers    []*Agora.McpServer
	TurnDetection *Agora.MllmTurnDetection
}

// XaiGrok is the xAI Grok MLLM vendor (mllm.vendor "xai").
type XaiGrok struct {
	options XaiGrokOptions
}

// NewXaiGrok creates an xAI Grok MLLM vendor.
func NewXaiGrok(opts XaiGrokOptions) *XaiGrok {
	if opts.APIKey == "" {
		panic("XaiGrok requires APIKey")
	}
	if opts.URL == "" {
		opts.URL = "wss://api.x.ai/v1/realtime"
	}
	return &XaiGrok{options: opts}
}

// XAIGrokOptions is deprecated.
//
// Deprecated: Use XaiGrokOptions instead.
type XAIGrokOptions = XaiGrokOptions

// XAIGrok is deprecated.
//
// Deprecated: Use XaiGrok instead.
type XAIGrok = XaiGrok

// NewXAIGrok is deprecated.
//
// Deprecated: Use NewXaiGrok instead.
func NewXAIGrok(opts XAIGrokOptions) *XAIGrok {
	return NewXaiGrok(opts)
}

func (x *XaiGrok) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for k, v := range x.options.Params {
		params[k] = v
	}
	if x.options.Voice != "" {
		params["voice"] = x.options.Voice
	}
	if x.options.Language != "" {
		params["language"] = x.options.Language
	}
	if x.options.SampleRate != nil {
		params["sample_rate"] = *x.options.SampleRate
	}

	config := map[string]interface{}{
		"vendor":  "xai",
		"api_key": x.options.APIKey,
		"url":     x.options.URL,
		"params":  params,
	}
	if x.options.GreetingMessage != "" {
		config["greeting_message"] = x.options.GreetingMessage
	}
	if x.options.FailureMessage != "" {
		config["failure_message"] = x.options.FailureMessage
	}
	if x.options.InputModalities != nil {
		config["input_modalities"] = x.options.InputModalities
	}
	if x.options.OutputModalities != nil {
		config["output_modalities"] = x.options.OutputModalities
	}
	if x.options.Messages != nil {
		config["messages"] = x.options.Messages
	}
	addMllmTools(config, x.options.Tools, x.options.McpServers)
	if x.options.TurnDetection != nil {
		config["turn_detection"] = x.options.TurnDetection
	}
	return config
}

type GeminiLiveOptions struct {
	APIKey string
	Model  string
	// ThinkingLevel is sent as params.thinking_level only for the
	// extended-thinking models (models/gemini-3.8-live-extended-thinking,
	// gemini-4-live and models/gemini-live-1), and omitted when empty.
	ThinkingLevel string
	// LanguageCodes is sent as params.language_codes for Gemini 3.8.
	LanguageCodes    []string
	URL              string
	Instructions     string
	Voice            string
	AffectiveDialog  *bool
	ProactiveAudio   *bool
	TranscribeAgent  *bool
	TranscribeUser   *bool
	HttpOptions      map[string]interface{}
	GreetingMessage  string
	FailureMessage   string
	InputModalities  []string
	OutputModalities []string
	Messages         []map[string]interface{}
	AdditionalParams map[string]interface{}
	// Tools configures inline REST tools exposed to Gemini Live.
	Tools []*Agora.LlmTool
	// McpServers configures MCP servers available to Gemini Live.
	McpServers    []*Agora.McpServer
	TurnDetection *Agora.MllmTurnDetection
	// TranslateTo is sent as params.translate_to whenever it is set, for any
	// model. It switches the gemini-4-live-translate preview model to speech
	// translation. Codes are a vendor allow-list that the SDK does not
	// validate: es and pt-BR work, es-ES does not. A rejected code closes the
	// session mid-stream with a 1007.
	TranslateTo string
	// EchoTargetLanguage is sent as params.echo_target_language whenever it is
	// set, for any model.
	EchoTargetLanguage *bool
}

type GeminiLive struct {
	options GeminiLiveOptions
}

func NewGeminiLive(opts GeminiLiveOptions) *GeminiLive {
	opts.APIKey = strings.TrimSpace(opts.APIKey)
	if opts.APIKey == "" {
		panic("GeminiLive requires APIKey")
	}
	opts.Model = strings.TrimSpace(opts.Model)
	if opts.Model == "" {
		opts.Model = GeminiLiveDefaultModel
	}
	if IsGeminiLiveDuplexModel(opts.Model) {
		panic("GeminiLive does not support " + opts.Model + "; it only works on the Interactions API. Use NewGeminiLiveDuplex")
	}
	switch opts.ThinkingLevel {
	case "", GeminiThinkingLevelLow, GeminiThinkingLevelMedium, GeminiThinkingLevelHigh:
	default:
		panic("GeminiLive ThinkingLevel must be low, medium, or high")
	}
	return &GeminiLive{options: opts}
}

func (g *GeminiLive) ToConfig() map[string]interface{} {
	if _, ok := lookupGeminiLiveModel(g.options.Model); ok {
		return buildGemini38Config(g.options)
	}
	params := map[string]interface{}{}
	for k, v := range g.options.AdditionalParams {
		params[k] = v
	}
	params["model"] = g.options.Model
	if g.options.Instructions != "" {
		params["instructions"] = g.options.Instructions
	}
	if g.options.Voice != "" {
		params["voice"] = g.options.Voice
	}
	if g.options.AffectiveDialog != nil {
		params["affective_dialog"] = *g.options.AffectiveDialog
	}
	if g.options.ProactiveAudio != nil {
		params["proactive_audio"] = *g.options.ProactiveAudio
	}
	if g.options.TranscribeAgent != nil {
		params["transcribe_agent"] = *g.options.TranscribeAgent
	}
	if g.options.TranscribeUser != nil {
		params["transcribe_user"] = *g.options.TranscribeUser
	}
	if g.options.HttpOptions != nil {
		params["http_options"] = g.options.HttpOptions
	}
	if g.options.TranslateTo != "" {
		params["translate_to"] = g.options.TranslateTo
	}
	if g.options.EchoTargetLanguage != nil {
		params["echo_target_language"] = *g.options.EchoTargetLanguage
	}

	config := map[string]interface{}{
		"vendor":  "gemini",
		"api_key": g.options.APIKey,
		"url":     g.options.URL,
		"params":  params,
	}
	if g.options.GreetingMessage != "" {
		config["greeting_message"] = g.options.GreetingMessage
	}
	if g.options.FailureMessage != "" {
		config["failure_message"] = g.options.FailureMessage
	}
	if g.options.InputModalities != nil {
		config["input_modalities"] = g.options.InputModalities
	}
	if g.options.OutputModalities != nil {
		config["output_modalities"] = g.options.OutputModalities
	}
	if g.options.Messages != nil {
		config["messages"] = g.options.Messages
	}
	addMllmTools(config, g.options.Tools, g.options.McpServers)
	if g.options.TurnDetection != nil {
		config["turn_detection"] = g.options.TurnDetection
	}
	return config
}

type VertexAIOptions struct {
	ProjectID           string
	Location            string
	Model               string
	URL                 string
	Voice               string
	AffectiveDialog     *bool
	ProactiveAudio      *bool
	TranscribeAgent     *bool
	TranscribeUser      *bool
	HttpOptions         map[string]interface{}
	Instructions        string
	Messages            []map[string]interface{}
	ADCredentialsString string
	AdditionalParams    map[string]interface{}
	GreetingMessage     string
	FailureMessage      string
	InputModalities     []string
	OutputModalities    []string
	// Tools configures inline REST tools exposed to Vertex AI.
	Tools []*Agora.LlmTool
	// McpServers configures MCP servers available to Vertex AI.
	McpServers    []*Agora.McpServer
	TurnDetection *Agora.MllmTurnDetection
}

type VertexAI struct {
	options VertexAIOptions
}

func NewVertexAI(opts VertexAIOptions) *VertexAI {
	if opts.ProjectID == "" {
		panic("VertexAI requires ProjectID")
	}
	if opts.ADCredentialsString == "" {
		panic("VertexAI requires ADCredentialsString")
	}
	if opts.Location == "" {
		opts.Location = "us-central1"
	}
	if opts.Model == "" {
		opts.Model = "gemini-2.0-flash-exp"
	}
	return &VertexAI{options: opts}
}

func (v *VertexAI) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for k, val := range v.options.AdditionalParams {
		params[k] = val
	}
	params["model"] = v.options.Model
	params["project_id"] = v.options.ProjectID
	params["location"] = v.options.Location
	params["adc_credentials_string"] = v.options.ADCredentialsString
	if v.options.Voice != "" {
		params["voice"] = v.options.Voice
	}
	if v.options.Instructions != "" {
		params["instructions"] = v.options.Instructions
	}
	if v.options.AffectiveDialog != nil {
		params["affective_dialog"] = *v.options.AffectiveDialog
	}
	if v.options.ProactiveAudio != nil {
		params["proactive_audio"] = *v.options.ProactiveAudio
	}
	if v.options.TranscribeAgent != nil {
		params["transcribe_agent"] = *v.options.TranscribeAgent
	}
	if v.options.TranscribeUser != nil {
		params["transcribe_user"] = *v.options.TranscribeUser
	}
	if v.options.HttpOptions != nil {
		params["http_options"] = v.options.HttpOptions
	}
	params["project_id"] = v.options.ProjectID
	params["location"] = v.options.Location
	params["adc_credentials_string"] = v.options.ADCredentialsString

	config := map[string]interface{}{
		"vendor": "vertexai",
		"url":    v.options.URL,
		"params": params,
	}
	if v.options.GreetingMessage != "" {
		config["greeting_message"] = v.options.GreetingMessage
	}
	if v.options.FailureMessage != "" {
		config["failure_message"] = v.options.FailureMessage
	}
	if v.options.InputModalities != nil {
		config["input_modalities"] = v.options.InputModalities
	}
	if v.options.OutputModalities != nil {
		config["output_modalities"] = v.options.OutputModalities
	}
	if v.options.Messages != nil {
		config["messages"] = v.options.Messages
	}
	addMllmTools(config, v.options.Tools, v.options.McpServers)
	if v.options.TurnDetection != nil {
		config["turn_detection"] = v.options.TurnDetection
	}

	return config
}

func addMllmTools(config map[string]interface{}, tools []*Agora.LlmTool, mcpServers []*Agora.McpServer) {
	if tools != nil {
		config["tools"] = tools
	}
	if mcpServers != nil {
		config["mcp_servers"] = mcpServers
	}
}
