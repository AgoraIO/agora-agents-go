---
sidebar_position: 10
title: Preview Endpoint
description: How NewAgoraClient routes preview sessions and pins the gateway's agora-feature gate header.
---

# Preview Endpoint

Some providers ship on a preview gateway before they reach the production Conversational AI environment. `NewAgoraClient` detects those providers from each session's resolved start body and routes that session automatically.

Everything in this guide is temporary by design. When a preview provider goes GA it moves to the production gateway, and the corresponding entry disappears.

## Using a preview provider

OpenAI GPT Live, Gemini TTS, and Gemini Live MLLM models use the production endpoint, except the [Gemini Live preview models](#gemini-live-preview-models). Historical preview exports remain available for source compatibility and do not enable preview routing.

Select one of the [Gemini ASR preview models](#gemini-asr-preview-models) to use the preview endpoint for Gemini ASR.
Use [Fish Realtime-1 Mini](#fish-realtime-1-mini) for speech-to-speech over the OpenAI Realtime protocol.
Use [Soniox Omnio](#soniox-omnio) for Soniox speech-to-speech.
Use [Rime Prism](#rime-prism) for Rime speech-to-speech.
Use [Gradium two-voice TTS](#gradium-two-voice-tts) for two voices in one reply.

```go
agent := agentkit.NewAgent(client).WithMllm(
    vendors.NewOpenAIGPTLive(vendors.OpenAIGPTLiveOptions{
        APIKey: os.Getenv("OPENAI_API_KEY"),
        Prompt: "Be concise",
    }),
)
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "demo", AgentUID: "1", RemoteUIDs: []string{"100"},
})
agentID, err := session.Start(ctx)
```

This session uses the production endpoint. So do Gemini Live sessions, except the preview models.

There is no separate preview client. On `Start`, the SDK calls `RequiredPreviewFeatures` on the resolved body. Preview sessions bind the preview base URL and gate transport for their full lifecycle; GA sessions keep production regional routing.

## The gate header

The gateway routes preview traffic on a single request header:

```
agora-feature: <feature-name>
```

| Constant                   | Value           |
| -------------------------- | --------------- |
| `PreviewFeatureHeader`     | `agora-feature` |
| `PreviewFeatureLiveModels` | `live-models`   |
| `PreviewFeatureGeminiLive` | `gemini-live`  |
| `PreviewFeatureGemini`     | `gemini`        |
| `PreviewFeatureFishAudio`  | `fish-audio`    |
| `PreviewFeatureSonioxOmnio` | `avatar-actions` |
| `PreviewFeatureRimePrism` | `avatar-actions` |
| `PreviewFeatureGradiumSpeakers` | `avatar-actions` |

`PreviewFeatureGemini` gates the Gemini ASR and Gemini Live MLLM preview models.
`PreviewFeatureGeminiLive`, `PreviewFeatureLiveModels`, and `GeminiLivePreviewURL` remain exported for source compatibility. Gemini TTS and non-preview Live, as well as
GPT Live, use the configured regional production endpoint without an automatic
gate header. Gemini Live keeps the production `greeting_message` field.

The SDK derives the feature list from the resolved session body; callers do not select it manually.

### The header is not overridable

`option.WithHTTPHeader` **replaces the entire header map** rather than merging into it. That is normal Go SDK behavior, but it means a per-call header option would silently drop the gate — and a preview request that loses the header is not rejected, it routes to the production environment where the preview providers do not exist.

So the gate is applied below the option layer, in a wrapped `core.HTTPClient`:

```go
func (p *previewGateClient) Do(req *http.Request) (*http.Response, error) {
    req.Header.Set(PreviewFeatureHeader, p.features)
    return p.inner.Do(req)
}
```

A custom `HTTPClient` passed in `AgoraClientOptions` is **wrapped for preview sessions**, so supplying your own transport keeps the gate intact:

```go
client := agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
    Area:       option.AreaUS,
    AppID:      appID,
    HTTPClient: myInstrumentedClient,
})
```

The header rides every session verb, not just `Start` — including `Say`, `Interrupt`, `Think`, `Update`, history/info/turn reads, and `Stop`. `AgoraClient.StopAgent` has no session body from which to derive routing and remains production-only. To stop a preview agent by ID without its session (for example after a server restart), pass `AgoraClient.PreviewRequestOptions` to the generated client:

```go
opts := append([]option.RequestOption{option.WithToken(token)},
	client.PreviewRequestOptions(agentkit.PreviewFeatureGemini)...)
err := client.Agents.Stop(ctx, &Agora.StopAgentsRequest{Appid: appID, AgentID: agentID}, opts...)
```

The options bind the request to the preview host and pin the gate inside the client's `HTTPClient`, so do not add the header with `option.WithHTTPHeader`. Pass them after any `option.WithHTTPClient` or `option.WithBaseURL` of your own.

## Intake node behavior

The gateway decides where a request goes before it validates the body. That produces failure modes that look like outages but are routing problems.

| Symptom                                                    | What it means                                                                                      |
| ---------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `503` `{"reason":"ServiceUnavailable"}` on `POST .../join` | The gate header was not recognised. The request died before validation, so the body is irrelevant. |
| `401` `Missing authorization header`                       | Routing worked; auth did not.                                                                      |
| `404` `{"reason":"NotFound"}` (legacy host: `no Route matched with those values`) | The base URL path is wrong.                                                                        |
| `400` validation error                                     | You are past the gate. The header is fine and the body is the problem.                             |

The 503 is the one that misleads. It reads as a partner-side outage and invites waiting it out, when the fix is usually a one-line header change.

### Diagnosing without starting a billable agent

Two probes, neither of which allocates an agent:

1. **`GET .../v2/projects/{appId}/agents`** — a `200` proves host, auth, and routing are all healthy. If this succeeds while `join` fails, the problem is specific to the start path.
2. **A deliberately invalid start body** — send properties with no `llm` and no `mllm` at all. A `400` means you are past the gate; a `503` means you are not. This is what separates "my config is wrong" from "my header is wrong". On the current preview host the same invalid body also returns `400` without the header, so this probe confirms the path and auth there but does not prove the gate was applied.

### Known gap (as of 2026-08-09)

A missing gate header is _intended_ to route to the production environment, where a preview config would fail. In practice an ungated start currently **succeeds** against the preview host, so the fallback is not observable from the client side.

The SDK cannot control the intake node, and this does not affect SDK users because the header is pinned. It matters only for callers hitting the REST API directly, who may get a request that appears to succeed while silently landing in the wrong environment. Flag it to the endpoint owner rather than working around it in SDK code.

## Session-scoped detection

`RequiredPreviewFeatures` reads the resolved request body rather than the vendor types, so hand-written configs and preset-enriched bodies are covered too. Gemini Live preview models are detected separately by `IsGeminiLivePreviewModel`, which reads the [Gemini Live model table](#model-table).

Routing state is stored on the `AgentSession`, not `AgoraClient`. One client can therefore start GA and preview sessions without leaking the preview host or gate header between them.

## Preview vendors

Gemini TTS, non-preview Live, and GPT Live are production-routed.

## Gemini ASR preview models

Use `NewGeminiSTT` as the ASR stage in a cascading session. Set `GeminiSTTOptions.Model` to one of these IDs.

- `gemini-transcribe-live-1`
- `gemini-transcribe-1`

<!-- snippet: fragment -->
```go
agent = agent.WithStt(vendors.NewGeminiSTT(vendors.GeminiSTTOptions{
    APIKey: os.Getenv("GOOGLE_API_KEY"),
    Model:  vendors.GeminiSTTModelTranscribeLive1,
}))
```

The SDK checks `asr.vendor` and `asr.params.model` in the resolved start request. When the vendor is `gemini` and the model ID matches one of the two IDs exactly, it sends all session requests to the preview endpoint with `agora-feature: gemini`. Both `NewGeminiSTT` and raw ASR configs in `AgentSession` use this rule. Other Gemini ASR model IDs, including the default `gemini-3.5-transcribe-live`, use the configured regional production endpoint. [Preview base URL](#base-url)

Use `session.Stop(ctx)` to stop a preview agent from its session. To stop a Gemini ASR preview agent by ID, pass `PreviewFeatureGemini` to `AgoraClient.PreviewRequestOptions` and call the generated `Agents.Stop` method. With App Credentials, supply a Convo AI REST token on the request. [Request options example](#the-header-is-not-overridable)

## Fish Realtime-1 Mini

Use `NewFishAudioRealtime` with your Fish Audio API key and Fish voice ID.

<!-- snippet: fragment -->
```go
agent := agentkit.NewAgent(client).WithMllm(
    vendors.NewFishAudioRealtime(vendors.FishAudioRealtimeOptions{
        APIKey: os.Getenv("FISH_AUDIO_API_KEY"),
        Voice:  os.Getenv("FISH_AUDIO_VOICE_ID"),
    }),
)
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "demo", AgentUID: "1", RemoteUIDs: []string{"100"},
})
agentID, err := session.Start(ctx)
```

`Model` defaults to `realtime-1-mini` (`vendors.FishAudioRealtimeModelMini`), `URL` defaults to `wss://api.fish.audio/v1/realtime` (`vendors.FishAudioRealtimeURL`). `NewFishAudioRealtime` sends `mllm.vendor: "openai"` underneath. `NewOpenAIRealtime` with the Fish URL, the `realtime-1-mini` model, and `input_audio_transcription` set to `{}` produces an identical request body and is equivalent.

The SDK sends `agora-feature: fish-audio` for the full session lifecycle when the resolved start request has `mllm.vendor` set to `openai`, `mllm.params.model` set to `realtime-1-mini`, and `mllm.url` set to `wss://api.fish.audio/v1/realtime`. Hand-written MLLM configurations use the same rule.

Caller transcripts are on by default. Fish transcribes with its own model, and caller transcripts arrive once per completed turn, with no partial results. For real-time transcript delivery over RTM, pass an `agentkit.AdvancedFeatures` with `EnableRtm` set to a pointer to `true` to `agent.WithAdvancedFeatures`.

Use `session.Stop(ctx)` from a running session. When you only have the agent ID, pass `client.PreviewRequestOptions(agentkit.PreviewFeatureFishAudio)` to the generated `Agents.Get` or `Agents.Stop` call. With App Credentials, include a Convo AI REST token in those request options. [Request options example](#the-header-is-not-overridable)

## Soniox Omnio

Use `NewSonioxOmnio` with your Soniox API key. Soniox Omnio is a speech-to-speech model that decides the end of each turn itself. Agora serves it through the preview endpoint.

<!-- snippet: fragment -->
```go
enableRTM := true
agent := agentkit.NewAgent(client).
    WithMllm(vendors.NewSonioxOmnio(vendors.SonioxOmnioOptions{
        APIKey:          os.Getenv("SONIOX_API_KEY"),
        Instructions:    "You are Emma, a friendly assistant.",
        GreetingMessage: "Hi, I'm Emma. How can I help?",
    })).
    WithAdvancedFeatures(&agentkit.AdvancedFeatures{EnableRtm: &enableRTM})
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "demo", AgentUID: "1", RemoteUIDs: []string{"100"},
})
agentID, err := session.Start(ctx)
```

The session starts with `POST https://us-west-1-preview.ai.agora.io/api/conversational-ai-agent/v2/projects/<appid>/join` and the header `agora-feature: avatar-actions`. The start body contains:

```json
"advanced_features": { "enable_rtm": true, "enable_mllm": true },
"mllm": {
  "vendor": "soniox",
  "url": "wss://interactions-rt.soniox.com/v1/interactions-websocket",
  "api_key": "<soniox-api-key>",
  "greeting_message": "Hi, I'm Emma. How can I help?",
  "messages": [ { "role": "system", "content": "You are Emma, a friendly assistant." } ],
  "params": { "model": "omnio-v1", "voice": "Emma" }
}
```

`Model` defaults to `omnio-v1` (`vendors.SonioxOmnioModelV1`). `Voice` defaults to `Emma`. `URL` defaults to `wss://interactions-rt.soniox.com/v1/interactions-websocket` (`vendors.SonioxOmnioURL`) and is always sent. Empty or whitespace-only `Model`, `Voice`, and `URL` values use the defaults. `Instructions` is optional; when set it becomes a leading `system` message in `mllm.messages`, before any `Messages`, and `mllm.messages` is omitted when both are empty. `SingleLanguage`, `InitialLanguage`, `LanguageHints`, and `Speed` are sent as `mllm.params.single_language`, `initial_language`, `language_hints`, and `speed` only when set. `Speed` accepts 0.7 to 1.3; Soniox rejects other values, and the SDK does not check the range. The SDK never sends `mllm.enable`, `turn_detection`, or `input_audio_transcription` for Omnio, and `NewSonioxOmnio` panics if `Params` contains `turn_detection` or `input_audio_transcription`.

`Params` entries are sent in `mllm.params` unchanged; typed options win on conflict. Set other Soniox Omnio session fields there, for example `timezone`, `recognition_context`, `max_duration_ms`, or `voice_isolation_enabled`. Soniox ignores fields it doesn't recognise, so check spelling against the [Soniox Omnio configuration reference](https://docs.soniox.com/omnio/configuration).

The SDK sends `agora-feature: avatar-actions` for the full session lifecycle whenever the resolved start request has `mllm.vendor` set to `soniox`, whatever the model. Hand-written MLLM configurations use the same rule. Every Soniox MLLM session uses the preview endpoint until Agora serves Soniox in production.

Use `session.Stop(ctx)` from a running session. When you only have the agent ID, pass `client.PreviewRequestOptions(agentkit.PreviewFeatureSonioxOmnio)` to the generated `Agents.Get` or `Agents.Stop` call. [Request options example](#the-header-is-not-overridable)

## Rime Prism

Use `NewRimePrism` with your Rime API key. Rime Prism is a speech-to-speech model that waits for the caller to finish speaking. Short backchannels such as "mm-hm" do not cut its reply, while an interruption such as "wait, stop" does. Agora serves it through the preview endpoint.

Each Rime API key supports one concurrent Prism session. Stop a session before you start another with the same key, or use a separate key for each concurrent session.

<!-- snippet: fragment -->
```go
enableRTM := true
agent := agentkit.NewAgent(client).
    WithMllm(vendors.NewRimePrism(vendors.RimePrismOptions{
        APIKey:          os.Getenv("RIME_API_KEY"),
        Instructions:    "You are Emma, a friendly assistant.",
        GreetingMessage: "Hi, I'm Emma. How can I help?",
    })).
    WithAdvancedFeatures(&agentkit.AdvancedFeatures{EnableRtm: &enableRTM}).
    WithMllmDirectAudio(true)
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "demo", AgentUID: "1", RemoteUIDs: []string{"100"},
})
agentID, err := session.Start(ctx)
```

The session starts with `POST https://us-west-1-preview.ai.agora.io/api/conversational-ai-agent/v2/projects/<appid>/join` and the header `agora-feature: avatar-actions`. The start body contains:

```json
"parameters": { "mllm_direct_audio": true },
"advanced_features": { "enable_rtm": true, "enable_mllm": true },
"mllm": {
  "vendor": "rime",
  "url": "wss://prism.api.rime.ai/v1/realtime",
  "api_key": "<rime-api-key>",
  "greeting_message": "Hi, I'm Emma. How can I help?",
  "messages": [ { "role": "system", "content": "You are Emma, a friendly assistant." } ],
  "params": { "voice": "aurora" },
  "turn_detection": { "mode": "server_vad" }
}
```

`Voice` is always sent as `mllm.params.voice` and wins over `Params["voice"]`; it defaults to `aurora` when neither is set. `URL` defaults to `wss://prism.api.rime.ai/v1/realtime` (`vendors.RimePrismURL`) and is always sent. Empty or whitespace-only `Voice` and `URL` values use the defaults. `Instructions` is optional; when set it becomes the first `system` message in `mllm.messages`, before any `Messages`, and `mllm.messages` is omitted when both are empty. `TurnDetection` defaults to `{mode: "server_vad"}`. The SDK never sends `mllm.enable`. `Params` entries are sent in `mllm.params` unchanged; typed options win on conflict.

`WithMllmDirectAudio(true)` sets `parameters.mllm_direct_audio`, which sends caller audio straight to Prism. The time from the end of speech to the first audio is about 0.35 to 0.5 seconds, compared with 0.75 to 1.4 seconds without it. It applies only when `turn_detection.mode` is `server_vad`, the audio is mono, SAL is off, and the session does not use SIP. It is fixed when the agent starts; an update call cannot change it. The SDK never sets it automatically.

The SDK sends `agora-feature: avatar-actions` for the full session lifecycle whenever the resolved start request has `mllm.vendor` set to `rime`. Hand-written MLLM configurations use the same rule. Rime TTS (`tts.vendor: "rime"`) does not trigger preview routing and keeps using the production endpoint.

Use `session.Stop(ctx)` from a running session. When you only have the agent ID, pass `client.PreviewRequestOptions(agentkit.PreviewFeatureRimePrism)` to the generated `Agents.Get` or `Agents.Stop` call. [Request options example](#the-header-is-not-overridable)

## Gradium two-voice TTS

`NewGradiumTTS` can speak with two voices in one reply. Set `Speakers`, a slice of `vendors.GradiumSpeaker{Name, VoiceID}`, and tell the LLM to write the speaker name in braces before each speaker's words: `{Harper} Hi! {Nolan} Hello.` A tag sets the voice until the next tag, and each reply starts with the first speaker. The slice is sent in order as `tts.params.speakers`.

<!-- snippet: fragment -->
```go
agent := agentkit.NewAgent(client).
    WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{APIKey: os.Getenv("DEEPGRAM_API_KEY")})).
    WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
        APIKey:  os.Getenv("OPENAI_API_KEY"),
        BaseURL: "https://api.openai.com/v1/chat/completions",
        Model:   "gpt-4o-mini",
        SystemMessages: []map[string]interface{}{{
            "role": "system",
            "content": "You are two podcast hosts, Harper and Nolan. Before each host's words, write the host's " +
                "name in braces, for example: {Harper} Welcome back! {Nolan} Great to be here.",
        }},
    })).
    WithTts(vendors.NewGradiumTTS(vendors.GradiumTTSOptions{
        APIKey: os.Getenv("GRADIUM_API_KEY"),
        Speakers: []vendors.GradiumSpeaker{
            {Name: "Harper", VoiceID: "<harper-voice-id>"},
            {Name: "Nolan", VoiceID: "<nolan-voice-id>"},
        },
    }))
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "demo", AgentUID: "1", RemoteUIDs: []string{"100"},
})
agentID, err := session.Start(ctx)
```

The session starts with `POST https://us-west-1-preview.ai.agora.io/api/conversational-ai-agent/v2/projects/<appid>/join` and the header `agora-feature: avatar-actions`. The start body contains:

```json
"tts": {
  "vendor": "gradium",
  "params": {
    "api_key": "<gradium-api-key>",
    "speakers": [
      { "name": "Harper", "voice_id": "<harper-voice-id>" },
      { "name": "Nolan", "voice_id": "<nolan-voice-id>" }
    ]
  }
}
```

`NewGradiumTTS` panics when `Speakers` is a non-nil empty slice, when a `Name` or `VoiceID` is blank, when two names match (case-sensitive), when a name contains `{` or `}`, or when `VoiceID` is also set. `Speakers` wins over `AdditionalParams["speakers"]`.

The SDK sends `agora-feature: avatar-actions` (`PreviewFeatureGradiumSpeakers`) for the full session lifecycle whenever the resolved start request has `tts.vendor` set to `gradium` and a non-empty `tts.params.speakers` list. Hand-written TTS configurations use the same rule. Single-voice Gradium (no `Speakers`) keeps using the production endpoint with no feature header.

Use `session.Stop(ctx)` from a running session. When you only have the agent ID, pass `client.PreviewRequestOptions(agentkit.PreviewFeatureGradiumSpeakers)` to the generated `Agents.Get` or `Agents.Stop` call. [Request options example](#the-header-is-not-overridable)

## The vendor type is not the whole wire shape

A vendor constructor emitting the right map is not proof of what ships, because the shared builder in `agentkit/core/properties.go` **also writes into the vendor config map** after the vendor is done with it — using the Agora schema spellings, which are correct for every GA provider but need not match what a preview route reads.

Every field the builder injects is listed below. Each one is a candidate for a silent mismatch on a preview route:

| Category | Key                                                                                         | Written from                                                                              | When                                     |
| -------- | ------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- | ---------------------------------------- |
| `mllm`   | `greeting_message`                                                                          | agent-level `Greeting`                                                                    | only when the key is absent              |
| `mllm`   | `failure_message`                                                                           | agent-level `FailureMessage`                                                              | only when the key is absent              |
| `advanced_features` | `enable_mllm: true` (`mllm.enable` is never sent)                                  | `WithMllm()`                                                                              | always                                   |
| `parameters` | `audio_scenario: "default"`                                                           | builder default                                                                           | always                                   |
| `asr`    | `language`                                                                                  | turn detection `language`                                                                 | **always — overwrites any vendor value** |
| `llm`    | `system_messages`, `greeting_message`, `greeting_configs`, `failure_message`, `max_history` | agent-level `Instructions`, `Greeting`, `GreetingConfigs`, `FailureMessage`, `MaxHistory` | only when the key is absent              |

Gemini Live preview sessions are not rewritten: they get exactly these injections, like the GA Gemini 3.8 models. See [Start body](#start-body).

So when a preview provider documents a field that appears in that table, putting it on the vendor options struct is not the whole fix. One of three things applies:

- **The builder always overwrites it** (`asr.language`) — confirm whether a vendor-level option belongs under `asr.params` instead.
- **It is an Agora engine field rather than the provider's** (`failure_message`) — leave it in the schema spelling.
- **The preview route spells it differently** — keep any preview-only translation isolated from the shared builder so it can be removed when that provider reaches production.

### Verify against the request body, not the vendor output

`ToConfig()` returning the right map proves nothing about what ships, because the builder runs after it. Both checks are needed:

1. A unit test on the vendor constructor, for the keys the vendor owns.
2. An **end-to-end test that starts a session against a stub HTTP client and asserts on the captured request body** — the only check that sees the builder's injections. Add preview routing coverage alongside `agentkit/preview_test.go`.

The manual version is `Debug: true`, which logs the fully resolved body. Diff it against the payload the provider documented, key by key. A value sitting under a name the route ignores fails **silently** — no error, no validation complaint, the agent simply never greets. Go's `map[string]interface{}` bodies make this especially easy to miss: an unknown key is not a compile error, so nothing upstream of the gateway objects.

Wire parity across the three SDKs is a hard requirement, so a change here lands in Go, TypeScript, and Python together, verified by diffing the serialized bodies.

## Adding a future preview family

The shared routing mechanism remains in `agentkit/preview_client.go`; provider-specific implementations can be removed independently when they reach production. To add a family:

1. Add a `PreviewFeature*` constant in `preview_client.go`. The value is what goes in the `agora-feature` header.
2. Add a dedicated vendor implementation under `agentkit/vendors`, returning the same config shape as production vendors so the builder accepts it unchanged.
3. Register ASR vendors and their features in `previewASRVendors`. For model-specific routing, also check the model ID in the ASR branch of `requiredPreviewFeatures()`.
4. **Diff the resolved request body against the payload the provider documented**, not the vendor constructor output — see [The vendor type is not the whole wire shape](#the-vendor-type-is-not-the-whole-wire-shape).
5. Add an end-to-end test that starts a session and asserts on the captured body, alongside the vendor unit test.

Generated files are overwritten on the next Fern run; `.fernignore` protects `agentkit/`. At GA, remove the provider's preview check and move its constructor into the appropriate production vendor file.

## Gemini Live Duplex

Gemini Live Duplex 1 is a full-duplex preview voice model that only works on the Gemini Interactions API, so it has its own vendor. Use `NewGeminiLiveDuplex`, not `NewGeminiLive` (which panics for `models/gemini-live-duplex-1`). Sessions whose `mllm.vendor` is `gemini_duplex` use the preview endpoint with `agora-feature: gemini` for the full lifecycle.

```go
agent.WithMllm(vendors.NewGeminiLiveDuplex(vendors.GeminiLiveDuplexOptions{
    APIKey:        googleAPIKey,
    ThinkingLevel: vendors.GeminiThinkingLevelLow,
    GoogleSearch:  Agora.Bool(true),
}))
```

`Model` defaults to `models/gemini-live-duplex-1` (`GeminiLiveDuplexModelLiveDuplex1`) and accepts any string. `URL` defaults to `wss://generativelanguage.googleapis.com/v1beta/interactions/live` and is always sent. `Voice`, `Language`, `Instructions`, `ThinkingLevel` and `GoogleSearch` are sent in `mllm.params` only when set. `turn_detection` is always `{"mode": "server_vad"}`; `NewGeminiLiveDuplex` panics for any other mode.

Limits: English (en-US) only, server VAD only, no conversation history or text input, prebuilt voices only.

Default body:

```json
"mllm": {
  "vendor": "gemini_duplex",
  "url": "wss://generativelanguage.googleapis.com/v1beta/interactions/live",
  "api_key": "<google-api-key>",
  "params": { "model": "models/gemini-live-duplex-1" },
  "turn_detection": { "mode": "server_vad" }
}
```

## Gemini Live preview models

`gemini-4-live`, `gemini-4-live-translate` and `models/gemini-live-1` run on the preview endpoint behind `agora-feature: gemini`. The SDK detects them from `mllm.params.model` in the resolved body, so `NewGeminiLive` and hand-written configs route the same way. Use the model strings exactly as written: `gemini-4-live` and `gemini-4-live-translate` have no `models/` prefix, and `models/gemini-live-1` has it.

| Model | Constant | Notes |
| ----- | -------- | ----- |
| `gemini-4-live` | `GeminiLiveModel4Live` | Conversational voice model. Accepts `ThinkingLevel` (`GeminiThinkingLevelLow`, `GeminiThinkingLevelMedium`, `GeminiThinkingLevelHigh`), sent as `mllm.params.thinking_level`. With no level set, the field is omitted and the service default applies. |
| `gemini-4-live-translate` | `GeminiLiveModel4LiveTranslate` | Live Translate: speech in, translated speech out. Set `TranslateTo` and optionally `EchoTargetLanguage`. |
| `models/gemini-live-1` | `GeminiLiveModelLive1` | Gemini Live 1 preview voice model. Accepts `ThinkingLevel`, sent as `mllm.params.thinking_level` and omitted when unset. |

Gemini Live Duplex 1 does not run on the `gemini` vendor. See [Gemini Live Duplex](#gemini-live-duplex).

```go
agent.WithMllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{
    APIKey:        googleAPIKey,
    Model:         vendors.GeminiLiveModel4Live,
    ThinkingLevel: vendors.GeminiThinkingLevelMedium,
}))

agent.WithMllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{
    APIKey:             googleAPIKey,
    Model:              vendors.GeminiLiveModel4LiveTranslate,
    TranslateTo:        "es",
    EchoTargetLanguage: Agora.Bool(false),
}))
```

These models follow the GA Gemini 3.8 path exactly. `NewGeminiLive` builds them with the same builder and defaults as `models/gemini-3.8-live` (`https://generativelanguage.googleapis.com`, voice `Puck`, `advanced_features.enable_mllm`, the default `parameters.audio_scenario`), sends the Google credential as top-level `mllm.api_key`, and uses the production `mllm.greeting_message` field. Only the route differs, and it is chosen by model name alone.

`ThinkingLevel` uses the same mechanism and placement as `models/gemini-3.8-live-extended-thinking`: it is sent as `params.thinking_level` only for models whose table row sets `extendedThinking`, and only when set.

`TranslateTo` and `EchoTargetLanguage` are sent as `params.translate_to` and `params.echo_target_language` whenever you set them, for any model. Only `gemini-4-live-translate` acts on them.

### Model table

`agentkit/vendors/gemini_live.go` holds one table, `geminiLiveModels`, mapping each Gemini Live model name that uses the 3.8 envelope to `{preview, extendedThinking bool}`:

| Model | preview | extendedThinking |
| ----- | ------- | ---------------- |
| `models/gemini-3.8-live` | false | false |
| `models/gemini-3.8-live-extended-thinking` | false | true |
| `gemini-4-live` | true | true |
| `gemini-4-live-translate` | true | false |
| `models/gemini-live-1` | true | true |

Every decision reads it. `GeminiLive.ToConfig` uses the 3.8 builder for any model in the table and sends `thinking_level` only for `extendedThinking` rows, and `RequiredPreviewFeatures` adds `PreviewFeatureGemini` when `mllm.vendor` is `gemini` and the table marks `mllm.params.model` as preview (`IsGeminiLivePreviewModel`). A model missing from the table uses the legacy builder and the production route.

`geminiLiveModelAliases` maps alias names to a row of the table. An alias routes and builds exactly like its target, and `params.model` is sent as the caller wrote it.

### Rename plan

If a model is renamed later:

1. Add the new name to `geminiLiveModels` with the same flags, and an exported constant for it.
2. Either move the old name from the table to `geminiLiveModelAliases`, pointing at the new name, and mark its exported constant `Deprecated`, or remove it outright when no external caller used it.
3. At GA, set `preview: false` on the row. The body does not change, so routing is the only behavior that moves.

`TestGeminiLiveModelAliasRoutesAndBuildsLikeItsTarget` registers an alias and proves it routes and builds identically.

`translate_to` codes are a vendor allow-list, not a format, and the SDK does not validate them. `es`, `fr`, `ja`,
`pt`, `zh`, `ko`, `hi`, `ar`, `de`, `pt-BR`, `pt-PT`, `zh-CN`, `zh-Hans`, and `cmn` work. `es-ES`, `en-US`, `ja-JP`,
`de-DE`, `ko-KR`, `es-MX`, and `spa` do not. A rejected code closes the socket mid-stream with an opaque `1007`, which
looks like a transport fault rather than a bad argument.

A translating session also closes with `1007` if it receives `system_instruction`, `tools`, or `media_resolution`.
The Agora extension omits all three while translating, so instructions and tools configured on a translating session
have no effect.

### Start body

An preview session sends the GA `models/gemini-3.8-live` body with only `params.model` changed (plus `params.thinking_level` for `gemini-4-live` when you set `ThinkingLevel`). Nothing in the SDK rewrites it. `TestGeminiPreviewModelsUsePreviewHostWithGABody` starts each preview model and the GA model against a stub HTTP client and asserts that the bodies are equal apart from `params.model`, and that the preview request goes to `PreviewAPIBaseURL` with `agora-feature: gemini`.

Live A/B testing on the preview host confirmed that it accepts `advanced_features.enable_mllm`, voice `Puck`, an `https://` URL, `parameters.audio_scenario: "default"`, and `params.instructions`. Omitting `mllm.url` returns `500`.

### MLLM is enabled with `advanced_features.enable_mllm`, never `mllm.enable`

Every MLLM session, for every vendor, region, and route (GA or preview), sends `advanced_features.enable_mllm: true` and no `mllm.enable`. The SDK adds `enable_mllm` when an MLLM is configured, merges it into any `advanced_features` you set (`enable_rtm`, `enable_tools`, and so on are kept), and drops an `mllm.enable` key from hand-written vendor configs. Cascading ASR/LLM/TTS sessions never get `enable_mllm`.

The reason is RTM metrics. Live A/B tests on production (`models/gemini-3.8-live`) and on the preview host showed that when `mllm.enable: true` is in the body, the agent never publishes RTM `message.metrics` (TTFB) events. Sending both `mllm.enable` and `advanced_features.enable_mllm` also suppresses them. With `advanced_features.enable_mllm: true` alone, metrics arrive. Audio and transcripts work either way, so the failure is silent. `TestMLLMEnabledViaAdvancedFeaturesOnWire` and `TestGeminiPreviewRoutingWithEnableMLLM` guard the wire shape.

This is currently a known Conversational AI API bug: the presence of `mllm.enable` suppresses RTM metrics. It has been reported to the API team. Until it is fixed, `advanced_features.enable_mllm` is the only setting that keeps metrics working, and the SDK may switch back to `mllm.enable` once the API is fixed. Only Gemini Live was verified; other MLLM vendors were not tested, and the SDK uses `enable_mllm` for them too.

MLLM bodies never contain `asr`, `llm`, or `tts`, not even as `null`.

A minimal session sends exactly this `properties` object:

```json
{
  "channel": "<channel>",
  "token": "<rtc token>",
  "agent_rtc_uid": "<uid>",
  "remote_rtc_uids": ["<uid>"],
  "parameters": { "audio_scenario": "default" },
  "advanced_features": { "enable_mllm": true },
  "mllm": {
    "vendor": "gemini",
    "url": "https://generativelanguage.googleapis.com",
    "api_key": "<google api key>",
    "params": { "model": "gemini-4-live", "voice": "Puck" }
  }
}
```

Anything else in the body is something you configured. For example, `ThinkingLevel` adds `params.thinking_level` for `gemini-4-live`, `TranslateTo` adds `params.translate_to`, `WithGreeting` adds `mllm.greeting_message`, `CreateSessionOptions.IdleTimeout` and `EnableStringUID` add `idle_timeout` and `enable_string_uid`, and `WithAdvancedFeatures(&AdvancedFeatures{EnableRtm: ...})` adds `enable_rtm` next to `enable_mllm` and `parameters.data_channel: "rtm"`. `enable_rtm` is what RTM `message.metrics` and transcripts need.

The reference preview request also carries keys that the SDK does not send by default. They are session choices, so the SDK does not default them:

| Key | How to send it |
| --- | --- |
| `idle_timeout`, `enable_string_uid` | Session options (`CreateSessionOptions.IdleTimeout` and `EnableStringUID`). |
| `advanced_features.enable_rtm`, `parameters.data_channel` | `WithAdvancedFeatures(&AdvancedFeatures{EnableRtm: ...})`. `data_channel: "rtm"` follows automatically. |
| `parameters.enable_flexible` | Not reachable. `SessionParams` has no `EnableFlexible` field, and its generated `MarshalJSON` drops unknown keys. |
| `silence_timeout`, `agent_rtm_uid`, `rtm_token` | Not reachable. The start request schema has no top-level field for them. |

## Base URL

```
https://us-west-1-preview.ai.agora.io/api/conversational-ai-agent
```

This is the preview environment. Request paths append to it exactly as they do in production — `POST {base}/v2/projects/{appId}/join`. Unlike the legacy host, the base has no `/preview` segment: the service path is `/api/conversational-ai-agent`, the same as production. `{host}/preview/api/conversational-ai-agent`, `{host}/conversational-ai-agent`, and the bare host all return `404 NotFound`.

`https://partner.ai.agora.io/preview/api/conversational-ai-agent` is the deprecated legacy preview environment and will be retired. It does not serve `agora-feature: gemini`; `join` there returns `503`.

## Debug output

`Debug: true` marshals the resolved start request. The body is passed through `RedactSecrets` first, which replaces vendor API keys, the RTC token, and the App ID with `[REDACTED]` while leaving model names, voices, and instructions readable.

Empty strings are left visible on purpose: `""` is the signature of an unset environment variable, and hiding it would disguise the exact misconfiguration the debug output exists to surface.

## Related

- [Regional Routing](./regional-routing.md) — the production domain pool preview sessions bypass
- [Error Handling](./error-handling.md) — API error handling

## Gemini 3.8 Flash TTS production migration

`GeminiTTS` emits `tts.vendor = "gemini"` with `api_key`, `model`, `voice`,
and optional `style` inside `tts.params`. It defaults to `gemini-3.8-flash-tts`
and `Puck`. Model names are sent unchanged; there is no automatic fallback or
model rewriting.
Model strings remain open for future model IDs. Blank keys are rejected.

Existing v2.11.0 calls now use the client's configured regional production
endpoint for start, say, interrupt, think, update, reads, and stop. Handwritten
Gemini TTS configs follow the same route, and no preview feature header is added.
`NewGeminiTTS`, `GeminiTTSOptions`, and `GeminiTTSModelFlash38` remain available
from `agentkit/vendors` with the same options and wire fields. `AdditionalParams`
is merged into `tts.params`, with named options taking precedence. `SkipPatterns`
maps to the generated top-level `tts.skip_patterns` field. The implementation
now lives in `gemini_tts.go`. The provider does not expose a configurable sample rate.

```go
agent.WithTts(vendors.NewGeminiTTS(vendors.GeminiTTSOptions{
    APIKey: googleAPIKey,
    Model: vendors.GeminiTTSModelFlash38,
    Voice: "Puck",
    Style: "warm and reassuring",
}))
```

Greeting audio for `gemini-3.8-flash-tts` was verified in the Next.js, Python,
and Go demos on 2026-09-22. A successful start response alone does not
establish that synthesis works; verify audio delivery when testing.
