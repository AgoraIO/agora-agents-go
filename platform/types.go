// Package platform exposes the hand-maintained Conversational AI Platform REST API resources.
// Its wire contract is checked against the repository-root openapi.json snapshot;
// it is not produced by the Fern generator. The module's /v2 suffix is the Go
// module major version, not the REST API version.
package platform

import (
	"encoding/json"
	"net/http"
)

const (
	SessionStatusIdle     = "idle"
	SessionStatusStarting = "starting"
	SessionStatusRunning  = "running"
	SessionStatusStopping = "stopping"
	SessionStatusStopped  = "stopped"
	SessionStatusFailed   = "failed"

	ActionIfBusyInterrupt = "interrupt"
	ActionIfBusyQueue     = "queue"
	ActionIfBusyDrop      = "drop"
	ActionIfBusyMerge     = "merge"

	ActionInterruptionInherit = "inherit"
	ActionInterruptionOff     = "off"

	RealtimeSensitivityHigh = "high"
	RealtimeSensitivityLow  = "low"
)

// Response retains headers such as ETag and Agora-Request-Id alongside a body.
type Response[T any] struct {
	Body T
	// Header is a detached copy of all response headers.
	Header     http.Header
	ETag       string
	RequestID  string
	StatusCode int

	raw []byte // response body, kept for ContractViolation
}

type Page[T any] struct {
	Data struct {
		Count int `json:"count"`
		List  []T `json:"list"`
	} `json:"data"`
	HasMore    bool    `json:"has_more"`
	NextCursor *string `json:"next_cursor"`
}

type ListOptions struct {
	Limit  int
	Cursor string
	Order  string
}

