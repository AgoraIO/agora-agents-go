---
sidebar_position: 10
title: Conversational AI v3 preview
description: Manage agents, sessions, secrets, numbers, and campaigns with the v1 REST path from the v3 preview SDK.
---

# Conversational AI v3 preview (P1)

In v3, an **agent** is a saved configuration identified by `agent_id`. A running instance is a **session**, identified by `agent_session_id`. Use `Agent.CreateSession(...).Start(ctx)` to explicitly start an unsaved Platform session. `Save` creates or updates a saved configuration; it does not start a session. The Go import path remains `github.com/AgoraIO/agora-agents-go/v2`: its `/v2` suffix is the module's semantic major version, independent of the REST API version.

## Migrating from v2

The client exposes `client.Agents`, `client.Sessions`, `client.Secrets`, `client.Numbers`, `client.Campaigns`. Use `Agents` for saved configurations and `Sessions` for individual runs.

Calling `CreateSession` on an inline agent now creates an ephemeral session. The same method on a saved agent starts a session by agent ID. Neither path falls back to v2. Choose one explicit RTC subscriber. Wildcards and multiple subscribers are unsupported.

For low-level clients, replace the join request with one of the following project endpoints.

| Endpoint | Request |
| --- | --- |
| POST /sessions/ephemeral | Inline `agent` plus `transport` |
| POST /sessions | Saved `agent_id` plus `transport` |

Move channel, token, agent UID and remote UIDs into RTC transport as `channel`, `token`, `uid` and `subscribe_uids`. Move provider settings into `agent.pipeline` and use milliseconds for `lifecycle.idle_timeout_ms`. Saved BYOK credentials require secret references. Inline agents can supply provider credentials directly.

Persist the returned `agent_session_id` separately from the saved agent ID. Read status after a restart with `client.Sessions.Get(ctx, sessionID)`. Session updates replace the full messages or LLM parameters supplied. Include the initial system message to retain instructions.

RTC sessions support token authentication. For phone calls, numbers and campaigns configure Basic authentication with `AppID, CustomerID, CustomerSecret` from the project and Agora Console RESTful API keys. The SDK enforces this policy before HTTP. Use a registered number ID for `from` and an E.164 destination for `to`. Omit RTC settings. Campaigns require a saved agent.

## Realtime sessions and preview access

Use `WithMllm` with a single realtime vendor. AgentKit sets `pipeline.mode` to `realtime` and puts the provider under `pipeline.mllm`. Leave out the separate speech recognition, LLM, TTS, silence and cascaded turn settings. Set instructions and initial messages on the agent. Configure realtime voice detection on the vendor.

`mllm.vendor` is an extensible string (for example `openai`, `azure`, `gemini`, `vertexai`, `openai_gpt_live`, `xai`, or early-access providers); Platform validates provider availability and entitlement. Supply a secret reference for a saved agent. An ephemeral session also accepts a direct provider credential. Vertex AI takes either an API key or an ADC credential string. Azure requires a `wss://` resource URL. Gemini and Vertex AI use provider-managed endpoints.

Gemini 4 Live and Gemini Live Translate require preview access and RTC. Check model access with your project administrator. For an assigned gateway, set `V3Options.BaseURL` on a separate client or set `AGORA_AGENTS_V3_BASE_URL` for the process. The client option takes precedence. Use an origin without a path. The global and Japan origins `https://agents.api.agora.io` and `https://jp.agents.api.agora.io` use `/v1/projects/{appid}`. Other origins use the preview path `/conversational-ai/v1/projects/{appid}`. Selecting a model never changes the gateway or adds a feature header.

Define function tools and MCP servers directly on the model. Remove the old advanced-feature and tool switches. A session update can replace `agent.overrides.pipeline.mllm.messages` or `params`. Send the complete replacement for each field. To change model, credentials, endpoint, Vertex project or location, or translation settings, start a new session.

Audit preset and pipeline IDs, speech controls, history and turn retrieval before switching.

### Provider changes since v2.21

Gradium supports ordered `speakers` in `pipeline.tts.params`. Choose either a single voice or a speaker list. Confirm access on the configured gateway before using multiple speakers. The SDK does not switch gateways automatically.

Rime Prism speech-to-speech (`rime`), `parameters.mllm_direct_audio` and the v2 `agora-feature: avatar-actions` routing rule have no equivalent in the current Platform contract. Use v2.21 for those features until Platform support is confirmed. Rime TTS is a separate provider option.

## Move behavioral instructions to the agent

Use `WithInstructions(text)` for both saved and ephemeral agents. Each call returns a new agent and replaces its full prompt. Compose shared rules and model-specific guidance into one string before calling it.

Move system entries from the old vendor `SystemMessages` option and any realtime behavioral prompt into that string. Move user and assistant history from the model vendor to `WithMessages(messages)` on the agent. Each call replaces the full list. An empty list clears it. Switching providers preserves it. The API receives `instructions` first, followed by `messages`. A running session’s message update replaces the entire history, so include the system message first to retain the instructions.

For example, `agent.WithMessages([]agentkit.Message{{Role: "user", Content: "I need help."}})` returns a new agent. Saving it makes that history available to every new session using the saved agent. Keep private caller history on an ephemeral agent.

## Set the context limit on the LLM

