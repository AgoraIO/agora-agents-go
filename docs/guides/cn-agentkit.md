---
sidebar_position: 5
title: CN AgentKit
description: The CN AgentKit facade and its mainland China vendors.
---

# CN AgentKit

> **Not available in v3 yet:** the v3 API doesn't cover mainland China. Use SDK v2.21 for the CN region. Without a v3 base URL, every request from a CN client returns a `*platform.ConfigurationError`.

The CN AgentKit facade (`option.AreaCN`) provides the vendors for mainland China.

`NewAgent(client, opts...)` requires a non-nil `*AgoraClient` from `NewAgoraClient`. Passing `nil` panics with `NewAgent requires AgoraClient`.

```go
package main

import (
    "context"
    "fmt"
    "time"

    agentkit "github.com/AgoraIO/agora-agents-go/v3/agentkit/cn"
    vendors "github.com/AgoraIO/agora-agents-go/v3/agentkit/cn/vendors"
)

func main() {
    client := agentkit.NewAgoraClient(agentkit.ClientOptions{
        AppID:          "your-app-id",
        AppCertificate: "your-app-certificate",
    })

    agent := agentkit.NewAgent(client).WithStt(
        vendors.NewTencentSTT(vendors.TencentSTTOptions{
            Key:    "secret-key",
            AppID:  "app-id",
            Secret: "secret",
        }),
    ).WithLlm(
        vendors.NewTencentLLM(vendors.TencentLLMOptions{
            APIKey:  "api-key",
            Model:   "hunyuan-turbos-latest",
            BaseURL: "https://api.hunyuan.cloud.tencent.com/v1/chat/completions",
        }),
    ).WithTts(
        vendors.NewTencentTTS(vendors.TencentTTSOptions{
            AppID:     "app-id",
            SecretID:  "secret-id",
            SecretKey: "secret-key",
        }),
    )

    session := agent.CreateSession(agentkit.CreateSessionOptions{
        Name:        fmt.Sprintf("conversation-%d", time.Now().UnixMilli()),
        Channel:     fmt.Sprintf("demo-channel-%d", time.Now().UnixMilli()),
        AgentUID:   "1001",
        RemoteUIDs: []string{"1002"},
    })

    _, _ = session.Start(context.Background())
}
```

## Routing Behavior

`agentkit/cn.NewAgoraClient(...)` always uses `option.AreaCN` internally. You do not need to pass an `Area` value. The v3 API has no mainland China host yet, so requests fail unless you set `ClientOptions.V3.BaseURL` or `AGORA_AGENTS_V3_BASE_URL`.

When `WithStt()` is omitted on `agentkit/cn.Agent`, the request falls back to `asr.vendor = "fengming"` automatically.

Qwen Omni MLLM is available only from the CN vendor package. Its realtime WebSocket `URL` is required, while `TurnDetection` is optional. `Tools` and typed `McpServers` are supported:

```go
agent := agentkit.NewAgent(client).WithMllm(
    vendors.NewQwenOmni(vendors.QwenOmniOptions{
        APIKey: "your-dashscope-key",
        Model:  "qwen3-omni-flash-realtime",
        URL:    "wss://dashscope.aliyuncs.com/api-ws/v1/realtime",
    }),
)
```

## Package Layout

- Global/default package: `github.com/AgoraIO/agora-agents-go/v3/agentkit`
- Global/default vendors: `github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors`
- CN facade: `github.com/AgoraIO/agora-agents-go/v3/agentkit/cn`
- CN vendors: `github.com/AgoraIO/agora-agents-go/v3/agentkit/cn/vendors`

## Supported Surfaces

The CN facade currently supports:

- Cascading ASR / LLM / TTS flows and Qwen Omni MLLM flows
- `WithStt`, `WithLlm`, `WithTts`, `WithMllm`, and `WithAvatar` on `cn.Agent`
- CN-specific STT, LLM, TTS, MLLM, and avatar vendors from `agentkit/cn/vendors`
- Session-level options via `NewAgent(client, opts...)` such as `WithTurnDetectionConfig` and `WithFillerWords`

The CN facade does **not** support:

- Chain methods such as `WithTurnDetection` or `WithSal` on `cn.Agent` (use the matching `AgentOption` on `NewAgent` instead where available)
- `WithSalConfig` or `WithGreeting` as `AgentOption` helpers
- `AgentPresets` or `ResolveSessionPresets*` helpers

For CN TTS vendors, `AdditionalParams map[string]interface{}` and `SkipPatterns []int` are available consistently across all TTS option structs.

### Global vs CN Agent API

| Capability | Global `agentkit` | `agentkit/cn` |
|---|---|---|
| Client options | `AgoraClientOptions` with `Area` | `ClientOptions` (fixed `AreaCN`) |
| Vendor chaining | `WithStt`, `WithLlm`, `WithTts`, `WithMllm`, `WithAvatar` | `WithStt`, `WithLlm`, `WithTts`, `WithMllm`, `WithAvatar` |
| MLLM vendors | OpenAI Realtime, Azure OpenAI Realtime, Gemini Live, Vertex AI, xAI Grok | Qwen Omni |
| Avatar vendors | LiveAvatar, Generic, Anam, Akool, HeyGen | SenseTime only |
| Turn detection | `WithTurnDetectionConfig` or `WithTurnDetection` | `WithTurnDetectionConfig` on `NewAgent` only |

See [Vendors](../concepts/vendors.md#cn-vendors-agentkitcnvendors) for the CN constructor catalog.
