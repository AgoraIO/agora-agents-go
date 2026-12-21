# Architecture

A [configuration](../../../agentkit/agent.go) holds instructions, greeting, initial messages and model builders. [Mapping](../../../agentkit/deploy.go) produces the provider and credential fields. Saving creates a server resource and returns a snapshot. A session can be started directly from either handle.

The [project client](../../../agentkit/agora_client.go) binds credentials. [Session state](../../../agentkit/agent_session.go) tracks one execution. The [HTTP layer](../../../platform/client.go) owns transport concerns. Keep provider serialization out of the HTTP layer. Trace an invitation from `CreateSession` to the final HTTP request in [these tests](../../../agentkit/deploy_http_test.go).

See [why these boundaries exist](../L2/agentkit-design-decisions.md).