Move `MaxHistory` from the agent to the LLM vendor options. AgentKit sends it as `pipeline.llm.max_history`. The API accepts 1–1,024 recent messages and defaults to 32. Each user or assistant message counts separately. Agent instructions do not count.

Switching models keeps the initial messages set by `WithMessages()`. The new model uses its own history limit or the API default.

## Configure the fallback on the LLM

Move the failure message from the agent to the LLM vendor’s `FailureMessage` option. AgentKit sends it as `pipeline.llm.failure_message`. If the model fails to respond, the TTS stage speaks that text. When switching providers, set the fallback on the new vendor to keep it.

## Control speech boundaries manually

Choose `semantic`, `vad`, or `manual` independently for each boundary. For push-to-talk, use this v3 `pipeline.turn_detection` value.

```json
{
  "start_of_speech": {"type": "manual"},
  "end_of_speech": {"type": "manual"}
}
```

In AgentKit, remove the v2 `mode` and `config` wrapper. Give each boundary a `type` and put timing settings directly alongside it. Omit either boundary to use semantic detection for that boundary.

```go
pushToTalk := agent.WithTurnDetection(&agentkit.TurnDetectionConfig{
    StartOfSpeech: &agentkit.StartOfSpeechConfig{Type: "manual"},
    EndOfSpeech: &agentkit.EndOfSpeechConfig{Type: "manual"},
})
```

The platform enables RTM automatically. Omit the v2 fields `advanced_features.enable_rtm` and `parameters.data_channel`. The client still sends `manualSOS` on press and `manualEOS` on release through the client toolkit over RTM. Send only the signal for each boundary configured as manual.

## Migrating agent parameters

Remove `WithParameters()` and the agent-level `parameters` object. V3 manages the data channel automatically. The current contract has no equivalent for `speak.batch`, `enable_metrics`, or `enable_error_message`. Configure graceful stop, retention and RTC audio when creating a session. Configure silence handling on the agent.

Keep provider-specific `params` on the ASR, LLM and TTS stages. Function tools still use `parameters` for their JSON Schema.

## Graceful stop

Replace the v2 agent parameter `farewell_config` with `GracefulStop` on each AgentKit session or outbound call. Convert timeout values from seconds to milliseconds. This example lets the agent finish speaking for up to 10 seconds after a stop request or idle timeout.

```go
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "room", RemoteUIDs: []string{"2"},
    GracefulStop: &agentkit.GracefulStopOptions{TimeoutMS: agentkit.Int(10000)},
})
```

Omit the option to leave graceful stop off. An empty options object enables it with the platform timeout of 30 seconds. For an explicit override, use `GracefulStop: &agentkit.GracefulStopOptions{Enabled: agentkit.Bool(false)}`. Graceful stop never adds a farewell message or extends the maximum session duration.

This convenience applies to saved and ephemeral agents in AgentKit. When using the low-level API directly, set `lifecycle.graceful_stop.enabled` explicitly to enable it.

## Data retention

The platform keeps conversation data for **30 days by default**. Omit `DataPolicy` to keep that default. To migrate a v2 agent that used `WithSessionOptOut` with a value of `true`, set retention to `none` on every RTC session or outbound call. This also disables variable extraction.

```go
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "room", RemoteUIDs: []string{"2"},
    DataPolicy: &agentkit.SessionDataPolicy{Retention: "none"},
})
```

The option works the same way for saved and ephemeral agents. Set it at session start. For campaigns, set `DataPolicy` on the campaign creation request to apply the policy to every call. A session with retention `none` also rejects conversation history reads with 403 `HistoryDisabled`.

## RTC session geofencing

Replace `WithGeofence()` with a geofence on each RTC session. The SDK sends it under `transport.geofence` for both saved and ephemeral agents. Phone calls reject this option.

```go
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "room", RemoteUIDs: []string{"2"},
    Geofence: &agentkit.SessionGeofence{Area: agentkit.GeofenceAreaEurope},
})
```

Region constants now use lowercase values. Choose `global`, `north_america`, `europe`, `asia`, `india`, or `japan`. Only `global` allows excluding one non-global region.

**Rollout pending.** The engineering OpenAPI file omits this field. Confirm backend support before relying on regional restrictions.

## RTC media encryption

Replace `WithRtc()` with the encryption option on each RTC session. Use the same session options for saved and ephemeral agents. The SDK sends these values in `transport.encryption` and rejects them on phone calls.

```go
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "room", RemoteUIDs: []string{"2"},
    Encryption: &agentkit.RTCEncryption{
        Mode: "aes_256_gcm2", Key: encryptionKey, Salt: encryptionSalt,
    },
})
```

Use a named mode in place of the v2 numeric code. For example, mode `8` becomes `aes_256_gcm2`. Both GCM2 modes require a Base64-encoded salt that decodes to 32 bytes. Supply the key and salt for the channel each time you start an encrypted session. Retrieving a saved agent never returns them.

## RTC audio scenario

Move the audio scenario from the agent builder to `AudioScenario` when creating a saved or ephemeral RTC session. Omit it to use the platform default (`aiserver`), or select `chorus` for ultra-low latency. The SDK rejects this option on phone calls.

```go
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "room", RemoteUIDs: []string{"2"}, AudioScenario: agentkit.AudioScenarioChorus,
})
```

## Session labels

Move labels from the agent builder to each RTC session or outbound phone call. Saved and ephemeral agents accept the same string pairs. Reuse a map to apply the same labels across sessions.

