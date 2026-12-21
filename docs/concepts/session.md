---
sidebar_position: 3
title: Session
description: AgentSession lifecycle — state machine, methods, and event handling.
---

# Session

`agentkit.AgentSession` manages the lifecycle of a running agent. It wraps the Fern-generated `agents.Client` and provides state tracking, event emission, and convenience methods.

## Creating a Session

Pass the agent instance name in `CreateSessionOptions.Name`. This value is sent as the top-level `name` field on `/join`. If omitted, AgentKit generates `agent-<unix_timestamp>`.

<!-- snippet: fragment -->
```go
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Name:        fmt.Sprintf("conversation-%d", time.Now().UnixMilli()),
    Channel:     fmt.Sprintf("demo-channel-%d", time.Now().UnixMilli()),
    AgentUID:   "1001",
    RemoteUIDs: []string{"1002"},
})
```

### CreateSessionOptions Fields

| Field | Type | Required | Description |
|---|---|---|---|
| `Name` | `string` | No | Agent instance name for `/join` (default: `agent-<unix_timestamp>`) |
| `Channel` | `string` | Yes | Agora channel name |
| `Token` | `string` | Conditional | Pre-generated RTC token (skips auto-generation) |
| `AgentUID` | `string` | Yes | Agent's UID in the channel |
| `RemoteUIDs` | `[]string` | Yes | Remote participant UIDs |
| `IdleTimeout` | `*int` | No | Idle timeout in seconds |
| `EnableStringUID` | `*bool` | No | Enable string UIDs |
| `ExpiresIn` | `int` | No | Auto-generated token lifetime in seconds |
| `Preset` | `[]string` | No | Advanced preset value for project-specific routing |
| `PipelineID` | `string` | No | Published AI Studio pipeline ID; overrides `agent.PipelineID()` |
| `Debug` | `bool` | No | Log the start request payload |
| `Warn` | `func(string)` | No | Custom warning sink |

### AgentSessionOptions Fields

Low-level `NewAgentSession` accepts the same session fields via `AgentSessionOptions`:

| Field | Type | Required | Description |
|---|---|---|---|
| `Client` | `*agents.Client` | Yes | The Fern-generated agents sub-client |
| `Agent` | `*Agent` | Yes | Agent from `NewAgent(client, ...)` |
| `AppID` | `string` | Yes | Agora App ID |
| `AppCertificate` | `string` | Conditional | Required if `Token` is not provided |
| `Name` | `string` | No | Session name (defaults to `agent-<unix_timestamp>`) |
| `Channel` | `string` | Yes | Agora channel name |
| `Token` | `string` | Conditional | Pre-generated RTC token (skips auto-generation) |
| `AgentUID` | `string` | Yes | Agent's UID in the channel |
| `RemoteUIDs` | `[]string` | Yes | Remote participant UIDs |
| `IdleTimeout` | `*int` | No | Idle timeout in seconds |
| `EnableStringUID` | `*bool` | No | Enable string UIDs |

## State Machine

```
         Start()           API success
  ┌──────┐      ┌──────────┐      ┌─────────┐
  │ idle │─────>│ starting │─────>│ running │
  └──┬───┘      └────┬─────┘      └────┬────┘
     │               │                  │
     │               │ error            │ Stop()
     │               ▼                  ▼
     │          ┌─────────┐      ┌──────────┐
     │          │  error  │      │ stopping │
     │          └────┬────┘      └────┬─────┘
     │               │                │
     │               │                │ API success
     │               ▼                ▼
     │          ┌─────────┐      ┌─────────┐
     └─────────>│  (can   │      │ stopped │
     (restart)  │ restart)│      └─────────┘
                └─────────┘
```

### Session States

| State | Value | Description |
|---|---|---|
| `StatusIdle` | `"idle"` | Initial state, ready to start |
| `StatusStarting` | `"starting"` | `Start()` was called, or the session exists but the agent isn't running yet |
| `StatusRunning` | `"running"` | Agent is active and processing |
| `StatusStopping` | `"stopping"` | The API accepted the stop, but the session hasn't ended yet |
| `StatusStopped` | `"stopped"` | Agent has stopped (can restart) |
| `StatusError` | `"error"` | A start or stop failed, or the session failed |

Statuses this SDK version doesn't know are returned as the API sent them. Such a session counts as active: you can stop it but not restart it.

### Valid Transitions

- `Start()` is valid from: `idle`, `stopped`, `error`, `stopping`. After an unconfirmed stop, it first checks that the previous session has ended.
- `Stop()` is valid whenever the session hasn't ended, including after a failed stop
- `Say()`, `Speak()`, `Inject()`, `Interrupt()` and `Update()` are valid from: `starting` (after `Start()` returns) and `running`
- `GetHistory()`, `GetInfo()` require a valid agent ID (any state after a successful start)

