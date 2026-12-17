# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/).

## [Unreleased]

### Added

- Synced the v3 OpenAPI snapshot (`openapi.json` / `openapi.yaml`) with the 2026-11-27 preview API: semantic `pipeline.turn_detection.start_of_speech` now accepts `interrupt_duration_ms` (120–1200, default 160; shorter speech is ignored) and `prefix_padding_ms` (0–5000, default 800; audio kept from before the detected start), matching VAD. `v3.Pipeline.TurnDetection` is an open map, so these fields pass through without a type change.

### Fixed

- `AssignNumber` now sends only enabled inbound end-call conditions and supports `OnVoicemail`. It omits the unsupported `on_fax` and `on_conversation_complete` fields.
- AgentKit turn-detection conversion no longer rejects `end_of_speech.max_wait_ms: -1` (wait with no timeout), which the API accepts.
- The v3 preview guide now uses `AGORA_AGENTS_V3_BASE_URL`, the variable the SDK reads, instead of `AGORA_V3_BASE_URL`.

## [v3.0.0-alpha.4] — 2026-11-06

### Changed

- Updated the Conversational AI v3 preview with client tokens, string-UID RTM transport tokens, blank base URL handling, and structured error classification. The module-compatible Go SDK version remains `v2.14.0-alpha.4`; see its notes below.

### Added

- `agentkit.GenerateClientToken` for front-end token routes. It grants RTC and RTM only, with no ConvoAI service, so client tokens cannot authenticate ConvoAI REST calls. `UID` takes the string form of a numeric UID or a user account.
- A structured v3 error taxonomy shared with the Python and TypeScript SDKs. Every error from the `v3` package and from AgentKit paths that call v3 is a validation, configuration, connection (with a timeout subtype), or API (with a 412 precondition subtype) error. API covers non-2xx responses and 2xx responses that violate the API contract. Match categories with the new `v3.ErrValidation`, `v3.ErrConfiguration`, `v3.ErrConnection`, `v3.ErrTimeout`, `v3.ErrAPI`, and `v3.ErrPreconditionFailed` sentinels via `errors.Is`, or the new `*v3.ValidationError`, `*v3.ConfigurationError`, `*v3.ConnectionError`, and `*v3.APIError` types via `errors.As`; all implement the new `v3.Error` interface. `*v3.APIError` exposes the status code, headers, raw and parsed JSON body, `Detail`, `Reason`, and `RequestID`; `v3.ContractViolation` builds one for an unusable 2xx `*v3.Response[T]`. Cause chains are preserved: connection errors unwrap to the `net`/`context` error, non-2xx API errors unwrap to `*core.APIError`, and contract violations unwrap to their cause.

### Changed

- v3 error messages changed. Local validation errors now say `v3: ...` as before but are `*v3.ValidationError` values instead of plain strings; the invalid-base-URL, missing-App-ID, and authorization errors are `*v3.ConfigurationError`; authorization messages gain a `v3: invalid authorization: ` prefix. API errors read `v3: API error: status 404 AgentNotFound (request ID ...): <detail>` instead of `404: <body>`, and `*v3.PreconditionFailedError` reads `v3: precondition failed: status 412 ...`. Transport and body-read failures read `v3: request failed: ...` or `v3: request timed out: ...`. Migration: match with `errors.Is`/`errors.As` instead of comparing strings; `errors.As(err, &coreErr)` with `*core.APIError`, `errors.As(err, &stale)` with `*v3.PreconditionFailedError`, `errors.Is(err, context.DeadlineExceeded)`, and the AgentKit sentinels keep working.
- 2xx responses the SDK cannot use are now `*v3.APIError` contract violations carrying the real 2xx status, headers, body, and request ID: an undecodable or empty body (previously a plain decode error), a 412 reload without an ETag (`Latest` previously returned an empty ETag), and in AgentKit a saved agent or number GET without an ETag (previously sent as an invalid conditional write), a session start without `agent_session_id`, a has-more number page with a missing or repeated cursor (`AssignNumber` by E.164 previously reported `ErrNumberNotFound`), and an invalid number `inbound` value. Their messages change from `agentkit: ...` to `v3: API error: status 200 ...: <problem>`.
- Every v3 412 is now a `*v3.PreconditionFailedError`, including operations without a reload; their `Latest(ctx)` returns a validation error. `PreconditionFailedError.Cause` is now the `*v3.APIError` (which unwraps to `*core.APIError`).
- AgentKit's `ErrUnsupportedField`, `ErrNumberNotFound`, `ErrSecretRefNotSupported`, and `ErrUnsupportedSessionOperation` keep their names, identity, and messages and now also match `v3.ErrValidation`. Other AgentKit v3-path local errors (session option, state, and client checks) keep their messages and now match `v3.ErrValidation` or `v3.ErrConfiguration`.