```go
labels := agentkit.Labels{"team": "support"}
rtc := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "room", RemoteUIDs: []string{"2"}, Labels: labels,
})
phone := agent.Call(agentkit.CallOptions{
    From: numberID, To: "+12025550123",
    CreateSessionOptions: agentkit.CreateSessionOptions{Labels: labels},
})
```

The platform returns labels in session details and notification payloads. It reserves `_direction` and names starting with `v3_studio_`. Campaigns, contacts and phone numbers have no custom labels field.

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

The REST field is `filler_words.enabled`. Move timing out of `fixed_time_config` and place phrases or instructions directly under `content`.

## Prompt after silence

Move `parameters.silence_config` to `WithSilence`. This sets `pipeline.silence_config.enabled` to `true` for both saved and ephemeral agents. Omit the call to inherit the platform default.

```go
support := agent.WithSilence(agentkit.SilenceConfig{
    TimeoutMs: 5000,
    Action: agentkit.SilenceActionSpeak,
    Content: "Are you still there?",
})
```

Choose an integer timeout from 0 to 60,000 milliseconds. Use `speak` to read the text aloud or `think` to give the model an instruction. To end a phone call after silence, set `call_policy.max_silence_duration_ms` separately.

## Configure interruptions

Move the policy from `WithInterruption()` into the same turn detection configuration as the speech boundaries. Each builder call replaces the whole turn detection configuration. The standalone `WithInterruptionConfig` option is also removed.

```go
support := agent.WithTurnDetection(&agentkit.TurnDetectionConfig{
    StartOfSpeech: &agentkit.StartOfSpeechConfig{Type: "vad"},
    Interruption: &agentkit.TurnInterruption{Mode: "keywords", Keywords: []string{"stop", "wait"}},
})
```

The default mode, `start_of_speech`, allows any speech to interrupt. Use `keywords` for specific phrases or `off` to prevent interruptions. In `off` mode, set `WhenOff` to `append` (the default) to process speech after the reply or `ignore` to discard it. Saved and ephemeral agents send this policy under `pipeline.turn_detection.interruption`.

## Configure the greeting

Use `agent.WithGreeting("Hello {{name}}!", agentkit.GreetingOptions{On: agentkit.FirstJoin, DelayMs: 500})` on a builder that declares the `name` variable. For fixed text, pass only the message. Omit the greeting to stay silent. This setting belongs to the agent and survives changes to the model provider.

The default is `each_join` with no delay. Choose `first_join` for a single greeting. The delay accepts 0–5000 milliseconds. The greeting uses text playback only.

## Save and retrieve an agent

With a configured client, save once and store the returned agent ID. A later process can use that ID with a client for the same project. Neither operation starts a session.

```go
saved, err := agentkit.NewAgent(client).Save(ctx, agentkit.SaveOptions{Name: "Support"})
if err != nil {
    return err
}
loaded, err := agentkit.GetSavedAgent(ctx, client, saved.ID)
if err != nil {
    return err
}
fmt.Println(loaded.ID, loaded.Name, loaded.ETag)
```

Read the configuration returned by the server from the handle, for example `loaded.Data().Instructions`. The snapshot stays in memory and reading it sends no request. `Data()` returns a detached copy. Changes to that copy cannot affect the handle. Write-only credentials are omitted.

Saving, loading and updating each return a new handle. Earlier snapshots stay unchanged. Call `agentkit.GetSavedAgent(ctx, client, saved.ID)` to fetch the latest version.

## Retrieve an existing session

After a process restart, use a client for the same project and the saved `agent_session_id`. The lookup makes a single GET request. It works for RTC and phone sessions, including sessions started with inline configuration.

```go
session, err := agentkit.GetAgentSession(ctx, client, sessionID)
if err != nil {
    return err
}
if session.Status() == agentkit.StatusRunning {
    return session.Stop(ctx)
}
```

Use `session.GetInfo(ctx)` to refresh status and `session.Update(ctx, properties)` to change a running session.

## Read conversation history

`session.History(ctx)` calls `GET /sessions/{agent_session_id}/history` for a started v3 session and returns a `*v3.SessionHistory`. Without AgentKit, call `c.Sessions.History(ctx, sessionID)`. Each read returns the current window, oldest message first: replace the previous view instead of appending, because the runtime can merge entries and omit older turns. `Items` is empty, never nil, before the first committed message.

```go
history, err := session.History(ctx)
var apiErr *v3.APIError
switch {
case errors.As(err, &apiErr) && apiErr.IsHistoryDisabled():
    // the session was started with data_policy.retention "none"
case errors.As(err, &apiErr) && apiErr.Reason == "TaskNotRunning":
    // live history is available only while the session is running
case err != nil:
    return err
default:
    for _, m := range history.Items {
        fmt.Printf("%s: %s\n", m.Role, m.Content)
    }
}
```

`StartTS` is in Unix seconds. `TurnID`, `SpeechStartedMs`, `SpeechEndedMs` (Unix milliseconds), and the user-only `AudioProcessingDelayMs` are pointers set only when the runtime measured them; a `0` delay is a valid measurement. History is currently served live, so `Status` is `running`; future releases may return retained history for `stopped` or `failed` sessions, and the SDK does not restrict the status locally. The legacy v2 `GetHistory` method is not available on v3 sessions.

