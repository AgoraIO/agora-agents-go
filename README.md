# Agora Agents Go

This is the SDK for the Conversational AI v3 API. Coming from v2? See [Upgrade from v2](docs/guides/v3-preview.md#upgrade-from-v2).

[![fern shield](https://img.shields.io/badge/%F0%9F%8C%BF-Built%20with%20Fern-brightgreen)](https://buildwithfern.com?utm_source=github&utm_medium=github&utm_campaign=readme&utm_source=https%3A%2F%2Fgithub.com%2FAgoraIO%2Fagora-agents-go)
[![Go Reference](https://pkg.go.dev/badge/github.com/AgoraIO/agora-agents-go/v3.svg)](https://pkg.go.dev/github.com/AgoraIO/agora-agents-go/v3)
[![Go Report Card](https://goreportcard.com/badge/github.com/AgoraIO/agora-agents-go)](https://goreportcard.com/report/github.com/AgoraIO/agora-agents-go)
[![Release](https://img.shields.io/github/v/release/AgoraIO/agora-agents-go?sort=semver)](https://github.com/AgoraIO/agora-agents-go/releases)

The Agora Conversational AI SDK provides convenient access to the Agora Conversational AI APIs, 
enabling you to build voice-powered AI agents with support for both cascading flows (ASR -> LLM -> TTS) 
and multimodal flows (MLLM) for real-time audio processing.

## Install

```sh
go get github.com/AgoraIO/agora-agents-go/v3@latest
```

## Requirements

- Go 1.21+

## Agent workflows

Use one immutable `Agent` configuration in two ways:

- **Run it directly:** `Agent.CreateSession(...).Start(ctx)` starts an ephemeral session.
- **Save it:** `Agent.Save` stores the configuration, `SavedAgent.CreateSession` starts sessions from it and `SavedAgent.Update` changes it.

`Agent.Call` and `SavedAgent.Call` place outbound phone calls. `AgoraClient.Secrets`, `Numbers` and `Campaigns` manage the rest of your project. Saved agents need secret references instead of provider keys: `agentkit.SecretRef("set", "key")`.

Phone calls, numbers and campaigns need `CustomerID` and `CustomerSecret`. See [Configure, run, and save agents](docs/guides/saving-agents.md) and the [v3 guide](docs/guides/v3-preview.md).

## Quick Start

Start with the `Agent` builder: create a client with app credentials, pass it to `NewAgent(client, ...)` (required; `nil` panics), choose your ASR, LLM, and TTS providers, then start a session. Omit vendor API keys for supported Agora-managed global models, or provide keys when you want BYOK.
Set Agora interaction language with `TurnDetectionConfig.Language`; the explicit interaction language takes precedence. Otherwise the SDK uses the speech recognition vendor's language, and Ares defaults to `en-US`.

```go
package main

import (
    "context"
    "fmt"
    "os"
    "time"

    Agora "github.com/AgoraIO/agora-agents-go/v3"
    "github.com/AgoraIO/agora-agents-go/v3/agentkit"
    "github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
    "github.com/AgoraIO/agora-agents-go/v3/option"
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
    // The UID your end user joins the channel with. The agent listens to this user only.
    userUID, err := requireEnv("AGORA_USER_UID")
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
            SpeechThreshold: float64Ptr(0.5),
            StartOfSpeech: &agentkit.StartOfSpeechConfig{
                Type: agentkit.StartOfSpeechModeVad,
                InterruptDurationMs: intPtr(160),
                PrefixPaddingMs: intPtr(300),
            },
            EndOfSpeech: &agentkit.EndOfSpeechConfig{
                Type: agentkit.EndOfSpeechModeVad,
                SilenceDurationMs: intPtr(480),
            },
        }),
    ).WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{
        Model: "nova-3",
        Language: "en",
    })).WithGreeting(greeting).WithInstructions(agentPrompt).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
        Model:           "gpt-4o-mini",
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
        RemoteUIDs:  []string{userUID},
        IdleTimeout: intPtr(30),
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

US, EU and AP clients use `https://agents.api.agora.io`. The v3 API isn't available in mainland China yet, so use SDK v2.21 for the CN region. Vendor constructors live in `agentkit/vendors` (global/default) and `agentkit/cn/vendors` (mainland China). The Quick Start above uses the global (`option.AreaUS`) pattern. See [Regional Routing](./docs/guides/regional-routing.md) for routing and package layout.

### BYOK version

Use the same `Agent` builder shape, but provide credentials explicitly when you want vendor-managed billing and routing instead of Agora-managed global models.

```go
agent := agentkit.NewAgent(client, agentkit.WithTurnDetectionConfig(&agentkit.TurnDetectionConfig{
    Language: Agora.AsrLanguageEnUs.Ptr(),
})).WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{
    APIKey:   os.Getenv("DEEPGRAM_API_KEY"),
    Model:    "nova-3",
    Language: "en",
})).WithGreeting(greeting).WithInstructions(agentPrompt).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
    APIKey:          os.Getenv("OPENAI_API_KEY"),
    BaseURL:         "https://api.openai.com/v1/chat/completions",
    Model:           "gpt-4o-mini",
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

Migrating from `github.com/AgoraIO-Conversational-AI/agent-server-sdk-go`? Update your module path and imports to `github.com/AgoraIO/agora-agents-go/v3` — see the [v2.0.0 changelog](./changelog.md#v200--2026-05-21) or [installation guide](./docs/getting-started/installation.md#migrating-from-a-previous-module-path).

## BYOK

If you want to bring your own vendor credentials instead of using Agora-managed global models, use the BYOK guide:

- [BYOK Guide](./docs/guides/byok.md)

## MLLM (Realtime / Multimodal)

Saved agents and ephemeral sessions support cascaded and realtime pipelines. Gemini 4 Live and Gemini Live Translate require preview access and RTC.

Use `WithMllm()` for OpenAI Realtime, Gemini Live, Vertex AI, or xAI Grok. No STT, LLM, or TTS vendor is needed when MLLM mode is enabled.

```go
agent := agentkit.NewAgent(client).WithGreeting("Hello! Ready to chat.").WithMllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{
    APIKey:          os.Getenv("OPENAI_API_KEY"),
    Model:           "gpt-4o-realtime-preview",
}))
```

For Gemini 3.8 Live Extended Thinking, use the same single `GeminiLive` class as the regular Live model:

```go
geminiAgent := agentkit.NewAgent(client).WithGreeting("Hello! Ready to chat.").WithMllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{
    APIKey:        os.Getenv("GOOGLE_API_KEY"),
    Model:         "models/gemini-3.8-live-extended-thinking",
    ThinkingLevel: "medium",
}))
```

Use `models/gemini-3.8-live` without `ThinkingLevel` for the lower-latency model.

Rime Prism, Soniox Omnio, Gemini Live Duplex, Fish Audio Realtime-1 Mini and other early access providers work in ephemeral sessions with no extra configuration. See [Early Access Providers](./docs/guides/preview-endpoint.md).

See the [MLLM Flow guide](./docs/guides/mllm-flow.md) for full examples with Gemini Live, Vertex AI, and xAI Grok.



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
- [Conversational AI v3](./docs/guides/v3-preview.md)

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