### Fixed

- String-UID agents on Platform sessions now get an RTC + RTM + ConvoAI transport token instead of an RTC-only one, so they can log in to RTM, the session's data channel.
- A blank or whitespace-only v3 base URL (`V3Options.BaseURL`, `option.WithBaseURL`, or `AGORA_AGENTS_V3_BASE_URL`) now counts as unset instead of failing origin validation, and surrounding whitespace is ignored. The new `v3.ResolveBaseURL` is the single source of the v3 origin for both `v3.NewClient` and AgentKit.

## [v2.14.0-alpha.4] — 2026-11-06

### Changed

- Updated the module-compatible Go SDK for the Conversational AI v3 alpha.4 preview; see the `v3.0.0-alpha.4` section above for client token, transport, base URL, and error taxonomy details.

## [v3.0.0-alpha.3] — 2026-10-30

### Changed

- Updated the Conversational AI v3 preview with Basic/Token007 authentication, ConvoAI service grants, independent RTM expiration, preserved ASR provider languages, and the Sarvam `bulbul:v3` default. The module-compatible Go SDK version remains `v2.14.0-alpha.3`; see its notes below.

## [v2.14.0-alpha.3] — 2026-10-29

### Fixed

- Restored HTTP Basic authentication alongside Token007 for AgentKit and low-level clients, with complete-pair and conflicting-mode validation. RTC token generation remains independent of REST authentication.
- Preserved custom token expiration semantics: RTM login uses the whole-token lifetime, while `PrivilegeExpire` adjusts only RTC privileges.
- Generated ConvoAI REST tokens include the ConvoAI product service using the official token builder; regression tests decode signatures, services, identities, expiration, and session request authorization.
- Required provider ASR language parameters survive Platform conversion for AssemblyAI, Google, Microsoft, Sarvam, and Speechmatics.
- Sarvam TTS sends the required `bulbul:v3` model by default, preserving explicit overrides.

## [v3.0.0-alpha.2] — 2026-10-29

### Changed

- Corrected Platform provider serialization and documentation examples; added explicit ephemeral sessions, outbound call helpers, inbound end-call controls, optional extraction results, and compatible secret-key metadata decoding.

### Fixed

- Preserved Gemini URL credentials during Platform configuration normalization. SDK-generated RTC tokens are retained across failed-start retries and refreshed for new unkeyed session lifecycles after a successful start; caller-provided tokens remain unchanged.

## [v3.0.0-alpha.1] — 2026-10-28

### Changed

- **Conversational AI v3 preview availability** — The current preview rollout is available in the US region only. This describes preview availability; the SDK keeps its existing regional routing behavior for other areas.

## [v2.13.0] — 2026-10-29

### Added

- **RTZR STT** — Added the global `NewRTZRSTT` provider with typed options and `RtzrAsr`/`RtzrAsrParams` aliases.
- **Speak configuration** — Added `SpeakConfig` and `ParametersSpeak` aliases for `WithParameters` support of `parameters.speak.batch` in the global and CN facades.
- **Sarvam TTS options** — Added `SpeechSampleRate`, `EnablePreprocessing`, `Model`, flattened `AdditionalParams`, and `SarvamTTSLanguage` constants.

### Changed

- **Turn end playback metadata** — Turn analytics now expose optional `IntendedPlaybackDurationMs` for interrupted turns. `PlaybackDurationMs` reports actual playback for both normal and interrupted turns. Session documentation and regression tests cover missing values, zero durations, and pagination.
- **Gemini TTS production routing** — `NewGeminiTTS` and raw `tts.vendor = "gemini"` configurations now use the configured regional production endpoint without the `gemini-live` preview gate for the full session lifecycle. The v2.11.0 constructor, model constant, defaults, validation, and `tts.params` wire fields remain compatible; preview routing helpers and constants remain exported.
- **Deepgram STT credentials** — `APIKey` now serializes as `asr.params.api_key`. Legacy raw `key` configurations are normalized before sending, and both credential fields prevent managed ASR preset inference.
- **Sarvam TTS sample rate** — The deprecated `SampleRate` alias now serializes as `speech_sample_rate`; `SpeechSampleRate` takes precedence. Avatar validation recognizes the configured speech sample rate, including custom TTS configs.

- Tavus, Protoface, and LemonSlice are minimal provider wrappers with default API endpoints, explicit URL overrides, and shared GenericAvatar serialization, session defaults, and token handling.
- LemonSlice defaults AvatarID to the vendor-recommended fixed `lemonslice`; explicit overrides remain supported. Typed optional selector and aspect-ratio fields serialize directly in avatar.params and override AdditionalParams without mutating caller input.
- **Source compatibility:** these providers are no longer exact aliases of GenericAvatar, and LemonSliceOptions is now a superset rather than an exact GenericAvatarOptions alias. TavusOptions and ProtofaceOptions retain their GenericAvatarOptions aliases. LemonSlice now requires exactly one nonempty string selector (agent_id, agent_image_url, or agent_image_base64) in the effective merged parameters. Malformed supplied selectors are rejected. Optional aspect_ratio accepts only 2x3, 9x16, or 1x1; omission retains the provider default 2x3.

