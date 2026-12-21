---
sidebar_position: 2
title: Agent Reference
description: Complete API reference for agentkit.Agent — functional options, methods, and ToProperties.
---

# Agent Reference

Package: `github.com/AgoraIO/agora-agents-go/v3/agentkit`

## NewAgent

<!-- snippet: fragment -->
```go
func NewAgent(client *AgoraClient, opts ...AgentOption) *Agent
```

Creates a new `Agent` bound to the provided `AgoraClient` and configured with the given functional options.

`client` is required. Pass a non-nil `*AgoraClient` from `NewAgoraClient`. If `client` is `nil`, `NewAgent` panics with `NewAgent requires AgoraClient`.

## AgentOption Type

<!-- snippet: fragment -->
```go
type AgentOption func(*BaseAgent)
```

## AgentOption Functions

### WithInstructions

<!-- snippet: fragment -->
```go
func WithInstructions(instructions string) AgentOption
```

Set the agent’s behavioral instructions.

### WithGreeting

<!-- snippet: fragment -->
```go
func WithGreeting(text string, options ...GreetingOptions) AgentOption
```

Sets the agent greeting. Choose `each_join` (default) or `first_join` and an optional delay of 0–5000 milliseconds.

### WithTurnDetectionConfig

<!-- snippet: fragment -->
```go
func WithTurnDetectionConfig(td *TurnDetectionConfig) AgentOption
```

Sets cascading-flow turn detection configuration. Use `Language` for the Agora interaction language, `StartOfSpeech` and `EndOfSpeech` for SOS/EOS detection, `TurnDetectionConfig.Interruption` for interruption behavior, and MLLM vendor `TurnDetection` for MLLM turn detection.

### WithSalConfig

<!-- snippet: fragment -->
```go
func WithSalConfig(sal *SalConfig) AgentOption
```

The v3 API has no equivalent yet. Starting or saving an agent with this option returns `ErrUnsupportedField`.

### WithFillerWords

<!-- snippet: fragment -->
```go
func WithFillerWords(fw *FillerWordsConfig) AgentOption
```

