---
sidebar_position: 1
title: Architecture
description: How AgentKit, the Platform client and the shared packages fit together.
---

# Architecture

The SDK is organized into two layers with distinct responsibilities.

## Layer Diagram

```
┌─────────────────────────────────────────────────────┐
│                  Your Application                    │
├─────────────────────────────────────────────────────┤
│  agentkit/         │  agentkit/vendors/              │
│  ─────────         │  ────────────────               │
│  NewAgoraClient()  │  NewOpenAI()                    │
│  NewAgent(client)  │  NewElevenLabsTTS()             │
│  CreateSession()   │  NewDeepgramSTT()               │
│  Session lifecycle │  NewOpenAIRealtime()            │
│  Token generation  │  NewLiveAvatarAvatar()          │
│                    │  ... (30+ vendor constructors)  │
├─────────────────────────────────────────────────────┤
│  platform/         │  option/                        │
│  ─────────         │  ────────                       │
│  client.Agents     │  WithBaseURL()                  │
│  client.Sessions   │  WithHTTPClient()               │
│  client.Secrets    │  WithToken()                    │
│  client.Numbers    │  WithBasicAuth()                │
│  client.Campaigns  │  WithMaxAttempts()              │
├─────────────────────────────────────────────────────┤
│  Agora (root)      │  core/                          │
│  ──────────        │  ──────                         │
│  Request/Response  │  HTTP caller, retries,          │
│  types, pointer    │  Pool, Area, DNS resolver       │
│  helpers, enums    │                                 │
└─────────────────────────────────────────────────────┘
```

## Platform layer (`platform/`, `client/`, `option/`)

The Platform client covers every v3 operation:

- **Resource clients** for agents, sessions, secrets, numbers and campaigns
- **Typed errors** that separate invalid input, configuration, connection and API failures
- **Request options** for authentication, timeouts and custom headers
- **Automatic retries** with exponential backoff for reads. Writes are sent once.

<!-- snippet: fragment -->
```go
resp, err := c.Sessions.Get(ctx, sessionID)
```

The root package holds shared types and pointer helpers such as `Agora.String()`. The older v2 REST clients (`agents`, `agentmanagement`, `telephony`, `phonenumbers`) are still importable.

## Hand-Written Agentkit Layer (`agentkit/`, `agentkit/vendors/`)

Built on top of the Platform client. This layer provides:

- **`agentkit.NewAgoraClient`** — creates the client handle required by `NewAgent`
- **`agentkit.NewAgent`** — functional options pattern for building agent configurations; `client` is required
- **Vendor constructors** — `vendors.NewOpenAI()`, `vendors.NewElevenLabsTTS()`, etc. with validation
- **`agent.CreateSession`** — session lifecycle management (start, stop, say, interrupt, update)
- **Automatic token generation** — generates RTC tokens from app credentials
- **Sample rate validation** — prevents avatar/TTS sample rate mismatches at build time

## When to Use Which Layer

| Use Case | Layer | Example |
|---|---|---|
| Build a conversational agent | `agentkit` | `NewAgoraClient` -> `NewAgent(client)` -> `WithLlm` -> `WithTts` -> `CreateSession` -> `Start` |
| Make a phone call | `agentkit` | `agent.Call(opts).Start(ctx)` |
| Manage phone numbers | `platform` | `client.Numbers.List(ctx, opts)` |
| Build requests yourself | `platform` | `client.Sessions.StartEphemeral(ctx, req)` |

## Context Propagation

All API calls in the Go SDK take `context.Context` as their first argument. This is idiomatic Go and enables:

- **Timeouts:** `context.WithTimeout(ctx, 5*time.Second)`
- **Cancellation:** `context.WithCancel(ctx)` for graceful shutdown
- **Deadline propagation:** Pass request-scoped deadlines through the call chain

<!-- snippet: fragment -->
```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

agentID, err := session.Start(ctx)
if err != nil {
    log.Fatalf("Start failed: %v", err)
}
```
