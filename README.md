# Agora Agents Go

Conversational AI v3 P1 preview: [stored agents, secrets, numbers, and sessions](docs/guides/v3-preview.md). The Go module's `/v2` suffix is its semantic major version, not the REST API version.

[![fern shield](https://img.shields.io/badge/%F0%9F%8C%BF-Built%20with%20Fern-brightgreen)](https://buildwithfern.com?utm_source=github&utm_medium=github&utm_campaign=readme&utm_source=https%3A%2F%2Fgithub.com%2FAgoraIO%2Fagora-agents-go)
[![Go Reference](https://pkg.go.dev/badge/github.com/AgoraIO/agora-agents-go/v2.svg)](https://pkg.go.dev/github.com/AgoraIO/agora-agents-go/v2)
[![Go Report Card](https://goreportcard.com/badge/github.com/AgoraIO/agora-agents-go)](https://goreportcard.com/report/github.com/AgoraIO/agora-agents-go)
[![Release](https://img.shields.io/github/v/release/AgoraIO/agora-agents-go?sort=semver)](https://github.com/AgoraIO/agora-agents-go/releases)

The Agora Conversational AI SDK provides convenient access to the Agora Conversational AI APIs, 
enabling you to build voice-powered AI agents with support for both cascading flows (ASR -> LLM -> TTS) 
and multimodal flows (MLLM) for real-time audio processing.

## Install

```sh
go get github.com/AgoraIO/agora-agents-go/v2@latest
```

## Requirements

- Go 1.21+

## Agent workflows

Use the same immutable `Agent` configuration to start an existing session or save a reusable configuration. See [Configure, run, and save agents](docs/guides/saving-agents.md) for the version-neutral workflow. The [Conversational AI v3 P1 preview guide](docs/guides/v3-preview.md) covers staging-specific details.

## Conversational AI v3 P1 preview

This checkout includes a handwritten client for the Conversational AI API v1 path used by the v3 preview. Install these features with `go get github.com/AgoraIO/agora-agents-go/v2@v2.14.0-alpha.3`; the `@latest` installation command above does not select prereleases. This checkout prepares alpha.3; the versioned command is available after publication. Before publication, use `@v3-api-preview`. The module path remains `/v2` because that suffix is the Go module's semantic major version, not the REST API version. Use `Agent.CreateEphemeralSession(...).Start(ctx)` for an explicit unsaved Platform session, or `SavedAgent.CreateSession` for a saved agent. `Agent.Call` and `SavedAgent.Call` configure outbound calls. Inline agents always start ephemeral sessions.

- `Agent.Save` creates a stored configuration, and `SavedAgent.Update` updates it with an ETag guarded patch. `WithVariable` adds typed template or extraction variables.
- `AgoraClient.Secrets` and `AgoraClient.Numbers` provide project setup. `agentkit.SecretRef("set", "key")` stores a `$secrets.set.key` reference in the agent configuration; secret values are write-only.
- `SavedAgent.AssignNumber`, `UnassignNumber`, and `ListNumbers` manage project-scoped number assignments. E.164 lookup and `ListNumbers` scan project number pages, so the scan cost grows with the project.
- `c` exposes the 32 operations in the checked-in OpenAPI snapshot. Lists use cursor pagination; resource updates use ETags, and sessions support the documented limited PATCH. AgentKit starts sessions from saved agents or ephemeral configs that use variables, secret references, or inline credentials. Saved-agent BYOK credentials must use secret references. Campaign create accepts up to 50,000 contacts and a data policy; this preview does not provide contacts/events APIs or a dialing state machine.

Campaign create and lifecycle actions accept an optional idempotency key with a 24-hour server window. Agent updates remain conditional merge PATCHes. See the [v3 preview guide](docs/guides/v3-preview.md) for staging setup, examples, and limits.

## Quick Start

Start with the `Agent` builder: create a client with app credentials, pass it to `NewAgent(client, ...)` (required; `nil` panics), choose your ASR, LLM, and TTS providers, then start a session. Omit vendor API keys for supported Agora-managed global models, or provide keys when you want BYOK.
Set Agora interaction language with `TurnDetectionConfig.Language`; the explicit interaction language takes precedence. The Platform adapter otherwise promotes vendor language to `pipeline.asr.language`, and defaults Ares to `en-US`; legacy session serialization retains its original shape.

```go
package main

import (
    "context"
    "fmt"
    "os"
    "time"

    Agora "github.com/AgoraIO/agora-agents-go/v2"
    "github.com/AgoraIO/agora-agents-go/v2/agentkit"
    "github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors"
    "github.com/AgoraIO/agora-agents-go/v2/option"
)

const (
    agentPrompt = "You are a concise, technically credible voice assistant. Keep replies short unless the user asks for detail."
    greeting    = "Hi there! I am your Agora voice assistant. How can I help?"
)

func stringPtr(v string) *string { return &v }
func intPtr(v int) *int { return &v }
func float64Ptr(v float64) *float64 { return &v }
func boolPtr(v bool) *bool { return &v }

func requireEnv(name string) (string, error) {
    value := os.Getenv(name)
    if value == "" {
        return "", fmt.Errorf("missing required environment variable: %s", name)
    }
    return value, nil
}

func startConversation(ctx context.Context) (string, error) {
    appID, err := requireEnv("AGORA_APP_ID")
    if err != nil {
        return "", err
    }
    appCertificate, err := requireEnv("AGORA_APP_CERTIFICATE")
    if err != nil {
        return "", err
    }
    expiresIn, err := agentkit.ExpiresInHours(1)
    if err != nil {
        return "", err
    }

    client := agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
        Area:           option.AreaUS,
        AppID:          appID,
        AppCertificate: appCertificate,
    })

    agent := agentkit.NewAgent(client,
        agentkit.WithTurnDetectionConfig(&agentkit.TurnDetectionConfig{
            Language: Agora.AsrLanguageEnUs.Ptr(),
            Config: &agentkit.TurnDetectionNestedConfig{
                SpeechThreshold: float64Ptr(0.5),
                StartOfSpeech: &agentkit.StartOfSpeechConfig{
                    Mode: agentkit.StartOfSpeechMode("vad"),
                    VadConfig: &agentkit.StartOfSpeechVadConfig{
                        InterruptDurationMs: intPtr(160),
                        PrefixPaddingMs:     intPtr(300),
                    },
                },
                EndOfSpeech: &agentkit.EndOfSpeechConfig{
                    Mode: agentkit.EndOfSpeechMode("vad").Ptr(),
                    VadConfig: &agentkit.EndOfSpeechVadConfig{
                        SilenceDurationMs: intPtr(480),
                    },
                },
            },
        }),
        agentkit.WithAdvancedFeatures(&agentkit.AdvancedFeatures{
            EnableRtm:   boolPtr(true),
            EnableTools: boolPtr(true),
        }),
        agentkit.WithParameters(&agentkit.SessionParams{
            DataChannel:        agentkit.DataChannelRtm.Ptr(),
            EnableErrorMessage: boolPtr(true),
        }),
    ).WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{
        Model: "nova-3",
        Language: "en",
    })).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
        Model:           "gpt-4o-mini",
        SystemMessages:  []map[string]interface{}{{"role": "system", "content": agentPrompt}},
        GreetingMessage: greeting,
        FailureMessage:  "Please wait a moment.",
        MaxHistory:      intPtr(50),
        Params: map[string]interface{}{
            "max_tokens": 1024,
            "temperature": 0.7,
            "top_p": 0.95,
        },
    })).WithTts(vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{
        Model:   "speech_2_6_turbo",
        VoiceID: "English_captivating_female1",
    }))

    session := agent.CreateSession(agentkit.CreateSessionOptions{
        Name:        fmt.Sprintf("conversation-%d", time.Now().UnixMilli()),
        Channel:     fmt.Sprintf("demo-channel-%d", time.Now().UnixMilli()),
        AgentUID:    "123456",
        RemoteUIDs:  []string{"*"},
        IdleTimeout: intPtr(30),
        ExpiresIn:   expiresIn,
        Debug:       false,
    })

    return session.Start(ctx)
}

func main() {
    agentID, err := startConversation(context.Background())
    if err != nil {
        panic(err)
    }
    fmt.Println(agentID)
}
```

### Why no token or vendor key in the example?

`AgoraClient` generates the required ConvoAI REST auth and RTC join tokens automatically when you provide `AppID` and `AppCertificate`. For supported Agora-managed global models, leave vendor API keys unset; provide keys when you want BYOK. CN MiniMax TTS is not Agora-managed and always requires `Key`. CN custom LLM routing reuses the OpenAI-compatible shape, so `APIKey` is also required there.

### Regional agent builders

`Area` on `AgoraClient` controls regional API routing. Vendor constructors live in `agentkit/vendors` (global/default) and `agentkit/cn/vendors` (mainland China). The Quick Start above uses the global (`option.AreaUS`) pattern. See `[docs/guides/regional-routing.md](./docs/guides/regional-routing.md)` for routing and package layout.

## AI Studio pipeline IDs

Use `WithPipelineID` when you want a published AI Studio pipeline to provide the base agent configuration:

```go
agent := agentkit.NewAgent(client,
    agentkit.WithPipelineID("studio-pipeline-id"),
)

session := agent.CreateSession(agentkit.CreateSessionOptions{
    Name:        fmt.Sprintf("conversation-%d", time.Now().UnixMilli()),
    Channel:     fmt.Sprintf("demo-channel-%d", time.Now().UnixMilli()),
    AgentUID:   "1",
    RemoteUIDs: []string{"100"},
})
```

You can override it per session:

```go
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Name:        fmt.Sprintf("conversation-%d", time.Now().UnixMilli()),
    Channel:     fmt.Sprintf("demo-channel-%d", time.Now().UnixMilli()),
    AgentUID:   "1",
    RemoteUIDs: []string{"100"},
    PipelineID: "session-pipeline-id",
})
```

AgentKit sends the resolved value as the top-level `/join` field `pipeline_id`, not inside `properties`. Explicit Agent config such as `WithLlm`, `WithTts`, `WithStt`, `WithMllm`, and advanced features may send `properties` fields that override the saved pipeline settings.

### BYOK version

Use the same `Agent` builder shape, but provide credentials explicitly when you want vendor-managed billing and routing instead of Agora-managed global models.

```go
agent := agentkit.NewAgent(client, agentkit.WithTurnDetectionConfig(&agentkit.TurnDetectionConfig{
    Language: Agora.AsrLanguageEnUs.Ptr(),
})).WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{
    APIKey:   os.Getenv("DEEPGRAM_API_KEY"),
    Model:    "nova-3",
    Language: "en",
})).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
    APIKey:          os.Getenv("OPENAI_API_KEY"),
    BaseURL:         "https://api.openai.com/v1/chat/completions",
    Model:           "gpt-4o-mini",
    SystemMessages:  []map[string]interface{}{{"role": "system", "content": agentPrompt}},
    GreetingMessage: greeting,
    MaxTokens:       intPtr(1024),
    Temperature:     float64Ptr(0.7),
    TopP:            float64Ptr(0.95),
})).WithTts(vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{
    Key:     os.Getenv("MINIMAX_API_KEY"),
    GroupID: os.Getenv("MINIMAX_GROUP_ID"),
    Model:   "speech_2_6_turbo",
    VoiceID: "English_captivating_female1",
    URL:     "wss://api-uw.minimax.io/ws/v1/t2a_v2",
}))
```

Migrating from `github.com/AgoraIO-Conversational-AI/agent-server-sdk-go`? Update your module path and imports to `github.com/AgoraIO/agora-agents-go/v2` — see the [v2.0.0 changelog](./changelog.md#v200--2026-05-21) or [installation guide](./docs/getting-started/installation.md#migrating-from-a-previous-module-path).

## BYOK

If you want to bring your own vendor credentials instead of using Agora-managed global models, use the BYOK guide:

- [BYOK Guide](./docs/guides/byok.md)

## MLLM (Realtime / Multimodal)

The current preview supports cascaded pipelines only. The following MLLM builder example cannot start a session yet.

Use `WithMllm()` for OpenAI Realtime, Gemini Live, Vertex AI, or xAI Grok. No STT, LLM, or TTS vendor is needed when MLLM mode is enabled.

```go
agent := agentkit.NewAgent(client).WithMllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{
    APIKey:          os.Getenv("OPENAI_API_KEY"),
    Model:           "gpt-4o-realtime-preview",
    GreetingMessage: "Hello! Ready to chat.",
}))
```

For Gemini 3.8 Live Extended Thinking, use the same single `GeminiLive` class as the regular Live model:

```go
geminiAgent := agentkit.NewAgent(client).WithMllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{
    APIKey:        os.Getenv("GOOGLE_API_KEY"),
    Model:         "models/gemini-3.8-live-extended-thinking",
    ThinkingLevel: "medium",
    GreetingMessage: "Hello! Ready to chat.",
}))
```

Use `models/gemini-3.8-live` without `ThinkingLevel` for the lower-latency model. Gemini sessions use the preview gateway and `agora-feature: gemini-live`; the Google key is sent as `mllm.api_key`. See the [Preview Endpoint guide](./docs/guides/preview-endpoint.md).

See the [MLLM Flow guide](./docs/guides/mllm-flow.md) for full examples with Gemini Live, Vertex AI, and xAI Grok.

> Avatars are not supported with MLLM. The avatar publisher requires the cascading ASR + LLM + TTS pipeline; combining `WithMllm()` with `WithAvatar()` returns an error from `Agent.ToProperties()` and `AgentSession.Start()`.

## Avatars

AgentKit supports LiveAvatar, Generic Avatar (including Tavus, Protoface, and LemonSlice), Anam, Akool, deprecated HeyGen, and SenseTime (CN). Avatar `AgoraToken` is optional: when omitted, `session.Start()` generates a token using the same ConvoAI token format as the agent token, scoped to the avatar `AgoraUID`. Avatars require the cascading ASR + LLM + TTS pipeline (not MLLM).

See the [Avatar Integration guide](./docs/guides/avatars.md) for sample-rate requirements, provider URL defaults, LemonSlice image/agent selectors and aspect ratios, and Generic Avatar setup.

## Documentation

- [Overview](./docs/index.md)
- [Authentication](./docs/getting-started/authentication.md)
- [Quick Start](./docs/getting-started/quick-start.md)
- [CN AgentKit](./docs/guides/cn-agentkit.md)
- [BYOK Guide](./docs/guides/byok.md)
- [Configure, run, and save agents](./docs/guides/saving-agents.md)
- [Regional Routing](./docs/guides/regional-routing.md)
- [MLLM Flow](./docs/guides/mllm-flow.md)
- [Low-Level API](./docs/guides/low-level-api.md)
- [Conversational AI v3 preview](./docs/guides/v3-preview.md)

## Reference

- [SDK Reference](./reference.md)
- [Agora Conversational AI Docs](https://docs.agora.io/en/conversational-ai/overview)

## Contributing

While we value open-source contributions to this SDK, this library is generated programmatically.
Additions made directly to this library would have to be moved over to our generation code,
otherwise they would be overwritten upon the next generated release. Feel free to open a PR as
a proof of concept, but know that we will not be able to merge it as-is. We suggest opening
an issue first to discuss with us!

On the other hand, contributions to the README are always very welcome!

REST authentication supports generated ConvoAI Token007 tokens, supplied `Token` values, or a complete `CustomerID` / `CustomerSecret` Basic-auth pair. See [Authentication](docs/getting-started/authentication.md).
