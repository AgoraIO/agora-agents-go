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

Creates a session from an `Agent` builder. Pass the agent instance name in `CreateSessionOptions.Name`; if empty, defaults to `agent-<unix_timestamp>`.

### CreateSessionOptions

<!-- snippet: fragment -->
```go
type CreateSessionOptions struct {
    Name            string
    Channel         string
    Token           string
    AgentUID        string
    RemoteUIDs      []string
    IdleTimeout     *int
    EnableStringUID *bool
    ExpiresIn       int
    Preset          []string
    PipelineID      string
    Debug           bool
    Warn            func(string)
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `Name` | `string` | No | Agent instance name for `/join` (default: `agent-<unix_timestamp>`) |
| `Channel` | `string` | Yes | Agora channel name |
| `Token` | `string` | Conditional | Pre-generated RTC token |
| `AgentUID` | `string` | Yes | Agent's UID in the channel |
| `RemoteUIDs` | `[]string` | Yes | Remote participant UIDs |
| `IdleTimeout` | `*int` | No | Idle timeout in seconds |
| `EnableStringUID` | `*bool` | No | Enable string UID mode |
| `ExpiresIn` | `int` | No | Auto-generated token lifetime in seconds |
| `Preset` | `[]string` | No | Advanced preset value for project-specific routing. Leave unset for normal builder usage. |
| `PipelineID` | `string` | No | Published AI Studio pipeline ID to send on session start. Overrides `agent.PipelineID()`. |
| `Debug` | `bool` | No | Enable debug logging of the start request |
| `Warn` | `func(string)` | No | Custom warning sink; defaults to logger |

## NewAgentSession

<!-- snippet: fragment -->
```go
func NewAgentSession(opts AgentSessionOptions) *AgentSession
```

Creates a new session. If `Name` is empty, defaults to `agent-<unix_timestamp>`. The session starts in `StatusIdle`.

### AgentSessionOptions

<!-- snippet: fragment -->
```go
type AgentSessionOptions struct {
    Client          *agents.Client
    Agent           AgentRuntime
    AppID           string
    AppCertificate  string
    Name            string
    Channel         string
    Token           string
    AgentUID        string
    RemoteUIDs      []string
    IdleTimeout     *int
    EnableStringUID *bool
    ExpiresIn       int
    UseAppCredentialsForREST bool
    Preset          []string
    PipelineID      string
    Debug           bool
    Warn            func(string)
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `Client` | `*agents.Client` | Yes | Fern-generated agents sub-client (from `c.Agents`) |
| `Agent` | `AgentRuntime` | Yes | Agent from `NewAgent(client, ...)` |
| `AppID` | `string` | Yes | Agora App ID |
| `AppCertificate` | `string` | Conditional | Required if `Token` is not set |
| `Name` | `string` | No | Agent instance name for `/join` (default: `agent-<unix_timestamp>`) |
| `Channel` | `string` | Yes | Agora channel name |
| `Token` | `string` | Conditional | Pre-generated RTC token |
| `AgentUID` | `string` | Yes | Agent's UID in the channel |
| `RemoteUIDs` | `[]string` | Yes | Remote participant UIDs |
| `IdleTimeout` | `*int` | No | Idle timeout in seconds |
| `EnableStringUID` | `*bool` | No | Enable string UID mode |
| `ExpiresIn` | `int` | No | Auto-generated token lifetime in seconds |
| `UseAppCredentialsForREST` | `bool` | No | Generate ConvoAI REST auth headers per request |
| `Preset` | `[]string` | No | Advanced preset value for project-specific routing. Leave unset for normal builder usage. |
| `PipelineID` | `string` | No | Published AI Studio pipeline ID to send on session start. Overrides `agent.PipelineID()`. |
| `Debug` | `bool` | No | Enable debug logging of the start request |
| `Warn` | `func(string)` | No | Custom warning sink; defaults to logger |

`PipelineID` is sent as the top-level `/join` field `pipeline_id`, not inside `properties`. If unset, `AgentSession.Start()` uses the agent-level value from `WithPipelineID`.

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

Starts the agent session. Returns the agent ID assigned by the API.

- **Valid from:** `idle`, `stopped`, `error`, `stopping`
- **After an unconfirmed stop:** retrieves the previous session first. If it has ended, the new start proceeds. If it's still active, `Start` returns an error with its ID. If the lookup fails, RTC sessions start anyway, because the API rejects a second agent on the same channel and UID. Phone calls return an error instead of dialing twice.
- **After a call attempt that timed out:** returns an error instead of redialing, unless the session has an `IdempotencyKey`
- **Transitions to:** the status the API returns, usually `running`, or `starting` if the agent isn't ready yet (success), or `error` (failure). A failed restart keeps the previous session ID, so `Stop` still works.
- **Emits:** `"started"` on success, `"error"` on failure
- **Validates:** Avatar config and avatar/TTS sample rate match before making the API call
- **Sends:** `CreateSessionOptions.Name` as the top-level `/join` `name` field (auto-generated as `agent-<unix_timestamp>` when empty)
- **Applies:** Explicit `Preset` values when provided and Agora-managed configuration when supported vendor credentials are omitted
- **Resolves:** `PipelineID` as session-level value first, then agent-level value; sends the resolved value as top-level `/join.pipeline_id`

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

Updates the agent's properties while running.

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

Retrieves turn-by-turn analytics for the session. `PageIndex` starts at 1. Use `GetAllTurns` to iterate through every page with a default page size of 50 and return the final response with aggregated `Turns`.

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

Injects a thought or instruction into a running agent. In v2.7, omitting `on_listening_action` uses the server default `interrupt`. Set `agentkit.ThinkOnListeningActionInject.Ptr()` if you need legacy inject behavior. AgentKit also exposes `ThinkOnThinkingActionInterrupt`, `ThinkOnThinkingActionIgnore`, `ThinkOnSpeakingActionInterrupt`, and `ThinkOnSpeakingActionIgnore` convenience constants.

## Getters

<!-- snippet: fragment -->
```go
func (s *AgentSession) ID() string
```
Returns the agent ID (empty string before `Start` succeeds).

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
Returns the generated agents client for direct API access.

## Presets and BYOK

Prefer configuring vendors on the `Agent` builder. When you omit credentials for supported Agora-managed global models, AgentKit sends the matching Agora-managed configuration at session start. CN MiniMax TTS is not Agora-managed and always requires `Key`.

`Preset` is an advanced session option for project-specific settings, not for selecting Agora-managed models. Most applications should use the builder instead.

- Omit vendor credentials on the builder for supported Agora-managed global models.
- Provide vendor API keys when you want BYOK.
- Pass `Preset` on `agent.CreateSession(...)` only when you need project-specific settings.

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
| `"started"` | `map[string]string{"agent_id": "..."}` | `Start()` succeeds |
| `"stopped"` | `map[string]string{"agent_id": "..."}` | `Stop()` succeeds |
| `"error"` | `error` | `Start()` or `Stop()` fails |

Handlers run synchronously. Panics in handlers are recovered and reported through the session warning sink. Register handlers before calling `Start()`.

## Thread Safety

All state access is protected by `sync.RWMutex`. The session is safe for concurrent use across goroutines.