### Fixed

- **Credential redaction** — Debug logging now redacts RTZR client credentials and Sarvam subscription keys.

## [v2.12.0] — 2026-10-07

### Added

- **Tavus, Protoface, and LemonSlice avatar aliases** — AgentKit now exports `Tavus`, `Protoface`, `TavusOptions`, `ProtofaceOptions`, `NewTavus`, `NewProtoface`, `LemonSlice`, `LemonSliceOptions`, and `NewLemonSlice` from `agentkit/vendors`. All three providers reuse `GenericAvatar` configuration, validation, token handling, and the `generic` wire vendor. The avatar guide includes examples, with public API and serialization tests covering the aliases.

## [v2.11.0] — 2026-09-23

### Added

- **Gemini TTS preview** — Added the Agent Kit Gemini TTS provider with the `gemini-3.8-flash-tts` model, default `Puck` voice, and optional natural-language `style`. Credentials serialize inside `tts.params`.
- **Session-scoped TTS routing** — Gemini TTS selects the preview endpoint with `agora-feature: gemini-live` for the full session lifecycle, including raw TTS configs, without changing the shared client's production route. Gemini ASR, Gemini Live, and OpenAI GPT Live retain their production routing.

## [v2.10.0] — 2026-09-18

### Added

- **Smallest AI providers** — Added `NewSmallestAISTT` and `NewSmallestAITTS` with typed provider options, passthrough parameters, and request-shape coverage.
- **Typed MLLM tools and MCP servers** — AgentKit MLLM vendors now expose typed inline REST `Tools` and `McpServers` at the top-level `mllm` fields. Qwen Omni and mainland-China LLM vendors support the same options, while the existing map-based GPT Live MCP option remains compatible.

### Changed

- **Gemini Live routing** — All Gemini Live model IDs now use the regional production gateway without a preview feature header and send `greeting_message`. The exported `GeminiLivePreviewURL` and `PreviewFeatureGeminiLive` symbols remain available only for source compatibility and no longer opt requests into preview routing.
- **OpenAI GPT Live routing** — `NewOpenAIGPTLive` now uses the production regional gateway and no longer sends the preview `agora-feature: live-models` gate. Its typed REST tool and MCP configuration options are documented alongside the production contract.

### Fixed

- **Configuration cloning** — `CloneValue` preserves nil slices as nil, keeps empty slices serializable as `[]`, and copies string/int slices without aliasing the source configuration.

## [v2.9.0] — 2026-09-15

### Added

- **Gemini 3.8 Live MLLM** — `NewGeminiLive` now supports `models/gemini-3.8-live` and `models/gemini-3.8-live-extended-thinking`. The standard Live model is the default; Extended Thinking accepts `low`, `medium`, or `high` through `ThinkingLevel`.

### Changed

- **Gemini Live routing and credentials** — Gemini 3.8 sessions use the preview gateway with `agora-feature: gemini-live`, send the Google credential as top-level `mllm.api_key`, and keep older Gemini Live model IDs on the production route.
- **Gemini Live documentation** — The vendor reference and MLLM guide document the existing `GeminiLive` API for both 3.8 models and the Extended Thinking level.

## [v2.8.1] — 2026-09-11

### Changed

- **OpenAI GPT Live defaults** — `NewOpenAIGPTLive` now defaults to the shortened `gpt-live-1` model name and omits the alpha selector. Explicit `Model` and `AlphaSelector` options remain available for future preview contracts.

## [v2.8.0] — 2026-09-10

### Added

- **Generated filler words** — AgentKit now exposes generated filler content types and mode constants, including optional service-default generation and custom OpenAI-compatible filler LLM configuration.
- **Inline LLM tools** — Global and mainland China LLM vendor options now accept typed `Tools` definitions for inline REST function calls. AgentKit exposes the generated `LlmTool` types, and tool execution is enabled with `WithTools(true)` alongside MCP tools.
- **OpenAI GPT Live v3** — Added the preview `NewOpenAIGPTLive` MLLM vendor with typed session, audio, tool-delegation, endpoint, and MCP options. It routes sessions through the preview gateway and defaults to the `gpt-live-1-diamond-alpha` model and required `quicksilver=v3` contract selector.
- **Gemini ASR production support** — `NewGeminiSTT` is now a global production vendor backed by the generated Gemini schema. It supports recognition language, language hints, custom vocabulary, word timestamps, SMART/VERBATIM transcription modes, diarization, sample rate, and additional vendor parameters.

### Changed

