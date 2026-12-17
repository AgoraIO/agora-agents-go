---
sidebar_position: 4
title: Vendors Reference
description: Complete API reference for all vendor constructors and configuration structs.
---

# Vendors Reference

Package: `github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors`

This reference describes the default/global vendor package. Mainland China vendor constructors live under `github.com/AgoraIO/agora-agents-go/v2/agentkit/cn/vendors`.

## Package layout

- Global/default package: `github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors`
- CN package: `github.com/AgoraIO/agora-agents-go/v2/agentkit/cn/vendors`

## SampleRate

<!-- snippet: fragment -->
```go
type SampleRate int

const (
    SampleRate8kHz  SampleRate = 8000
    SampleRate16kHz SampleRate = 16000
    SampleRate22kHz SampleRate = 22050
    SampleRate24kHz SampleRate = 24000
    SampleRate44kHz SampleRate = 44100
    SampleRate48kHz SampleRate = 48000
)
```

## Interfaces

<!-- snippet: fragment -->
```go
type LLM interface {
    ToConfig() map[string]interface{}
}

type TTS interface {
    ToConfig() map[string]interface{}
    GetSampleRate() *SampleRate
}

type STT interface {
    ToConfig() map[string]interface{}
}

type MLLM interface {
    ToConfig() map[string]interface{}
}

type Avatar interface {
    ToConfig() map[string]interface{}
    RequiredSampleRate() SampleRate
}
```

---

## LLM Vendors

### NewOpenAI

<!-- snippet: fragment -->
```go
func NewOpenAI(opts OpenAIOptions) *OpenAI
```

Panics if `Model` is empty. Panics if `APIKey` is empty unless `Model` is one of the supported Agora-managed global/default OpenAI models (`gpt-4o-mini`, `gpt-4.1-mini`, `gpt-5-nano`, `gpt-5-mini`) and `BaseURL` / `Vendor` are not set.

#### OpenAIOptions

| Field             | Type                       | Required | Default                                        | Description             |
| ----------------- | -------------------------- | -------- | ---------------------------------------------- | ----------------------- |
| `APIKey`          | `string`                   | BYOK only | —                                             | OpenAI API key. Optional for supported Agora-managed global/default OpenAI models. |
| `Model`           | `string`                   | Yes      | —                                              | Model identifier        |
| `BaseURL`         | `string`                   | BYOK only | —                                             | API endpoint. Required when `APIKey` is set. |
| `Temperature`     | `*float64`                 | No       | —                                              | Sampling temperature    |
| `TopP`            | `*float64`                 | No       | —                                              | Nucleus sampling        |
| `MaxTokens`       | `*int`                     | No       | —                                              | Max tokens in response  |
| `SystemMessages`  | `[]map[string]interface{}` | No       | —                                              | System messages         |
| `GreetingMessage` | `string`                   | No       | —                                              | Initial greeting        |
| `FailureMessage`  | `string`                   | No       | —                                              | Fallback on error       |
| `InputModalities` | `[]string`                 | No       | `["text"]`                                     | Input modality types    |
| `OutputModalities` | `[]string`                | No       | —                                              | Output modality types   |
| `Params`          | `map[string]interface{}`   | No       | —                                              | Additional model params |
| `Headers`         | `map[string]string`        | No       | —                                              | Custom HTTP headers forwarded to the LLM provider |
| `GreetingConfigs` | `map[string]interface{}`   | No       | —                                              | Greeting playback configuration |
| `TemplateVariables` | `map[string]string`      | No       | —                                              | Template variables for messages |
| `McpServers`      | `[]map[string]interface{}` | No       | —                                              | MCP servers exposed to the model |
| `Tools`           | `[]*Agora.LlmTool`         | No       | —                                              | Inline REST tool definitions exposed to the model |

`McpServers` and `Tools` define tools exposed to the model. Enable tool execution
separately with `agentkit.WithTools(true)` or `agent.WithTools(true)`.

### NewAzureOpenAI

<!-- snippet: fragment -->
```go
func NewAzureOpenAI(opts AzureOpenAIOptions) *AzureOpenAI
```

Panics if `APIKey`, `Model`, `Endpoint`, or `DeploymentName` is empty.

#### AzureOpenAIOptions

| Field             | Type                       | Required | Default                | Description          |
| ----------------- | -------------------------- | -------- | ---------------------- | -------------------- |
| `APIKey`          | `string`                   | Yes      | —                      | Azure OpenAI API key |
| `Endpoint`        | `string`                   | Yes      | —                      | Azure endpoint URL   |
| `DeploymentName`  | `string`                   | Yes      | —                      | Deployment name      |
| `APIVersion`      | `string`                   | No       | `"2024-08-01-preview"` | API version          |
| `Model`           | `string`                   | Yes      | —                      | Deployment's base model name (e.g., `"gpt-4o"`). Emitted as `params.model` for parity with the TypeScript SDK. |
| `Temperature`     | `*float64`                 | No       | —                      | Sampling temperature |
| `TopP`            | `*float64`                 | No       | —                      | Nucleus sampling     |
| `MaxTokens`       | `*int`                     | No       | —                      | Max tokens           |
| `SystemMessages`  | `[]map[string]interface{}` | No       | —                      | System messages      |
| `GreetingMessage` | `string`                   | No       | —                      | Initial greeting     |
| `FailureMessage`  | `string`                   | No       | —                      | Fallback on error    |
| `InputModalities` | `[]string`                 | No       | `["text"]`             | Input modality types |
| `OutputModalities` | `[]string`                | No       | —                      | Output modality types |
| `Params`          | `map[string]interface{}`   | No       | —                      | Additional model params |
| `Headers`         | `map[string]string`        | No       | —                      | Custom HTTP headers forwarded to the LLM provider |
| `GreetingConfigs` | `map[string]interface{}`   | No       | —                      | Greeting playback configuration |
| `TemplateVariables` | `map[string]string`      | No       | —                      | Template variables for messages |

### NewAnthropic

<!-- snippet: fragment -->
```go
func NewAnthropic(opts AnthropicOptions) *Anthropic
```

Panics if `APIKey`, `Model`, `URL`, `Headers`, or `MaxTokens` is empty.

#### AnthropicOptions

| Field             | Type                       | Required | Default                        | Description          |
| ----------------- | -------------------------- | -------- | ------------------------------ | -------------------- |
| `APIKey`          | `string`                   | Yes      | —                              | Anthropic API key    |
| `Model`           | `string`                   | Yes      | —                              | Model identifier     |
| `URL`             | `string`                   | Yes      | —                              | Anthropic messages endpoint URL |
| `Headers`         | `map[string]string`        | Yes      | —                              | Request headers, including Anthropic API version |
| `MaxTokens`       | `*int`                     | Yes      | —                              | Max tokens           |
| `Temperature`     | `*float64`                 | No       | —                              | Sampling temperature |
| `TopP`            | `*float64`                 | No       | —                              | Nucleus sampling     |
| `SystemMessages`  | `[]map[string]interface{}` | No       | —                              | System messages      |
| `GreetingMessage` | `string`                   | No       | —                              | Initial greeting     |
| `FailureMessage`  | `string`                   | No       | —                              | Fallback on error    |
| `InputModalities` | `[]string`                 | No       | `["text"]`                     | Input modality types |
| `OutputModalities` | `[]string`                | No       | —                              | Output modality types |
| `Params`          | `map[string]interface{}`   | No       | —                              | Additional model params |
| `GreetingConfigs` | `map[string]interface{}`   | No       | —                              | Greeting playback configuration |
| `TemplateVariables` | `map[string]string`      | No       | —                              | Template variables for messages |

### NewGemini

<!-- snippet: fragment -->
```go
func NewGemini(opts GeminiOptions) *Gemini
```

Panics if `APIKey` or `Model` is empty.

#### GeminiOptions

| Field             | Type                       | Required | Default                  | Description          |
| ----------------- | -------------------------- | -------- | ------------------------ | -------------------- |
| `APIKey`          | `string`                   | Yes      | —                        | Google AI API key |
| `Model`           | `string`                   | Yes      | —                        | Model identifier     |
| `URL`             | `string`                   | No       | auto-generated           | Optional full Gemini `streamGenerateContent` URL override |
| `Temperature`     | `*float64`                 | No       | —                        | Sampling temperature |
| `TopP`            | `*float64`                 | No       | —                        | Nucleus sampling     |
| `TopK`            | `*int`                     | No       | —                        | Top-K sampling       |
| `MaxOutputTokens` | `*int`                     | No       | —                        | Max output tokens    |
| `SystemMessages`  | `[]map[string]interface{}` | No       | —                        | System messages      |
| `GreetingMessage` | `string`                   | No       | —                        | Initial greeting     |
| `FailureMessage`  | `string`                   | No       | —                        | Fallback on error    |
| `InputModalities` | `[]string`                 | No       | `["text"]`               | Input modality types |
| `OutputModalities` | `[]string`                | No       | —                        | Output modality types |
| `Params`          | `map[string]interface{}`   | No       | —                        | Additional model params |
| `Headers`         | `map[string]string`        | No       | —                        | Custom HTTP headers forwarded to the LLM provider |
| `GreetingConfigs` | `map[string]interface{}`   | No       | —                        | Greeting playback configuration |
| `TemplateVariables` | `map[string]string`      | No       | —                        | Template variables for messages |

### Other LLM vendors

The SDK also includes named helpers for the remaining Agora-supported LLM providers. These helpers choose the correct request format internally.

| Constructor | Options Struct | Required Fields |
|---|---|---|
| `NewGroq` | `GroqOptions` | `APIKey`, `Model`, `BaseURL` |
| `NewVertexAILLM` | `VertexAILLMOptions` | `APIKey`, `Model`, `ProjectID`, `Location` |
| `NewXaiLLM` | `XaiLLMOptions` | `APIKey`, `Model`, `BaseURL` |
| `NewAmazonBedrock` | `AmazonBedrockOptions` | `AccessKey`, `SecretKey`, `Region`, `Model` |
| `NewDify` | `DifyOptions` | `APIKey`, `URL`, `Model` |
| `NewCustomLLM` | `CustomLLMOptions` | `APIKey`, `BaseURL`, `Model` |

`VertexAILLMOptions` accepts an optional `URL` override. When omitted, AgentKit builds the Vertex AI `streamGenerateContent` endpoint from `ProjectID`, `Location`, and `Model`.

### NewXaiLLM

<!-- snippet: fragment -->
```go
func NewXaiLLM(opts XaiLLMOptions) *XaiLLM
```

Panics if `APIKey`, `Model`, or `BaseURL` is empty.

#### XaiLLMOptions

`XaiLLMOptions` is an alias of `OpenAIOptions`.

Use `NewXaiLLM` for xAI Grok chat-completions style LLM integrations in the global/default vendor package. It emits `vendor: "xai"` with OpenAI-compatible request formatting.

### NewSpekoLLM

<!-- snippet: fragment -->
```go
func NewSpekoLLM(opts SpekoLLMOptions) *SpekoLLM
```

Speko LLM uses `llm.vendor = "custom"` and `llm.style = "openai"`. The default reasoning effort `none` disables reasoning for low-latency voice interactions.

| Field | Type | Required | Default |
|---|---|---|---|
| `APIKey` | `string` | Yes | — |
| `BaseURL` | `string` | No | `https://router.speko.dev/v1/chat/completions` |
| `Model` | `string` | No | `auto` |
| `ReasoningEffort` | `string` | No | `none` |
| `Params` | `map[string]any` | No | — |