A retrieved handle controls only that run. It cannot start another session or reconstruct the original agent configuration. Stopped and failed sessions are read-only while the service retains them. If the service returns 404, the lookup propagates the API error.

## Quickstart

Set the project App ID and a REST token. The default API origin is `https://preview.ai.agora.io`; the SDK appends `/conversational-ai/v1/projects/{appid}`. `V3Options.BaseURL` can override the origin for local gateways.

```sh
export AGORA_APP_ID='your-project-app-id'
export AGORA_REST_TOKEN='your-rest-token'
# Optional origin override; omit to use https://preview.ai.agora.io
export AGORA_AGENTS_V3_BASE_URL='https://preview.ai.agora.io'
```

Save as `main.go` and run `go run main.go`. This makes a read-only list request:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/AgoraIO/agora-agents-go/v2/agentkit"
    "github.com/AgoraIO/agora-agents-go/v2/option"
    "github.com/AgoraIO/agora-agents-go/v2/v3"
)

func main() {
    c := agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
        Area: option.AreaUS,
        AppID: os.Getenv("AGORA_APP_ID"),
        Token: os.Getenv("AGORA_REST_TOKEN"),
        V3: &agentkit.V3Options{BaseURL: os.Getenv("AGORA_AGENTS_V3_BASE_URL")},
    })
    page, err := c.Agents.List(context.Background(), v3.ListOptions{Limit: 10})
    if err != nil { log.Fatal(err) }
    fmt.Printf("count=%d next=%v request=%s\n", page.Body.Data.Count,
        page.Body.NextCursor, page.RequestID)
}
```

A client can use an Agora REST `Token` or set `AppCertificate`; AgentKit signs a fresh ConvoAI token for each request in app-credentials mode. Alternatively, supply both `CustomerID` and `CustomerSecret` for Basic authentication; do not combine them with `Token`. `AppCertificate` may still generate RTC transport tokens in Basic mode. Internal `X-Studio-*` / `X-Consumer-Username` headers are rejected. The `AGORA_AGENTS_V3_BASE_URL` environment variable and `V3Options.BaseURL` override the default origin; the explicit option takes precedence. A blank or whitespace-only value counts as unset, and surrounding whitespace is ignored. The SDK does not hard-code regional availability; follow the preview rollout guidance for the target project.

## AgentKit workflows

### Save and update a stored agent

The following body assumes `ctx context.Context`, `c *agentkit.AgoraClient`, and imports for `agentkit` and `agentkit/vendors`:

```go
agent := agentkit.NewAgent(c,
    agentkit.WithVariable("resolved", agentkit.VariableDefinition{
        Type: "bool", Extract: true, Description: "Was the issue resolved?",
    }),
).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
    Model: "gpt-5.6-luna",
})).WithInstructions("Help the caller briefly and politely.")

// Create once; persist the returned ID.
saved, err := agent.Save(ctx, agentkit.SaveOptions{Name: "Support"})
if err != nil { return err }

// Later, update the same stored configuration with a new immutable config.
updatedAgentConfig := agent.WithVariable("priority", agentkit.VariableDefinition{
    Type: "str", Description: "What should the agent prioritize?",
})
saved, err = saved.Update(ctx, updatedAgentConfig)
if err != nil { return err }
```

`WithVariable` also exists as `agent.WithVariable(name, def)`, returning a new immutable builder. Names match `^[a-z][a-z0-9_]{0,63}$`; types are `str`, `int`, `float`, `bool`, `date`, and `datetime`. `Options`, when provided, must contain 1–100 unique JSON scalar values. Descriptions are limited to 2000 Unicode characters; `Extract: true` requires a nonempty description. The no-error builder methods panic for invalid definitions. `agentkit.GetSavedAgent(ctx, c, id)` loads a handle; `saved.Delete(ctx)` deletes it. `saved.Update(ctx, config)` reuses its ID and name and returns a handle with the fresh ETag. Handles expose `ID`, `Name`, `ETag`, and `Raw` (`*v3.AgentsClient`). Agent creation is not an upsert yet: repeated POSTs can create distinct agents. Agent PATCH uses JSON merge patch with conditional ETags.

`Save` without an ID POSTs a new agent. Save its returned ID: names are not unique upsert keys and agent POST has no supported idempotency key. `SavedAgent.Update` GETs the current ETag, then PATCHes. It sends recursive `null`s to clear readable stale fields, omitting server-owned IDs, timestamps, and resolved credential metadata. A 412 becomes `ErrPreconditionFailed` joined with the underlying `*v3.PreconditionFailedError`, so `errors.Is(err, v3.ErrPreconditionFailed)` and `errors.As(err, &apiErr)` also match; save does not retry the conflict automatically. See [Errors](#errors).

For cascaded saves, an explicit `TurnDetection.Language` is preserved as `pipeline.asr.language`, taking precedence over the ASR vendor language as on v2. Otherwise the ASR vendor language is promoted to the block-level field, and Ares defaults to `en-US`. Without an explicit STT vendor, it uses the existing global `ares` default with managed credentials; endpoint availability remains a backend concern.

Empty message content is valid. Variable descriptions allow up to 2000 Unicode characters.

### Secrets and numbers

Create the secret set before saving a provider that uses `SecretRef`. Values are write-only. Secret and number POSTs do not support `Idempotency-Key`; pass `""` to their compatibility string arguments. A nonempty value is rejected locally. New secret set/key names use ASCII letters, digits, and underscores; legacy hyphenated keys can only be deleted with a null-valued `Secrets.Update`. Session starts accept a 1–256 character visible ASCII `Idempotency-Key`. After an uncertain outcome, list sessions before retrying with the same key. A duplicate returns `409 IdempotencyKeyConflict` without the original response. This code also assumes `os` and `agentkit` imports:

```go
secret, err := c.Secrets.Create(ctx, agentkit.SecretCreate{
    Name: "prod",
    Secrets: map[string]string{"openai": os.Getenv("OPENAI_API_KEY")},
}, "")
if err != nil { return err }
_ = secret.Body.Keys // Values are never returned.