- **Ares and Fengming STT parameters** — `Keywords` is emitted as top-level `asr.keywords`; other `AdditionalParams` remain under `asr.params`, while nested `AdditionalParams["keywords"]` is rejected to prevent ambiguous requests.
- **Restricted single-value options** — Inline tool execution mode and generated filler fallback strategy now use named string types and exported constants instead of unrestricted string pointers.
- **Gemini ASR routing and compatibility** — Gemini ASR now uses the normal regional production endpoint and generated request validation. The deprecated `LanguageCodes` option remains compatible as an alias for `LanguageHints`, which serializes as `params.language_hints` and takes precedence when both are set.

### Fixed

- **GPT Live v3 contract selection** — `NewOpenAIGPTLive` now serializes `params.alpha_selector: "quicksilver=v3"` by default so preview workers consistently send the required OpenAI alpha header. Callers can still override the selector explicitly.

## [v2.7.0] — 2026-08-26

### Added

- **Automatic preview routing** — `NewAgoraClient` detects preview providers from the resolved start body and binds preview routing to that session.
- **Gemini preview ASR** — `NewGeminiSTT` (`gemini-3.5-transcribe-live`), a cascading ASR stage served only by the preview gateway.
- **Gemini ASR language selection** — `LanguageCodes` serializes to `params.language_codes`, replacing the singular `params.language` this vendor previously sent. Omitted from the request when nil, which is how the provider spells auto-detect. `GeminiSTTOptions` has no `Language` field: the top-level `asr.language` comes from turn detection, as it does for every STT vendor.
- **Gemini ASR custom vocabulary** — `CustomVocabulary` biases recognition toward supplied words and phrases via `params.custom_vocabulary`. Omitted from the request when nil.
- **Session-scoped preview state** — preview routing follows every session lifecycle request, while GA sessions and `StopAgent` remain on production routing.
- **Debug redaction** — `RedactSecrets` replaces vendor API keys, RTC tokens, and the App ID with `[REDACTED]` in `Debug: true` output. Empty strings stay visible so an unset environment variable remains diagnosable.

### Fixed

- **Gemini ASR parameter compatibility** — `WordTimestamp` is now omitted unless explicitly set. Enabling it together with `CustomVocabulary` fails locally instead of sending a combination Gemini does not support.

### Notes

- The gate header is applied in a wrapped `core.HTTPClient` rather than via `option.WithHTTPHeader`, so header-map replacement cannot drop it. A custom `HTTPClient` passed to `AgoraClientOptions` is wrapped for preview sessions.

### Documentation

- Added [Preview Endpoint](docs/guides/preview-endpoint.md), covering the gate header, intake-node failure signatures, and how to add a future preview family.
- Documented every key the shared builder injects into a vendor config map, and why a preview provider must be verified against the resolved request body rather than the vendor constructor output — a value written under a spelling the route ignores fails silently.

## [v2.6.1] — 2026-08-19

### Fixed

- **Speechmatics credential field** — `SpeechmaticsSTT` now emits the REST-compatible `asr.params.key`. `SpeechmaticsSTTOptions.Key` is preferred; the deprecated `APIKey` field remains supported and is normalized to `key`.

## [v2.6.0] — 2026-08-10

### Added

- **Azure OpenAI Realtime MLLM** — `vendors.NewAzureOpenAIRealtime` configures Azure-hosted realtime sessions (`mllm.vendor`: `"azure"`) with model, voice, instructions, output modalities, and greeting support.
- **Qwen Omni MLLM (mainland China)** — `cn/vendors.NewQwenOmni` (`mllm.vendor`: `"qwen_omni"`), plus `cn.Agent.WithMllm` and the `cn/vendors.MLLM` alias, so mainland China agents can run realtime MLLM pipelines.
- **Typecast TTS** — `vendors.NewTypecastTTS` (`tts.vendor`: `"typecast"`) with `SkipPatterns` and passthrough `AdditionalParams`.
- **Ares ASR** — `vendors.NewAresSTT`, the Agora-managed global ASR provider, with optional `Keywords` hints.
- **Fengming keyword hints** — `cn/vendors.NewFengmingSTT` now accepts an optional `FengmingSTTOptions` with `Keywords` and `AdditionalParams`; the existing no-argument call still works.
- **Configurable API base URL** — Setting `AGORA_AGENTS_API_BASE_URL` pins the client to a fixed base URL, bypassing DNS-based domain selection and region cycling. The area-specific Conversational AI path suffix is still appended.

### Changed

- **AssemblyAI ASR** — `AssemblyAISTTOptions.URI` is renamed to `WsURL` and now serializes as `asr.params.ws_url` instead of `asr.params.uri`. Callers setting `URI` must rename the field.
- **Generated core refresh** — Regenerated core types for the latest Conversational AI schema, adding `AresAsrParams`, `FengmingAsrParams`, `TypecastTts`, and the `azure` and `qwen_omni` MLLM vendors.
- **MLLM routing docs** — `docs/guides/regional-routing.md` documents the MLLM package boundary: the global Azure constructor belongs to the global `agentkit` client and Qwen Omni to the `agentkit/cn` facade.

