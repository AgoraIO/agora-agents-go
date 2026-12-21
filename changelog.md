# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/).

## [v3.0.0] — 2026-12-21

The SDK now uses the Conversational AI v3 API, with saved agents, secrets, phone numbers and campaigns. If you use v2.21, start with the [upgrade guide](https://github.com/AgoraIO/agora-agents-go/blob/v3.0.0/docs/guides/v3-preview.md#upgrade-from-v2).

### Breaking changes

**Packages and clients**

- **Module path:** `github.com/AgoraIO/agora-agents-go/v2` → `github.com/AgoraIO/agora-agents-go/v3`. You can import both while you migrate.
- **Low-level client:** `client.Client` with `Agents`, `AgentManagement`, `Telephony` and `PhoneNumbers` → `platform.Client` with `Agents`, `Sessions`, `Secrets`, `Numbers` and `Campaigns`. `client.NewClient` needs `ForAppID(appID)` before use.
- **`AgoraClient` fields:** `Agents` is now the saved-agent client. `AgentManagement`, `Telephony`, `PhoneNumbers`, `AgentsClient()` and `AgentManagementClient()` are removed.
- **Phone calls:** `Telephony` calls → `Agent.Call` or `SavedAgent.Call`, then `Start` and `Stop`.
- **Phone numbers:** `PhoneNumbers` → `Numbers`, plus `SavedAgent.AssignNumber`.
- **Host:** regional `api-*.agora.io` hosts → `https://agents.api.agora.io`. US, EU and AP all use this host. Use `AgoraClientOptions.V3.BaseURL` to override it.
- **Global regions only:** clients with `AreaCN`, including `agentkit/cn`, return a configuration error for every request unless you set a v3 base URL. V3 doesn't support that region yet, so stay on v2.21 if you use it.
- **Credentials:** calls, numbers and campaigns now need `CustomerID` and `CustomerSecret`. App credentials and tokens still work for RTC sessions.

**Sessions**

- **Session model:** `Agent.CreateSession` now starts an ephemeral v3 session. To store the configuration, use `Agent.Save`, then `SavedAgent.CreateSession`.
- **Session ID:** `Start` and `ID()` return an `agent_session_id`. The `started` and `stopped` events carry `agent_session_id` instead of `agent_id`.
- **Subscribers:** `RemoteUIDs: []string{"*"}` or several UIDs → exactly one user UID. The agent and user UIDs must both be numeric or both be strings.
- **Session name:** `Name` isn't sent to the API, so it no longer prevents duplicate sessions. Use `IdempotencyKey`.
- **Status:** after `Stop`, `Status()` is usually `stopping`, not `stopped`. After `Start`, it can be `starting`. Statuses this SDK doesn't know are returned as sent.
- **Retries:** starts and other writes were retried on 408, 429 and 5xx. They're now sent once. To retry a start safely, set `IdempotencyKey`.
- **History:** `GetHistory` → `History`.
- **Think:** `Think` and `ThinkWithOptions` → `Inject`.
- **Turns and raw clients:** `GetTurns`, `GetAllTurns`, `Raw` and `RawAgentManagement` don't work with v3 sessions.
- **Session updates:** `Update` accepts only the token, LLM messages and LLM or realtime `params`.
- **Removed session options:** `Preset`, `PipelineID` and `ExpiresIn` return an error. `EnableStringUID` has no effect.
- **Errors:** AgentKit returns typed `platform` errors, such as `*platform.ValidationError` and `*platform.APIError`. For failed responses, `errors.As` with `*core.APIError` still works.

**Settings that moved**

- **Agora-managed MiniMax models:** `speech_2_6_turbo` and `speech_2_8_turbo` → `speech-2.6-turbo` and `speech-2.8-turbo`. The v3 API rejects the underscore spelling.
- **Instructions:** vendor `Instructions`, `Prompt` and system messages → `Agent.WithInstructions`.
- **Messages:** vendor `SystemMessages` and `Messages` → `Agent.WithMessages`, with user and assistant messages only.
- **Greeting:** vendor `GreetingMessage` → `Agent.WithGreeting`. `WithGreetingConfigs` and `GreetingConfigs` → `GreetingOptions{On, DelayMs}`.
- **Failure message:** `Agent.WithFailureMessage` → `FailureMessage` on the LLM vendor.
- **History limit:** `Agent.WithMaxHistory` → `MaxHistory` on the LLM or realtime vendor.
- **Template variables:** LLM `template_variables` → `Agent.WithVariable`, with values in `CreateSessionOptions.Values`.
- **Turn detection:** the `Config` wrapper, `Mode` and the nested `VadConfig` and `SemanticConfig` → `StartOfSpeech` and `EndOfSpeech` with `Type` and the settings beside it. The deprecated top-level fields and `Languages` are removed.
- **Interruption:** `WithInterruption` and `WithInterruptionConfig` → `TurnDetectionConfig.Interruption`.
- **Silence:** `SessionParams.SilenceConfig` → `Agent.WithSilence`.
- **Filler words:** `FixedTimeConfig`, `StaticConfig` and `GeneratedConfig` → fields directly on `Trigger` and `Content`. Generated phrases use the agent's own LLM.
- **Labels:** `Agent.WithLabels` → `CreateSessionOptions.Labels`.
- **Encryption:** `Agent.WithRtc` → `CreateSessionOptions.Encryption`, with named modes instead of numbers.
- **Audio scenario:** `Agent.WithAudioScenario` → `CreateSessionOptions.AudioScenario`. `AudioScenarioDefault` is removed.
- **Graceful stop:** `SessionParams.FarewellConfig` → `CreateSessionOptions.GracefulStop`, in milliseconds.
- **Data retention:** `Agent.WithSessionOptOut(true)` → `DataPolicy: &SessionDataPolicy{Retention: "none"}` on each session.
- **Geofence:** `Agent.WithGeofence` → `CreateSessionOptions.Geofence`, with lowercase regions. The v3 API doesn't support geofencing yet, so a session start that sets it fails.

**Removed without a replacement**

- `WithMllmDirectAudio`, which streamed the caller's audio straight to the speech-to-speech model. The v3 API has no field for it yet.
- `WithGreetingAudioURL`. Greetings are text only.
- `WithParameters` and the remaining `SessionParams` options. The data channel is always RTM.
- `WithAdvancedFeatures` and `WithTools`. Set `Tools` and `McpServers` on the vendor. Function tool names now allow only letters and digits (`get_weather` → `getWeather`), and each function tool needs a description and an `https://` URL.
- Selective attention locking and AI Studio pipelines. `WithSalConfig` and `WithPipelineID` still compile, but starting or saving the agent returns `ErrUnsupportedField`.
- The accessors and types for removed settings, such as `Agent.Labels()`, `InterruptionConfig` and `GeofenceConfig`.
- Preview endpoint helpers: `PreviewAPIBaseURL`, `ApplyPreviewShape`, `PreviewFeatureGeminiLive`, `PreviewFeatureLiveModels` and `AgoraClient.PreviewRequestOptions`. Early access providers now use the standard v3 endpoint.
- The `vendors` helper that reported whether a Gemini Live model needed the preview endpoint. The SDK detects these models itself.
- `FailureMessage` on the Rime Prism, Soniox Omnio, Gemini Live Duplex and Fish Audio Realtime vendors.

### Added

- **Saved agents:** `Agent.Save`, `GetSavedAgent`, `SavedAgent.Update` and `SavedAgent.Delete`. Updates fail if someone else changed the agent first. An update that omits the LLM, TTS or realtime stage keeps the saved one.
- **Early access providers:** Rime Prism, Soniox Omnio, Gemini Live Duplex, Fish Audio Realtime-1 Mini, Gemini 4 Live, Gemini Live Translate, Gemini Live 1, the Gemini transcription models and Gradium speaker lists work in ephemeral sessions. The SDK detects them, including in low-level requests, and adds the `agora-feature` header. Saving an agent that uses one returns a validation error. See [Early Access Providers](https://github.com/AgoraIO/agora-agents-go/blob/v3.0.0/docs/guides/preview-endpoint.md).
- **Secrets:** store provider keys with `AgoraClient.Secrets` and refer to them with `SecretRef`.
- **Phone numbers and campaigns:** `AgoraClient.Numbers` and `AgoraClient.Campaigns`.
- **Typed variables:** declare them with `WithVariable`, including values to extract after the conversation.
- **Session controls:** `Speak`, `Inject` and `InterruptWithReceipt`, plus `UpdateRealtime` for realtime messages and parameters. They return 409 `TaskNotRunning` if the agent isn't ready yet.
- **Conversation history:** `AgentSession.History` and `platform.SessionsClient.History`.
- **Session recovery:** `GetAgentSession` returns a handle for a session ID, for example after a restart.
- **Session options:** `MaxDuration`, `GracefulStop`, `DataPolicy`, `Values` and `IdempotencyKey`.
- **Realtime turn detection:** `WithRealtimeTurnDetection`.
- **Default area:** `AgoraClientOptions.Area` is optional and defaults to `AreaUS`. Leaving it out used to panic.
- **Vendor options:** API keys for Amazon Bedrock and Vertex AI, voice and audio settings for MiniMax TTS, and `MaxHistory` and headers on realtime vendors that support them.
- **OpenAPI contract:** the repository includes `openapi.json` and `openapi.yaml` for the v3 API.
- An MIT license.

### Changed

- User IDs are sent as strings. Numeric IDs such as `"1002"` still join as numeric RTC users.
- Agents with a string UID get a token that covers RTC, RTM and the Conversational AI API.
- The generated v2 packages, such as `agents` and `telephony`, are still importable, but no client in this module exposes them.
- **Debug output:** `Debug: true` prints each API call a session makes, including the method, URL, headers and body. It masks all provider credentials, secrets and custom headers.

### Fixed

- If `Stop` fails, you can call it again. `Start` checks that the previous session has ended first, and a failed restart keeps its ID.
- Retries stop waiting when the request context is cancelled or its deadline passes. They previously waited up to 60 seconds.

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

## [v2.21.0] — 2026-12-17

### Added

- **Rime Prism speech-to-speech** — Added `vendors.NewRimePrism` (`RimePrismOptions`) for Rime Prism, served through Agora's preview endpoint. It sends `mllm.vendor: "rime"` and panics when `APIKey` is empty or whitespace-only. `Voice` defaults to `aurora` (`RimePrismDefaultVoice`) and `URL` defaults to the Rime Prism realtime endpoint `wss://prism.api.rime.ai/v1/realtime` (`RimePrismURL`); empty or whitespace-only values use the defaults. `Instructions` is optional and becomes the first `system` message in `mllm.messages`, ahead of any `Messages`. `TurnDetection` defaults to `{mode: "server_vad"}`. `GreetingMessage`, `FailureMessage`, `Params`, `Tools`, and `McpServers` are also accepted; `Params` entries are sent in `mllm.params` unchanged (typed options win). Prism waits for the caller to finish speaking: short backchannels such as "mm-hm" do not cut its reply, while an explicit interruption does. Each Rime API key supports one concurrent session.
- **Rime Prism routing** — A session uses the preview endpoint with `agora-feature: avatar-actions` for its full lifecycle whenever the resolved start request has `mllm.vendor` set to `rime`, so no extra setup is needed. Hand-written configs route the same way. Rime TTS (`tts.vendor: "rime"`) stays on production.
- **`mllm_direct_audio` session parameter** — `agentkit.WithMllmDirectAudio` and `Agent.WithMllmDirectAudio` set `parameters.mllm_direct_audio`, which streams caller audio straight to the speech-to-speech model for lower latency (about 250–300 ms lower in our measurements). It applies only with server VAD (`turn_detection.mode: "server_vad"`), mono audio, SAL off, and no SIP. It is set when the agent joins; an update cannot change it. The SDK never sets it automatically.
- **Gradium two-voice TTS** — `GradiumTTSOptions` has a new `Speakers` field, a slice of `vendors.GradiumSpeaker{Name, VoiceID}`, sent in order as `tts.params.speakers`. The LLM tags each turn with the speaker's name in braces, for example `{Harper} Hi! {Nolan} Hello.`; a tag sets the voice until the next tag, and each reply starts with the first speaker. `NewGradiumTTS` panics when `Speakers` is a non-nil empty slice, when a `Name` or `VoiceID` is blank, when two names match (case-sensitive), when a name contains `{` or `}`, or when `VoiceID` is also set.
- **Gradium two-voice routing** — A session uses the preview endpoint with `agora-feature: avatar-actions` for its full lifecycle whenever the resolved start request has `tts.vendor` set to `gradium` and a non-empty `tts.params.speakers` list, so no extra setup is needed. Hand-written configs route the same way. Single-voice Gradium stays on production with no feature header.
- **New exported identifiers** — `agentkit.PreviewFeatureRimePrism`, `agentkit.PreviewFeatureGradiumSpeakers`, `agentkit.WithMllmDirectAudio`, `vendors.MllmVendorRime`, `vendors.RimePrismURL`, `vendors.RimePrismDefaultVoice`, `vendors.RimePrismOptions`, `vendors.RimePrism`, `vendors.NewRimePrism`, and `vendors.GradiumSpeaker`.

## [v2.20.0] — 2026-12-16

### Added

- **Gemini Live 1 preview model** — `NewGeminiLive` now supports the preview model `models/gemini-live-1` (`GeminiLiveModelLive1`, Gemini Live 1), sent with its `models/` prefix. It accepts `ThinkingLevel` (`low`, `medium`, `high`), sent as `params.thinking_level` and omitted when unset, and routes to the preview endpoint with `agora-feature: gemini`.
- **Gemini Live Duplex vendor** — Added `vendors.NewGeminiLiveDuplex` (`GeminiLiveDuplexOptions`) for the Gemini Live Duplex 1 preview full-duplex voice model, sent as `mllm.vendor: "gemini_duplex"`. `APIKey` is required. `Model` defaults to `models/gemini-live-duplex-1` (`GeminiLiveDuplexModelLiveDuplex1`) and accepts any string. `URL` defaults to `wss://generativelanguage.googleapis.com/v1beta/interactions/live` (`GeminiLiveDuplexURL`) and is always sent. `Voice`, `Language`, `Instructions`, `ThinkingLevel` and the new `GoogleSearch` (`*bool`, omitted when nil) map to `mllm.params`; greeting, failure message, tools and MCP servers are accepted as on `NewGeminiLive`. `turn_detection` is always sent as `{"mode": "server_vad"}`, and the constructor panics for any other mode. Limits: English (en-US) only, server VAD only, no conversation history or text input, prebuilt voices only.
- **Gemini Live Duplex routing** — A session whose resolved start request has `mllm.vendor` set to `gemini_duplex` uses the preview endpoint with `agora-feature: gemini` for its full lifecycle, including hand-written configs.
- **Gemini duplex guard** — `NewGeminiLive` panics for `models/gemini-live-duplex-1` and `gemini-live-duplex-1`, pointing to `NewGeminiLiveDuplex`, because the model does not work on the `gemini` vendor.
- **New exported identifiers** — `vendors.MllmVendorGeminiDuplex`, `vendors.GeminiLiveDuplexURL`, `vendors.GeminiLiveDuplexModelLiveDuplex1`, `vendors.GeminiLiveDuplexOptions`, `vendors.GeminiLiveDuplex`, `vendors.NewGeminiLiveDuplex`, `vendors.IsGeminiLiveDuplexModel`, and `vendors.GeminiLiveModelLive1`.

## [v2.19.0] — 2026-12-16

### Added

- **Speko ASR and TTS** — Added the global `NewSpekoSTT` and `NewSpekoTTS` providers and typed Speko variants in the generated SDK. Recognition language follows the agent's turn-detection configuration. TTS requires an output sample rate and supports optional skip patterns.
- **Speko LLM** — Added the global `NewSpekoLLM` provider with an OpenAI-compatible configuration. It defaults to the `auto` model and reasoning effort `none`. The generated LLM parameters also expose `ReasoningEffort`.

## [v2.18.0] — 2026-12-15

### Added

- **Soniox Omnio** — Added `SonioxOmnio` speech-to-speech MLLM (Soniox Omnio), served through Agora's preview endpoint. `vendors.NewSonioxOmnio` takes `SonioxOmnioOptions` with a required `APIKey` and sends `mllm.vendor: "soniox"`. `Model` defaults to `omnio-v1` (`SonioxOmnioModelV1`), `Voice` defaults to `Emma`, and `URL` defaults to `wss://interactions-rt.soniox.com/v1/interactions-websocket` (`SonioxOmnioURL`); empty or whitespace-only values use the default. `Instructions` is optional and is sent as a leading system message in `mllm.messages`; `mllm.messages` is omitted when there are no instructions or messages. Optional `SingleLanguage`, `InitialLanguage`, `LanguageHints`, and `Speed` (0.7 to 1.3) map to `mllm.params`, and `GreetingMessage`, `FailureMessage`, `Messages`, `Params`, `Tools`, and `McpServers` are also accepted. `Params` entries are sent in `mllm.params` unchanged (typed options win), so other Soniox Omnio session fields can be set there. Omnio decides the end of each turn itself, so no `turn_detection` or `input_audio_transcription` is sent. It panics when `APIKey` is empty or whitespace-only, or when `Params` contains `turn_detection` or `input_audio_transcription`.
- **Soniox Omnio routing** — A session uses the preview endpoint with `agora-feature: avatar-actions` for its full lifecycle whenever the resolved start request has `mllm.vendor` set to `soniox`, whatever the model. Hand-written configs route the same way.
- **New exported identifiers** — `agentkit.PreviewFeatureSonioxOmnio`, `vendors.MllmVendorSoniox`, `vendors.SonioxOmnioURL`, `vendors.SonioxOmnioModelV1`, `vendors.SonioxOmnioDefaultVoice`, `vendors.SonioxOmnioOptions`, `vendors.SonioxOmnio`, and `vendors.NewSonioxOmnio`.

## [v2.17.0] — 2026-12-14

### Added

- **Fish Audio Realtime-1 Mini (preview)** — `vendors.NewFishAudioRealtime` takes `FishAudioRealtimeOptions` with a required `APIKey` and `Voice` (the Fish voice ID). `Model` defaults to `realtime-1-mini` (`FishAudioRealtimeModelMini`), `URL` defaults to `wss://api.fish.audio/v1/realtime` (`FishAudioRealtimeURL`), and caller transcripts are on by default. Fish transcribes with its own model, and caller transcripts arrive once per completed turn. It accepts the same optional fields as `OpenAIRealtimeOptions` (`Instructions`, `GreetingMessage`, `FailureMessage`, `InputModalities`, `OutputModalities`, `Messages`, `Params`, `Tools`, `McpServers`, `TurnDetection`). It panics when `APIKey` or `Voice` is empty, like `NewOpenAIRealtime` does for `APIKey`.
- **Fish wire shape** — `NewFishAudioRealtime` delegates to `NewOpenAIRealtime` and sends `mllm.vendor: "openai"`, because the REST API requires it. `NewOpenAIRealtime` with the Fish URL, the `realtime-1-mini` model, and `input_audio_transcription` set to `{}` produces an identical request body and keeps working unchanged.
- **Fish preview routing** — A session uses the preview endpoint with `agora-feature: fish-audio` when the resolved start request has `mllm.vendor` set to `openai`, `mllm.params.model` set to `realtime-1-mini`, and `mllm.url` set to exactly `wss://api.fish.audio/v1/realtime`. A custom URL or another model stays on production.
- **Gemini ASR preview models** — `NewGeminiSTT` with `gemini-transcribe-live-1` or `gemini-transcribe-1` (available as `vendors.GeminiSTTModelTranscribeLive1` and `vendors.GeminiSTTModelTranscribe1`) routes to the preview endpoint with `agora-feature: gemini`. The default `gemini-3.5-transcribe-live` and all other model IDs stay on production.
- **Whole-lifecycle routing** — Preview routing applies for the full session lifecycle (start, say, interrupt, update, history, info, turns, stop) and to hand-written configs that match the rules above.
- **New exported identifiers** — `agentkit.PreviewFeatureFishAudio`, `vendors.IsGeminiASRPreviewModel`, `vendors.GeminiSTTModelTranscribeLive1`, `vendors.GeminiSTTModelTranscribe1`, `vendors.IsFishAudioRealtimePreviewModel`, `vendors.FishAudioRealtimeURL`, `vendors.FishAudioRealtimeModelMini`, `vendors.FishAudioRealtimeOptions`, `vendors.FishAudioRealtime`, and `vendors.NewFishAudioRealtime`.

### Known limitations

- **`AgoraClient.StopAgent` targets production only** — It cannot stop a preview agent by ID. Use `session.Stop(ctx)` from the session that started it, or pass `client.PreviewRequestOptions(agentkit.PreviewFeatureFishAudio)` (or `PreviewFeatureGemini`) to the generated `Agents.Stop` call.

## [v2.16.0] — 2026-12-03

### Added

- **Gemini Live preview models** — `NewGeminiLive` now supports the preview models `gemini-4-live` (`GeminiLiveModel4Live`) and `gemini-4-live-translate` (`GeminiLiveModel4LiveTranslate`). `gemini-4-live` accepts `ThinkingLevel` (`low`, `medium`, `high`), sent as `params.thinking_level` exactly as for `models/gemini-3.8-live-extended-thinking` and omitted when unset. `gemini-4-live-translate` is Live Translate. They follow the GA Gemini 3.8 path exactly: same builder, same defaults, and the same start body as `models/gemini-3.8-live` apart from `params.model`. Only the route differs, and it is chosen by model name.
- **Gemini Live model table** — One table in `agentkit/vendors/gemini_live.go` maps each model name to `{preview, extendedThinking}`. It picks the 3.8 builder in `ToConfig`, decides whether `thinking_level` is sent, and drives preview routing through `IsGeminiLivePreviewModel`. Alias rows resolve to the same entry, so a future rename can keep the old name as a deprecated alias.
- **Gemini translation options** — `TranslateTo` and `EchoTargetLanguage` send `params.translate_to` and `params.echo_target_language` whenever they are set, for any model. `gemini-4-live-translate` uses them for Live Translate.
- **Gemini preview routing** — Sessions using these models, including hand-written configs, use the preview endpoint with `agora-feature: gemini` for the full session lifecycle. Other Gemini Live models keep production routing.
- **Stateless preview routing** — `AgoraClient.PreviewRequestOptions(features...)` returns per-call options that route a generated-client call, such as `Agents.Stop` by agent ID, to the preview endpoint with the `agora-feature` gate pinned in the HTTP client. It matches TypeScript `createPreviewRoute` and Python `create_preview_session_clients`.

### Changed

- Preview routing now targets `https://us-west-1-preview.ai.agora.io/api/conversational-ai-agent`. The legacy `https://partner.ai.agora.io/preview/api/conversational-ai-agent` preview environment is deprecated.

### Fixed

- **MLLM RTM metrics** — MLLM sessions now enable MLLM mode with `advanced_features.enable_mllm: true` and no longer send `mllm.enable`. With `mllm.enable` in the start body, alone or together with `enable_mllm`, the agent never published RTM `message.metrics` (TTFB) events, although audio and transcripts worked. This applies to every MLLM vendor (Gemini Live GA and preview models, OpenAI Realtime, GPT Live, Vertex AI, Azure, xAI, Qwen Omni) in every area, on production and preview routes. `enable_mllm` is merged into caller-supplied `advanced_features` without dropping keys such as `enable_rtm` or `enable_tools`; an `enable` key in a hand-written MLLM config is dropped; cascading sessions never receive `enable_mllm`. This reverses the v1.4.0 change that moved the flag to `mllm.enable`. The metrics suppression is currently a known Conversational AI API bug and has been reported to the API team; the SDK may return to `mllm.enable` once it is fixed. Only Gemini Live was verified.

## [v2.15.0] — 2026-11-19

### Breaking Changes

- **Hume TTS support removed** — Hume retired its legacy TTS API on 2026-11-13. As a result, Agents SDK removes support for Hume TTS in AgentKit. Applications using Hume TTS must migrate to another supported TTS provider.

### Added

- **ElevenLabs ASR** — Added the global `NewElevenLabsSTT` provider with a required API key and additional parameters for Engine v2.16.
- **Fish Audio ASR** — Added the global `NewFishAudioSTT` provider with a required API key and additional parameters.
- **Qwen ASR** — Added the mainland China `cn/vendors.NewQwenSTT` provider with a required API key and additional parameters. Generated ASR unions support all three providers through typed configurations and optional visitor extensions, preserving existing `AsrVisitor` implementations. Recognition language follows the agent's turn-detection configuration.

### Fixed

- **Multi-language turn detection** — `TurnDetectionConfig` could not express multiple languages, although the API supports them, and a comma-separated `Language` panicked. Set the new `Languages []Agora.AsrLanguage` field for a multi-language session. AgentKit sends the list to `asr.language` and `turn_detection.language` as a comma-separated string, without duplicates. When there is more than one language and `Config.EndOfSpeech.Mode` is unset, AgentKit sends `end_of_speech.mode: "vad"`. Setting both `Language` and `Languages` returns an error.
- **Semantic end-of-speech languages** — Semantic end of speech supports one English or Chinese `Language` only (`en-US`, `en-IN`, `zh-CN`, `zh-HK`, `zh-TW`). With `Languages` or any other language, the service silently used VAD instead, so the setting had no effect. `ToPropertiesMap` and `Start` now return an error. Use one English or Chinese language, or set `end_of_speech.mode: "vad"`.

## [v2.14.0] — 2026-11-11

### Added

- **Soniox TTS** — Added the global `NewSonioxTTS` provider with typed streaming speech options, speed validation, additional parameters, and skip patterns. Only `APIKey` is required; omitted options use provider defaults.
- **MiniMax Duplex TTS** — Added the mainland China `NewMiniMaxDuplexTTS` provider with typed voice, audio, pronunciation, and voice modification settings. BYOK credentials, a model, and `VoiceSetting.VoiceID` are required; fractional voice multipliers and explicit `false` values are preserved.
- **StepFun ASR** — Added the mainland China `NewStepFunSTT` provider with `APIKey` and additional parameters. Generated ASR/TTS unions support all three new vendors through typed configurations and optional visitor extensions, preserving existing visitor interfaces.

## [v2.13.1] — 2026-11-06

### Added

- `agentkit.GenerateClientToken` for front-end token routes. It grants RTC and RTM only, with no ConvoAI service, so client tokens cannot authenticate ConvoAI REST calls. `UID` takes the string form of a numeric UID or a user account.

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
