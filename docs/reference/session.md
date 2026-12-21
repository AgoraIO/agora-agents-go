---
sidebar_position: 3
title: Session Reference
description: Complete API reference for agentkit.AgentSession — lifecycle methods, state machine, and events.
---

# Session Reference

Package: `github.com/AgoraIO/agora-agents-go/v3/agentkit`

## CreateSession

<!-- snippet: fragment -->
```go
func (a *Agent) CreateSession(opts CreateSessionOptions) *AgentSession
```

Creates a session from an `Agent` builder.

### CreateSessionOptions

<!-- snippet: fragment -->
```go
type CreateSessionOptions struct {
    Name           string
    Channel        string
    Token          string
    AgentUID       string
    RemoteUIDs     []string
    IdleTimeout    *int
    MaxDuration    *int
    Values         map[string]any
    Labels         Labels
    IdempotencyKey string
    Encryption     *RTCEncryption
    Geofence       *SessionGeofence
    AudioScenario  string
    GracefulStop   *GracefulStopOptions
    DataPolicy     *SessionDataPolicy
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `Name` | `string` | No | Local name for the session. It isn't sent to the API. |
| `Channel` | `string` | Yes | Agora channel name |
| `Token` | `string` | No | RTC token. By default the SDK generates one when `AppCertificate` and `AgentUID` are set. |
| `AgentUID` | `string` | No | Agent's UID in the channel. The API assigns one if you omit it. |
| `RemoteUIDs` | `[]string` | Yes | Your user's UID. Pass exactly one, of the same kind (numeric or string) as `AgentUID`. |
| `IdleTimeout` | `*int` | No | Idle timeout in seconds |
| `MaxDuration` | `*int` | No | Maximum session duration in seconds |
| `Values` | `map[string]any` | No | Values for the agent's variables |
| `Labels` | `Labels` | No | Labels returned in session details and notifications |
| `IdempotencyKey` | `string` | No | Makes `Start` safe to retry for 24 hours |
| `Encryption` | `*RTCEncryption` | No | RTC media encryption |
| `Geofence` | `*SessionGeofence` | No | Not supported by the v3 API yet: a start that sets it fails |
| `AudioScenario` | `string` | No | `aiserver` (default) or `chorus` |
| `GracefulStop` | `*GracefulStopOptions` | No | Let the agent finish speaking before it stops |
| `DataPolicy` | `*SessionDataPolicy` | No | Data retention. The default is 30 days. |

`Preset`, `PipelineID`, `ExpiresIn` and `ClientReference` return an error. `EnableStringUID` has no effect. `Debug: true` prints each API call the session makes, with credentials and the App ID redacted. Use it for local development.

## NewAgentSession

<!-- snippet: fragment -->
```go
func NewAgentSession(opts AgentSessionOptions) *AgentSession
```

Low-level constructor for the older v2 REST client. Use `Agent.CreateSession` or `SavedAgent.CreateSession` for v3 sessions.

## SessionStatus

<!-- snippet: fragment -->
```go
type SessionStatus string

const (
    StatusIdle     SessionStatus = "idle"
    StatusStarting SessionStatus = "starting"
    StatusRunning  SessionStatus = "running"
    StatusStopping SessionStatus = "stopping"
    StatusStopped  SessionStatus = "stopped"
    StatusError    SessionStatus = "error"
)
```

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
     │               │                │ success
     │               ▼                ▼
     │          ┌─────────┐      ┌─────────┐
     └─────────>│  (can   │      │ stopped │
     (restart)  │ restart)│      └─────────┘
                └─────────┘
```

## Methods

### Start

<!-- snippet: fragment -->
```go
func (s *AgentSession) Start(ctx context.Context) (string, error)
```

Starts the session. Returns its `agent_session_id`.

- **Valid from:** `idle`, `stopped`, `error`, `stopping`
- **After an unconfirmed stop:** retrieves the previous session first. If it has ended, the new start proceeds. If it's still active, `Start` returns an error with its ID. If the lookup fails, RTC sessions start anyway, because the API rejects a second agent on the same channel and UID. Phone calls return an error instead of dialing twice.
- **After a call attempt that timed out:** returns an error instead of redialing, unless the session has an `IdempotencyKey`
- **Transitions to:** the status the API returns, usually `running`, or `starting` if the agent isn't ready yet (success), or `error` (failure). A failed restart keeps the previous session ID, so `Stop` still works.
- **Emits:** `"started"` on success, `"error"` on failure
- **Validates:** Avatar config and avatar/TTS sample rate match before making the API call
- **Applies:** Agora-managed configuration when you omit credentials for a supported vendor