## [v2.2.0] — 2026-06-05

### Added

- **Expanded provider surface** — Added generated API support for the latest Conversational AI vendors and configuration types, including Dify LLM and Generic Avatar.
- **Interaction language handling** — AgentKit now consistently derives REST `asr.language` from `TurnDetectionConfig.Language` while keeping provider-specific STT language values under `asr.params`.
- **Deepgram keyterm** — Added `Keyterm` support on `DeepgramSTT`, serialized as `asr.params.keyterm`.

### Changed

- **Agent instance name** — Removed `WithName` from the `Agent` builder. Set the `/join` `name` field with `CreateSessionOptions.Name` instead; when omitted, AgentKit generates `agent-<unix_timestamp>`.
- **MiniMax managed presets** — MiniMax preset-backed TTS now keeps the preset model as an internal hint while sending only supported partial TTS settings such as `voice_setting.voice_id`.
- **Vertex AI LLM routing** — `NewVertexAILLM` now keeps project and location in the generated endpoint URL instead of duplicating them in `llm.params`.

### Fixed

- **Provider wire keys** — Corrected alias-sensitive TTS payloads so Google TTS emits `VoiceSelectionParams` and `AudioConfig`, Rime TTS emits `modelId`, and Murf TTS preserves `voiceId`.
- **AgentKit request validation** — Start request validation preserves generated wire keys while still allowing preset and pipeline-backed partial configs.
- **Request body coverage** — Added regression tests for BYOK, preset-backed, mixed preset/BYOK, and pipeline override request shapes across provider configurations.
- **TTS vendor tests** — Added Microsoft TTS coverage to the vendor helper test matrix.

## [v2.1.0] — 2026-06-02

### Added

- **Turn detection language** — AgentKit now manages Agora interaction language through `TurnDetectionConfig.Language`, validates it against the supported BCP-47 language list, and sends the default `en-US` when no language is provided.
- **Provider parameter parity** — ASR, LLM, MLLM, TTS, and avatar wrappers expose typed provider parameters plus passthrough fields where the generated core supports additional properties.

### Changed

- **Generated core refresh** — Regenerated core types from the v2.1 API schema.
- **Deepgram TTS passthrough** — `NewDeepgramTTS` now uses `AdditionalParams` for passthrough fields and flattens them into `tts.params`; the removed nested `params.params` shape is no longer documented or emitted.
- **OpenAI TTS** — Docs and tests now reflect the generated core shape, including `Instructions` and `Speed` under `tts.params`.
- **TTS provider docs** — Updated TTS provider reference tables to match implemented wrapper fields and generated core params.

### Fixed

- **Managed-provider validation** — AgentKit validation now distinguishes preset-backed providers from BYOK providers so required provider fields are only required when credentials are caller-supplied.
- **Language placement** — Provider-specific STT language values remain under `asr.params`; the REST `asr.language` field is populated from `turn_detection.language`.
- **Deepgram TTS explicit fields** — `AdditionalParams` can no longer override explicit `APIKey`, `Model`, `BaseURL`, or `SampleRate` values.

## [v2.0.0] — 2026-05-21

AgentKit alignment for Conversational AI v2.7.

### Added

- **Alias parity** — Exported `SttConfig`, session/conversation type aliases, `IsAvatarTokenManaged`, think type aliases, and cross-SDK discovery table in `docs/reference/agent.md`.
- **`AgoraClient.Telephony` and `AgoraClient.PhoneNumbers`** — AgentKit callers can reach the v2.7 telephony and phone-number REST endpoints without rebuilding the generated client.
- **`vendors.NewXaiGrok`** — xAI Grok MLLM sessions (`mllm.vendor`: `"xai"`), matching the TypeScript `XaiGrok` shape. `NewXAIGrok` remains as a deprecated alias.
- **`vendors.NewGenericAvatar` and `IsGenericAvatar`** — Generic avatar wrapper for custom avatar providers.
- **Avatar parameter enrichment** — Generic avatars get `agora_appid`, `agora_channel`, and `agora_token` from the session when omitted; LiveAvatar and HeyGen get `agora_token` auto-generated when omitted.
- **`WithGreetingConfigs`** — `llm.greeting_configs`, including v2.7 `interruptable`.
- **`GetTurnsOptions` and `GetAllTurns`** — Turn pagination helpers. `GetAllTurns` returns the full response with aggregated `Turns`.
- **Think action constants** — `ThinkOnListeningAction*`, `ThinkOnThinkingAction*`, and `ThinkOnSpeakingAction*` for v2.7 Think actions.
- **Interruption constants** — `InterruptionModeStartOfSpeech`, `InterruptionModeKeywords`, `InterruptionDisabledStrategyAppend`, and `InterruptionDisabledStrategyIgnore` for the v2.7 `interruption` object.
- **Speak priority constants** — `SpeakPriorityInterrupt`, `SpeakPriorityAppend`, and `SpeakPriorityIgnore` for `AgentSession.Say`.
- **MLLM turn detection constants** — `MllmTurnDetectionModeAgoraVad`, `MllmTurnDetectionModeServerVad`, and `MllmTurnDetectionModeSemanticVad` for the MLLM `turn_detection.mode` field.
- **`AzureOpenAIOptions.Model`** — Emits `params.model` for parity with the TypeScript SDK; Azure ignores the value for chat completions, but downstream tooling and logs surface it.

