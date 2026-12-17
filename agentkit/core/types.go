package core

import Agora "github.com/AgoraIO/agora-agents-go/v2"

type Profile string

const (
	ProfileGlobal Profile = "global"
	ProfileCN     Profile = "cn"
)

// CredentialMode identifies how credentials are supplied to a provider.
type CredentialMode string

const (
	// CredentialModeManaged uses credentials managed by Agora.
	CredentialModeManaged CredentialMode = "managed"
	// CredentialModeBYOK uses credentials supplied by the caller.
	CredentialModeBYOK CredentialMode = "byok"
)

// SilenceConfig prompts the participant after 0–60000 ms of silence.
type SilenceConfig struct {
	TimeoutMs int           `json:"timeout_ms"`
	Action    SilenceAction `json:"action"`
	Content   string        `json:"content"`
}
type SilenceAction string

type SessionParams struct {
	Speak              *SpeakConfig                                               `json:"speak,omitempty"`
	FarewellConfig     *FarewellConfig                                            `json:"farewell_config,omitempty"`
	DataChannel        *ParametersDataChannel                                     `json:"data_channel,omitempty"`
	EnableMetrics      *bool                                                      `json:"enable_metrics,omitempty"`
	EnableErrorMessage *bool                                                      `json:"enable_error_message,omitempty"`
	AudioScenario      *Agora.StartAgentsRequestPropertiesParametersAudioScenario `json:"audio_scenario,omitempty"`
	OptOut             *bool                                                      `json:"opt_out,omitempty"`
}

// TurnDetectionConfig describes v3 speech boundaries. Language sets pipeline.asr.language.
type TurnDetectionConfig struct {
	Language        *Agora.AsrLanguage   `json:"language,omitempty"`
	SpeechThreshold *float64             `json:"speech_threshold,omitempty"`
	StartOfSpeech   *StartOfSpeechConfig `json:"start_of_speech,omitempty"`
	EndOfSpeech     *EndOfSpeechConfig   `json:"end_of_speech,omitempty"`
	Interruption    *TurnInterruption    `json:"interruption,omitempty"`
}
type StartOfSpeechConfig struct {
	Type                        StartOfSpeechMode `json:"type"`
	InterruptDurationMs         *int              `json:"interrupt_duration_ms,omitempty"`
	SpeakingInterruptDurationMs *int              `json:"speaking_interrupt_duration_ms,omitempty"`
	PrefixPaddingMs             *int              `json:"prefix_padding_ms,omitempty"`
}
type EndOfSpeechConfig struct {
	Type              EndOfSpeechMode `json:"type"`
	SilenceDurationMs *int            `json:"silence_duration_ms,omitempty"`
	MaxWaitMs         *int            `json:"max_wait_ms,omitempty"`
	PauseStateEnabled *bool           `json:"pause_state_enabled,omitempty"`
}
type TurnInterruption struct {
	Mode     string   `json:"mode"`
	Keywords []string `json:"keywords,omitempty"`
	WhenOff  string   `json:"when_off,omitempty"`
}
type StartOfSpeechMode string
type EndOfSpeechMode string
type (
	SalConfig          = Agora.StartAgentsRequestPropertiesSal
	SalMode            = Agora.StartAgentsRequestPropertiesSalSalMode
	AdvancedFeatures   = Agora.StartAgentsRequestPropertiesAdvancedFeatures
	SessionParamsInput = SessionParams
	SpeakConfig        = Agora.StartAgentsRequestPropertiesParametersSpeak
	ParametersSpeak    = SpeakConfig
	GeofenceConfig     = Agora.StartAgentsRequestPropertiesGeofence
	RtcConfig          = Agora.StartAgentsRequestPropertiesRtc
	FillerWordsConfig  = Agora.StartAgentsRequestPropertiesFillerWords
)

type (
	McpServersItem = map[string]interface{}
)

type (
	FarewellConfig        = Agora.StartAgentsRequestPropertiesParametersFarewellConfig
	ParametersDataChannel = Agora.StartAgentsRequestPropertiesParametersDataChannel
)

type ParametersAudioScenario string