### Stop

<!-- snippet: fragment -->
```go
func (s *AgentSession) Stop(ctx context.Context) error
```

Asks the API to stop the session. Stopping is asynchronous, so the status is usually `stopping` when `Stop` returns. Call `GetInfo` to confirm that it's `stopped`.

- **Valid from:** any state with a session that hasn't ended, including `error` after a failed stop. Call it again to retry.
- **Already ended or already stopping:** returns nil
- **Transitions to:** `stopping` or `stopped` (success), or `error` (failure)
- **Emits:** `"stopped"` each time `Stop` succeeds, even if the session is still stopping, or `"error"` on failure

### Say

<!-- snippet: fragment -->
```go
func (s *AgentSession) Say(ctx context.Context, text string, priority *Agora.SpeakAgentsRequestPriority, interruptable *bool) error
```

Sends text for the agent to speak.

- **Valid from:** `starting` (after `Start` returns) and `running`. Returns 409 `TaskNotRunning` if the agent isn't ready yet.
- **Parameters:**
  - `text` — the text to speak
  - `priority` — optional priority level (pass `nil` for default). Use the `agentkit.SpeakPriorityInterrupt.Ptr()`, `agentkit.SpeakPriorityAppend.Ptr()`, or `agentkit.SpeakPriorityIgnore.Ptr()` convenience constants instead of the raw generated enum.
  - `interruptable` — whether the utterance can be interrupted (pass `nil` for default)

### Interrupt

<!-- snippet: fragment -->
```go
func (s *AgentSession) Interrupt(ctx context.Context) error
```

Interrupts the agent's current speech.

- **Valid from:** `starting` (after `Start` returns) and `running`. Returns 409 `TaskNotRunning` if the agent isn't ready yet.

### Update

<!-- snippet: fragment -->
```go
func (s *AgentSession) Update(ctx context.Context, properties *Agora.UpdateAgentsRequestProperties) error
```

Updates the token, LLM messages, or LLM or realtime `params` of an active session. Other properties return an error.

- **Valid from:** `starting` (after `Start` returns) and `running`. Returns 409 `TaskNotRunning` if the agent isn't ready yet.

### GetHistory

<!-- snippet: fragment -->
```go
func (s *AgentSession) GetHistory(ctx context.Context) (*Agora.GetHistoryAgentsResponse, error)
```

Retrieves conversation history from the v2 API. v3 sessions return `ErrUnsupportedSessionOperation`; use `History`.

- **Requires:** Valid agent ID (any state after successful `Start`)

### History

<!-- snippet: fragment -->
```go
func (s *AgentSession) History(ctx context.Context) (*platform.SessionHistory, error)
```

Reads the v3 conversation history via `GET /sessions/{agent_session_id}/history`. Replace any previous view with each result. A session started with retention `none` returns a 403 `HistoryDisabled` `*platform.APIError` (`IsHistoryDisabled()`); a session that is not running returns 409 `TaskNotRunning`.

- **Requires:** A started v3 session; returns a `platform.ErrValidation` error before `Start` or on v2 sessions

### GetInfo

<!-- snippet: fragment -->
```go
func (s *AgentSession) GetInfo(ctx context.Context) (*Agora.GetAgentsResponse, error)
```

Gets the current agent status from the API.

- **Requires:** Valid agent ID

### GetTurns

<!-- snippet: fragment -->
```go
func (s *AgentSession) GetTurns(ctx context.Context, opts ...GetTurnsOptions) (*Agora.GetTurnsAgentsResponse, error)
func (s *AgentSession) GetAllTurns(ctx context.Context, opts ...GetAllTurnsOptions) (*Agora.GetTurnsAgentsResponse, error)

type GetTurnsOptions struct {
    PageIndex *int
    PageSize  *int
}

type GetAllTurnsOptions struct {
    PageSize *int
}
```

