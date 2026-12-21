---
sidebar_position: 4
title: Regional Routing
description: How Area affects the Go SDK, and which host v3 requests use.
---

# Regional Routing

AgentKit sessions, saved agents, calls, numbers and campaigns use the v3 host for the client's `Area`:

| Area | v3 host |
|---|---|
| `AreaUS` (default), `AreaEU`, `AreaAP` | `https://agents.api.agora.io` |
| `AreaCN` | None yet |

> **Not available in v3 yet:** the v3 API doesn't cover mainland China. Use SDK v2.21 for the CN region. Without a v3 base URL, every request from a CN client returns a `*platform.ConfigurationError`.

To use another host, set `AgoraClientOptions.V3.BaseURL` or `AGORA_AGENTS_V3_BASE_URL`. `Area` also selects the regional domains described below for the older v2 REST clients.

```go
package main

import (
    "github.com/AgoraIO/agora-agents-go/v3/agentkit"
    "github.com/AgoraIO/agora-agents-go/v3/option"
)

func main() {
    client := agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
        Area:           option.AreaUS,
        AppID:          "your-app-id",
        AppCertificate: "your-app-certificate",
    })

    _ = client
}
```

## Area enum

| Constant | Region |
|---|---|
| `option.AreaUS` | United States (west + east) |
| `option.AreaEU` | Europe (west + central) |
| `option.AreaAP` | Asia-Pacific (southeast + northeast) |
| `option.AreaCN` | Chinese mainland (east + north) |

## AgentKit packages

Vendor constructors are organized in separate packages:

| Package | Description |
|---|---|
| `agentkit` | Global/default agent builder; supports cascading and MLLM |
| `agentkit/vendors` | Global/default vendor constructors |
| `agentkit/cn` | Mainland China facade; sets `option.AreaCN` on the client |
| `agentkit/cn/vendors` | Mainland China vendor constructors |

RTZR STT is a global provider exposed by `agentkit/vendors.NewRTZRSTT`; it is not part of the CN vendor package.

MLLM constructors follow the same boundary:

| MLLM | Package | Agora routing |
|---|---|---|
| Azure OpenAI Realtime | `agentkit/vendors.NewAzureOpenAIRealtime` | Global `agentkit` client with `AreaUS`, `AreaEU`, or `AreaAP` as appropriate |
| Qwen Omni | `agentkit/cn/vendors.NewQwenOmni` | Mainland China `agentkit/cn` client, which uses `AreaCN` (not available in v3 yet) |

The vendor package selects the provider catalog. Do not combine the global Azure constructor with the CN facade or the CN Qwen Omni constructor with the global facade.

Global/default example:

```go
package main

import (
    "github.com/AgoraIO/agora-agents-go/v3/agentkit"
    "github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
    "github.com/AgoraIO/agora-agents-go/v3/option"
)

func main() {
    client := agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
        Area:           option.AreaUS,
        AppID:          "your-app-id",
        AppCertificate: "your-app-certificate",
    })

    _ = agentkit.NewAgent(client).WithStt(
        vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{Model: "nova-3", Language: "en-US"}),
    ).WithLlm(
        vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-4o-mini"}),
    ).WithTts(
        vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{Model: "speech-2.6-turbo", VoiceID: "English_captivating_female1"}),
    )
}
```

If you omit `WithStt()` in the global/default facade, AgentKit falls back to `asr.vendor = "ares"`.

CN example. It needs a v3 base URL, because v3 has no mainland China host yet:

```go
package main

import (
    agentkit "github.com/AgoraIO/agora-agents-go/v3/agentkit/cn"
    vendors "github.com/AgoraIO/agora-agents-go/v3/agentkit/cn/vendors"
)

func main() {
    client := agentkit.NewAgoraClient(agentkit.ClientOptions{
        AppID:          "your-app-id",
        AppCertificate: "your-app-certificate",
    })

    _ = agentkit.NewAgent(client).WithStt(
        vendors.NewFengmingSTT(),
    ).WithLlm(
        vendors.NewAliyun(vendors.AliyunOptions{
            APIKey:  "api-key",
            BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions",
            Model:   "qwen-plus",
        }),
    ).WithTts(
        vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{
            Key:   "minimax-key",
            Model: "speech-01-turbo",
            VoiceSetting: &vendors.MiniMaxVoiceSetting{
                VoiceID: "female-shaonv",
            },
        }),
    )
}
```

If you omit `WithStt()` in the CN facade, AgentKit falls back to `asr.vendor = "fengming"`.

## How the domain pool works

Each area has two regional domain prefixes and two domain suffixes. The pool:

1. Starts with the first regional prefix and the first domain suffix.
2. Resolves the best domain suffix via DNS every 30 seconds.
3. Constructs the full URL as `https://{prefix}.{suffix}{path}`.

## Region-to-domain mapping

| Area | Primary prefix | Fallback prefix | Primary suffix | Fallback suffix | Path |
|---|---|---|---|---|---|
| `option.AreaUS` | `api-us-west-1` | `api-us-east-1` | `agora.io` | `sd-rtn.com` | `/api/conversational-ai-agent` |
| `option.AreaEU` | `api-eu-west-1` | `api-eu-central-1` | `agora.io` | `sd-rtn.com` | `/api/conversational-ai-agent` |
| `option.AreaAP` | `api-ap-southeast-1` | `api-ap-northeast-1` | `agora.io` | `sd-rtn.com` | `/api/conversational-ai-agent` |
| `option.AreaCN` | `api-cn-east-1` | `api-cn-north-1` | `sd-rtn.com` | `agora.io` | `/cn/api/conversational-ai-agent` |

Note: `option.AreaCN` uses `sd-rtn.com` as the primary suffix and the `/cn/api/conversational-ai-agent` path by default.

## When to override lower-level routing

The generated `client` and `option` packages also expose lower-level routing primitives such as `option.WithBaseURL`, `option.WithPool`, and `core.NewPool`. Use those only when you are building direct generated-client integrations. AgentKit sessions ignore these settings. To send them to another gateway, set `AgoraClientOptions.V3.BaseURL`.
