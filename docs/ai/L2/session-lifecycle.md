# Session lifecycle

Read when changing start, stop or recovery.

| Operation | Identity and body |
| --- | --- |
| POST `/sessions/ephemeral` | Inline `agent` and `transport` (returns `201`) |
| POST `/sessions` | Saved `agent_id` and `transport` (returns `201`) |
| GET `/sessions/{agent_session_id}` | Read the individual run |
| POST `/sessions/{agent_session_id}:speak` | Speak literal text (`if_busy`, `interruption`), returns `SessionActionReceipt` |
| POST `/sessions/{agent_session_id}:inject` | Inject one user message (`if_busy`, `interruption`), returns `SessionActionReceipt` |
| POST `/sessions/{agent_session_id}:interrupt` | No body; interrupts current speech/generation, returns `SessionActionReceipt` |
| GET `/sessions/{agent_session_id}/history` | No query; returns `SessionHistory` (`Sessions.History`, `AgentSession.History`). 403 `HistoryDisabled` for retention `none`, 409 `TaskNotRunning` when not running. Status is not locked to `running` |
| POST `/sessions/{agent_session_id}:stop` | No body. The low-level result contains the session. |

Use `agentkit.GetAgentSession(ctx, client, sessionID)` to resume control after restart. If the ID is known, `client.Sessions.Stop(ctx, sessionID)` needs no preceding list or get. The API can report `idle` for a session that exists but isn't running yet. AgentKit maps it to `starting`. A local stop transition or a successful response can precede remote completion. The returned status may be `stopping`. Poll by ID if completion matters. Check status casing at the adapter boundary. Preserve 404 and 409 reasons. A timeout does not establish completion.

For an unknown ID, narrow the list by channel, status and start time and follow opaque cursors. Phone sessions have no RTC channel. Never stop the first result on a name match. Reconcile an ambiguous start before retrying and reuse its idempotency key.

Keep labels on the session or individual call. Set audio scenario, encryption and geofence only on RTC. Pass exactly one subscriber. AgentKit idle and maximum durations are seconds. The wire uses milliseconds. Graceful stop is off when omitted. Supplying options enables it by default. Preserve explicit false and zero milliseconds. Omit retention to keep 30 days. Explicit `none` disables extraction.

See the [stop request test](../../../platform/session_write_test.go), [history test](../../../platform/session_history_test.go) and [retrieval test](../../../agentkit/session_retrieval_test.go).