`Params` forwards extra values under `llm.params`. An explicit `ReasoningEffort` takes precedence over `Params["reasoning_effort"]`.

<!-- snippet: fragment -->
```go
llm := vendors.NewSpekoLLM(vendors.SpekoLLMOptions{APIKey: "<speko-key>"})
```

---

## TTS Vendors

### NewElevenLabsTTS

<!-- snippet: fragment -->
```go
func NewElevenLabsTTS(opts ElevenLabsTTSOptions) *ElevenLabsTTS
```

Panics if `Key`, `ModelID`, `VoiceID`, or `BaseURL` is empty.

#### ElevenLabsTTSOptions

| Field          | Type          | Required | Description                                    |
| -------------- | ------------- | -------- | ---------------------------------------------- |
| `Key`          | `string`      | Yes      | ElevenLabs API key                             |
| `ModelID`      | `string`      | Yes      | Model identifier (e.g., `"eleven_turbo_v2_5"`) |
| `VoiceID`      | `string`      | Yes      | Voice identifier                               |
| `BaseURL`      | `string`      | Yes      | WebSocket base URL                             |
| `SampleRate`   | `*SampleRate` | No       | Output sample rate                             |
| `OptimizeStreamingLatency` | `*int` | No | Latency optimization level, 0-4 |
| `Stability` | `*float64` | No | Voice stability, 0.0-1.0 |
| `SimilarityBoost` | `*float64` | No | Voice similarity boost, 0.0-1.0 |
| `Style` | `*float64` | No | Voice style exaggeration, 0.0-1.0 |
| `UseSpeakerBoost` | `*bool` | No | Enable speaker boost |
| `SkipPatterns` | `[]int`       | No       | Patterns to skip in TTS output                 |

### NewMicrosoftTTS

<!-- snippet: fragment -->
```go
func NewMicrosoftTTS(opts MicrosoftTTSOptions) *MicrosoftTTS
```

Panics if `Key`, `Region`, or `VoiceName` is empty.

#### MicrosoftTTSOptions

| Field          | Type          | Required | Description                              |
| -------------- | ------------- | -------- | ---------------------------------------- |
| `Key`          | `string`      | Yes      | Azure Speech Services key                |
| `Region`       | `string`      | Yes      | Azure region (e.g., `"eastus"`)          |
| `VoiceName`    | `string`      | Yes      | Voice name (e.g., `"en-US-JennyNeural"`) |
| `SampleRate`   | `*SampleRate` | No       | Output sample rate                       |
| `Speed`        | `*float64`    | No       | Speaking rate multiplier                 |
| `Volume`       | `*float64`    | No       | Audio volume                             |
| `SkipPatterns` | `[]int`       | No       | Patterns to skip                         |

### NewOpenAITTS

<!-- snippet: fragment -->
```go
func NewOpenAITTS(opts OpenAITTSOptions) *OpenAITTS
```

Panics if `Voice` is empty. `APIKey`, `Model`, and `BaseURL` are required together for BYOK. `APIKey` is optional for the Agora-managed global/default `tts-1` path. Always returns `SampleRate24kHz` from `GetSampleRate()`.

#### OpenAITTSOptions

| Field            | Type       | Required | Description                        |
| ---------------- | ---------- | -------- | ---------------------------------- |
| `APIKey`         | `string`   | BYOK only | OpenAI API key. Optional for the Agora-managed global/default `tts-1` path. |
| `Voice`          | `string`   | Yes      | Voice name                         |
| `Model`          | `string`   | BYOK only | Model identifier                   |
| `BaseURL`        | `string`   | BYOK only | OpenAI TTS endpoint URL            |
| `Instructions`   | `string`   | No       | Custom instructions for voice style, accent, pace, and tone |
| `Speed`          | `*float64` | No       | Speech speed multiplier            |
| `SkipPatterns`   | `[]int`    | No       | Patterns to skip                   |

### NewGenericTTS

<!-- snippet: fragment -->
```go
func NewGenericTTS(opts GenericTTSOptions) *GenericTTS
```

Available in both `github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors` and `github.com/AgoraIO/agora-agents-go/v2/agentkit/cn/vendors`. Panics if `URL` is empty, malformed, lacks a host, or uses a scheme other than HTTP or HTTPS. Supported URLs serialize with `vendor: "generic_http"`.

`AdditionalParams` values are copied into `tts.params` first. Non-empty named fields take precedence over matching additional parameters.

#### GenericTTSOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `URL` | `string` | Yes | Absolute Generic OpenAI-compatible TTS endpoint using HTTP or HTTPS |
| `Headers` | `map[string]string` | No | Custom HTTP headers forwarded to the TTS service |
| `APIKey` | `string` | No | API key sent as `params.api_key` |
| `Model` | `string` | No | TTS model name |
| `Voice` | `string` | No | Voice name |
| `Speed` | `*float64` | No | Speech rate |
| `SampleRate` | `*SampleRate` | No | Output sample rate |
| `ResponseFormat` | `string` | No | Output audio format sent as `params.response_format`; currently `pcm` is supported |
| `Instruction` | `string` | No | Additional style instruction |
| `AdditionalParams` | `map[string]interface{}` | No | Additional provider parameters forwarded under `tts.params` |
| `SkipPatterns` | `[]int` | No | Patterns to skip |

### NewCartesiaTTS

<!-- snippet: fragment -->
```go
func NewCartesiaTTS(opts CartesiaTTSOptions) *CartesiaTTS
```

Panics if `VoiceID` or `ModelID` is empty, if the credential mode is invalid, or if `APIKey` is empty in BYOK mode.
Set `CredentialMode: agentkit.CredentialModeManaged` to use Agora-managed credentials without an API key.
Omitting `CredentialMode` retains BYOK behavior. An explicit mode is serialized as top-level `tts.credential_mode`; an empty API key is omitted from `tts.params`.

#### CartesiaTTSOptions

| Field          | Type          | Required | Description                                          |
| -------------- | ------------- | -------- | ---------------------------------------------------- |
| `CredentialMode` | `CredentialMode` | No | `managed` or `byok`; defaults to BYOK when omitted |
| `APIKey`       | `string`      | BYOK only | Cartesia API key; optional in managed mode          |
| `VoiceID`      | `string`      | Yes      | Voice identifier (serialized as `{"mode":"id","id":"..."}`) |
| `ModelID`      | `string`      | Yes      | Model identifier                                     |
| `BaseURL`      | `string`      | No       | WebSocket URL for the Cartesia streaming API         |
| `Language`     | `string`      | No       | Target language for speech synthesis                 |
| `SampleRate`   | `*SampleRate` | No       | Output sample rate                                   |
| `SkipPatterns` | `[]int`       | No       | Patterns to skip                                     |

### NewGeminiTTS

<!-- snippet: fragment -->
```go
func NewGeminiTTS(opts GeminiTTSOptions) *GeminiTTS
```

Uses the configured regional production endpoint. Existing v2.11.0 preview calls
remain compatible and no longer add a preview feature header. Credentials and
options serialize inside `tts.params`, with `tts.vendor = "gemini"`.

#### GeminiTTSOptions

| Field | Type | Required | Default | Description |
|---|---|---|---|---|
| `APIKey` | `string` | Yes | — | Google Gemini API key |
| `Model` | `string` | No | `GeminiTTSModelFlash38` | Model identifier, sent verbatim |
| `Voice` | `string` | No | `Puck` | Voice name |
| `Style` | `string` | No | omitted | Natural-language speaking instruction |
| `AdditionalParams` | `map[string]interface{}` | No | omitted | Provider-specific parameters merged into `tts.params`; named fields take precedence |
| `SkipPatterns` | `[]int` | No | omitted | Patterns to skip in TTS output |

Panics on blank credentials, model, or voice. An empty model or voice uses its
default. `GetSampleRate()` returns nil.

### NewGoogleTTS

<!-- snippet: fragment -->
```go
func NewGoogleTTS(opts GoogleTTSOptions) *GoogleTTS
```

Panics if `Key` or `VoiceName` is empty.

#### GoogleTTSOptions

| Field          | Type     | Required | Description          |
| -------------- | -------- | -------- | -------------------- |
| `Key`          | `string` | Yes      | Google Cloud API key |
| `VoiceName`    | `string` | Yes      | Voice name           |
| `LanguageCode` | `string` | No       | Language code        |
| `SampleRate`   | `*SampleRate` | No | Output sample rate |
| `SkipPatterns` | `[]int`  | No       | Patterns to skip     |

### NewAmazonTTS

<!-- snippet: fragment -->
```go
func NewAmazonTTS(opts AmazonTTSOptions) *AmazonTTS
```

Panics if `AccessKey`, `SecretKey`, `Region`, `VoiceID`, or `Engine` is empty.

#### AmazonTTSOptions

| Field          | Type     | Required | Description      |
| -------------- | -------- | -------- | ---------------- |
| `AccessKey`    | `string` | Yes      | AWS access key   |
| `SecretKey`    | `string` | Yes      | AWS secret key   |
| `Region`       | `string` | Yes      | AWS region       |
| `VoiceID`      | `string` | Yes      | Polly voice ID   |
| `Engine`       | `string` | Yes      | Polly engine type |
| `SkipPatterns` | `[]int`  | No       | Patterns to skip |

### NewDeepgramTTS

<!-- snippet: fragment -->
```go
func NewDeepgramTTS(opts DeepgramTTSOptions) *DeepgramTTS
```

Panics if `APIKey` or `Model` is empty.

#### DeepgramTTSOptions

| Field          | Type                     | Required | Description |
| -------------- | ------------------------ | -------- | ----------- |
| `APIKey`       | `string`                 | Yes      | Deepgram API key |
| `Model`        | `string`                 | Yes      | Deepgram TTS model (e.g., `"aura-2-thalia-en"`) |
| `BaseURL`      | `string`                 | No       | WebSocket endpoint; defaults server-side to `wss://api.deepgram.com/v1/speak` |
| `SampleRate`   | `*SampleRate`            | No       | Output sample rate |
| `AdditionalParams` | `map[string]interface{}` | No       | Additional Deepgram TTS parameters, flattened into `params` |
| `SkipPatterns` | `[]int`                  | No       | Patterns to skip |

### NewRimeTTS

<!-- snippet: fragment -->
```go
func NewRimeTTS(opts RimeTTSOptions) *RimeTTS
```

When `CredentialMode` is `managed`, panics if `BaseURL` or `ModelID` is empty. When `CredentialMode` is omitted or set to `byok`, panics if `Key`, `Speaker`, or `ModelID` is empty. Panics if `CredentialMode` is any other value.

#### RimeTTSOptions

| Field            | Type             | Required     | Description                                   |
| ---------------- | ---------------- | ------------ | --------------------------------------------- |
| `CredentialMode` | `CredentialMode` | No           | Shared credential mode. Use `agentkit.CredentialModeManaged` or `agentkit.CredentialModeBYOK`. Defaults to BYOK behavior when omitted. |
| `Key`            | `string`         | BYOK only    | Rime API key                                  |
| `Speaker`        | `string`         | BYOK only    | Speaker identifier                            |
| `ModelID`        | `string`         | Yes          | Model identifier                              |
| `BaseURL`        | `string`         | Managed mode | WebSocket URL. Optional in BYOK mode.         |
| `SkipPatterns`   | `[]int`          | No           | Patterns to skip                              |

### NewFishAudioTTS

<!-- snippet: fragment -->
```go
func NewFishAudioTTS(opts FishAudioTTSOptions) *FishAudioTTS
```

