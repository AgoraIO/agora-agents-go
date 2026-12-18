# Conventions

The Go module suffix `/v2` is independent of the REST contract. Preserve context propagation and explicit error returns. Use pointers when omission differs from zero or false.

Keep public names idiomatic and preserve wire field names. Separate session options from the agent builder. Avoid secondary aliases for the same operation. When updating a default, test absence, explicit disablement and the configured value. The [decision record](../L2/agentkit-design-decisions.md) explains why these cases differ.