type VariableDefinition struct {
	Type        string `json:"type,omitempty"`
	Required    bool   `json:"required,omitempty"`
	Options     []any  `json:"options,omitempty"`
	Extract     bool   `json:"extract,omitempty"`
	Description string `json:"description,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type Greeting struct {
	Mode    string `json:"mode"`
	On      string `json:"on,omitempty"`
	DelayMs *int   `json:"delay_ms,omitempty"`
	Text    string `json:"text"`
}

// ProviderModule keeps provider-specific params open while typing the stable
// credential envelope. Values returned by the API omit write-only credential fields.
type ProviderModule struct {
	Vendor           string            `json:"vendor"`
	Credential       *Credential       `json:"credential,omitempty"`
	URL              string            `json:"url,omitempty"`
	Model            string            `json:"model,omitempty"`
	Style            string            `json:"style,omitempty"`
	Language         string            `json:"language,omitempty"`
	Enabled          *bool             `json:"enabled,omitempty"`
	Params           map[string]any    `json:"params,omitempty"`
	Headers          map[string]string `json:"headers,omitempty"`
	InputModalities  []string          `json:"input_modalities,omitempty"`
	OutputModalities []string          `json:"output_modalities,omitempty"`
	MaxHistory       *int              `json:"max_history,omitempty"`
	FailureMessage   string            `json:"failure_message,omitempty"`
	MCPServers       []map[string]any  `json:"mcp_servers,omitempty"`
	Tools            []map[string]any  `json:"tools,omitempty"`
	SkipPatterns     []string          `json:"skip_patterns,omitempty"`
}
type Credential struct {
	Mode   string            `json:"mode"`
	Fields map[string]string `json:"fields,omitempty"`
}

// Pipeline holds the active cascaded or realtime pipeline and its provider modules.
// Extra provider-specific fields can be supplied in the maps without losing typing
// of the stable top-level shape. Omit Pipeline (nil) on create to use the managed
// default pipeline; never send null or an empty object.
type Pipeline struct {
	MLLM          map[string]any `json:"mllm,omitempty"`
	Mode          string         `json:"mode"`
	ASR           map[string]any `json:"asr,omitempty"`
	LLM           map[string]any `json:"llm,omitempty"`
	TTS           map[string]any `json:"tts,omitempty"`
	Avatar        map[string]any `json:"avatar,omitempty"`
	TurnDetection map[string]any `json:"turn_detection,omitempty"`
	SilenceConfig map[string]any `json:"silence_config,omitempty"`
}

// SilenceConfig prompts a participant after a period of silence.
type SilenceConfig struct {
	Enabled   bool   `json:"enabled"`
	TimeoutMS int    `json:"timeout_ms"`
	Action    string `json:"action"`
	Content   string `json:"content"`
}

// RealtimeServerVad configures provider server-side VAD for a realtime pipeline.
// StartOfSpeechSensitivity and EndOfSpeechSensitivity accept "high" or "low" (Gemini/Vertex AI).
type RealtimeServerVad struct {
	Type                     string   `json:"type"`
	Threshold                *float64 `json:"threshold,omitempty"`
	PrefixPaddingMS          *int     `json:"prefix_padding_ms,omitempty"`
	SilenceDurationMS        *int     `json:"silence_duration_ms,omitempty"`
	IdleTimeoutMS            *int     `json:"idle_timeout_ms,omitempty"`
	StartOfSpeechSensitivity string   `json:"start_of_speech_sensitivity,omitempty"`
	EndOfSpeechSensitivity   string   `json:"end_of_speech_sensitivity,omitempty"`
}

func (v RealtimeServerVad) MarshalJSON() ([]byte, error) {
	type wire RealtimeServerVad
	out := wire(v)
	if out.Type == "" {
		out.Type = "server_vad"
	}
	return json.Marshal(out)
}

// RealtimeSemanticVad configures semantic VAD for OpenAI Realtime / Azure OpenAI.
type RealtimeSemanticVad struct {
	Type      string `json:"type"`
	Eagerness string `json:"eagerness,omitempty"`
}

func (v RealtimeSemanticVad) MarshalJSON() ([]byte, error) {
	type wire RealtimeSemanticVad
	out := wire(v)
	if out.Type == "" {
		out.Type = "semantic_vad"
	}
	return json.Marshal(out)
}

// RealtimeAgoraVad configures Agora VAD for a realtime pipeline.
type RealtimeAgoraVad struct {
	Type                        string   `json:"type"`
	Threshold                   *float64 `json:"threshold,omitempty"`
	InterruptDurationMS         *int     `json:"interrupt_duration_ms,omitempty"`
	SpeakingInterruptDurationMs *int     `json:"speaking_interrupt_duration_ms,omitempty"`
	PrefixPaddingMS             *int     `json:"prefix_padding_ms,omitempty"`
	SilenceDurationMS           *int     `json:"silence_duration_ms,omitempty"`
}

// AgoraVad aliases RealtimeAgoraVad for concise construction.
type AgoraVad = RealtimeAgoraVad

func (v RealtimeAgoraVad) MarshalJSON() ([]byte, error) {
	type wire RealtimeAgoraVad
	out := wire(v)
	if out.Type == "" {
		out.Type = "agora_vad"
	}
	return json.Marshal(out)
}

// RealtimeTurnDetection represents the active realtime turn_detection union
// ("server_vad", "semantic_vad", or "agora_vad") placed on RealtimePipeline.TurnDetection.
type RealtimeTurnDetection struct {
	Type                        string   `json:"type"`
	Threshold                   *float64 `json:"threshold,omitempty"`
	InterruptDurationMS         *int     `json:"interrupt_duration_ms,omitempty"`
	SpeakingInterruptDurationMs *int     `json:"speaking_interrupt_duration_ms,omitempty"`
	PrefixPaddingMS             *int     `json:"prefix_padding_ms,omitempty"`
	SilenceDurationMS           *int     `json:"silence_duration_ms,omitempty"`
	IdleTimeoutMS               *int     `json:"idle_timeout_ms,omitempty"`
	StartOfSpeechSensitivity    string   `json:"start_of_speech_sensitivity,omitempty"`
	EndOfSpeechSensitivity      string   `json:"end_of_speech_sensitivity,omitempty"`
	Eagerness                   string   `json:"eagerness,omitempty"`
}

// MllmHTTPOptions configures Gemini Developer API HTTP options (api_version: "v1beta").
type MllmHTTPOptions struct {
	APIVersion string `json:"api_version"`
}

// MllmInputAudioTranscription configures OpenAI Realtime / Azure user captions.
type MllmInputAudioTranscription struct {
	Model    string `json:"model,omitempty"`
	Language string `json:"language,omitempty"`
	Prompt   string `json:"prompt,omitempty"`
}

// SessionMllmParams holds live-updatable provider settings for a running realtime model.
type SessionMllmParams struct {
	Voice                   string                       `json:"voice,omitempty"`
	Language                string                       `json:"language,omitempty"`
	InputAudioTranscription *MllmInputAudioTranscription `json:"input_audio_transcription,omitempty"`
	TranscribeUser          *bool                        `json:"transcribe_user,omitempty"`
	TranscribeAgent         *bool                        `json:"transcribe_agent,omitempty"`
	TranscriptionMode       string                       `json:"transcription_mode,omitempty"`
	ThinkingLevel           string                       `json:"thinking_level,omitempty"`
	MediaResolution         string                       `json:"media_resolution,omitempty"`
	AffectiveDialog         *bool                        `json:"affective_dialog,omitempty"`
	ProactiveAudio          *bool                        `json:"proactive_audio,omitempty"`
	Temperature             *float64                     `json:"temperature,omitempty"`
	Speed                   *float64                     `json:"speed,omitempty"`
	MaxTokens               *int                         `json:"max_tokens,omitempty"`
	MaxOutputTokens         any                          `json:"max_output_tokens,omitempty"`
	SampleRate              *int                         `json:"sample_rate,omitempty"`
}

// ToMap converts SessionMllmParams into a map suitable for SessionRealtimePatch.Params.
func (p SessionMllmParams) ToMap() (map[string]any, error) {
	return structToAnyMap(p)
}

// MllmParams holds provider settings for a realtime model at creation time.
type MllmParams struct {
	Voice                   string                       `json:"voice,omitempty"`
	Language                string                       `json:"language,omitempty"`
	InputAudioTranscription *MllmInputAudioTranscription `json:"input_audio_transcription,omitempty"`
	TranscribeUser          *bool                        `json:"transcribe_user,omitempty"`
	TranscribeAgent         *bool                        `json:"transcribe_agent,omitempty"`
	TranscriptionMode       string                       `json:"transcription_mode,omitempty"`
	ThinkingLevel           string                       `json:"thinking_level,omitempty"`
	MediaResolution         string                       `json:"media_resolution,omitempty"`
	AffectiveDialog         *bool                        `json:"affective_dialog,omitempty"`
	ProactiveAudio          *bool                        `json:"proactive_audio,omitempty"`
	Temperature             *float64                     `json:"temperature,omitempty"`
	Speed                   *float64                     `json:"speed,omitempty"`
	MaxTokens               *int                         `json:"max_tokens,omitempty"`
	MaxOutputTokens         any                          `json:"max_output_tokens,omitempty"`
	SampleRate              *int                         `json:"sample_rate,omitempty"`
	ProjectID               string                       `json:"project_id,omitempty"`
	Location                string                       `json:"location,omitempty"`
	TranslateTo             string                       `json:"translate_to,omitempty"`
	EchoTargetLanguage      *bool                        `json:"echo_target_language,omitempty"`
	HttpOptions             *MllmHTTPOptions             `json:"http_options,omitempty"`
	Extra                   map[string]any               `json:"-"`
}

func (p MllmParams) MarshalJSON() ([]byte, error) {
	type wire MllmParams
	base, err := structToAnyMap(wire(p))
	if err != nil {
		return nil, err
	}
	if base == nil {
		base = map[string]any{}
	}
	for k, v := range p.Extra {
		if _, exists := base[k]; !exists {
			base[k] = v
		}
	}
	return json.Marshal(base)
}

// Mllm configures the realtime speech-to-speech model stage.
// TurnDetection and SilenceConfig live on RealtimePipeline, not under Mllm.
type Mllm struct {
	Vendor           string            `json:"vendor"`
	Model            string            `json:"model,omitempty"`
	Credential       *Credential       `json:"credential,omitempty"`
	URL              string            `json:"url,omitempty"`
	Headers          map[string]string `json:"headers,omitempty"`
	MaxHistory       *int              `json:"max_history,omitempty"`
	Params           any               `json:"params,omitempty"`
	InputModalities  []string          `json:"input_modalities,omitempty"`
	OutputModalities []string          `json:"output_modalities,omitempty"`
	Tools            []map[string]any  `json:"tools,omitempty"`
	MCPServers       []map[string]any  `json:"mcp_servers,omitempty"`
}

// CascadedPipeline is the cascaded variant of the active-pipeline union.
type CascadedPipeline struct {
	Mode          string         `json:"mode"`
	ASR           map[string]any `json:"asr,omitempty"`
	LLM           map[string]any `json:"llm,omitempty"`
	TTS           map[string]any `json:"tts,omitempty"`
	Avatar        map[string]any `json:"avatar,omitempty"`
	TurnDetection map[string]any `json:"turn_detection,omitempty"`
	SilenceConfig map[string]any `json:"silence_config,omitempty"`
}

func (c CascadedPipeline) MarshalJSON() ([]byte, error) {
	type wire CascadedPipeline
	out := wire(c)
	if out.Mode == "" {
		out.Mode = "cascaded"
	}
	return json.Marshal(out)
}

// ToPipeline converts CascadedPipeline into a Pipeline value.
func (c CascadedPipeline) ToPipeline() *Pipeline {
	return &Pipeline{
		Mode:          "cascaded",
		ASR:           c.ASR,
		LLM:           c.LLM,
		TTS:           c.TTS,
		Avatar:        c.Avatar,
		TurnDetection: c.TurnDetection,
		SilenceConfig: c.SilenceConfig,
	}
}

// RealtimePipeline is the realtime variant of the active-pipeline union.
// TurnDetection and SilenceConfig live directly on RealtimePipeline, not under MLLM.
type RealtimePipeline struct {
	Mode          string         `json:"mode"`
	MLLM          any            `json:"mllm"`
	TurnDetection any            `json:"turn_detection,omitempty"`
	SilenceConfig any            `json:"silence_config,omitempty"`
	Avatar        map[string]any `json:"avatar,omitempty"`
}

func (r RealtimePipeline) MarshalJSON() ([]byte, error) {
	type wire RealtimePipeline
	out := wire(r)
	if out.Mode == "" {
		out.Mode = "realtime"
	}
	return json.Marshal(out)
}

// ToPipeline converts RealtimePipeline into a Pipeline value.
func (r RealtimePipeline) ToPipeline() (*Pipeline, error) {
	p := &Pipeline{Mode: "realtime", Avatar: r.Avatar}
	if r.MLLM != nil {
		m, err := structToAnyMap(r.MLLM)
		if err != nil {
			return nil, err
		}
		p.MLLM = m
	}
	if r.TurnDetection != nil {
		td, err := structToAnyMap(r.TurnDetection)
		if err != nil {
			return nil, err
		}
		p.TurnDetection = td
	}
	if r.SilenceConfig != nil {
		sc, err := structToAnyMap(r.SilenceConfig)
		if err != nil {
			return nil, err
		}
		p.SilenceConfig = sc
	}
	return p, nil
}

// AsCascaded returns the cascaded active-pipeline view when p.Mode == "cascaded".
func (p *Pipeline) AsCascaded() (*CascadedPipeline, bool) {
	if p == nil || p.Mode != "cascaded" {
		return nil, false
	}
	return &CascadedPipeline{
		Mode:          p.Mode,
		ASR:           p.ASR,
		LLM:           p.LLM,
		TTS:           p.TTS,
		Avatar:        p.Avatar,
		TurnDetection: p.TurnDetection,
		SilenceConfig: p.SilenceConfig,
	}, true
}

// AsRealtime returns the realtime active-pipeline view when p.Mode == "realtime".
func (p *Pipeline) AsRealtime() (*RealtimePipeline, bool) {
	if p == nil || p.Mode != "realtime" {
		return nil, false
	}
	return &RealtimePipeline{
		Mode:          p.Mode,
		MLLM:          p.MLLM,
		TurnDetection: p.TurnDetection,
		SilenceConfig: p.SilenceConfig,
		Avatar:        p.Avatar,
	}, true
}

func structToAnyMap(value any) (map[string]any, error) {
	if value == nil {
		return nil, nil
	}
	if m, ok := value.(map[string]any); ok {
		return m, nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(encoded, &out); err != nil {
		return nil, err
	}
	return out, nil
}

type AgentCreate struct {
	AgentName    string                        `json:"agent_name"`
	Instructions *string                       `json:"instructions,omitempty"`
	Messages     []Message                     `json:"messages,omitempty"`
	Greeting     any                           `json:"greeting,omitempty"`
	Variables    map[string]VariableDefinition `json:"variables,omitempty"`
	Pipeline     *Pipeline                     `json:"pipeline,omitempty"`
	FillerWords  any                           `json:"filler_words,omitempty"`
}

// AgentPatch is an RFC 7396 merge-patch object. Nil values clear fields.
type AgentPatch map[string]any
type Agent struct {
	AgentID      string                        `json:"agent_id"`
	CreateTS     int64                         `json:"create_ts"`
	UpdateTS     int64                         `json:"update_ts"`
	AgentName    string                        `json:"agent_name"`
	Instructions *string                       `json:"instructions"`
	Messages     []Message                     `json:"messages"`
	Greeting     json.RawMessage               `json:"greeting"`
	Variables    map[string]VariableDefinition `json:"variables"`
	Pipeline     json.RawMessage               `json:"pipeline"`
	FillerWords  json.RawMessage               `json:"filler_words"`
}
type AgentListItem struct {
	AgentID   string `json:"agent_id"`
	AgentName string `json:"agent_name"`
	CreateTS  int64  `json:"create_ts"`
	UpdateTS  int64  `json:"update_ts"`
}
type Deleted struct {
	Deleted bool `json:"deleted"`
}

type SecretCreate struct {
	Name    string            `json:"name"`
	Secrets map[string]string `json:"secrets"`
}
type SecretReplace struct {
	Secrets map[string]string `json:"secrets"`
}
type SecretUpdate struct {
	Secrets map[string]*string `json:"secrets"`
}
type SecretSet struct {
	Name     string      `json:"name"`
	Keys     []SecretKey `json:"keys"`
	CreateTS int64       `json:"create_ts"`
	UpdateTS int64       `json:"update_ts"`
}
type SecretKey struct {
	Key      string `json:"key"`
	CreateTS *int64 `json:"create_ts,omitempty"`
	UpdateTS *int64 `json:"update_ts,omitempty"`
}

// UnmarshalJSON accepts rollout-era key names and the launch metadata objects.
func (k *SecretKey) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		var key string
		if err := json.Unmarshal(data, &key); err != nil {
			return err
		}
		*k = SecretKey{Key: key}
		return nil
	}
	type wire SecretKey
	var value wire
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*k = SecretKey(value)
	return nil
}

type SecretKeyWrite struct {
	Value string `json:"value"`
}
type SecretKeyOptions struct {
	IfMatch     string
	IfNoneMatch string
}

type SipAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type SipTrunk struct {
	Name       *string   `json:"name,omitempty"`
	Hostname   string    `json:"hostname"`
	Port       *int      `json:"port,omitempty"`
	Transport  string    `json:"transport,omitempty"`
	Auth       *SipAuth  `json:"auth,omitempty"`
	AllowedIPs *[]string `json:"allowed_ips,omitempty"`
}

// TransferRule defines a SIP transfer rule for inbound, outbound, or campaign calls.
type TransferRule struct {
	Mode              string            `json:"mode,omitempty"`
	To                string            `json:"to"`
	Condition         string            `json:"condition"`
	MaxRingDurationMS *int              `json:"max_ring_duration_ms,omitempty"`
	Headers           map[string]string `json:"headers,omitempty"`
}

// InboundCallPolicy contains the supported inbound call controls.
type InboundCallPolicy struct {
	MaxCallDurationMS    *int                  `json:"max_call_duration_ms,omitempty"`
	MaxSilenceDurationMS *int                  `json:"max_silence_duration_ms,omitempty"`
	EndCall              *InboundEndCallPolicy `json:"end_call,omitempty"`
	TransferEnabled      *bool                 `json:"transfer_enabled,omitempty"`
	Transfer             []TransferRule        `json:"transfer,omitempty"`
}
type InboundEndCallPolicy = CampaignEndCallPolicy

type Inbound struct {
	AgentID    *string        `json:"agent_id"`
	CallPolicy map[string]any `json:"call_policy,omitempty"`
}
type NumberCreate struct {
	Number      string   `json:"number"`
	Description *string  `json:"description,omitempty"`
	SipTrunk    SipTrunk `json:"sip_trunk"`
	Inbound     *Inbound `json:"inbound,omitempty"`
}
type NumberPatch map[string]any
type Number struct {
	NumberID    string          `json:"number_id"`
	Number      string          `json:"number"`
	Description *string         `json:"description"`
	SipTrunk    json.RawMessage `json:"sip_trunk"`
	Inbound     json.RawMessage `json:"inbound"`
	CreateTS    int64           `json:"create_ts"`
}
type NumberListItem = Number

// Failure holds structured runtime failure details for sessions and campaigns.
type Failure struct {
	Code     string  `json:"code"`
	Provider *string `json:"provider,omitempty"`
	Message  string  `json:"message"`
	TS       int64   `json:"ts"`
}

type SessionAnalysis struct {
	Status     string         `json:"status"`
	SkipReason *string        `json:"skip_reason"`
	CompleteTS *int64         `json:"complete_ts"`
	Result     map[string]any `json:"result"`
	Error      *string        `json:"error"`
}
type Session struct {
	Analysis       *SessionAnalysis `json:"analysis,omitempty"`
	AgentSessionID string           `json:"agent_session_id"`
	CreateTS       int64            `json:"create_ts,omitempty"`
	// CreatedAt accepts the rollout-era response field. New responses use CreateTS.
	CreatedAt json.RawMessage   `json:"created_at,omitempty"`
	StartTS   *int64            `json:"start_ts"`
	AgentID   *string           `json:"agent_id"`
	Labels    map[string]string `json:"labels,omitempty"`
	Failure   *Failure          `json:"failure"`
	StopTS    *int64            `json:"stop_ts"`
	Status    string            `json:"status"`
	AgentName string            `json:"agent_name"`
	Message   *string           `json:"message,omitempty"`
}

// SpeakActionRequest speaks literal text without calling the LLM.
type SpeakActionRequest struct {
	Text         string `json:"text"`
	IfBusy       string `json:"if_busy,omitempty"`
	Interruption string `json:"interruption,omitempty"`
}

// InjectMessage is a user message submitted via POST .../sessions/{id}:inject.
type InjectMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// InjectBusyPolicy configures per-state handling when the agent is busy during :inject.
type InjectBusyPolicy struct {
	Listening string `json:"listening,omitempty"`
	Thinking  string `json:"thinking,omitempty"`
	Speaking  string `json:"speaking,omitempty"`
}

// InjectActionRequest submits one user message to generate a reply.
// IfBusy may be a string ("interrupt", "queue", "drop") or an InjectBusyPolicy (or *InjectBusyPolicy).
type InjectActionRequest struct {
	Messages     []InjectMessage `json:"messages"`
	IfBusy       any             `json:"if_busy,omitempty"`
	Interruption string          `json:"interruption,omitempty"`
}

// SessionActionReceipt confirms dispatch of :speak, :inject, or :interrupt.
type SessionActionReceipt struct {
	AgentSessionID string `json:"agent_session_id"`
	Channel        string `json:"channel"`
	StartTS        int64  `json:"start_ts"`
}

// History message roles.
const (
	HistoryRoleUser      = "user"
	HistoryRoleAssistant = "assistant"
)

// SessionHistory is the conversation history window returned by
// GET .../sessions/{agent_session_id}/history. Replace any previous view on
// each read rather than appending: the runtime can merge entries and omit
// older turns. Unknown response fields are ignored, so additive fields do not
// break decoding.
type SessionHistory struct {
	AgentSessionID string `json:"agent_session_id"`
	// Status is one of the SessionStatus* values. Live runtime reads return
	// running; future releases may also return retained history for stopped
	// or failed sessions.
	Status string `json:"status"`
	// StartTS is the session creation time in Unix seconds, when available.
	StartTS *int64 `json:"start_ts,omitempty"`
	// Items lists messages oldest first. It is empty, never nil, before the
	// first committed message.
	Items []HistoryMessage `json:"items"`
}

// HistoryMessage is a user or assistant message from the session
// conversation. Timing fields are set only when the runtime measured them.
type HistoryMessage struct {
	// Role is HistoryRoleUser or HistoryRoleAssistant.
	Role    string `json:"role"`
	Content string `json:"content"`
	// TurnID is the turn this message belongs to.
	TurnID *int `json:"turn_id,omitempty"`
	// SpeechStartedMs is when speech or playback started, in Unix milliseconds.
	SpeechStartedMs *int64 `json:"speech_started_ms,omitempty"`
	// SpeechEndedMs is when speech or playback ended, in Unix milliseconds.
	SpeechEndedMs *int64 `json:"speech_ended_ms,omitempty"`
	// AudioProcessingDelayMs is the measured audio processing delay for user
	// voice input, in milliseconds. 0 is a valid measurement; it is never set
	// on assistant messages.
	AudioProcessingDelayMs *int64 `json:"audio_processing_delay_ms,omitempty"`
}

// SessionPatch updates only a running session's RTC token and supported agent
// overrides. Pipeline params are complete replacements when supplied.
type SessionPatch struct {
	Transport *SessionTransportPatch `json:"transport,omitempty"`
	Agent     *SessionAgentPatch     `json:"agent,omitempty"`
}
type SessionTransportPatch struct {
	Token string `json:"token"`
}
type SessionAgentPatch struct {
	Overrides *SessionAgentOverridesPatch `json:"overrides,omitempty"`
}
type SessionAgentOverridesPatch struct {
	Messages *[]Message            `json:"messages,omitempty"`
	Pipeline *SessionPipelinePatch `json:"pipeline,omitempty"`
}

// SessionRealtimePatch distinguishes omitted fields from empty replacements.
type SessionRealtimePatch struct {
	Params   *map[string]any `json:"params,omitempty"`
	Messages *[]Message      `json:"messages,omitempty"`
}
type SessionPipelinePatch struct {
	MLLM *SessionRealtimePatch `json:"mllm,omitempty"`
	LLM  *SessionModulePatch   `json:"llm,omitempty"`
}
type SessionModulePatch struct {
	Params map[string]any `json:"params"`
}

func (p SessionModulePatch) MarshalJSON() ([]byte, error) {
	body := map[string]any{}
	if p.Params != nil {
		body["params"] = p.Params
	}
	return json.Marshal(body)
}

// SessionTransport describes the RTC connection associated with a session.
type SessionTransport struct {
	Type          string              `json:"type"`
	Channel       string              `json:"channel,omitempty"`
	Token         string              `json:"token,omitempty"`
	UID           string              `json:"uid,omitempty"`
	SubscribeUIDs []string            `json:"subscribe_uids,omitempty"`
	Encryption    *RTCEncryption      `json:"encryption,omitempty"`
	AudioScenario string              `json:"audio_scenario,omitempty"`
	Geofence      *Geofence           `json:"geofence,omitempty"`
	From          string              `json:"from,omitempty"`
	To            string              `json:"to,omitempty"`
	CallPolicy    *CampaignCallPolicy `json:"call_policy,omitempty"`
}

type RTCEncryption struct {
	Mode string `json:"mode"`
	Key  string `json:"key"`
	Salt string `json:"salt,omitempty"`
}

type Geofence struct {
	Area        string `json:"area"`
	ExcludeArea string `json:"exclude_area,omitempty"`
}

// SessionLifecycle contains optional session timeouts in milliseconds.
type SessionLifecycle struct {
	IdleTimeoutMS *int          `json:"idle_timeout_ms,omitempty"`
	MaxDurationMS *int          `json:"max_duration_ms,omitempty"`
	GracefulStop  *GracefulStop `json:"graceful_stop,omitempty"`
}

type GracefulStop struct {
	Enabled   bool `json:"enabled"`
	TimeoutMS *int `json:"timeout_ms,omitempty"`
}

type DataPolicy struct {
	Retention string `json:"retention,omitempty"`
}

// SessionStartRequest starts a session from an existing saved agent.
type SessionStartRequest struct {
	AgentID    string            `json:"agent_id"`
	Values     map[string]any    `json:"values,omitempty"`
	Labels     map[string]string `json:"labels,omitempty"`
	Transport  SessionTransport  `json:"transport"`
	Lifecycle  *SessionLifecycle `json:"lifecycle,omitempty"`
	DataPolicy *DataPolicy       `json:"data_policy,omitempty"`
}

// EphemeralAgent is an inline agent configuration that is not saved.
type EphemeralAgent struct {
	Instructions *string                       `json:"instructions,omitempty"`
	Messages     []Message                     `json:"messages,omitempty"`
	Greeting     any                           `json:"greeting,omitempty"`
	Variables    map[string]VariableDefinition `json:"variables,omitempty"`
	Pipeline     *Pipeline                     `json:"pipeline,omitempty"`
	FillerWords  any                           `json:"filler_words,omitempty"`
}

// SessionStartEphemeralRequest starts a session from an unsaved agent config.
type SessionStartEphemeralRequest struct {
	Labels     map[string]string `json:"labels,omitempty"`
	Agent      EphemeralAgent    `json:"agent"`
	Values     map[string]any    `json:"values,omitempty"`
	Transport  SessionTransport  `json:"transport"`
	Lifecycle  *SessionLifecycle `json:"lifecycle,omitempty"`
	DataPolicy *DataPolicy       `json:"data_policy,omitempty"`
}

type SessionWriteOptions struct {
	// ConvoAIToken is a combined ConvoAI and RTC token used when no authorization is configured.
	ConvoAIToken   string
	IdempotencyKey string
}
type SessionListOptions struct {
	ListOptions
	Channel       string
	Status        string
	Statuses      []string
	StartedAfter  *int64
	StartedBefore *int64
}

// UnmarshalJSON rejects removed preview fields instead of silently discarding
// them when a caller loads an agent configuration from JSON.
func (p *Pipeline) UnmarshalJSON(data []byte) error {
	if err := validatePreviewPipeline(json.RawMessage(data)); err != nil {
		return err
	}
	type wire Pipeline
	var decoded wire
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*p = Pipeline(decoded)
	return nil
}

func (p *SessionPipelinePatch) UnmarshalJSON(data []byte) error {
	if err := validatePreviewPipeline(json.RawMessage(data)); err != nil {
		return err
	}
	type wire SessionPipelinePatch
	var decoded wire
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*p = SessionPipelinePatch(decoded)
	return nil
}