Panics if `ReferenceID` or `Backend` is empty, if the credential mode is invalid, or if `Key` is empty in BYOK mode.
Set `CredentialMode: agentkit.CredentialModeManaged` to use Agora-managed credentials without an API key.
Omitting `CredentialMode` retains BYOK behavior. An explicit mode is serialized as top-level `tts.credential_mode`; an empty API key is omitted from `tts.params`.

#### FishAudioTTSOptions

| Field          | Type     | Required | Description        |
| -------------- | -------- | -------- | ------------------ |
| `CredentialMode` | `CredentialMode` | No | `managed` or `byok`; defaults to BYOK when omitted |
| `Key`          | `string` | BYOK only | FishAudio API key; optional in managed mode |
| `ReferenceID`  | `string` | Yes      | Reference audio ID |
| `Backend`      | `string` | Yes      | Backend model version |
| `SkipPatterns` | `[]int`  | No       | Patterns to skip   |

### NewMiniMaxTTS

<!-- snippet: fragment -->
```go
func NewMiniMaxTTS(opts MiniMaxTTSOptions) *MiniMaxTTS
```

Panics if `Model` is empty. `Key` is optional for supported Agora-managed global/default MiniMax models (`speech-2.6-turbo`, `speech_2_6_turbo`, `speech-2.8-turbo`, `speech_2_8_turbo`). BYOK requires `Key`, `GroupID`, `VoiceID`, and `URL`. In Agora-managed mode, `GroupID`, `VoiceID`, and `URL` are optional overrides.

#### MiniMaxTTSOptions

| Field          | Type     | Required | Description                               |
| -------------- | -------- | -------- | ----------------------------------------- |
| `Key`          | `string` | No       | MiniMax API key. Optional for supported Agora-managed global/default MiniMax models. |
| `GroupID`      | `string` | No       | MiniMax group ID. Required for BYOK.      |
| `Model`        | `string` | Yes      | Model name (e.g., `speech-02-turbo`)      |
| `VoiceID`      | `string` | No       | Voice style identifier. Required for BYOK; optional override for Agora-managed mode. |
| `URL`          | `string` | No       | WebSocket endpoint. Required for BYOK; optional override for Agora-managed mode. |
| `SkipPatterns` | `[]int`  | No       | Patterns to skip                          |

### NewMurfTTS

<!-- snippet: fragment -->
```go
func NewMurfTTS(opts MurfTTSOptions) *MurfTTS
```

Panics if `Key` is empty.

#### MurfTTSOptions

| Field          | Type     | Required | Description                              |
| -------------- | -------- | -------- | ---------------------------------------- |
| `Key`          | `string` | Yes      | Murf API key                             |
| `VoiceID`      | `string` | No       | Voice ID (e.g., `Ariana`, `Natalie`)     |
| `BaseURL`      | `string` | No       | WebSocket endpoint                       |
| `Locale`       | `string` | No       | Voice locale                             |
| `Rate`         | `*float64` | No      | Speech rate                              |
| `Pitch`        | `*float64` | No      | Pitch adjustment                         |
| `Model`        | `string` | No       | TTS model                                |
| `SampleRate`   | `*int`   | No       | Audio sample rate                        |
| `SkipPatterns` | `[]int`  | No       | Patterns to skip                         |

### NewSarvamTTS

<!-- snippet: fragment -->
```go
func NewSarvamTTS(opts SarvamTTSOptions) *SarvamTTS
```

Panics if `Key`, `Speaker`, or `TargetLanguageCode` is empty.

#### SarvamTTSOptions

| Field                | Type     | Required | Description          |
| -------------------- | -------- | -------- | -------------------- |
| `Key`                | `string` | Yes      | Sarvam API key       |
| `Speaker`            | `string` | Yes      | Speaker name         |
| `TargetLanguageCode` | `SarvamTTSLanguage` | Yes | Target language code |
| `Pitch`              | `*float64` | No     | Pitch adjustment for `bulbul:v2` |
| `Pace`               | `*float64` | No     | Speed of speech |
| `Loudness`           | `*float64` | No     | Volume level for `bulbul:v2` |
| `SpeechSampleRate`   | `*int` | No | Output sample rate in Hz; service default is `24000` |
| `SampleRate`         | `*int` | No | Deprecated alias for `SpeechSampleRate` |
| `EnablePreprocessing` | `*bool` | No | Normalize English words and numeric entities |
| `Model`             | `string` | No | TTS model; service default is `bulbul:v3` |
| `AdditionalParams`  | `map[string]interface{}` | No | Additional vendor parameters, flattened into `tts.params` |
| `SkipPatterns`       | `[]int`  | No       | Patterns to skip     |

Use language constants such as `vendors.SarvamTTSLanguageEnIN` (`"en-IN"`) and `vendors.SarvamTTSLanguageHiIN` (`"hi-IN"`). String literals remain accepted; convert string variables with `vendors.SarvamTTSLanguage(code)`.

Both sample-rate options serialize as `tts.params.speech_sample_rate`. When both are set, `SpeechSampleRate` wins. Explicit options override matching keys in `AdditionalParams`; the additional parameters are not sent as a nested `additional_params` field. Explicit `false` values are preserved, while omitted options leave the service defaults unchanged. Avatar sample-rate checks use the resolved speech sample rate.

### NewXaiTTS

<!-- snippet: fragment -->
```go
func NewXaiTTS(opts XaiTTSOptions) *XaiTTS
```

Panics if `APIKey` or `Language` is empty.

#### XaiTTSOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | xAI API key |
| `VoiceID` | `string` | No | xAI voice identifier |
| `Language` | `string` | Yes | BCP-47 language code |
| `SampleRate` | `*SampleRate` | No | Output sample rate |
| `SkipPatterns` | `[]int` | No | Patterns to skip |

### NewGradiumTTS

<!-- snippet: fragment -->
```go
func NewGradiumTTS(opts GradiumTTSOptions) *GradiumTTS
```

Panics if `APIKey` is empty. Available only in `github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors`.

`AdditionalParams` values are copied into `tts.params` first. Non-empty named fields take precedence over matching additional parameters.

#### GradiumTTSOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | Gradium API key |
| `URL` | `string` | No | WebSocket endpoint for streaming TTS output |
| `ModelName` | `string` | No | Gradium TTS model name |
| `VoiceID` | `string` | No | Gradium voice identifier. Cannot be combined with `Speakers` |
| `Speakers` | `[]GradiumSpeaker` | No | Two-voice speakers, sent in order as `tts.params.speakers`. Routes the session to the preview endpoint |
| `SampleRate` | `*SampleRate` | No | Output sample rate |
| `AdditionalParams` | `map[string]interface{}` | No | Additional provider parameters forwarded under `tts.params` |
| `SkipPatterns` | `[]int` | No | Patterns to skip |

#### GradiumSpeaker

| Field | Type | Required | Description |
|---|---|---|---|
| `Name` | `string` | Yes | Speaker name the LLM writes in braces (`name`) |
| `VoiceID` | `string` | Yes | Gradium voice identifier for this speaker (`voice_id`) |

The LLM writes the speaker name in braces before each speaker's words, such as `{Harper} Hi! {Nolan} Hello.`; a tag sets the voice until the next tag, and each reply starts with the first speaker. `NewGradiumTTS` panics when `Speakers` is a non-nil empty slice, when a `Name` or `VoiceID` is blank, when names are not unique (case-sensitive), when a name contains `{` or `}`, or when `VoiceID` is also set. Sessions with speakers route to the preview endpoint with `agora-feature: avatar-actions`; single-voice Gradium stays on production. See [Preview endpoint](../guides/preview-endpoint.md#gradium-two-voice-tts) for a full example.

<!-- snippet: fragment -->
```go
tts := vendors.NewGradiumTTS(vendors.GradiumTTSOptions{
    APIKey: os.Getenv("GRADIUM_API_KEY"),
    Speakers: []vendors.GradiumSpeaker{
        {Name: "Harper", VoiceID: "<harper-voice-id>"},
        {Name: "Nolan", VoiceID: "<nolan-voice-id>"},
    },
})
// LLM system prompt: "Write {Harper} or {Nolan} before each speaker's words."
```

### NewMistralTTS

<!-- snippet: fragment -->
```go
func NewMistralTTS(opts MistralTTSOptions) *MistralTTS
```

Panics if `APIKey` is empty. Available only in `github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors`.

`AdditionalParams` values are copied into `tts.params` first. Non-empty named fields take precedence over matching additional parameters.

#### MistralTTSOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | Mistral API key |
| `Model` | `string` | No | Mistral TTS model name |
| `Voice` | `string` | No | Mistral voice identifier |
| `AdditionalParams` | `map[string]interface{}` | No | Additional provider parameters forwarded under `tts.params` |
| `SkipPatterns` | `[]int` | No | Patterns to skip |

### NewTypecastTTS

Package: `github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors`

<!-- snippet: fragment -->
```go
func NewTypecastTTS(opts TypecastTTSOptions) *TypecastTTS
```

Panics if `APIKey`, `VoiceID`, or `Model` is empty. Typecast is available from the global/default vendor package.

Named fields are written after `AdditionalParams`, so `APIKey`, `VoiceID`, and `Model` take precedence over matching passthrough keys.

#### TypecastTTSOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | Typecast API key; serialized as `tts.params.api_key` |
| `VoiceID` | `string` | Yes | Typecast voice identifier; serialized as `tts.params.voice_id` |
| `Model` | `string` | Yes | Typecast model identifier; serialized as `tts.params.model` |
| `AdditionalParams` | `map[string]interface{}` | No | Additional provider parameters forwarded under `tts.params` |
| `SkipPatterns` | `[]int` | No | Patterns to skip |

### NewSonioxTTS

<!-- snippet: fragment -->
```go
func NewSonioxTTS(opts SonioxTTSOptions) *SonioxTTS
```

Global Soniox TTS provider (`tts.vendor = "soniox"`). Requires `APIKey`. Optional fields are `BaseURL`, `Model`, `Language`, `Voice`, `SampleRate`, `Speed` (0.7–1.3), `ReduceSilence`, `ReturnTimestamps`, `ClientReferenceID`, and `Dump`. Defaults remain with the provider when omitted.

`AdditionalParams` accepts extra provider parameters, with named options taking precedence. `SkipPatterns` is also supported.

### NewSpekoTTS

<!-- snippet: fragment -->
```go
func NewSpekoTTS(opts SpekoTTSOptions) *SpekoTTS
```

The global Speko TTS provider emits `tts.vendor = "speko"`.

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | Speko API key |
| `SampleRate` | `SampleRate` | Yes | Positive output sample rate in Hz |
| `AdditionalParams` | `map[string]any` | No | Extra values under `tts.params`. The explicit API key and sample rate take precedence. |
| `SkipPatterns` | `[]int` | No | Bracket patterns to skip during synthesis |

<!-- snippet: fragment -->
```go
tts := vendors.NewSpekoTTS(vendors.SpekoTTSOptions{
    APIKey:     "<speko-key>",
    SampleRate: vendors.SampleRate24kHz,
})
```

### NewSmallestAITTS

```go
func NewSmallestAITTS(opts SmallestAITTSOptions) *SmallestAITTS
```