number, err := c.Numbers.Create(ctx, agentkit.NumberCreate{
    Number: "+12025550123",
    SipTrunk: agentkit.SipTrunk{Hostname: "sip.example.com", Transport: "tls"},
}, "")
if err != nil { return err }

maxCallMS := 900000
_, err = saved.AssignNumber(ctx, number.Body, agentkit.AssignNumberOptions{
    MaxCallDurationMS: &maxCallMS,
})
if err != nil { return err }
_, err = saved.UnassignNumber(ctx, number.Body.NumberID)
if err != nil { return err }
```

Assignment accepts `number_id`, `agentkit.Number`, `*agentkit.Number`, or a formatted E.164 value. E.164 lookup scans this project's pages because the API has no number filter, then GETs the matched number for an ETag. Assignment PATCHes only the inbound agent and explicitly supplied call policy fields; one 412 causes one fresh GET and retry. A missing project number returns `ErrNumberNotFound`. Number POST rejects a nonempty idempotency argument because the API does not accept that header. `SecretRef("prod", "openai")` yields `$secrets.prod.openai`; passing it to the v2 session path returns `ErrSecretRefNotSupported`.

`saved.ListNumbers(ctx)` returns the numbers whose `inbound.agent_id` equals the saved agent ID. It scans **every number page in the project**, with no per-number GETs, because the API has no agent filter. Its request cost grows with the project's total number count; use it deliberately for large projects. The v3 session list is also project-wide; there is no `SavedAgent.ListSessions` helper because matching the nonunique `agent_name` would be unreliable.

## Low-level reference: all 36 operations

Import `github.com/AgoraIO/agora-agents-go/v2/v3`. `agentkit.AgoraClient` already has the App ID. The root `client.NewClient(...)` has no App ID option: use `api.ForAppID(appID)` before calling its resources, or construct `v3.NewClient(appID, opts...)` directly. An empty App ID or resource ID fails locally before HTTP.

Every method takes `ctx context.Context` first and returns `(*v3.Response[T], error)`. Below are its **exact remaining arguments**, response body `T`, and relevant headers. A `Response[T]` contains `Body`, a detached `Header http.Header` with all response headers, raw `ETag`, `RequestID` (from `Agora-Request-Id`), and `StatusCode`. Use `response.Header.Get("Location")` or `response.Header.Get("Idempotent-Replayed")` to inspect those headers. `ifMatch` must be the literal ETag, including quotes if the server sent them. `""` omits optional header arguments.

| Method after `c` | Arguments after `ctx` | Body `T` | Header/filter note |
|---|---|---|---|
| `Agents.Create` | `body v3.AgentCreate` | `v3.Agent` | No idempotency key |
| `Agents.List` | `opts v3.ListOptions` | `v3.Page[v3.AgentListItem]` | limit, cursor, order |
| `Agents.Get` | `id string` | `v3.Agent` | `agent_id` |
| `Agents.Update` | `id, ifMatch string, patch v3.AgentPatch` | `v3.Agent` | Required `If-Match` |
| `Agents.Delete` | `id string` | `v3.Deleted` | `agent_id` |
| `Secrets.Create` | `body v3.SecretCreate, idempotencyKey string` | `v3.SecretSet` | Optional `Idempotency-Key` (`""` omits it) |
| `Secrets.List` | `opts v3.ListOptions` | `v3.Page[v3.SecretSet]` | limit, cursor, order |
| `Secrets.Get` | `name string` | `v3.SecretSet` | Secret set name |
| `Secrets.Update` | `name, ifMatch string, body v3.SecretUpdate` | `v3.SecretSet` | Optional `If-Match`; nil values delete keys |
| `Secrets.Replace` | `name, ifMatch string, body v3.SecretReplace` | `v3.SecretSet` | Required `If-Match` |
| `Secrets.Delete` | `name, ifMatch string` | `v3.Deleted` | Required `If-Match` |
| `Secrets.SetKey` | `name, key string, body v3.SecretKeyWrite, opts v3.SecretKeyOptions` | `v3.SecretKey` | Optional `If-Match` and `If-None-Match` |
| `Secrets.DeleteKey` | `name, key, ifMatch string` | `v3.Deleted` | Optional `If-Match` |
| `Numbers.Create` | `body v3.NumberCreate, idempotencyKey string` | `v3.Number` | Pass `""`; a nonempty key is rejected |
| `Numbers.List` | `opts v3.ListOptions` | `v3.Page[v3.NumberListItem]` | limit, cursor, order |
| `Numbers.Get` | `id string` | `v3.Number` | `number_id` |
| `Numbers.Update` | `id, ifMatch string, patch v3.NumberPatch` | `v3.Number` | Required `If-Match` |
| `Numbers.Delete` | `id string` | `v3.Deleted` | `number_id` |
| `Sessions.Start` | `body v3.SessionStartRequest, opts ...v3.SessionWriteOptions` | `v3.Session` | Saved `agent_id`, values, labels, RTC transport, lifecycle, data policy, optional idempotency key |
| `Sessions.StartEphemeral` | `body v3.SessionStartEphemeralRequest, opts ...v3.SessionWriteOptions` | `v3.Session` | Inline agent config, values, labels, transport, lifecycle, data policy, optional idempotency key |
| `Sessions.Stop` | `id string` | `v3.Session` | Bodyless `POST /sessions/{agent_session_id}:stop`. Preserve 404 and 409 errors. |
| `Sessions.Speak` | `id string, body v3.SpeakActionRequest` | `v3.SessionActionReceipt` | Speak literal text (`if_busy`, `interruption`); not supported for realtime pipelines |
| `Sessions.Inject` | `id string, body v3.InjectActionRequest` | `v3.SessionActionReceipt` | Inject one user message (`if_busy` string or per-state policy, `interruption`) |
| `Sessions.Interrupt` | `id string` | `v3.SessionActionReceipt` | Bodyless `POST /sessions/{agent_session_id}:interrupt` |
| `Sessions.History` | `id string` | `v3.SessionHistory` | `GET /sessions/{agent_session_id}/history`, no query parameters; replace the previous view on each read. 403 `HistoryDisabled` (retention `none`), 404 `TaskNotFound`, 409 `TaskNotRunning` |
| `Sessions.List` | `opts v3.SessionListOptions` | `v3.Page[v3.Session]` | channel, comma-separated status (`Status` or `Statuses`), started_after/before, limit, cursor (no `order`) |
| `Sessions.Get` | `id string` | `v3.Session` | `agent_session_id` |
| `Sessions.Update` | `id string, patch v3.SessionPatch` | `v3.Session` | Optional RTC token and message/LLM params overrides only |
| `Campaigns.Create` | `body v3.CampaignCreate, opts ...v3.CampaignWriteOptions` | `v3.Campaign` | Optional `Idempotency-Key` |
| `Campaigns.List` | `opts v3.CampaignListOptions` | `v3.Page[v3.Campaign]` | status, limit, cursor, order |
| `Campaigns.Get` | `id string` | `v3.Campaign` | `campaign_id` |
| `Campaigns.Update` | `id, ifMatch string, body v3.CampaignPatch` | `v3.Campaign` | Required `If-Match`; 412 exposes `Latest(ctx)` |
| `Campaigns.Delete` | `id string` | `v3.CampaignDeleteResponse` | Only final campaigns can be deleted |
| `Campaigns.Pause` | `id string, opts ...v3.CampaignWriteOptions` | `v3.Campaign` | Optional `Idempotency-Key` |
| `Campaigns.Resume` | `id string, opts ...v3.CampaignWriteOptions` | `v3.Campaign` | Optional `Idempotency-Key` |
| `Campaigns.Cancel` | `id string, opts ...v3.CampaignWriteOptions` | `v3.Campaign` | Optional `Idempotency-Key` |

Stop is asynchronous. Use the runtime `agent_session_id` directly, including after a restart. The returned session can still be `stopping`. Retrieve it again to confirm it has stopped.

`v3.ListOptions` has `Limit int`, `Cursor string`, and `Order string`. `v3.SessionListOptions` embeds it and adds `Channel`, `Status`, `Statuses`, `StartedAfter *int64`, and `StartedBefore *int64`; session list rejects a non-empty `Order` locally and never sends `order`. Each page has `Data.Count`, `Data.List`, `HasMore`, and `NextCursor`. `Count` is the page count, not a promised project total. A cursor loop:

Resource list defaults and limits: agents, secrets, numbers, campaigns, and sessions default to 50 items and allow 1–200. Agents, secrets, numbers, and campaigns default to `create_ts.desc` order. Leaving `SessionListOptions.Status` / `Statuses` empty sends no filter, so the server defaults to **`running`**, not all sessions. Use comma-separated lowercase status values such as `running,stopped,failed` (or `Statuses: []string{"running", "stopped", "failed"}`) to filter by multiple states; pagination cursors apply to the combined result.

```go
cursor := ""
for {
    page, err := c.Agents.List(ctx, v3.ListOptions{Limit: 100, Cursor: cursor})
    if err != nil { return err }
    for _, item := range page.Body.Data.List { fmt.Println(item.AgentID, item.AgentName) }
    if !page.Body.HasMore || page.Body.NextCursor == nil || *page.Body.NextCursor == "" { break }
    cursor = *page.Body.NextCursor
}
```

Conditional writes use ETags from GET responses. A stale tag returns `*v3.PreconditionFailedError`. `Latest(ctx)` performs a **new GET only when called** and returns `(any, string, error)` for latest body and ETag; the body is a `v3.Agent`, `v3.SecretSet`, or `v3.Number` depending on the resource. For example:

```go
current, err := c.Agents.Get(ctx, agentID)
if err != nil { return err }
_, err = c.Agents.Update(ctx, agentID, current.ETag,
    v3.AgentPatch{"instructions": "Updated instructions"})
