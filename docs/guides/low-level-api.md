---
sidebar_position: 9
title: Low-Level API
description: Use the resource clients for operations outside the AgentKit session lifecycle.
---

# Low-Level API

The `platform` package covers all v3 operations. AgentKit exposes the same resource clients on `AgoraClient`. See the [v3 guide](./v3-preview.md#low-level-reference-all-36-operations) for every method.

For starting and managing realtime agent sessions, prefer the AgentKit builder:

- create `agentkit.NewAgoraClient` with `AppID` and `AppCertificate`
- pass that client to `agentkit.NewAgent(client, ...)`
- configure vendors with `WithStt`, `WithLlm`, `WithTts`, or `WithMllm`
- call `session.Start(ctx)`, `session.Say(ctx, ...)`, `session.Update(ctx, ...)`, and `session.Stop(ctx)`

That path generates ConvoAI REST auth and RTC join tokens from app credentials, so application code does not need prebuilt REST tokens, RTC tokens, Customer ID, or Customer Secret.

## Resource clients

- `client.Agents` for saved agents
- `client.Sessions` for sessions
- `client.Secrets` for provider credentials
- `client.Numbers` for phone numbers
- `client.Campaigns` for outbound campaigns

Numbers and campaigns need `CustomerID` and `CustomerSecret`.

## App-Credentials Client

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

    _ = client.Sessions
    _ = client.Secrets
}
```

## Stopping By Agent ID

If you need to stop an agent from a separate request handler and do not have the original `AgentSession`, use `StopAgent`. It uses the same app credentials to mint the required ConvoAI REST auth header.

```go
if err := client.StopAgent(ctx, agentID); err != nil {
    return err
}
```

## Raw Types

Generated request and response types are still useful for strongly typed values, pointer helpers, and advanced payload construction. The root package exposes helpers such as `Agora.String`, `Agora.Bool`, `Agora.Int`, and `Agora.Float64` for optional fields.

```go
import Agora "github.com/AgoraIO/agora-agents-go/v3"

idleTimeout := Agora.Int(120)
greeting := Agora.String("Hello! How can I help?")
```

The older v2 REST clients are still importable. For their method signatures, see [reference.md](../../reference.md).
