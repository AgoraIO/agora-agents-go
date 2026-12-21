---
sidebar_position: 9
title: Configure, run, and save agents
description: Run one immutable Agent config directly, or save it for later updates and number assignment.
---

# Configure, run, and save agents

Build an `Agent` configuration once, then run it directly or save it for reuse. Sessions from an inline configuration are ephemeral. `Agent.Save` stores the configuration, and `SavedAgent.CreateSession` starts a session from its saved ID.

## Run a session with inline credentials

Configure the provider with its credential and start a session. The snippets assume `ctx context.Context` and imports for `agentkit`, `agentkit/vendors`, and `option`.

```go
client := agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
    Area: option.AreaUS,
    AppID: "your-app-id",
    AppCertificate: "your-app-certificate",
})
config := agentkit.NewAgent(client).WithInstructions("You are a helpful voice assistant.").WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
    APIKey: "your-openai-key",
    BaseURL: "https://api.openai.com/v1/chat/completions",
    Model: "gpt-4o-mini",
})).WithTts(vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{
    Model: "speech-2.6-turbo", VoiceID: "English_captivating_female1",
}))
session := config.CreateSession(agentkit.CreateSessionOptions{
    Name: "support-call",
    Channel: "support-call-room",
    AgentUID: "1",
    RemoteUIDs: []string{"1002"}, // your user's UID
})
agentSessionID, err := session.Start(ctx)
if err != nil { return err }
```

The agent remains an immutable builder: chaining `With*` methods returns a new configuration. The original `config` is unchanged if you derive a variant for another session or for saving.

## Save and update a configuration

Use `Save` when you need a stored configuration and a stable `agent_id`. Keep the returned `SavedAgent` handle: its `Update` method reuses the saved ID and name and returns a handle with the latest ETag.

```go
saved, err := config.Save(ctx, agentkit.SaveOptions{Name: "Support"})
if err != nil { return err }

updatedConfig := config.WithVariable("priority", agentkit.VariableDefinition{
    Type: "str", Description: "What should the agent prioritize?",
})
saved, err = saved.Update(ctx, updatedConfig)
if err != nil { return err }
```

`Save` without `AgentID` creates a stored agent. `saved.Update(ctx, config)` updates it conditionally using the current ETag; a stale ETag returns `agentkit.ErrPreconditionFailed`. `agentkit.GetSavedAgent(ctx, client, agentID)` reloads a handle. Start a session from the saved handle with `saved.CreateSession(opts)`, then use the same `Start`, `GetInfo`, and `Stop` methods as an inline session. An update that leaves out the LLM, TTS or realtime vendor keeps the saved one.

`AgoraClientOptions.V3.BaseURL` optionally overrides the default `https://agents.api.agora.io` origin. Token007 and Basic authentication are supported; internal Studio headers are rejected. See the [v3 guide](./v3-preview.md) for transport, pagination, response headers, and API limits.

## Store credentials as secret references

These examples also assume `client *agentkit.AgoraClient`, `openAIKey string`, and the `agentkit/vendors` import. Create a project secret set with the `client.Secrets` accessor, then use `SecretRef` in the provider config. Secret values are write-only: keep them in your secret manager and supply them on create or update.

```go
_, err := client.Secrets.Create(ctx, agentkit.SecretCreate{
    Name: "production",
    Secrets: map[string]string{"openai": openAIKey},
}, "")
if err != nil { return err }

storedConfig := agentkit.NewAgent(client).WithInstructions("Help the caller politely.").WithMllm(vendors.NewOpenAIRealtime(
    vendors.OpenAIRealtimeOptions{
        APIKey: agentkit.SecretRef("production", "openai"),
    },
))
saved, err := storedConfig.Save(ctx, agentkit.SaveOptions{Name: "Realtime support"})
if err != nil { return err }
```

Create the secret set before saving the agent that references it. `SecretRef("production", "openai")` produces `$secrets.production.openai`. Ephemeral sessions accept secret references too.

## Create and assign a number

Project numbers use the `client.Numbers` accessor. After creating a number, assign it through the saved-agent handle:

```go
number, err := client.Numbers.Create(ctx, agentkit.NumberCreate{
    Number: "+12025550123",
    SipTrunk: agentkit.SipTrunk{Hostname: "sip.example.com", Transport: "tls"},
}, "")
if err != nil { return err }

maxCallMS := 900000
_, err = saved.AssignNumber(ctx, number.Body, agentkit.AssignNumberOptions{
    MaxCallDurationMS: &maxCallMS,
})
if err != nil { return err }
```

`AssignNumber` also accepts a number ID or E.164 value. E.164 lookup scans the project's number pages because the API has no number filter, so it becomes more expensive as the project grows. `saved.ListNumbers(ctx)` has the same project-wide scan cost. See the [v3 guide](./v3-preview.md#secrets-and-numbers) for conditional updates, retries, and pagination limits.