Panics if `APIKey` is empty. Emits `tts.vendor = "smallestai"`.

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | Smallest AI API key |
| `URL` | `string` | No | Streaming TTS endpoint |
| `Model` | `string` | No | Model identifier |
| `VoiceID` | `string` | No | Voice identifier |
| `SampleRate` | `*int` | No | Output sample rate in Hz |
| `Speed` | `*float64` | No | Speech-rate multiplier |
| `Language` | `string` | No | Synthesis language |
| `NumberPronunciationLanguage` | `string` | No | Language used to pronounce numbers |
| `MathNotation` | `*bool` | No | Whether to verbalize mathematical notation |
| `PronunciationDicts` | `[]string` | No | Pronunciation dictionaries |
| `SessionID` | `string` | No | Client session identifier |
| `RequestID` | `string` | No | Client request identifier |
| `SkipPatterns` | `[]int` | No | Bracket patterns skipped during synthesis |
| `AdditionalParams` | `map[string]interface{}` | No | Additional values under `tts.params`; typed fields take precedence |

---

## STT Vendors

REST `asr.language` comes from the agent's `TurnDetectionConfig.Language` (default `en-US`). Pass the desired provider to `WithStt()`; configure `zh-CN` on the agent for Chinese recognition.

### NewElevenLabsSTT

<!-- snippet: fragment -->
```go
func NewElevenLabsSTT(opts ElevenLabsSTTOptions) *ElevenLabsSTT
```

Global ElevenLabs ASR provider (`asr.vendor = "elevenlabs"`). Panics if `APIKey` is empty. The explicit key takes precedence over `AdditionalParams["api_key"]`.

#### ElevenLabsSTTOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | ElevenLabs ASR API key |
| `AdditionalParams` | `map[string]any` | No | Additional provider parameters |

<!-- snippet: fragment -->
```go
stt := vendors.NewElevenLabsSTT(vendors.ElevenLabsSTTOptions{APIKey: "<elevenlabs-key>"})
```

### NewFishAudioSTT

<!-- snippet: fragment -->
```go
func NewFishAudioSTT(opts FishAudioSTTOptions) *FishAudioSTT
```

Global Fish Audio ASR provider (`asr.vendor = "fishaudio"`). Panics if `APIKey` is empty. The explicit key takes precedence over `AdditionalParams["api_key"]`.

#### FishAudioSTTOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | Fish Audio ASR API key |
| `AdditionalParams` | `map[string]any` | No | Additional provider parameters |

<!-- snippet: fragment -->
```go
stt := vendors.NewFishAudioSTT(vendors.FishAudioSTTOptions{APIKey: "<fishaudio-key>"})
```

### NewSpekoSTT

<!-- snippet: fragment -->
```go
func NewSpekoSTT(opts SpekoSTTOptions) *SpekoSTT
```

The global Speko STT provider emits `asr.vendor = "speko"`. Set the recognition language with `TurnDetectionConfig.Language`.

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | Speko API key |
| `AdditionalParams` | `map[string]any` | No | Extra values under `asr.params`. The explicit API key takes precedence. |

<!-- snippet: fragment -->
```go
stt := vendors.NewSpekoSTT(vendors.SpekoSTTOptions{APIKey: "<speko-key>"})
```

### NewSpeechmaticsSTT

<!-- snippet: fragment -->
```go
func NewSpeechmaticsSTT(opts SpeechmaticsSTTOptions) *SpeechmaticsSTT
```

Panics if both `Key` and the deprecated `APIKey` are empty, or if `Language` is empty. If both credential fields are set, `Key` takes precedence. AgentKit always serializes the credential as `asr.params.key`.

#### SpeechmaticsSTTOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `Key` | `string` | Yes | Speechmatics API key |
| `APIKey` | `string` | No | Deprecated alias for `Key`; retained for backward compatibility |
| `Language` | `string` | Yes | Speechmatics language code |
| `Model` | `string` | No | Model identifier |
| `URI` | `string` | No | Speechmatics streaming WebSocket URL |
| `AdditionalParams` | `map[string]interface{}` | No | Additional vendor params |

### NewDeepgramSTT

<!-- snippet: fragment -->
```go
func NewDeepgramSTT(opts DeepgramSTTOptions) *DeepgramSTT
```

Panics if `APIKey` is empty unless `Model` is one of the supported Agora-managed global/default Deepgram models (`nova-2`, `nova-3`).

`APIKey` serializes as `asr.params.api_key`. AgentKit normalizes a legacy raw `asr.params.key` to `api_key` before sending; an existing `api_key` takes precedence. Either credential field prevents managed ASR preset inference.

#### DeepgramSTTOptions

| Field              | Type                     | Required | Description              |
| ------------------ | ------------------------ | -------- | ------------------------ |
| `APIKey`           | `string`                 | BYOK only | Deepgram API key. Optional only for Agora-managed global/default `nova-2` and `nova-3`. |
| `Model`            | `string`                 | No       | Model (e.g., `"nova-2"`) |
| `Language`         | `string`                 | No       | Language code            |
| `Keyterm`          | `string`                 | No       | Boost specialized terms and brands; serialized as `asr.params.keyterm` |
| `SmartFormat`      | `*bool`                  | No       | Enable smart formatting  |
| `Punctuation`      | `*bool`                  | No       | Enable punctuation       |
| `AdditionalParams` | `map[string]interface{}` | No       | Additional vendor params |

### NewMicrosoftSTT

<!-- snippet: fragment -->
```go
func NewMicrosoftSTT(opts MicrosoftSTTOptions) *MicrosoftSTT
```

Panics if `Key`, `Region`, or `Language` is empty.

#### MicrosoftSTTOptions

| Field      | Type     | Required | Description               |
| ---------- | -------- | -------- | ------------------------- |
| `Key`      | `string` | Yes      | Azure Speech Services key |
| `Region`   | `string` | Yes      | Azure region              |
| `Language` | `string` | Yes      | Language code             |

### NewOpenAISTT

<!-- snippet: fragment -->
```go
func NewOpenAISTT(opts OpenAISTTOptions) *OpenAISTT
```

Panics if `APIKey` is empty.

#### OpenAISTTOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | OpenAI API key |
| `Model` | `string` | No | Transcription model |
| `Language` | `string` | No | OpenAI transcription language |
| `Prompt` | `string` | No | Prompt for OpenAI transcription |
| `InputAudioTranscription` | `map[string]interface{}` | No | OpenAI transcription settings |
| `AdditionalParams` | `map[string]interface{}` | No | Additional vendor params |

### NewGoogleSTT

<!-- snippet: fragment -->
```go
func NewGoogleSTT(opts GoogleSTTOptions) *GoogleSTT
```

Panics if `ProjectID`, `Location`, `ADCCredentialsString`, or `Language` is empty.

#### GoogleSTTOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `ProjectID` | `string` | Yes | Google Cloud project ID |
| `Location` | `string` | Yes | Google Cloud region |
| `ADCCredentialsString` | `string` | Yes | Google service account credentials JSON string |
| `Language` | `string` | Yes | Google recognition language |
| `Model` | `string` | No | Model identifier |
| `AdditionalParams` | `map[string]interface{}` | No | Additional vendor params |

### NewGeminiSTT

<!-- snippet: fragment -->
```go
func NewGeminiSTT(opts GeminiSTTOptions) *GeminiSTT
```

Panics if `APIKey` is empty. `Model` defaults to `gemini-3.5-transcribe-live`.