var stale *v3.PreconditionFailedError
if errors.As(err, &stale) {
    latest, tag, readErr := stale.Latest(ctx)
    if readErr != nil { return readErr }
    fmt.Printf("latest ETag: %s; resource: %#v\n", tag, latest)
}
return err
```

`AgentPatch` and `NumberPatch` are map types; explicit `nil` sends a merge-patch `null`. PATCH uses `application/json`, matching staging. All v3 writes make one transport attempt; the caller decides whether retrying a failed write is safe.

### Errors

Every error from a `v3` operation, and from AgentKit paths that call v3, belongs to exactly one category. Match categories with `errors.Is` and inspect details with `errors.As`; every categorized error also implements the `v3.Error` interface, whose `Category()` returns the most specific sentinel.

| Category | Sentinel (`errors.Is`) | Type (`errors.As`) | Meaning |
|---|---|---|---|
| Validation | `v3.ErrValidation` | `*v3.ValidationError` | Input rejected locally; no HTTP request was sent. |
| Configuration | `v3.ErrConfiguration` | `*v3.ConfigurationError` | The client is misconfigured: invalid base URL, missing App ID, or missing, invalid, or conflicting credentials. |
| Connection | `v3.ErrConnection` | `*v3.ConnectionError` | The request could not complete: DNS, refused or reset connections, TLS, cancellation, or a response body that could not be read. |
| Timeout (connection subtype) | `v3.ErrTimeout` (also `v3.ErrConnection`) | `*v3.ConnectionError` with `Timeout() == true` | A context deadline or HTTP client timeout expired. |
| API | `v3.ErrAPI` | `*v3.APIError` | Non-2xx responses and 2xx responses that violate the API contract: an undecodable or missing body, a missing required ETag or `agent_session_id`, an unusable pagination cursor, or an invalid number `inbound` value. |
| Precondition failed (API subtype) | `v3.ErrPreconditionFailed` (also `v3.ErrAPI`) | `*v3.PreconditionFailedError` (also `*v3.APIError`) | The server returned 412; ETag-guarded writes can reload with `Latest(ctx)`. |

`*v3.APIError` exposes `StatusCode`, `Header`, raw `Body []byte`, `ParsedBody` (decoded JSON, or `nil`), the body's `Detail` and `Reason` strings, and `RequestID` from `Agora-Request-Id`. For a 2xx contract violation these fields describe the real 2xx response and `Err` describes the violation (`v3: API error: status 200 (request ID ...): response has no ETag`); `v3.ContractViolation(resp, cause)` builds one from a `*v3.Response[T]`. `*v3.ConnectionError` unwraps to the transport error, so `errors.As(err, &netErr)` with a `net.Error` target and `errors.Is(err, context.DeadlineExceeded)` or `errors.Is(err, context.Canceled)` keep working. Validation and configuration errors carry the complete message in `Message` and any underlying cause in `Err`. Messages keep the `v3: ` (or `agentkit: `) prefix and never include credentials.

```go
_, err := c.Agents.Get(ctx, agentID)
var apiErr *v3.APIError
switch {
case err == nil:
case errors.Is(err, v3.ErrValidation), errors.Is(err, v3.ErrConfiguration):
    return err // fix the input or the client setup; retrying will not help
case errors.Is(err, v3.ErrTimeout):
    // retry with a longer deadline
case errors.Is(err, v3.ErrConnection):
    // network failure; retry reads, and writes only when that is safe
case errors.As(err, &apiErr):
    log.Printf("v3 %d %s (request %s): %s", apiErr.StatusCode, apiErr.Reason, apiErr.RequestID, apiErr.Detail)
}
```

Existing checks keep working: for non-2xx responses `*v3.APIError` and `*v3.PreconditionFailedError` unwrap to the shared `*core.APIError`, so `errors.As(err, &coreErr)` still matches with the same `StatusCode` and `Header`. AgentKit's `ErrUnsupportedField`, `ErrNumberNotFound`, `ErrSecretRefNotSupported`, and `ErrUnsupportedSessionOperation` keep their identity and messages and also match `v3.ErrValidation`. AgentKit's `ErrPreconditionFailed` is joined with the underlying `*v3.PreconditionFailedError`, so `v3.ErrPreconditionFailed` and `*v3.APIError` also match.

## Session options and campaign limits


`AgentSession.Update(ctx, *Agora.UpdateAgentsRequestProperties)` keeps the same call shape on v2 and v3. For v3 sessions, only token, LLM system messages, and complete LLM params replacements are sent; other legacy update fields are rejected. The versioned low-level client accepts `v3.SessionPatch` directly.

`IdleTimeout` and `MaxDuration` are public seconds and serialize to milliseconds. Idle timeout accepts 0–3600 seconds; max duration accepts 1–3600 seconds. `GracefulStop.TimeoutMS` already uses wire milliseconds (0–120000). RTC subscriber UID is required; agent UID may be omitted for server assignment. When both are explicit, their UID types must match. Numeric IDs may be digits; string UIDs are also accepted. Response statuses normalize to uppercase; start accepts both current `200/create_ts` and rollout-era `201/created_at` responses.

Campaign contacts are inline at create time (1–50,000 contacts; the create payload limit is 10 MiB); there is no contacts API. Campaign pacing supports `MaxConcurrent` and `MaxCallsPerSecond`, with no retry fields or SDK dialing/retry algorithm. The Preview contract does not guarantee campaign idempotency. Check campaign state before retrying a write. `CampaignCreate.DataPolicy` controls retention; campaign end-call policy includes voicemail.

## Compatibility and limits

`Save` collects unsupported v2 fields into one `ErrUnsupportedField` before HTTP. Current examples are `sal`, `advancedFeatures`, `pipelineId`, nonempty `template_variables` (v3 variables have no defaults), unverified provider fields, and multipart credentials that cannot map to one API key. Managed credentials omit endpoint URLs from the v3 payload; BYOK credentials retain explicitly configured URLs.

Provider credentials use `credential.fields` with provider-specific keys. Saved-agent writes accept only `$secrets.<set>.<key>` references; ephemeral inline session configs may use direct values. Secret values are write-only, so GET does not reconstruct credentials. Updates clear stale credential fields with merge-patch nulls alongside readable stale values. Sessions can be started from saved agent IDs or ephemeral inline configs, stopped, retrieved, and updated with the limited token/messages/LLM params patch. Optional typed `Session.Analysis` exposes extraction status, result, error, and completion metadata when returned by the server. Rollout responses may omit analysis. AgentKit exposes these through the same `AgentSession` handle; v3 session IDs remain distinct from v2 agent IDs, so legacy actions, history, turns, and `Raw` clients are unavailable for v3 sessions. Labels are supported on both saved-agent and ephemeral starts. The low-level `Campaigns` resource covers create, list, retrieve, conditional update, delete, pause, resume, and cancel; it does not implement a dialing or retry state machine. Contact ingestion APIs, per-contact results, events, and webhooks are not included. v2 telephony and phone-number clients keep their original semantics; they do not manage v3 project-scoped numbers.

## Maintenance and verification boundary

The v3 package is **handwritten against the repository-root `openapi.json` / `openapi.yaml` contract snapshot** and protected by `.fernignore`; Fern has not generated it. A contract test checks key routes and schema fields. Keep this guide and the types in sync as the schema evolves. Local tests cover paths, headers, pagination, conditional errors, AgentKit mapping, and number assignment. This preview has **not** been validated against a live staging or production gateway in this workspace. Regional availability follows the preview rollout; the SDK adds no region guard. Nested patch replacement semantics follow the checked-in schema. Managed credentials omit provider URLs; BYOK requests retain the configured URL. SIP trunk `allowed_ips` accepts the schema-defined IPv4 address/CIDR entries, `*`, and explicit empty-list clearing.

## Install the preview

Use the slashless preview branch (Go rejects a slash in a branch version query):

```sh
go get github.com/AgoraIO/agora-agents-go/v2@v2.14.0-alpha.3
```

The alpha.3 preview uses tag `v2.14.0-alpha.3`, compatible with the existing `/v2` module path. This checkout prepares that release; the command is available after the tag is published. Use `go get github.com/AgoraIO/agora-agents-go/v2@COMMIT` with a commit SHA from `release/v3-platform`. Go resolves it to a pseudo-version.

## Explicit sessions and outbound calls

```go
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "support", AgentUID: "1002", RemoteUIDs: []string{"1001"},
})
_, err := session.Start(ctx)
if err != nil { return err }

