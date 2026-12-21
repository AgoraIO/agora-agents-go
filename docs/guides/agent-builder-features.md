---
sidebar_position: 5
title: Agent Builder Features
description: Configure tools, filler words, and more.
---

# Agent Builder Features

The Agent builder supports many configuration options beyond the core LLM, TTS, and STT vendors. This guide shows how to use each feature.


## Overview

| Feature | Option / Method | Description |
|---|---|---|
| `pipeline.silence_config` | `WithSilence` | Prompt the participant after silence |
| `failureMessage` | LLM/MLLM vendor option | Message spoken when LLM fails |
| `MaxHistory` | LLM vendor option | Maximum recent messages in context, excluding agent instructions |
| `fillerWords` | `WithFillerWords` | Filler words while waiting for LLM |

Use `NewAgent(client, opts...)` for constructor options, or chain methods on an existing agent. All methods return a **new** `*Agent` (immutable).

## Tool configuration

Pass inline function tools and MCP servers to the LLM or realtime vendor. AgentKit sends them with the model. Function tool names can contain only letters and digits, such as `getWeather`, and each tool needs a description. See the [upgrade guide](./v3-preview.md) for all the rules. The platform enables client signaling automatically. The v3 API has no selective attention locking (SAL) yet, so an agent that sets it can't be started or saved.

## Silence handling

Choose how long the agent waits before prompting the user.

```go
agent := agentkit.NewAgent(client,
    agentkit.WithSilence(agentkit.SilenceConfig{
        TimeoutMs: 10000,
        Action:    agentkit.SilenceActionSpeak,
        Content:   "I'm still here. Take your time.",
    }),
).WithLlm(/* ... */).WithTts(/* ... */).WithStt(/* ... */)
```

## Failure Message and Max History

```go
agent := agentkit.NewAgent(client).
    WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
        APIKey:         "<key>",
        BaseURL:        "https://api.openai.com/v1/chat/completions",
        Model:          "gpt-4o-mini",
        FailureMessage: "Something went wrong.",
        MaxHistory:     Agora.Int(15),
    })).WithTts(/* ... */).WithStt(/* ... */)
```

## Filler words

While the agent waits for the LLM, it can play a short phrase. This example waits 1.5 seconds and shuffles the phrases.

```go
support := agent.WithFillerWords(&agentkit.FillerWordsConfig{
    Trigger: &agentkit.FillerWordsTrigger{ResponseWaitMs: 1500},
    Content: &agentkit.FillerWordsContent{
        Mode: "static", Phrases: []string{"Let me check.", "One moment."},
    },
})
```

AgentKit enables filler words when configured. Set `Enabled: Agora.Bool(false)` alongside the trigger and content to disable playback while keeping those settings. If you supply a trigger, its mode defaults to `fixed_time` and `ResponseWaitMs` must be an integer from 100 to 10,000. Omit the whole configuration to leave filler words off on a new agent.

Use `static` with 1–100 phrases and a selection rule of `shuffle` (default) or `round_robin`. For `generated` content, supply nonblank instructions directly on the content object. The agent uses its own BYOK OpenAI, Groq, or xAI LLM with OpenAI style, a model, and no custom headers.

## Getters

Read back configuration via getter methods:

```go
agent := agentkit.NewAgent(client)

agent.Sal()            // *SalConfig
agent.FillerWords()
```

## Chaining All Features

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    Agora "github.com/AgoraIO/agora-agents-go/v3"
    "github.com/AgoraIO/agora-agents-go/v3/agentkit"
    "github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
    "github.com/AgoraIO/agora-agents-go/v3/option"
)

func main() {
    client := agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
        Area:           option.AreaUS,
        AppID:          "<app_id>",
        AppCertificate: "<app_cert>",
    })

    agent := agentkit.NewAgent(client,
        agentkit.WithSilence(agentkit.SilenceConfig{
            TimeoutMs: 8000,
            Action:    agentkit.SilenceActionSpeak,
            Content:   "I'm listening.",
        }),
        agentkit.WithFillerWords(&agentkit.FillerWordsConfig{
            Trigger: &agentkit.FillerWordsTrigger{ResponseWaitMs: 1500},
            Content: &agentkit.FillerWordsContent{
                Mode: "static", Phrases: []string{"Let me check.", "One moment."},
            },
        }),
    ).WithGreeting("Hello! How can I help?").WithInstructions("You are a helpful voice assistant.").WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
        APIKey:  "<openai_key>",
        BaseURL: "https://api.openai.com/v1/chat/completions",
        Model:   "gpt-4o-mini",
        FailureMessage:  "Sorry, I had trouble processing that.",
        MaxHistory:      Agora.Int(20),
    })).WithTts(vendors.NewElevenLabsTTS(vendors.ElevenLabsTTSOptions{
        Key:     "<elevenlabs_key>",
        ModelID:  "eleven_turbo_v2_5",
        VoiceID:    "<voice_id>",
        BaseURL:    "wss://api.elevenlabs.io/v1",
    })).WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{
        APIKey:   "<deepgram_key>",
        Model:    "nova-2",
        Language: "en-US",
    }))

    session := agent.CreateSession(agentkit.CreateSessionOptions{
        Name:        fmt.Sprintf("conversation-%d", time.Now().UnixMilli()),
        Channel:     fmt.Sprintf("demo-channel-%d", time.Now().UnixMilli()),
        AgentUID:   "1001",
        RemoteUIDs: []string{"1002"},
    })

    ctx := context.Background()
    if _, err := session.Start(ctx); err != nil {
        log.Fatalf("Failed to start: %v", err)
    }
    defer session.Stop(ctx)
}
```

## Next steps

- [Agent Reference](../reference/agent.md) — full API signatures
- [Cascading Flow](./cascading-flow.md) — ASR → LLM → TTS setup
- [MLLM Flow](./mllm-flow.md) — multimodal flow with `mllm.enable`
- [Regional Routing](./regional-routing.md) — client area and geofence