Set `Model` to `gemini-transcribe-live-1` or `gemini-transcribe-1` to route the session to the preview endpoint with `agora-feature: gemini`. Other model IDs use the configured regional production endpoint. [Gemini ASR preview models](../guides/preview-endpoint.md#gemini-asr-preview-models)

#### GeminiSTTOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | Google Gemini API key |
| `Model` | `string` | No | Gemini transcription model identifier; defaults to `gemini-3.5-transcribe-live` |
| `Language` | `string` | No | Recognition language code |
| `LanguageHints` | `[]string` | No | Candidate transcription languages, sent as `params.language_hints`; nil is omitted and an empty slice is sent explicitly |
| `LanguageCodes` | `[]string` | No | Deprecated alias for `LanguageHints`; used only when `LanguageHints` is nil |
| `CustomVocabulary` | `[]string` | No | Words and phrases used to bias recognition |
| `SampleRate` | `int` | No | Audio sample rate; defaults to `16000` |
| `WordTimestamp` | `*bool` | No | Include word-level timestamps; incompatible with non-empty `CustomVocabulary` and SMART mode |
| `Mode` | `GeminiTranscriptionMode` | No | `GeminiTranscriptionModeSmart` or `GeminiTranscriptionModeVerbatim`; an empty value is validated as VERBATIM and omitted from the request |
| `Diarization` | `*bool` | No | Include speaker labels; nil is omitted and treated as `false` during validation; `true` is incompatible with SMART mode |
| `AdditionalParams` | `map[string]interface{}` | No | Additional vendor-specific parameters |

`LanguageHints` takes precedence when both it and `LanguageCodes` are set. `NewGeminiSTT` panics when `CustomVocabulary` is combined with `WordTimestamp: true`, or when SMART mode is combined with `WordTimestamp: true` or `Diarization: true`. `AdditionalParams` remains an unchecked passthrough map.

### NewAmazonSTT

<!-- snippet: fragment -->
```go
func NewAmazonSTT(opts AmazonSTTOptions) *AmazonSTT
```

Panics if `AccessKey`, `SecretKey`, `Region`, or `Language` is empty.

#### AmazonSTTOptions

| Field       | Type     | Required | Description    |
| ----------- | -------- | -------- | -------------- |
| `AccessKey` | `string` | Yes      | AWS access key |
| `SecretKey` | `string` | Yes      | AWS secret key |
| `Region`    | `string` | Yes      | AWS region     |
| `Language`  | `string` | Yes      | Amazon `language_code` |
| `AdditionalParams` | `map[string]interface{}` | No | Additional vendor params |

### NewAssemblyAISTT

<!-- snippet: fragment -->
```go
func NewAssemblyAISTT(opts AssemblyAISTTOptions) *AssemblyAISTT
```

Panics if `APIKey` or `Language` is empty.

#### AssemblyAISTTOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | AssemblyAI API key |
| `Language` | `string` | Yes | AssemblyAI language code |
| `WsURL` | `string` | No | AssemblyAI streaming WebSocket URL, serialized as `ws_url` |
| `AdditionalParams` | `map[string]interface{}` | No | Additional vendor params |

### NewAresSTT

Package: `github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors`

<!-- snippet: fragment -->
```go
func NewAresSTT(options ...AresSTTOptions) *AresSTT
```

Options are optional, so both `NewAresSTT()` and `NewAresSTT(AresSTTOptions{...})` are supported. More than one options value causes a panic. Ares is the Agora-managed default ASR provider for the global AgentKit facade.

REST `asr.language` still comes from `TurnDetectionConfig.Language`. `Keywords` is serialized at the top level as `asr.keywords`. `AdditionalParams` is copied unchanged under `asr.params`; AgentKit does not inspect, remove, or override keys in that map.

#### AresSTTOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `Keywords` | `[]string` | No | Hotwords forwarded as top-level `asr.keywords` |
| `AdditionalParams` | `map[string]interface{}` | No | Additional Ares parameters copied unchanged under `asr.params` |

### NewSarvamSTT

<!-- snippet: fragment -->
```go
func NewSarvamSTT(opts SarvamSTTOptions) *SarvamSTT
```

Panics if `APIKey` is empty.

#### SarvamSTTOptions

| Field      | Type     | Required | Description      |
| ---------- | -------- | -------- | ---------------- |
| `APIKey`   | `string` | Yes      | Sarvam API key   |
| `Language` | `string` | No       | Language code    |
| `Model`    | `string` | No       | Model identifier |

### NewRTZRSTT

<!-- snippet: fragment -->
```go
func NewRTZRSTT(opts RTZRSTTOptions) *RTZRSTT
```

Global RTZR streaming speech recognition, available in `agentkit/vendors`. Panics if `ClientID` or `ClientSecret` is empty.

| Field | Type | Required | Description |
|---|---|---|---|
| `ClientID` | `string` | Yes | RTZR client ID |
| `ClientSecret` | `string` | Yes | RTZR client secret |
| `APIBase` | `string` | No | RTZR API base URL |
| `ModelName` | `string` | No | Recognition model name |
| `Language` | `string` | No | Recognition language; service default is `ko` |
| `SampleRate` | `*int` | No | Input audio sample rate in Hz |
| `Encoding` | `string` | No | Input audio encoding |
| `UseITN` | `*bool` | No | Inverse text normalization |
| `UseDisfluencyFilter` | `*bool` | No | Filter disfluencies |
| `UseProfanityFilter` | `*bool` | No | Filter profanity |
| `UsePunctuation` | `*bool` | No | Add punctuation |
| `Keywords` | `[]string` | No | Recognition keywords; nil is omitted, an empty slice sends `[]` |
| `AdditionalParams` | `map[string]interface{}` | No | Additional RTZR params; explicit options take precedence |

RTZR options serialize as snake_case fields under `asr.params`, including `client_id`, `client_secret`, `model_name`, and `use_itn`. Provider `Language` stays in `params.language`; `asr.language` comes from turn detection. Unset options are omitted and explicit `false` values are preserved.

### NewXaiSTT

<!-- snippet: fragment -->
```go
func NewXaiSTT(opts XaiSTTOptions) *XaiSTT
```

Panics if `APIKey` is empty.

#### XaiSTTOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | xAI API key |
| `BaseURL` | `string` | No | xAI streaming STT WebSocket URL |
| `Language` | `string` | No | Recognition language |
| `SampleRate` | `*SampleRate` | No | Audio sample rate |
| `AdditionalParams` | `map[string]interface{}` | No | Additional vendor params |

### NewSmallestAISTT

```go
func NewSmallestAISTT(opts SmallestAISTTOptions) *SmallestAISTT
```

Panics if `APIKey` is empty. Emits `asr.vendor = "smallestai"`. Boolean options use Go `bool` values; `ToConfig` converts them to the `"true"` and `"false"` strings required by the wire schema.

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | Smallest AI API key |
| `URL` | `string` | No | Streaming ASR WebSocket endpoint |
| `Language` | `string` | No | Emitted at `asr.language` and `asr.params.language` |
| `SampleRate` | `*int` | No | Input sample rate in Hz |
| `Encoding` | `string` | No | Input audio encoding, such as `linear16` |
| `WordTimestamps` | `bool` | No | Include word timestamps |
| `SentenceTimestamps` | `bool` | No | Include sentence timestamps |
| `Diarize` | `bool` | No | Enable speaker diarization |
| `VADEvents` | `bool` | No | Return VAD events |
| `Endpointing` | `bool` | No | Enable endpoint detection |
| `EOUTimeoutMs` | `*int` | No | End-of-utterance timeout in milliseconds |
| `Format` | `bool` | No | Format transcript output |
| `FinalizeOnWords` | `bool` | No | Finalize based on recognized words |
| `MaxWords` | `string` | No | Maximum words per result, using the API wire type |
| `Punctuate` | `bool` | No | Add punctuation |
| `Capitalize` | `bool` | No | Capitalize transcript text |
| `ITNNormalize` | `bool` | No | Enable inverse text normalization |
| `FullTranscript` | `bool` | No | Return the full transcript |
| `Keywords` | `string` | No | Weighted keywords, for example `Codex:2,Smallest AI:2` |
| `RedactPII` | `bool` | No | Redact personally identifiable information |
| `RedactPCI` | `bool` | No | Redact payment-card information |
| `AdditionalParams` | `map[string]interface{}` | No | Additional values under `asr.params`; typed fields take precedence |

---

## MLLM Vendors

### NewOpenAIRealtime

<!-- snippet: fragment -->
```go
func NewOpenAIRealtime(opts OpenAIRealtimeOptions) *OpenAIRealtime
```

Panics if `APIKey` is empty.

#### OpenAIRealtimeOptions

| Field             | Type       | Required | Default                     | Description                                        |
| ----------------- | ---------- | -------- | --------------------------- | -------------------------------------------------- |
| `APIKey`          | `string`   | Yes      | —                           | OpenAI API key                                     |
| `Model`           | `string`   | No       | `"gpt-4o-realtime-preview"` | Model identifier                                   |
| `URL`             | `string`   | No       | `"wss://api.openai.com/v1/realtime"` | Realtime WebSocket URL                  |
| `GreetingMessage` | `string`                   | No       | —                           | Initial greeting                                   |
| `FailureMessage`  | `string`                   | No       | —                           | Fallback message                                   |
| `InputModalities` | `[]string`                 | No       | —                           | Input modalities                                   |
| `OutputModalities` | `[]string`                | No       | —                           | Output modalities                                  |
| `Messages`        | `[]map[string]interface{}` | No       | —                           | Conversation messages for short-term memory        |
| `Params`          | `map[string]interface{}`   | No       | —                           | Additional realtime params such as `voice`         |
| `Tools`           | `[]*Agora.LlmTool`          | No       | —                           | Inline REST tools exposed to the MLLM               |
| `McpServers`      | `[]*Agora.McpServer`        | No       | —                           | MCP servers exposed to the MLLM                     |
| `TurnDetection`   | `*Agora.MllmTurnDetection` | No | — | MLLM turn detection configuration; overrides top-level turn detection |

### NewFishAudioRealtime

<!-- snippet: fragment -->
```go
func NewFishAudioRealtime(opts FishAudioRealtimeOptions) *FishAudioRealtime
```

Fish Realtime-1 Mini (preview). Sends `mllm.vendor: "openai"` and delegates to `NewOpenAIRealtime`; the body equals `NewOpenAIRealtime` with the Fish URL and model. Panics if `APIKey` or `Voice` is empty. Routes to the preview endpoint with `agora-feature: fish-audio`; see [Preview Endpoint](../guides/preview-endpoint.md).

#### FishAudioRealtimeOptions

| Field                     | Type                       | Required | Default                              | Description                                                        |
| ------------------------- | -------------------------- | -------- | ------------------------------------ | ------------------------------------------------------------------ |
| `APIKey`                  | `string`                   | Yes      | —                                    | Fish Audio API key                                                 |
| `Voice`                   | `string`                   | Yes      | —                                    | Fish voice ID                                                      |
| `Model`                   | `string`                   | No       | `"realtime-1-mini"`                  | Model identifier (`FishAudioRealtimeModelMini`)                    |
| `URL`                     | `string`                   | No       | `"wss://api.fish.audio/v1/realtime"` | Realtime WebSocket URL (`FishAudioRealtimeURL`)                    |
| `Instructions`            | `string`                   | No       | —                                    | System instructions                                                |
| `GreetingMessage`         | `string`                   | No       | —                                    | Initial greeting                                                   |
| `FailureMessage`          | `string`                   | No       | —                                    | Fallback message                                                   |
| `InputModalities`         | `[]string`                 | No       | —                                    | Input modalities                                                   |
| `OutputModalities`        | `[]string`                 | No       | —                                    | Output modalities                                                  |
| `Messages`                | `[]map[string]interface{}` | No       | —                                    | Conversation messages for short-term memory                        |
| `Params`                  | `map[string]interface{}`   | No       | —                                    | Additional realtime params                                         |
| `Tools`                   | `[]*Agora.LlmTool`         | No       | —                                    | Inline REST tools exposed to the MLLM                              |
| `McpServers`              | `[]*Agora.McpServer`       | No       | —                                    | MCP servers exposed to the MLLM                                    |
| `TurnDetection`           | `*Agora.MllmTurnDetection` | No       | —                                    | MLLM turn detection configuration                                  |

### NewSonioxOmnio

<!-- snippet: fragment -->
```go
func NewSonioxOmnio(opts SonioxOmnioOptions) *SonioxOmnio
```

Soniox Omnio speech-to-speech MLLM, served through Agora's preview endpoint. Sends `mllm.vendor: "soniox"` (`vendors.MllmVendorSoniox`). Panics if `APIKey` is empty or whitespace-only, or if `Params` contains `turn_detection` or `input_audio_transcription`. Omnio decides the end of each turn itself, so there is no `TurnDetection` or `InputAudioTranscription` option, and `mllm.enable` is never sent. Every session with `mllm.vendor: "soniox"` routes to the preview endpoint with `agora-feature: avatar-actions`, whatever the model; see [Preview Endpoint](../guides/preview-endpoint.md#soniox-omnio).

`Params` entries are sent in `mllm.params` unchanged; typed fields win on conflict. Set other Soniox Omnio session fields there, for example `timezone`, `recognition_context`, `max_duration_ms`, or `voice_isolation_enabled`. Soniox ignores fields it doesn't recognise, so check spelling against the [Soniox Omnio configuration reference](https://docs.soniox.com/omnio/configuration).

#### SonioxOmnioOptions

| Field             | Type                       | Required | Default                                                        | Wire / description                                                      |
| ----------------- | -------------------------- | -------- | -------------------------------------------------------------- | ----------------------------------------------------------------------- |
| `APIKey`          | `string`                   | Yes      | —                                                              | `mllm.api_key`                                                          |
| `Voice`           | `string`                   | No       | `"Emma"`                                                       | `mllm.params.voice`; empty or whitespace-only uses the default          |
| `Model`           | `string`                   | No       | `"omnio-v1"`                                                   | `mllm.params.model` (`SonioxOmnioModelV1`); empty or whitespace-only uses the default |
| `URL`             | `string`                   | No       | `"wss://interactions-rt.soniox.com/v1/interactions-websocket"` | `mllm.url` (`SonioxOmnioURL`), always sent; empty or whitespace-only uses the default |
| `Instructions`    | `string`                   | No       | —                                                              | Optional; leading `{"role": "system"}` entry in `mllm.messages`         |
| `Messages`        | `[]map[string]interface{}` | No       | —                                                              | `mllm.messages`, after the `Instructions` message; omitted when both are empty |
| `GreetingMessage` | `string`                   | No       | —                                                              | `mllm.greeting_message`                                                 |
| `FailureMessage`  | `string`                   | No       | —                                                              | `mllm.failure_message`                                                  |
| `SingleLanguage`  | `*bool`                    | No       | —                                                              | `mllm.params.single_language`; keeps the whole call in the initial language |
| `InitialLanguage` | `string`                   | No       | —                                                              | `mllm.params.initial_language`, a language code such as `"en"`          |
| `LanguageHints`   | `[]string`                 | No       | —                                                              | `mllm.params.language_hints`                                            |
| `Speed`           | `*float64`                 | No       | —                                                              | `mllm.params.speed`; Soniox accepts 0.7 to 1.3 and rejects other values (no SDK range check) |
| `Params`          | `map[string]interface{}`   | No       | —                                                              | Extra `mllm.params` entries, sent unchanged; typed fields win. Must not contain `turn_detection` or `input_audio_transcription` |
| `Tools`           | `[]*Agora.LlmTool`         | No       | —                                                              | `mllm.tools`                                                            |
| `McpServers`      | `[]*Agora.McpServer`       | No       | —                                                              | `mllm.mcp_servers`                                                      |

### NewRimePrism

<!-- snippet: fragment -->
```go
func NewRimePrism(opts RimePrismOptions) *RimePrism
```

Rime Prism speech-to-speech MLLM, served through Agora's preview endpoint. Sends `mllm.vendor: "rime"` (`vendors.MllmVendorRime`). Panics with `RimePrism requires APIKey` if `APIKey` is empty or whitespace-only. `mllm.enable` is never sent; the SDK enables the MLLM through `advanced_features.enable_mllm`. Every session with `mllm.vendor: "rime"` routes to the preview endpoint with `agora-feature: avatar-actions`; `tts.vendor: "rime"` (RimeTTS) is unaffected. See [Preview Endpoint](../guides/preview-endpoint.md#rime-prism).

Prism waits for the caller to finish speaking. Short backchannels such as "mm-hm" do not cut its reply, while an interruption such as "wait, stop" does.

#### RimePrismOptions

| Field             | Type                       | Required | Default                              | Wire / description                                                      |
| ----------------- | -------------------------- | -------- | ------------------------------------ | ----------------------------------------------------------------------- |
| `APIKey`          | `string`                   | Yes      | —                                    | `mllm.api_key`                                                          |
| `URL`             | `string`                   | No       | `"wss://prism.api.rime.ai/v1/realtime"` | `mllm.url` (`RimePrismURL`), always sent; empty or whitespace-only uses the default |
| `Voice`           | `string`                   | No       | `"aurora"`                           | `mllm.params.voice`, always sent; wins over `Params["voice"]`. Defaults to `aurora` when neither `Voice` nor `Params["voice"]` is set (blank values count as unset) |
| `Instructions`    | `string`                   | No       | —                                    | Optional; first `{"role": "system"}` entry in `mllm.messages`           |
| `Messages`        | `[]map[string]interface{}` | No       | —                                    | `mllm.messages`, after the `Instructions` message; omitted when both are empty |
| `GreetingMessage` | `string`                   | No       | —                                    | `mllm.greeting_message`                                                 |
| `FailureMessage`  | `string`                   | No       | —                                    | `mllm.failure_message`                                                  |
| `TurnDetection`   | `*Agora.MllmTurnDetection` | No       | `{mode: "server_vad"}`               | `mllm.turn_detection`. `WithMllmDirectAudio` only applies with `server_vad` |
| `Params`          | `map[string]interface{}`   | No       | —                                    | Extra `mllm.params` entries, sent unchanged; typed fields win           |
| `Tools`           | `[]*Agora.LlmTool`         | No       | —                                    | `mllm.tools`                                                            |
| `McpServers`      | `[]*Agora.McpServer`       | No       | —                                    | `mllm.mcp_servers`                                                      |

To cut response latency, enable `parameters.mllm_direct_audio` with `WithMllmDirectAudio(true)`. It sends caller audio straight to Prism, about 0.35 to 0.5 seconds from the end of speech to the first audio, compared with 0.75 to 1.4 seconds without it. It applies only with `turn_detection.mode` `server_vad`, mono audio, SAL off, and no SIP, and it is fixed when the agent starts; an update call cannot change it. The SDK never sets it automatically.

<!-- snippet: fragment -->
```go
agent := agentkit.NewAgent(client).
    WithMllm(vendors.NewRimePrism(vendors.RimePrismOptions{
        APIKey:          os.Getenv("RIME_API_KEY"),
        Instructions:    "You are Emma, a friendly assistant.",
        GreetingMessage: "Hi, I'm Emma. How can I help?",
    })).
    WithMllmDirectAudio(true)
```

### NewOpenAIGPTLive

GPT Live v3 uses `mllm.vendor: "openai_gpt_live"`, model `gpt-live-1`, and `wss://api.openai.com/v1/live/sessions`. Sessions use the production regional gateway and do not require a preview feature header.

The SDK omits `params.alpha_selector` by default. Set `AlphaSelector` only when a future preview contract requires an `OpenAI-Alpha` selector. Other tuning defaults remain owned by the provider. Explicit options override entries in `Params`. Zero and false values are preserved.

| Option | Type | Wire parameter / behavior |
|---|---|---|
| `APIKey` | string, required | `mllm.api_key` |
| `URL` | string | `mllm.url`; overrides base/path. Only the legacy `/v1/live` route on OpenAI's host is rewritten to `/v1/live/sessions`. Custom endpoints are preserved. |
| `Model` | `string` | `params.model`. Defaults to gpt-live-1. |
| `Voice` | `string` | `params.voice`. Output voice; provider default marin. Custom voice objects require PR #1522; use params after rollout. |
| `Prompt` | `string` | `params.prompt`. Session instructions. |
| `BaseURL` | `string` | `params.base_url`. Host when url is omitted; default wss://api.openai.com. |
| `Path` | `string` | `params.path`. WebSocket path; default /v1/live/sessions. |
| `AlphaSelector` | `string` | Optional `params.alpha_selector` for preview contracts; omitted by default. |
| `Headers` | `string` | `params.headers`. Extra provider request headers as a JSON string; protocol headers win. |
| `OutputIdleEndMs` | `*int` | `params.output_idle_end_ms`. Assistant silence boundary in ms; provider default 600. Zero disables inference. |
| `InputIdleEndMs` | `*int` | `params.input_idle_end_ms`. Caller silence boundary in ms; provider default 1500. |
| `OutputSilencePeak` | `*int` | `params.output_silence_peak`. Speech amplitude threshold on the 16-bit scale; provider default 50. |
| `OutputSampleRate` | `*int` | `params.output_sample_rate`. Graph PCM sample rate; provider default 24000. |
| `OutputBufferMs` | `*int` | `params.output_buffer_ms`. Initial audio cushion; provider default 0. Negative disables pacing. |
| `InputBatchMs` | `*int` | `params.input_batch_ms`. Mic append batching in ms. Join default 0; extension class default 100. |
| `ToolEnabled` | `*bool` | `params.tool_enabled`. Advertise graph tools; provider default false. Does not control delegate built-ins. |
| `Delegation` | `string` | `params.delegation`. Tool delegation mode; provider default responses. Fixed for the session. |
| `ResponsesModel` | `string` | `params.responses_model`. Tool delegate model; provider default gpt-5.6-sol. |
| `InterruptOnUserTurn` | `*bool` | `params.interrupt_on_user_turn`. Interrupt playback on caller speech; provider default false. |
| `SessionParams` | `map[string]interface{}` | `params.session_params`. Unmodelled v3 session fields. Cannot override model, delegation, audio, instructions or input. |
| `Instructions` | string | Compatibility alias for `prompt`; explicit prompt wins. |
| `GreetingMessage` | string | `mllm.greeting_message`; v3 may reword this request. |
| `Messages` | list | `mllm.messages`; prior conversation seeded by Agora. |
| `Tools` | `[]*Agora.LlmTool` | `mllm.tools`; inline REST tools exposed to GPT Live. Requires `WithTools(true)`. |
| `McpServerConfigs` | `[]*Agora.McpServer` | `mllm.mcp_servers`; typed MCP servers exposed to GPT Live. Takes precedence over `McpServers`. |
| `McpServers` | `[]map[string]interface{}` | Deprecated compatibility representation for `mllm.mcp_servers`; use `McpServerConfigs`. Missing transport defaults to `streamable_http`. |
| `FailureMessage` | string | `mllm.failure_message` |
| `InputModalities / OutputModalities` | string lists | Agora outer `mllm.input_modalities` / `mllm.output_modalities` |
| `Params` | object | Additional snake_case provider parameters. |
| `TurnDetection` | object | Unsupported in v3; ignored with a warning. |
| `InputAudioTranscription` | object | Legacy Realtime option; rejected for GPT Live v3. |

Backend PR #1522 is not assumed to be deployed, so custom voice objects, `responses_params`, and first-class `context_management` have no typed options. After rollout, opt in through raw `Params`; before rollout, use `Params.session_params.context_management` for context management. Leaving context management unset preserves the provider default.

For complete examples and main-body settings, see [GPT Live v3](../guides/openai-gpt-live-v3.md).

### NewAzureOpenAIRealtime

Package: `github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors`

<!-- snippet: fragment -->
```go
func NewAzureOpenAIRealtime(opts AzureOpenAIRealtimeOptions) *AzureOpenAIRealtime
```

Panics if `APIKey` or `URL` is empty, or if `TurnDetection` is nil. Azure OpenAI Realtime is a global MLLM provider and emits `mllm.vendor = "azure"`.

`MaxHistory` is serialized at `mllm.max_history`, not inside `mllm.params`. The generated API limits this field to Azure OpenAI Realtime; the cascading agent-level `WithMaxHistory` option configures `llm.max_history` and is unrelated.

#### AzureOpenAIRealtimeOptions

| Field | Type | Required | Default | Description |
|---|---|---|---|---|
| `APIKey` | `string` | Yes | — | Azure OpenAI API key |
| `URL` | `string` | Yes | — | Complete Azure Realtime WebSocket URL, including resource, API version, and deployment |
| `Model` | `string` | No | — | Model identifier under `mllm.params.model` |
| `Voice` | `string` | No | — | Voice identifier under `mllm.params.voice` |
| `Instructions` | `string` | No | — | System instructions under `mllm.params.instructions` |
| `GreetingMessage` | `string` | No | — | Initial greeting |
| `MaxHistory` | `*int` | No | — | Azure-only conversation history limit at `mllm.max_history` |
| `OutputModalities` | `[]string` | No | — | Output modalities |
| `Messages` | `[]map[string]interface{}` | No | — | Conversation messages for short-term memory |
| `Tools` | `[]*Agora.LlmTool` | No | — | Inline REST tools exposed to the MLLM |
| `McpServers` | `[]*Agora.McpServer` | No | — | MCP servers exposed to the MLLM |
| `TurnDetection` | `*Agora.MllmTurnDetection` | Yes | — | Required MLLM turn detection configuration; overrides top-level turn detection |

### NewGeminiLive

`NewGeminiLive` supports existing Gemini Live models, both public Gemini 3.8 voice models, and the preview models `gemini-4-live` (`GeminiLiveModel4Live`), `gemini-4-live-translate` (`GeminiLiveModel4LiveTranslate`), `models/gemini-live-1` (`GeminiLiveModelLive1`, Gemini Live 1). Gemini Live Duplex 1 (`models/gemini-live-duplex-1`) does not work on this vendor: `NewGeminiLive` panics for it, so use [`NewGeminiLiveDuplex`](#newgeminiliveduplex). The preview models route to the preview endpoint with `agora-feature: gemini`; every other model ID uses production routing. All use `greeting_message`. `GeminiLivePreviewURL` remains exported for source compatibility only; it does not enable preview routing. See [Preview Endpoint](../guides/preview-endpoint.md).

<!-- snippet: fragment -->
```go
func NewGeminiLive(opts GeminiLiveOptions) *GeminiLive
```

Panics if `APIKey` is empty. An empty `Model` defaults to `models/gemini-3.8-live`.

#### GeminiLiveOptions

| Field              | Type                       | Required | Default | Description |
| ------------------ | -------------------------- | -------- | ------- | ----------- |
| `APIKey`           | `string`                   | Yes      | —       | Google AI API key |
| `Model`            | `string`                   | No       | `models/gemini-3.8-live` | Gemini Live model identifier |
| `ThinkingLevel`    | `string`                   | No       | —       | `low`, `medium`, or `high`; sent as `params.thinking_level` only for `models/gemini-3.8-live-extended-thinking`, `gemini-4-live` and `models/gemini-live-1`, omitted when empty |
| `LanguageCodes`    | `[]string`                 | No       | —       | 3.8 language codes in `mllm.params.language_codes` |
| `URL`              | `string`                   | No       | Model-specific endpoint | Custom endpoint; 3.8 defaults to the Gemini Developer API host without preview gateway routing |
| `Instructions`     | `string`                   | No       | —       | System instruction |
| `Voice`            | `string`                   | No       | —       | Voice name |
| `GreetingMessage`  | `string`                   | No       | —       | Initial greeting |
| `FailureMessage`   | `string`                   | No       | —       | Fallback message |
| `InputModalities`  | `[]string`                 | No       | —       | Input modalities |
| `OutputModalities` | `[]string`                 | No       | —       | Output modalities |
| `Messages`         | `[]map[string]interface{}` | No       | —       | Conversation messages |
| `AdditionalParams` | `map[string]interface{}`   | No       | —       | Additional Gemini params |
| `TranslateTo`      | `string`                   | No       | —       | Target language, sent as `params.translate_to`; used by `gemini-4-live-translate` |
| `EchoTargetLanguage` | `*bool`                  | No       | —       | Sent as `params.echo_target_language`; used by `gemini-4-live-translate` |
| `Tools`            | `[]*Agora.LlmTool`          | No       | —       | Inline REST tools exposed to the MLLM |
| `McpServers`       | `[]*Agora.McpServer`        | No       | —       | MCP servers exposed to the MLLM |
| `TurnDetection`    | `*Agora.MllmTurnDetection` | No | — | MLLM turn detection configuration; overrides top-level turn detection |

### NewGeminiLiveDuplex

```go
func NewGeminiLiveDuplex(opts GeminiLiveDuplexOptions) *GeminiLiveDuplex
```

Gemini Live Duplex 1 preview full-duplex voice model. Sends `mllm.vendor: "gemini_duplex"` (`vendors.MllmVendorGeminiDuplex`) and routes to the preview endpoint with `agora-feature: gemini`. Panics if `APIKey` is empty, `ThinkingLevel` is invalid, or `TurnDetection` has a mode other than `server_vad`. `turn_detection` is always sent as `{"mode": "server_vad"}`. Limits: English (en-US) only, server VAD only, no conversation history or text input, prebuilt voices only.

| Field | Type | Required | Default | Description |
| ----- | ---- | -------- | ------- | ----------- |
| `APIKey` | `string` | Yes | — | Google API key, sent as `mllm.api_key` |
| `Model` | `string` | No | `models/gemini-live-duplex-1` | `mllm.params.model` (`GeminiLiveDuplexModelLiveDuplex1`); any string is accepted |
| `URL` | `string` | No | `wss://generativelanguage.googleapis.com/v1beta/interactions/live` | `mllm.url` (`GeminiLiveDuplexURL`), always sent |
| `Voice` | `string` | No | — | Prebuilt voice, `params.voice` |
| `Language` | `string` | No | — | `params.language` |
| `Instructions` | `string` | No | — | `params.instructions` |
| `ThinkingLevel` | `string` | No | — | `low`, `medium`, or `high`; `params.thinking_level`, omitted when empty |
| `GoogleSearch` | `*bool` | No | — | `params.google_search`, omitted when nil |
| `GreetingMessage` / `FailureMessage` | `string` | No | — | `mllm.greeting_message` / `mllm.failure_message` |
| `AdditionalParams` | `map[string]interface{}` | No | — | Extra `mllm.params`; typed options win |
| `Tools` / `McpServers` | slices | No | — | Same as `NewGeminiLive` |
| `TurnDetection` | `*Agora.MllmTurnDetection` | No | — | Only `server_vad` (or unset mode); `server_vad_config` is kept |

### NewXaiGrok

<!-- snippet: fragment -->
```go
func NewXaiGrok(opts XaiGrokOptions) *XaiGrok
```

xAI Grok MLLM vendor (`mllm.vendor`: `"xai"`). Panics if `APIKey` is empty. Defaults `URL` to `wss://api.x.ai/v1/realtime`.

> `NewXAIGrok` / `XAIGrokOptions` are deprecated aliases.

#### XaiGrokOptions

Same fields as `XAIGrokOptions` below.

### NewXAIGrok (deprecated)

<!-- snippet: fragment -->
```go
func NewXAIGrok(opts XAIGrokOptions) *XAIGrok
```

Deprecated. Use `NewXaiGrok` instead.

#### XAIGrokOptions

| Field | Type | Required | Default | Description |
|---|---|---|---|---|
| `APIKey` | `string` | Yes | — | xAI API key |
| `URL` | `string` | No | `"wss://api.x.ai/v1/realtime"` | Realtime WebSocket URL |
| `Voice` | `string` | No | — | Voice identifier |
| `Language` | `string` | No | — | Language code |
| `SampleRate` | `*int` | No | — | Audio sample rate in Hz |
| `GreetingMessage` | `string` | No | — | Initial greeting |
| `FailureMessage` | `string` | No | — | Fallback message |
| `InputModalities` | `[]string` | No | — | Input modalities |
| `OutputModalities` | `[]string` | No | — | Output modalities |
| `Messages` | `[]map[string]interface{}` | No | — | Conversation messages |
| `Params` | `map[string]interface{}` | No | — | Additional xAI params |
| `Tools` | `[]*Agora.LlmTool` | No | — | Inline REST tools exposed to the MLLM |
| `McpServers` | `[]*Agora.McpServer` | No | — | MCP servers exposed to the MLLM |
| `TurnDetection` | `*Agora.MllmTurnDetection` | No | — | `agora_vad` / `server_vad` turn detection |

### NewVertexAI

<!-- snippet: fragment -->
```go
func NewVertexAI(opts VertexAIOptions) *VertexAI
```

 Panics if `ProjectID` or `ADCredentialsString` is empty.

#### VertexAIOptions

| Field             | Type       | Required | Default                  | Description                                     |
| ----------------- | ---------- | -------- | ------------------------ | ----------------------------------------------- |
| `ProjectID`       | `string`   | Yes      | —                        | GCP project ID                                  |
| `Location`        | `string`   | No       | `"us-central1"`          | GCP region                                      |
| `Model`           | `string`   | No       | `"gemini-2.0-flash-exp"` | Model identifier                                |
| `URL`             | `string`   | No       | —                        | Custom realtime WebSocket URL                   |
| `ADCredentialsString` | `string` | Yes     | —                        | ADC JSON credentials string                     |
| `Voice`           | `string`   | No       | —                        | Voice name                                      |
| `Instructions`    | `string`                   | No       | —                        | System instruction                              |
| `Messages`        | `[]map[string]interface{}` | No       | —                        | Conversation messages                           |
| `GreetingMessage` | `string`                   | No       | —                        | Initial greeting                                |
| `FailureMessage`  | `string`                   | No       | —                        | Fallback message                                |
| `InputModalities` | `[]string`                 | No       | —                        | Input modalities                                |
| `OutputModalities` | `[]string`                | No       | —                        | Output modalities                               |
| `AdditionalParams` | `map[string]interface{}`  | No       | —                        | Additional Vertex/Gemini params                 |
| `Tools`            | `[]*Agora.LlmTool`         | No       | —                        | Inline REST tools exposed to the MLLM           |
| `McpServers`       | `[]*Agora.McpServer`       | No       | —                        | MCP servers exposed to the MLLM                 |
| `TurnDetection`    | `*Agora.MllmTurnDetection` | No | — | MLLM turn detection configuration; overrides top-level turn detection |

## CN TTS Vendors

The following constructors live in `github.com/AgoraIO/agora-agents-go/v2/agentkit/cn/vendors`.

### NewMiniMaxDuplexTTS

MiniMax Duplex currently has only a CN implementation (`tts.vendor = "minimax_duplex"`). It uses BYOK credentials and does not infer an Agora-managed MiniMax preset. The constructor follows the existing CN MiniMax helper, with required `Key`, `Model`, and `VoiceSetting.VoiceID` rather than a timbre mix.

<!-- snippet: fragment -->
```go
import cnvendors "github.com/AgoraIO/agora-agents-go/v2/agentkit/cn/vendors"

tts := cnvendors.NewMiniMaxDuplexTTS(cnvendors.MiniMaxDuplexTTSOptions{
    Key:   "<minimax-key>",
    Model: "speech-2.8-turbo",
    VoiceSetting: &cnvendors.MiniMaxDuplexVoiceSetting{
        VoiceID: "female-shaonv",
    },
    AudioSetting: &cnvendors.MiniMaxDuplexAudioSetting{
        SampleRate: 24000,
        Format:     "pcm",
        Channels:   1,
    },
})
```

Duplex also accepts `URL`, `PronunciationDict`, `VoiceModify` (`Pitch`, `Intensity`, `Timbre`, `SoundEffects`), `LanguageBoost`, `TextNormalizationMode`, `SubtitleEnable`, `SubtitleType`, `ContinuousSound`, and `SessionID`. Voice speed, volume, and pitch use `*float64`; optional booleans use pointers so explicit `false` is preserved. `GetSampleRate()` reads `AudioSetting.SampleRate`.

`AdditionalParams` accepts extra provider parameters, with named options taking precedence. `SkipPatterns` is also supported.

## CN STT and MLLM Vendors

The following constructors live in `github.com/AgoraIO/agora-agents-go/v2/agentkit/cn/vendors` and are used with `agentkit/cn.Agent`.

### NewQwenOmni

<!-- snippet: fragment -->
```go
func NewQwenOmni(opts QwenOmniOptions) *QwenOmni
```

Panics if `APIKey`, `Model`, or `URL` is empty. Qwen Omni is a mainland China MLLM provider and emits `mllm.vendor = "qwen_omni"`. `TurnDetection` is optional and is omitted from the request when unset.

#### QwenOmniOptions

| Field | Type | Required | Default | Description |
|---|---|---|---|---|
| `APIKey` | `string` | Yes | — | DashScope API key |
| `Model` | `string` | Yes | — | Qwen Omni realtime model identifier |
| `URL` | `string` | Yes | — | Complete realtime WebSocket URL |
| `Voice` | `string` | No | — | Voice identifier under `mllm.params.voice` |
| `Instructions` | `string` | No | — | System instructions under `mllm.params.instructions` |
| `GreetingMessage` | `string` | No | — | Initial greeting |
| `FailureMessage` | `string` | No | — | Fallback message |
| `InputModalities` | `[]string` | No | — | Input modalities |
| `OutputModalities` | `[]string` | No | — | Output modalities |
| `Messages` | `[]map[string]interface{}` | No | — | Conversation messages for short-term memory |
| `Params` | `map[string]interface{}` | No | — | Additional realtime parameters; explicit entries override typed defaults |
| `Tools` | `[]*Agora.LlmTool` | No | — | Inline REST tools exposed to Qwen Omni |
| `McpServers` | `[]*Agora.McpServer` | No | — | Typed MCP servers exposed to Qwen Omni |
| `TurnDetection` | `*Agora.MllmTurnDetection` | No | — | Optional MLLM turn detection configuration; overrides top-level turn detection |

### NewQwenSTT

<!-- snippet: fragment -->
```go
func NewQwenSTT(opts QwenSTTOptions) *QwenSTT
```

Mainland China Qwen ASR provider (`asr.vendor = "qwen"`). Panics if `APIKey` is empty. The explicit key takes precedence over `AdditionalParams["api_key"]`. Recognition language comes from the agent's `TurnDetectionConfig.Language`.

#### QwenSTTOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | DashScope API key |
| `AdditionalParams` | `map[string]any` | No | Additional Qwen ASR parameters |

<!-- snippet: fragment -->
```go
import cnvendors "github.com/AgoraIO/agora-agents-go/v2/agentkit/cn/vendors"

stt := cnvendors.NewQwenSTT(cnvendors.QwenSTTOptions{APIKey: "<dashscope-key>"})
```

### NewStepFunSTT

<!-- snippet: fragment -->
```go
func NewStepFunSTT(opts StepFunSTTOptions) *StepFunSTT
```

Mainland China StepFun ASR provider (`asr.vendor = "stepfun"`). Requires `APIKey` and accepts `AdditionalParams`, with the explicit key taking precedence. Recognition language comes from the agent's turn detection configuration.

<!-- snippet: fragment -->
```go
stt := cnvendors.NewStepFunSTT(cnvendors.StepFunSTTOptions{APIKey: "<stepfun-key>"})
```

### NewFengmingSTT

<!-- snippet: fragment -->
```go
func NewFengmingSTT(options ...FengmingSTTOptions) *FengmingSTT
```

Options are optional, preserving the existing `NewFengmingSTT()` call. More than one options value causes a panic. Fengming is the Agora-managed default ASR provider for the mainland China AgentKit facade.

REST `asr.language` still comes from `TurnDetectionConfig.Language`. `Keywords` is serialized at the top level as `asr.keywords`. `AdditionalParams` is copied unchanged under `asr.params`; AgentKit does not inspect, remove, or override keys in that map.

#### FengmingSTTOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `Keywords` | `[]string` | No | Hotwords forwarded as top-level `asr.keywords` |
| `AdditionalParams` | `map[string]interface{}` | No | Additional Fengming parameters copied unchanged under `asr.params` |

---

## Avatar Vendors

### NewLiveAvatarAvatar

<!-- snippet: fragment -->
```go
func NewLiveAvatarAvatar(opts LiveAvatarAvatarOptions) *LiveAvatarAvatar
```

Panics if `APIKey` or `AgoraUID` is empty, or if `Quality` is not one of `"low"`, `"medium"`, `"high"`.

Required TTS sample rate: **24kHz** (`SampleRate24kHz`)

#### LiveAvatarAvatarOptions

| Field                 | Type     | Required | Description                                      |
| --------------------- | -------- | -------- | ------------------------------------------------ |
| `APIKey`              | `string` | Yes      | LiveAvatar API key                               |
| `Quality`             | `string` | Yes      | `"low"`, `"medium"`, or `"high"`                 |
| `AgoraUID`            | `string` | Yes      | UID for avatar's video stream                    |
| `AgoraToken`          | `string` | No       | Avatar Agora token. Auto-generated when omitted. |
| `AvatarID`            | `string` | No       | LiveAvatar avatar ID                             |
| `Enable`              | `*bool`  | No       | Enable or disable the avatar (default: `true`)   |
| `DisableIdleTimeout`  | `*bool`  | No       | Disable the idle timeout                         |
| `ActivityIdleTimeout` | `*int`   | No       | Idle timeout in seconds (default: 120)           |

### NewAkoolAvatar

<!-- snippet: fragment -->
```go
func NewAkoolAvatar(opts AkoolAvatarOptions) *AkoolAvatar
```

Panics if `APIKey` is empty.

Required TTS sample rate: **16kHz** (`SampleRate16kHz`)

#### AkoolAvatarOptions

| Field              | Type                     | Required | Description |
| ------------------ | ------------------------ | -------- | ----------- |
| `APIKey`           | `string`                 | Yes      | Akool API key |
| `AvatarID`         | `string`                 | No       | Avatar ID |
| `Enable`           | `*bool`                  | No       | Enable or disable the avatar |
| `AdditionalParams` | `map[string]interface{}` | No       | Additional vendor params |

### NewHeyGenAvatar (deprecated)

<!-- snippet: fragment -->
```go
func NewHeyGenAvatar(opts HeyGenAvatarOptions) *HeyGenAvatar
```

Deprecated alias for the LiveAvatar-compatible avatar shape. Use `NewLiveAvatarAvatar` for new integrations.

### NewAnamAvatar

<!-- snippet: fragment -->
```go
func NewAnamAvatar(opts AnamAvatarOptions) *AnamAvatar
```

Panics if `APIKey` is empty.

#### AnamAvatarOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | Anam API key |
| `AvatarID` | `string` | No | Anam avatar identifier (wire key: `params.avatar_id`) |
| `AvatarModel` | `string` | No | Anam model, such as `cara_mk4` for Cara 4 portrait mode |
| `VideoWidth` | `*int` | No | Output width in pixels; set together with `VideoHeight` |
| `VideoHeight` | `*int` | No | Output height in pixels; set together with `VideoWidth` |
| `Enable` | `*bool` | No | Enable or disable the avatar |
| `AdditionalParams` | `map[string]interface{}` | No | Additional vendor params |

### NewGenericAvatar

<!-- snippet: fragment -->
```go
func NewGenericAvatar(opts GenericAvatarOptions) *GenericAvatar
```

Panics if `APIKey`, `APIBaseURL`, `AvatarID`, or `AgoraUID` is empty. `AgoraAppID`, `AgoraChannel`, and `AgoraToken` are optional; AgentKit fills them from the session on `Start()` when omitted.

Generic avatars do not enforce a fixed TTS sample rate. Use the sample rate required by your avatar provider.

#### GenericAvatarOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `APIKey` | `string` | Yes | Generic avatar vendor API key |
| `APIBaseURL` | `string` | Yes | Generic avatar API endpoint |
| `AvatarID` | `string` | Yes | Avatar identifier |
| `AgoraUID` | `string` | Yes | UID for avatar video stream; use a different UID from `AgentUID` |
| `AgoraToken` | `string` | No | Avatar token; auto-generated with the same token format as agent tokens when omitted |
| `AgoraAppID` | `string` | No | Overrides session App ID |
| `AgoraChannel` | `string` | No | Overrides session channel |
| `Enable` | `*bool` | No | Enable or disable the avatar |
| `AdditionalParams` | `map[string]interface{}` | No | Additional vendor params |

### Branded generic avatar providers

`NewTavus(TavusOptions) *Tavus`, `NewProtoface(ProtofaceOptions) *Protoface`,
and `NewLemonSlice(LemonSliceOptions) *LemonSlice` are exported by
`agentkit/vendors`. They reuse GenericAvatar validation, serialization, session
defaults, and managed tokens with wire vendor `generic`. Their options expose
all GenericAvatarOptions fields directly.

Default APIBaseURL values are `https://tavusapi.com/v2/conversations/agora`,
`https://api.protoface.com/v1/agora`, and
`https://lemonslice.com/api/liveai/agora`, respectively. Explicit overrides are
retained. Tavus and Protoface still require AvatarID. LemonSlice defaults AvatarID
to the vendor-recommended fixed `lemonslice`, while retaining explicit overrides.

| LemonSlice option | Type | avatar.params key |
|---|---|---|
| AgentID | *string | agent_id |
| AgentImageURL | *string | agent_image_url |
| AgentImageBase64 | *string | agent_image_base64 |
| AspectRatio | *string | aspect_ratio |

Exactly one selector must be a nonempty string in effective merged params.
Empty, whitespace-only, or nonstring supplied selectors panic, including malformed
alternative selectors. Typed fields override matching AdditionalParams keys.
AspectRatio accepts only `2x3`, `9x16`, or `1x1`; nil omits the field
(provider default `2x3`). Input maps are not mutated.
See [provider examples](../guides/avatars.md#tavus-protoface-and-lemonslice-providers).

## CN Avatar Vendors

CN avatar constructors live in `github.com/AgoraIO/agora-agents-go/v2/agentkit/cn/vendors` and are used with `agentkit/cn.Agent.WithAvatar`.

For CN STT, LLM, and TTS constructors, see [Vendors concept — CN Vendors](../concepts/vendors.md#cn-vendors-agentkitcnvendors).

### NewSensetimeAvatar

Package: `github.com/AgoraIO/agora-agents-go/v2/agentkit/cn/vendors`

Use with `agentkit/cn.Agent.WithAvatar`. See [Avatars Guide](../guides/avatars.md#sensetime-avatar-example-cn) for a full example.

<!-- snippet: fragment -->
```go
func NewSensetimeAvatar(opts SensetimeAvatarOptions) *SensetimeAvatar
```

Panics if `AgoraUID`, `AppID`, or `AppKey` is empty.

Required TTS sample rate: **not enforced** (`RequiredSampleRate()` returns `0`). Configure TTS according to your SenseTime deployment.

`AgoraToken` is optional; AgentKit auto-generates `agora_token` on `Start()` when it is omitted and `AppCertificate` is configured on the client.

#### SensetimeAvatarOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `AgoraUID` | `string` | Yes | UID for avatar video stream; use a different UID from `AgentUID` |
| `AgoraToken` | `string` | No | Avatar Agora token; auto-generated when omitted |
| `AppID` | `string` | Yes | SenseTime app ID (wire key: `params.appId`) |
| `AppKey` | `string` | Yes | SenseTime app key |
| `SceneList` | `[]SensetimeScene` | No | Optional scene configuration with digital role settings |
| `Enable` | `*bool` | No | Enable or disable the avatar (default: `true`) |
| `AdditionalParams` | `map[string]interface{}` | No | Additional vendor params |

#### SensetimeScene

| Field | Type | Required | Description |
|---|---|---|---|
| `DigitalRole` | `SensetimeDigitalRole` | Yes | Digital role within the scene |

#### SensetimeDigitalRole

| Field | Type | Required | Description |
|---|---|---|---|
| `FaceFeatureID` | `string` | No | Face feature identifier (wire key: `params.sceneList[].digital_role.face_feature_id`) |
| `Position` | `SensetimePosition` | No | Avatar position (`x`, `y`) within the scene |
| `URL` | `string` | No | Avatar model package URL |

#### SensetimePosition

| Field | Type | Description |
|---|---|---|
| `X` | `int` | Horizontal position |
| `Y` | `int` | Vertical position |

### NewSpatiusAvatar

Package: `github.com/AgoraIO/agora-agents-go/v2/agentkit/cn/vendors`

Use with `agentkit/cn.Agent.WithAvatar`.

<!-- snippet: fragment -->
```go
func NewSpatiusAvatar(opts SpatiusAvatarOptions) *SpatiusAvatar
```

Panics if `SpatiusAPIKey`, `SpatiusAppID`, `SpatiusAvatarID`, or `AgoraUID` is empty.

Required TTS sample rate: **not enforced** (`RequiredSampleRate()` returns `0`). Configure TTS according to your Spatius deployment.

`AgoraToken` is optional; AgentKit auto-generates `agora_token` on `Start()` when it is omitted and `AppCertificate` is configured on the client.

#### SpatiusAvatarOptions

| Field | Type | Required | Description |
|---|---|---|---|
| `SpatiusAPIKey` | `string` | Yes | Spatius API key |
| `SpatiusAppID` | `string` | Yes | Spatius application ID |
| `SpatiusAvatarID` | `string` | Yes | Spatius avatar ID |
| `AgoraUID` | `string` | Yes | UID for avatar video stream; use a different UID from `AgentUID` |
| `AgoraToken` | `string` | No | Avatar Agora token; auto-generated when omitted |
| `Region` | `string` | No | Spatius service region, for example `cn-beijing` |
| `SampleRate` | `*SampleRate` | No | Avatar audio sample rate hint |
| `SessionExpireMinutes` | `*int` | No | Session validity duration in minutes |
| `Enable` | `*bool` | No | Enable or disable the avatar |
| `AdditionalParams` | `map[string]interface{}` | No | Additional vendor params |

---

## Sample Rate Constants

<!-- snippet: fragment -->
```go
const (
    LiveAvatarRequiredSampleRate = SampleRate24kHz
    AkoolRequiredSampleRate  = SampleRate16kHz  // 16000 Hz
)
```