call := saved.Call(agentkit.CallOptions{
    From: number.Body.NumberID, To: "+12025550123",
    CallPolicy: &agentkit.CallPolicy{
        EndCall: &agentkit.EndCallPolicy{OnUserRequest: true},
    },
})
_, err = call.Start(ctx)
if err != nil { return err }
```

`Agent.Call` also supports an unsaved configuration. Call returns a configured session; `Start`, `GetInfo`, and `Stop` share the existing lifecycle. `From` is a registered number ID, and `To` is an E.164 number. RTC options cannot be combined with telephone calls. `AssignNumberOptions.CallPolicy` accepts `InboundCallPolicy`, including the `InboundEndCallPolicy` conditions inbound numbers support: `OnUserRequest`, `OnAIAssistant`, and `OnVoicemail`. Only conditions set to `true` are sent. Existing duration shortcuts override the corresponding nested policy values when supplied.

For Platform RTC sessions, an explicit token is preserved. When a nonzero agent UID and App Certificate are available, AgentKit generates the RTC token using its existing token helpers. With an omitted or auto-assigned UID, it leaves token generation to the service. Generated tokens are retained for keyed retries so the request body stays stable; a new unkeyed session after a successful session refreshes the generated token, while failed start retries keep it.

`SecretSet.Keys` contains `SecretKey` values with optional `CreateTS`/`UpdateTS`; the client also accepts the rollout-era array of plain names and normalizes each name to `SecretKey{Key: name}`. `SecretKeyWrite`, `SecretKeyOptions`, `TurnInterruption`, VAD/semantic constants, and pointer helpers are available from `agentkit`.

Provider mapping uses explicit vendor defaults. OpenAI managed-model availability is validated by the service rather than a hardcoded SDK list. MiniMax exposes `Speed`, `Volume`, `Pitch`, `Emotion`, `SampleRate`, `Bitrate`, `Format`, and `Channel`, merging typed fields with `AdditionalParams`; the Platform adapter supplies a default speed of 1. Gemini credentials stay in `credential.fields.api_key` on Platform requests, and HeyGen maps to `liveavatar`. Bedrock accepts either `APIKey` or the existing access-key pair using vendor `amazon`; the two credential forms cannot be combined.
