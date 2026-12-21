# GPT Live v3

GPT Live targets `gpt-live-1` on `/v1/live/sessions` and runs through the production Conversational AI gateway.

<!-- snippet: fragment -->
```go
toolsEnabled := true
live := vendors.NewOpenAIGPTLive(vendors.OpenAIGPTLiveOptions{
    APIKey: openaiKey,
    Voice: "cedar",
    ToolEnabled: &toolsEnabled,
    McpServerConfigs: []*Agora.McpServer{{
        Name: "lookup",
        Endpoint: "https://tools.example/mcp",
    }},
})
agent := agentkit.NewAgent(client).WithInstructions("You are a helpful assistant. Keep responses concise.").WithMllm(live)
```

## Request placement

The following fragment shows a saved agent using an MCP server. Supply the key through a secret reference. An ephemeral session can also use the key directly.

```json
{
  "pipeline": {
    "mode": "realtime",
    "mllm": {
      "vendor": "openai_gpt_live",
      "model": "gpt-live-1",
      "credential": {"mode": "byok", "fields": {"api_key": "$secrets.prod.openai"}},
      "params": {"voice": "cedar", "tool_enabled": true},
      "mcp_servers": [{
        "name": "lookup",
        "endpoint": "https://tools.example/mcp",
        "transport": "streamable_http"
      }]
    }
  }
}
```

## Silence

Use `WithSilence` for cascaded agents. GPT Live handles endpointing internally.

## Advanced options

Custom voice objects, `responses_params` and context management have no typed options. Set context management through `session_params.context_management`.

`session_params` cannot override `model`, `delegation`, `audio`, `instructions`, `prompt`, or `input`; put modelled values in their dedicated options instead. Unknown session fields may still be rejected by the provider API. Delegation and voice are fixed for a session: apply changes when creating a new session. See the [vendor reference](../reference/vendors.md) for every option and provider default.