### Wait until the agent is running

A session can start before the agent is ready. Until it is, `Status()` is `starting`. You can stop it, but not start it again. `Say`, `Speak`, `Inject`, `Interrupt` and `Update` are sent right away, and the API returns 409 `TaskNotRunning` if the agent isn't ready. To avoid that, wait for `running`:

<!-- snippet: fragment -->
```go
for session.Status() == agentkit.StatusStarting {
    select {
    case <-ctx.Done():
        return ctx.Err()
    case <-time.After(500 * time.Millisecond):
    }
    if _, err := session.GetInfo(ctx); err != nil {
        return err
    }
}
if session.Status() != agentkit.StatusRunning {
    return fmt.Errorf("session is %s", session.Status())
}
```

## Methods

All methods that make API calls take `context.Context` as the first argument and return an `error`.

## Agora-managed models and BYOK

When you omit credentials for supported Agora-managed global models on the builder, AgentKit sends the matching Agora-managed configuration at session start. Pass your own vendor API keys when you need BYOK. CN MiniMax TTS is not Agora-managed and always requires `Key`.

### Start

<!-- snippet: fragment -->
```go
agentID, err := session.Start(ctx)
if err != nil {
    log.Fatalf("Failed to start: %v", err)
}
fmt.Println("Agent ID:", agentID)
```

Transitions: `idle`/`stopped`/`error` -> `starting` -> `running` (or `error`). `Start` can return while the session is still `starting`.
Returns the agent ID string assigned by the API. The `/join` `name` field comes from `CreateSessionOptions.Name`, or `agent-<unix_timestamp>` when that field is empty.

### Stop

<!-- snippet: fragment -->
```go
err := session.Stop(ctx)
if err != nil {
    log.Fatalf("Failed to stop: %v", err)
}
```

Transitions: `running` -> `stopping` or `stopped` (or `error`). Stopping is asynchronous: call `GetInfo` to confirm that the session has ended. If `Stop` fails, call it again.

### Say

Send text for the agent to speak:

<!-- snippet: fragment -->
```go
err := session.Say(ctx, "Hello, welcome!", nil, nil)
if err != nil {
    log.Printf("Say failed: %v", err)
}
```

Parameters:
- `text string` — the text to speak
- `priority *Agora.SpeakAgentsRequestPriority` — optional priority level
- `interruptable *bool` — whether this utterance can be interrupted

### Interrupt

Interrupt the agent's current speech:

<!-- snippet: fragment -->
```go
err := session.Interrupt(ctx)
if err != nil {
    log.Printf("Interrupt failed: %v", err)
}
```

### Update

Update agent properties while running:

<!-- snippet: fragment -->
```go
err := session.Update(ctx, &Agora.UpdateAgentsRequestProperties{
    // Updated properties...
})
if err != nil {
    log.Printf("Update failed: %v", err)
}
```

### GetHistory

Retrieve conversation history:

<!-- snippet: fragment -->
```go
history, err := session.GetHistory(ctx)
if err != nil {
    log.Printf("GetHistory failed: %v", err)
}
```

### GetInfo

Get the current agent status from the API:

<!-- snippet: fragment -->
```go
info, err := session.GetInfo(ctx)
if err != nil {
    log.Printf("GetInfo failed: %v", err)
}
```

## Getters

These do not make API calls:

<!-- snippet: fragment -->
```go
session.ID() string              // Agent ID (set after Start)
session.Status() SessionStatus   // Current state
session.Agent() AgentRuntime     // Agent runtime configuration abstraction
session.AppID() string           // App ID
session.Raw() *agents.Client     // Underlying Fern-generated client
```

## Event System

`AgentSession` supports an event handler pattern for reacting to lifecycle changes:

<!-- snippet: fragment -->
```go
session.On("started", func(data interface{}) {
    info := data.(map[string]string)
    fmt.Println("Agent started with ID:", info["agent_id"])
})

session.On("stopped", func(data interface{}) {
    fmt.Println("Agent stopped")
})

session.On("error", func(data interface{}) {
    err := data.(error)
    log.Println("Agent error:", err)
})
```

### Available Events

| Event | Data Type | Emitted When |
|---|---|---|
| `"started"` | `map[string]string{"agent_id": "..."}` | `Start()` succeeds |
| `"stopped"` | `map[string]string{"agent_id": "..."}` | `Stop()` succeeds, even if the session is still stopping |
| `"error"` | `error` | Any API call fails during Start or Stop |

Event handlers run synchronously in the calling goroutine. Panics in handlers are recovered and silently discarded. Register handlers before calling `Start()`.

## Thread Safety

`AgentSession` is safe for concurrent use. All state mutations are protected by a `sync.RWMutex`. Multiple goroutines can safely call `Status()`, `ID()`, and other getters while another goroutine calls `Start()` or `Stop()`.
