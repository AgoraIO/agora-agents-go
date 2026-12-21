# Provider integration

Read before adding a model, vendor option or early access route.

1. Check the [vendor adapters](../../../agentkit/vendors/) and existing model builders. Compare v2.21 additions against the actual v3 schema. Provider support and gateway entitlement are separate questions.
2. Put cascaded options under ASR, LLM or TTS. Realtime uses `pipeline.mode = realtime` and `pipeline.mllm`. Keep cascaded speech controls out of realtime. `mllm.vendor` accepts any provider name.
3. Map secrets through `agentkit.SecretRef` for saved agents. Keep non-secret vendor options in provider parameters. Test managed, saved BYOK and inline credentials as applicable. Check both requests and redacted responses.
4. Early access providers are rows in `internal/preview/preview.go`. That table drives the `agora-feature` header on ephemeral starts and the error when someone saves one. Never infer a region or switch hosts. See [Early Access Providers](../../guides/preview-endpoint.md).

See [BYOK](../../guides/byok.md) and [realtime models](../../guides/mllm-flow.md).