v2 sessions only: v3 sessions return `ErrUnsupportedSessionOperation`. Retrieves turn-by-turn analytics. `PageIndex` starts at 1. Use `GetAllTurns` to iterate through every page with a default page size of 50 and return the final response with aggregated `Turns`.

In each turn's `End.Metadata`, `PlaybackDurationMs` is the actual audio playback duration in milliseconds for `ok` and `interrupted` turns. `IntendedPlaybackDurationMs` is the intended playback duration and is included only for `interrupted` turns. For example, actual playback of `120` with an intended duration of `300` means playback was interrupted before the intended duration elapsed.

Both fields are optional `*int` values. Check for `nil` before using them, including for older responses that omit playback metadata; a returned `0` is a valid duration. `GetTurns` and `GetAllTurns` preserve both fields.

- **Requires:** Valid agent ID

When you consume server notifications, event `112` means all turns for the session have finished and are ready to query.

### Think

<!-- snippet: fragment -->
```go
func (s *AgentSession) Think(ctx context.Context, text string, onListeningAction *Agora.AgentThinkAgentManagementRequestOnListeningAction, onThinkingAction *Agora.AgentThinkAgentManagementRequestOnThinkingAction, onSpeakingAction *Agora.AgentThinkAgentManagementRequestOnSpeakingAction, interruptable *bool, metadata map[string]string) (*Agora.AgentThinkAgentManagementResponse, error)
func (s *AgentSession) ThinkWithOptions(ctx context.Context, text string, opts *ThinkOptions) (*Agora.AgentThinkAgentManagementResponse, error)
```

v2 sessions only. For v3 sessions, use `Inject`. Injects a thought or instruction into a running agent. Omitting `on_listening_action` uses the server default `interrupt`. Set `agentkit.ThinkOnListeningActionInject.Ptr()` if you need legacy inject behavior. AgentKit also exposes `ThinkOnThinkingActionInterrupt`, `ThinkOnThinkingActionIgnore`, `ThinkOnSpeakingActionInterrupt`, and `ThinkOnSpeakingActionIgnore` convenience constants.

## Getters

<!-- snippet: fragment -->
```go
func (s *AgentSession) ID() string
```
Returns the `agent_session_id` (empty string before `Start` succeeds).

<!-- snippet: fragment -->
```go
func (s *AgentSession) Status() SessionStatus
```
Returns the current session state.

<!-- snippet: fragment -->
```go
func (s *AgentSession) Agent() AgentRuntime
```
Returns the bound agent runtime abstraction.

<!-- snippet: fragment -->
```go
func (s *AgentSession) AppID() string
```
Returns the App ID.

<!-- snippet: fragment -->
```go
func (s *AgentSession) Raw() *agents.Client
```
Returns the older v2 REST client. It is nil for v3 sessions.

## Agora-managed models and BYOK

Prefer configuring vendors on the `Agent` builder. When you omit credentials for supported Agora-managed global models, AgentKit sends the matching Agora-managed configuration at session start. CN MiniMax TTS is not Agora-managed and always requires `Key`.

- Omit vendor credentials on the builder for supported Agora-managed global models.
- Provide vendor API keys when you want BYOK.

## Event System

### On

<!-- snippet: fragment -->
```go
func (s *AgentSession) On(event string, handler EventHandler)
```

Registers an event handler. Multiple handlers can be registered for the same event.

### Off

<!-- snippet: fragment -->
```go
func (s *AgentSession) Off(event string, handler EventHandler)
```

Unregisters a previously registered event handler.

### EventHandler

<!-- snippet: fragment -->
```go
type EventHandler func(data interface{})
```

### Events

| Event | Data Type | When |
|---|---|---|
| `"started"` | `map[string]string{"agent_session_id": "..."}` | `Start()` succeeds |
| `"stopped"` | `map[string]string{"agent_session_id": "..."}` | `Stop()` succeeds |
| `"error"` | `error` | `Start()` or `Stop()` fails |

Handlers run synchronously. Panics in handlers are recovered and reported through the session warning sink. Register handlers before calling `Start()`.

## Thread Safety

All state access is protected by `sync.RWMutex`. The session is safe for concurrent use across goroutines.