Configure [filler words](../guides/agent-builder-features.md#filler-words) to play while waiting for the LLM. A supplied trigger defaults to `fixed_time`. Generated content uses the agent’s LLM and requires instructions.

## Agent Methods

All vendor-chaining methods return a **new** `*Agent` (immutable clone). The original agent is not modified.

Accessor methods include vendor config getters, and getters for optional advanced configuration.

### WithLlm

<!-- snippet: fragment -->
```go
func (a *Agent) WithLlm(vendor vendors.LLM) *Agent
```

### WithTts

<!-- snippet: fragment -->
```go
func (a *Agent) WithTts(vendor vendors.TTS) *Agent
```

Also captures the vendor's sample rate for avatar validation.

### WithStt

<!-- snippet: fragment -->
```go
func (a *Agent) WithStt(vendor vendors.STT) *Agent
```

### WithMllm

<!-- snippet: fragment -->
```go
func (a *Agent) WithMllm(vendor vendors.MLLM) *Agent
```

### WithAvatar

<!-- snippet: fragment -->
```go
func (a *Agent) WithAvatar(vendor vendors.Avatar) *Agent
```

**Panics** if TTS is already configured with a sample rate that doesn't match the avatar's requirement. See [Avatars Guide](../guides/avatars.md).

### `WithSilence(config SilenceConfig)`

Return a new agent that prompts the participant after 0–60,000 ms of silence. Use `speak` for fixed text or `think` for an instruction to the model.

### WithTurnDetection (method)

<!-- snippet: fragment -->
```go
func (a *Agent) WithTurnDetection(td *TurnDetectionConfig) *Agent
```

Sets cascading-flow turn detection configuration. Use `Language` for the Agora interaction language, `StartOfSpeech` and `EndOfSpeech` for SOS/EOS detection, `TurnDetectionConfig.Interruption` for interruption behavior, and MLLM vendor `TurnDetection` for MLLM turn detection.

Example with `pause_state_enabled`:

```go
enabled := true
agent := agentkit.NewAgent(client,
    agentkit.WithTurnDetectionConfig(&agentkit.TurnDetectionConfig{
        EndOfSpeech: &agentkit.EndOfSpeechConfig{
            Type: agentkit.EndOfSpeechModeSemantic,
            PauseStateEnabled: &enabled,
        },
    }),
)
```

### WithInstructions (method)

<!-- snippet: fragment -->
```go
func (a *Agent) WithInstructions(instructions string) *Agent
```

Set the agent’s behavioral instructions.

### `func (a *Agent) WithMessages(messages []Message) *Agent`

Return a new agent with the entire initial conversation history replaced. Each message has a `user` or `assistant` role and string content. The builder copies the input and preserves its order. Pass an empty list to clear the history. Instructions and running sessions stay unchanged.

For example, `agent.WithMessages([]agentkit.Message{{Role: "user", Content: "I need help."}})` starts the history with one user message.

### WithGreeting (method)

<!-- snippet: fragment -->
```go
func (a *Agent) WithGreeting(text string, options ...GreetingOptions) *Agent
```

Sets the agent greeting. Choose `each_join` (default) or `first_join` and an optional delay of 0–5000 milliseconds.

### WithSal (method)

<!-- snippet: fragment -->
```go
func (a *Agent) WithSal(sal *SalConfig) *Agent
```

### WithFillerWords (method)

<!-- snippet: fragment -->
```go
func (a *Agent) WithFillerWords(fw *FillerWordsConfig) *Agent
```

## Getters

<!-- snippet: fragment -->
```go
func (a *Agent) Instructions() string
func (a *Agent) Greeting() string
func (a *Agent) LlmConfig() map[string]interface{}
func (a *Agent) TtsConfig() map[string]interface{}
func (a *Agent) SttConfig() map[string]interface{}
func (a *Agent) MllmConfig() map[string]interface{}
func (a *Agent) TtsSampleRate() *vendors.SampleRate
func (a *Agent) AvatarRequiredSampleRate() *vendors.SampleRate
func (a *Agent) Avatar() map[string]interface{}
func (a *Agent) TurnDetection() *TurnDetectionConfig
func (a *Agent) Sal() *SalConfig
func (a *Agent) FillerWords() *FillerWordsConfig
```

## CreateSession

<!-- snippet: fragment -->
```go
func (a *Agent) CreateSession(opts CreateSessionOptions) *AgentSession
```

Creates an ephemeral session from the agent builder. See [CreateSessionOptions](./session.md#createsessionoptions).

## ToProperties

<!-- snippet: fragment -->
```go
func (a *Agent) ToProperties(opts ToPropertiesOptions) (*Agora.StartAgentsRequestProperties, error)
```

Converts the agent configuration into API request properties. Handles token generation, LLM/TTS config merging, and validation.

Returns an error if:
- Neither `Token` nor `AppID`+`AppCertificate` is provided
- In cascading mode: LLM or TTS is not configured
- Config marshaling fails

### ToPropertiesOptions

<!-- snippet: fragment -->
```go
type ToPropertiesOptions struct {
    Channel                      string
    AgentUID                     string
    RemoteUIDs                   []string
    Token                        string
    AppID                        string
    AppCertificate               string
    IdleTimeout                  *int
    EnableStringUID               *bool
    SkipVendorValidation         bool
    SkipVendorValidationCategories []string
    AllowMissingVendorCategories []string
    Warn                         func(string)
}
```

| Field | Type | Description |
|---|---|---|
| `Channel` | `string` | Agora channel name |
| `AgentUID` | `string` | Agent's UID in the channel |
| `RemoteUIDs` | `[]string` | Remote participant UIDs |
| `Token` | `string` | Pre-generated RTC+RTM token (skips generation if set) |
| `AppID` | `string` | Agora App ID (for token generation) |
| `AppCertificate` | `string` | Agora App Certificate (for token generation) |
| `IdleTimeout` | `*int` | Session idle timeout |
| `SkipVendorValidation` | `bool` | **Deprecated.** Advanced escape hatch that disables all category validation. Use `SkipVendorValidationCategories` instead. |
| `SkipVendorValidationCategories` | `[]string` | Skip validation only for listed categories (`"asr"`, `"llm"`, `"tts"`). |
| `AllowMissingVendorCategories` | `[]string` | Allow missing config in listed categories (`"asr"`, `"llm"`, `"tts"`). |
| `Warn` | `func(string)` | Warning sink for recoverable config issues |

## Type Aliases

<!-- snippet: fragment -->
```go
type TurnDetectionConfig = Agora.StartAgentsRequestPropertiesTurnDetection
type SalConfig = Agora.StartAgentsRequestPropertiesSal
type LlmConfig = Agora.Llm
type MllmConfig = Agora.Mllm
type AsrConfig = Agora.Asr
type RtzrAsr = Agora.RtzrAsr
type RtzrAsrParams = Agora.RtzrAsrParams
type TtsConfig = Agora.Tts
type AvatarConfig = Agora.StartAgentsRequestPropertiesAvatar
type SttConfig = AsrConfig
type LlmStyle = Agora.LlmStyle
type SessionInfo = Agora.GetAgentsResponse
type ThinkResponse = Agora.AgentThinkAgentManagementResponse
```

Filler words mode constants are `FillerWordsContentModeStatic` and
`FillerWordsContentModeGenerated`. The fixed-time trigger constant is
`FillerWordsTriggerModeFixedTime`; the generated fallback constant is
`FillerWordsFallbackStrategyStatic`.

Additional SOS/EOS turn detection aliases: `StartOfSpeechConfig`, `EndOfSpeechConfig`, and related sub-types. Session/conversation aliases: `SessionListResponse`, `ConversationHistory`, `ConversationTurns`, etc. Think type aliases: `ThinkOnListeningAction`, `ThinkOnThinkingAction`, `ThinkOnSpeakingAction`.

## Cross-SDK discovery map

| Concept | Go | TypeScript | Python |
|---|---|---|---|
| STT payload alias (wire: `asr`) | `AsrConfig` / `SttConfig` | `SttConfig` / `AsrConfig` | `SttConfig` / `AsrConfig` |
| xAI MLLM (primary) | `XaiGrok` / `NewXaiGrok` | `XaiGrok` | `XaiGrok` |
| Avatar token auto-generation | Managed vendors: `liveavatar`, `heygen`, `generic`, `sensetime` (see [Avatars Guide](../guides/avatars.md)) | `isAvatarTokenManaged` | `is_avatar_token_managed` |
| Think inject constant | `ThinkOnListeningActionInject` | `ThinkOnListeningActionInject` | `ThinkOnListeningActionInject` |

## Token Generation

<!-- snippet: fragment -->
```go
func GenerateRtcToken(opts GenerateTokenOptions) (string, error)
func GenerateRtcTokenWithAccount(opts GenerateRtcTokenWithAccountOptions) (string, error)
func GenerateConvoAIToken(opts GenerateConvoAITokenOptions) (string, error)
```

### GenerateTokenOptions

<!-- snippet: fragment -->
```go
type GenerateTokenOptions struct {
    AppID          string
    AppCertificate string
    Channel        string
    UID            uint32
    Role           int
    ExpirySeconds  int
}
```

### Constants

<!-- snippet: fragment -->
```go
const (
    RolePublisher      = 1
    RoleSubscriber     = 2
    DefaultExpirySeconds = 86400
)
```

Avatar token automation uses `GenerateConvoAIToken` with the avatar `AgoraUID` as `UID`.