const (
	ParametersAudioScenarioDefault  ParametersAudioScenario = "default"
	ParametersAudioScenarioChorus   ParametersAudioScenario = "chorus"
	ParametersAudioScenarioAIServer ParametersAudioScenario = "aiserver"
)

type (
	GeofenceArea        = Agora.StartAgentsRequestPropertiesGeofenceArea
	GeofenceExcludeArea = Agora.StartAgentsRequestPropertiesGeofenceExcludeArea
)

type (
	LlmConfig               = Agora.Llm
	MllmConfig              = Agora.Mllm
	MllmTurnDetectionConfig = Agora.MllmTurnDetection
	MllmTurnDetectionMode   = Agora.MllmTurnDetectionMode
	AsrConfig               = Agora.Asr
	RtzrAsr                 = Agora.RtzrAsr
	RtzrAsrParams           = Agora.RtzrAsrParams
	SttConfig               = AsrConfig
	LlmStyle                = Agora.LlmStyle
	SttVendor               = string
	MllmVendor              = Agora.MllmVendor
	AvatarVendor            = Agora.StartAgentsRequestPropertiesAvatarVendor
	AgentConfig             = Agora.StartAgentsRequestProperties
	AgentConfigUpdate       = Agora.UpdateAgentsRequestProperties
	SessionInfo             = Agora.GetAgentsResponse
	SessionListResponse     = Agora.ListAgentsResponse
	SessionSummary          = Agora.ListAgentsResponseDataListItem
	SessionStatus           = Agora.ListAgentsResponseDataListItemStatus
	ConversationHistory     = Agora.GetHistoryAgentsResponse
	ConversationTurn        = Agora.GetHistoryAgentsResponseContentsItem
	ConversationRole        = Agora.GetHistoryAgentsResponseContentsItemRole
	ConversationTurns       = Agora.GetTurnsAgentsResponse
	ConversationSessionTurn = Agora.GetTurnsAgentsResponseTurnsItem
	ThinkResponse           = Agora.AgentThinkAgentManagementResponse
	ThinkOnListeningAction  = Agora.AgentThinkAgentManagementRequestOnListeningAction
	ThinkOnThinkingAction   = Agora.AgentThinkAgentManagementRequestOnThinkingAction
	ThinkOnSpeakingAction   = Agora.AgentThinkAgentManagementRequestOnSpeakingAction
	SpeakPriority           = Agora.SpeakAgentsRequestPriority
	Labels                  = map[string]string
	TtsConfig               = Agora.Tts
	AvatarConfig            = Agora.StartAgentsRequestPropertiesAvatar
)

type (
	FillerWordsTrigger                     = Agora.StartAgentsRequestPropertiesFillerWordsTrigger
	FillerWordsTriggerFixedTimeConfig      = Agora.StartAgentsRequestPropertiesFillerWordsTriggerFixedTimeConfig
	FillerWordsContent                     = Agora.StartAgentsRequestPropertiesFillerWordsContent
	FillerWordsContentMode                 = Agora.StartAgentsRequestPropertiesFillerWordsContentMode
	FillerWordsContentStaticConfig         = Agora.StartAgentsRequestPropertiesFillerWordsContentStaticConfig
	FillerWordsContentSelectionRule        = Agora.StartAgentsRequestPropertiesFillerWordsContentStaticConfigSelectionRule
	FillerWordsContentGeneratedConfig      = Agora.StartAgentsRequestPropertiesFillerWordsContentGeneratedConfig
	FillerWordsContentGeneratedLlmProvider = Agora.StartAgentsRequestPropertiesFillerWordsContentGeneratedConfigLlmProvider
)

type (
	LlmTool                   = Agora.LlmTool
	LlmToolFunction           = Agora.LlmToolFunction
	LlmToolFunctionParameters = Agora.LlmToolFunctionParameters
	LlmToolExecution          = Agora.LlmToolExecution
	LlmToolExecutionMode      = Agora.LlmToolExecutionMode
	LlmToolServer             = Agora.LlmToolServer
	LlmToolServerMethod       = Agora.LlmToolServerMethod
	McpServer                 = Agora.McpServer
)
