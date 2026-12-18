# Interfaces

| Intent | Go expression |
| --- | --- |
| Save once | `agent.Save(ctx, agentkit.SaveOptions{Name: "Ada"})` |
| Refresh by saved agent ID | `agentkit.GetSavedAgent(ctx, client, id)` |
| Read the current snapshot locally | `saved.Data()` |
| Retrieve a session handle | `agentkit.GetAgentSession(ctx, client, sessionID)` |
| Read status directly | `client.Sessions.Get(ctx, sessionID)` |
| Request a stop | `client.Sessions.Stop(ctx, sessionID)` |

Expressions assume an authenticated project client. Handle errors and persist the two IDs separately. See the [resource reference](../../reference/v3.md) and [session notes](../L2/session-lifecycle.md).