### Changed

- **Repository and module path** — The repository has been updated to [`AgoraIO/agora-agents-go`](https://github.com/AgoraIO/agora-agents-go) (formerly `AgoraIO-Conversational-AI/agent-server-sdk-go`). Update imports to `github.com/AgoraIO/agora-agents-go/v2`.
- **Go module v2 path alignment** — `go.mod` now declares `module github.com/AgoraIO/agora-agents-go/v2`, and all SDK imports/examples use `/v2` paths so standard Go module resolution works for `v2.0.0`.
- **ConvoAI token options** — `GenerateConvoAIToken()` now accepts an integer `UID` and handles the internal token string conversion for users, agents, and avatars.
- **Avatar token generation** — Removed the dedicated `GenerateAvatarRtcToken()` wrapper; avatar RTC tokens use the existing ConvoAI token helper.
- **Session lifecycle naming** — Renamed the AgentKit lifecycle type to `AgentSessionLifecycle`; `SessionStatus` is now the generated API status alias.
- **`AgentSession.Start`** — Sends a map-based join payload after preset resolution, preventing generated structs from reintroducing empty provider-owned fields such as `llm.url`, `llm.api_key`, or `tts.params.key`.
- **`ToPropertiesMap`** — Builds vendor configs from maps directly for closer parity with Python and TypeScript AgentKit.
- **`GetTurns`** — Supports `page_index` and `page_size`; callers with more than one page should paginate or call `GetAllTurns`.
- **`Agent.ToPropertiesMap`** — Rejects MLLM + enabled avatar combinations before generating tokens or building properties; avatars currently require the cascading ASR/LLM/TTS pipeline.
- **Avatar vendor `ToConfig()`** — HeyGen, LiveAvatar, Akool, Anam, and Generic now spread `AdditionalParams` first so required fields like `api_key`, `quality`, and `agora_uid` always take precedence over caller overrides.
- **`OpenAIRealtime.ToConfig`** — Explicit `Params["model"]` overrides the named `Model`, matching the TypeScript SDK and the existing Gemini/Vertex AI/xAI Grok behavior.

### Documentation

- Documented v2.7 error `reason` codes, Think default behavior, event `112`, avatar token handling, Generic avatars, xAI Grok, Deepgram TTS, Murf, Anam, LiveAvatar, `pause_state_enabled`, `audio_scenario`, and `pipeline_id`.

### Migration Notes

- Deprecated aliases remain for compatibility. Use `NewXaiGrok` / `XaiGrok` / `XaiGrokOptions` instead of `NewXAIGrok` / `XAIGrok` / `XAIGrokOptions`, and `NewLiveAvatarAvatar` / `LiveAvatarAvatar` / `LiveAvatarAvatarOptions` instead of `NewHeyGenAvatar` / `HeyGenAvatar` / `HeyGenAvatarOptions`.
- In v2.7, omitting `ThinkOptions.OnListeningAction` uses the server default `interrupt`. Pass `agentkit.ThinkOnListeningActionInject.Ptr()` to preserve inject-style behavior.
- Avatar `AgoraUID` should be distinct from the session `AgentUID`. The SDK warns on collisions and preserves explicitly provided avatar tokens.
- Go consumers should install and import via the `/v2` module path, for example: `go get github.com/AgoraIO/agora-agents-go/v2@v2.0.0`.

## [v1.4.0] — 2026-05-13

### Added

- **`NewDeepgramTTS`** — New TTS vendor wrapper for Deepgram (Beta). Accepts `APIKey`, `Model`, `BaseURL`, `SampleRate`, `AdditionalParams`, and `SkipPatterns`.
- **`Agent.WithTools(enabled bool)` / `WithTools` option** — Dedicated builder method and constructor option to enable MCP tool invocation (`advanced_features.enable_tools`). Replaces the raw `WithAdvancedFeatures(&AdvancedFeatures{EnableTools: Agora.Bool(true)})` call.
- **LLM vendors: `Headers` field** — All four LLM vendors (`OpenAI`, `AzureOpenAI`, `Anthropic`, `Gemini`) now accept an optional `Headers map[string]string` field. Use this to pass custom HTTP headers to the LLM provider (e.g., tenant identifiers, routing headers).
- **`AgentSession.Think()` / `ThinkWithOptions()`** — Send a custom instruction to a running agent through the agent management API.
- **`Agent.WithInterruption()` / `WithInterruptionConfig()`** — Configure the new top-level `interruption` object for unified interruption control.
- **MLLM turn detection** — `NewOpenAIRealtime`, `NewGeminiLive`, and `NewVertexAI` now accept `TurnDetection`, which maps to `mllm.turn_detection` and overrides top-level turn detection for MLLM sessions.
- **`AudioScenario` AgentKit support** — Session params and AgentKit request construction now expose the top-level `parameters.audio_scenario` field.

### Fixed

- **MiniMax TTS preset stripping** — When a MiniMax reseller preset is inferred (`minimax_speech_2_6_turbo` or `minimax_speech_2_8_turbo`), the `group_id` and `url` fields are now correctly stripped from `tts.params` alongside `key` and `model`. Previously they were forwarded to the API, causing request failures.
- **MLLM enable flag** — `Agent.WithMllm()` now sets `mllm.enable = true` and removes the deprecated `advanced_features.enable_mllm` flag from generated requests.
- **MLLM wrapper shape** — MLLM vendors no longer emit removed fields such as `style`; docs and tests now reflect the v2.6 MLLM contract.
- **Preset-backed OpenAI TTS** — `NewOpenAITTS` no longer requires `APIKey` when a reseller preset supplies credentials server-side.
- **AgentKit parity coverage** — Added regression coverage for interruption, MLLM turn detection, Deepgram TTS, LLM headers, and deprecated MLLM flag cleanup.

## [v1.3.4] — 2026-04-28

### Fixed

- **Managed preset payload fields** — AgentKit start payloads now stay in a dynamic map shape after preset resolution so provider-owned fields removed for managed presets do not reappear as generated Go zero values.
- **Preset inference and stripping** — MiniMax and OpenAI TTS preset fields are inferred and stripped correctly during start request construction.
- **Keyless ARES ASR payloads** — Preset-backed ARES ASR configurations without explicit credentials are preserved instead of being overwritten by empty struct fields.

## [v1.3.3] — 2026-04-27

### Fixed

- **Region base URL construction** — Corrected geofence/region routing when building the Conversational AI API base URL. Added unit tests for area routing behavior.

## [v1.3.2] — 2026-04-23

### Fixed

- **`GeminiLive` and `VertexAI` MLLM `url` parameter** — The optional WebSocket URL override supported by `OpenAIRealtime` was not exposed on the other two MLLM vendors, making it impossible to point them at a custom endpoint. Both constructors now accept an optional `URL` field that is passed through to the API request.
- **Reseller API key support** — Preset-backed vendor configurations now correctly handle reseller-managed API keys without requiring caller-supplied credentials.

## [v1.3.0] — 2026-04-02

### Added

- **`AgentSession.GetTurns()`** — Retrieve conversation turn analytics for a running session.
- **Session-level `Preset` and `PipelineID`** — `CreateSessionOptions` now accepts `Preset` and `PipelineID`. Automatic reseller preset inference for supported Deepgram (nova-2, nova-3), OpenAI (gpt-4o-mini, gpt-4.1-mini, gpt-5-nano, gpt-5-mini), and MiniMax (speech-2.6-turbo, speech-2.8-turbo) models.
- **`AgentPresets` constants** — Type-safe preset constant map for discoverable session preset composition.
- **`LiveAvatarAvatar` and `AnamAvatar`** — New avatar vendor wrappers. `LiveAvatarAvatar` is the successor to `HeyGenAvatar` and emits `vendor: "liveavatar"`.

### Changed

- **`GeminiLive` MLLM wrapper** — Output now matches the Agora low-level MLLM contract; `messages` stays at top level.
- **Avatar sample-rate validation** — `CreateSession` validates TTS sample rate against avatar vendor requirements and emits a warning (via `WarnHook`) when using `HeyGenAvatar` or `LiveAvatarAvatar` without an explicit 24 kHz TTS sample rate.

### Fixed

- **MLLM wrapper fields** — Removed unsupported wrapper-only fields that caused the Go surface to diverge from the generated Agora API contract.

## [v1.2.0] — 2026-03-27

### Fixed

- **`AresSTT`** — Removed redundant `language` key from the `Params` map. Ares only selects the provider; AgentKit populates REST `asr.language` from `TurnDetectionConfig.Language`.
- **`OpenAIRealtime` / `GeminiLive` (MLLM)** — Agent-level `greeting`, `FailureMessage`, and `MaxHistory` overrides are now correctly applied in MLLM mode.
- **`GeminiLive` (MLLM)** — `messages` is now correctly placed inside `params` as required by the Gemini Live API.

### Changed

- **`OpenAITTS`** — Constructor field renamed `Key` → `APIKey`. ⚠️ **Breaking change.**
- **`CartesiaTTS`** — Constructor field renamed `Key` → `APIKey`. Voice is now serialized as `{"mode": "id", "id": "<voice_id>"}`. ⚠️ **Breaking change.**
- **`HeyGenAvatar`** — Removed legacy fields `AvatarName`, `VoiceID`, `Language`, `Version`. Added `AgoraToken`, `AvatarID`, `Enable`, `DisableIdleTimeout`, `ActivityIdleTimeout`. Config now includes a top-level `enable` field (defaults `true`). ⚠️ **Breaking change.**

### Added

- **`OpenAITTS`** — New optional fields: `Instructions` (string) and `Speed` (float64).
- **`CartesiaTTS`** — `VoiceID` user-facing field is preserved; serialized to the required nested object format automatically.
- **`RimeTTS`** — New optional fields: `Lang` (string), `SamplingRate` (int), `SpeedAlpha` (float64).
- **`OpenAIRealtime`** — New optional fields: `PredefinedTools` ([]string), `FailureMessage` (string), `MaxHistory` (int).
- **`GeminiLive` (MLLM)** — New optional fields: `PredefinedTools` ([]string), `FailureMessage` (string), `MaxHistory` (int).

## [v1.1.0] — 2026-03-17

### Added

- **`NewMurfTTS`** — New TTS vendor wrapper for Murf.
- **`NewSarvamTTS`** — New TTS vendor wrapper for Sarvam.
- **`NewSarvamSTT`** — New STT vendor wrapper for Sarvam.
- All LLM vendors: added `MaxHistory` field for conversation history caching.
- **`AzureOpenAI`** — Added `Params` escape hatch for arbitrary API parameters.
- **`Anthropic`** — Added `URL` for custom endpoints and `Params` escape hatch.
- **`Gemini`** — Added `URL` for custom endpoints and `Params` escape hatch.
- **`SpeechmaticsSTT`**, **`SarvamSTT`** — Added optional `Model` field.

### Fixed

- **`MiniMaxTTS`** — Added required `GroupID`, `URL`, and correctly nested `VoiceSetting.VoiceID` fields.
- **`SarvamTTS`** — Corrected schema to `Key` + `Speaker` + `TargetLanguageCode`.

## [v1.0.0] — 2026-03-11

Initial stable release of Agora Agents Go.

### Added

- `Agent` builder with immutable fluent API (`WithLlm()`, `WithTts()`, `WithStt()`, `WithMllm()`, `WithAvatar()`) and `NewAgent(opts...)` constructor.
- `AgentSession` for session lifecycle management (`Start()`, `Stop()`, `Say()`, `Interrupt()`, `Update()`, `GetHistory()`, `GetInfo()`).
- App-credentials auth — pass `AppID` + `AppCertificate` to `AgoraClientOptions` and ConvoAI tokens are generated per request.
- Token utilities: `GenerateRtcToken`, `GenerateConvoAIToken`.
- Turn detection configuration via `TurnDetectionConfig` with full `StartOfSpeechConfig` / `EndOfSpeechConfig` nested types and constants.
- SAL (Selective Attention Locking) via `SalConfig` with `SalModeLocking` / `SalModeRecognition` constants.
- Filler words support via `FillerWordsConfig`.
- Session parameters: `SessionParams`, `SilenceConfig`, `FarewellConfig`.
- Geofencing via `GeofenceConfig` with `GeofenceArea` constants.
- Advanced features (MLLM mode) via `AdvancedFeatures`.
- `WarnHook` callback for runtime warnings (avatar sample rate mismatches, handler panics).
- Vendor integrations:
  - **LLM**: `NewOpenAI`, `NewAzureOpenAI`, `NewAnthropic`, `NewGemini`
  - **MLLM**: `NewOpenAIRealtime`, `NewGeminiLive`
  - **TTS**: `NewElevenLabsTTS`, `NewMicrosoftTTS`, `NewOpenAITTS`, `NewCartesiaTTS`, `NewGoogleTTS`, `NewAmazonTTS`, `NewHumeAITTS`, `NewRimeTTS`, `NewFishAudioTTS`, `NewMiniMaxTTS`
  - **STT**: `NewDeepgramSTT`, `NewMicrosoftSTT`, `NewOpenAISTT`, `NewGoogleSTT`, `NewAmazonSTT`, `NewAssemblyAISTT`, `NewAresSTT`, `NewSpeechmaticsSTT`
  - **Avatar**: `NewHeyGenAvatar`, `NewAkoolAvatar`
