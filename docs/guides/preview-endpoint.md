---
sidebar_position: 10
title: Early Access Providers
description: Use early access providers in ephemeral sessions. The SDK detects them and adds the routing header.
---

# Early Access Providers

Some providers are available before their general release. Use them like any other vendor: the SDK detects them when you start the session, and there's nothing to configure. Your project needs access to the provider.

Early access providers work in ephemeral RTC sessions only. You can't save them in an agent.

## Providers

| Provider | AgentKit | Detected when | Feature |
| --- | --- | --- | --- |
| Rime Prism | `vendors.NewRimePrism` | `mllm.vendor` is `rime` | `avatar-actions` |
| Soniox Omnio | `vendors.NewSonioxOmnio` | `mllm.vendor` is `soniox` | `avatar-actions` |
| Gemini Live Duplex | `vendors.NewGeminiLiveDuplex` | `mllm.vendor` is `gemini_duplex` | `gemini` |
| Gemini Live | `vendors.NewGeminiLive` | `mllm.vendor` is `gemini` and the model is `gemini-4-live`, `gemini-4-live-translate` or `models/gemini-live-1` | `gemini` |
| Gemini speech recognition | `vendors.NewGeminiSTT` | `asr.vendor` is `gemini` and the model is `gemini-transcribe-live-1` or `gemini-transcribe-1` | `gemini` |
| Fish Audio Realtime-1 Mini | `vendors.NewFishAudioRealtime` | `mllm.vendor` is `openai`, the model is `realtime-1-mini` and the URL is `wss://api.fish.audio/v1/realtime` | `fish-audio` |
| Gradium Full-Duplex TTS (multi-speaker) | `vendors.NewGradiumTTS` with `Speakers` | `tts.vendor` is `gradium` and `params.speakers` isn't empty | `avatar-actions` |

Matching is exact. Other models from the same vendors, Rime TTS and single-voice Gradium are generally available and start without a feature.

## Start a session

```go
agent := agentkit.NewAgent(client).
    WithInstructions("You are Emma, a friendly assistant.").
    WithGreeting("Hi, I'm Emma. How can I help?").
    WithMllm(vendors.NewRimePrism(vendors.RimePrismOptions{
        APIKey: os.Getenv("RIME_API_KEY"),
    }))
session := agent.CreateSession(agentkit.CreateSessionOptions{
    Channel: "demo", AgentUID: "1", RemoteUIDs: []string{"100"},
})
sessionID, err := session.Start(ctx)
```

Set instructions, messages and the greeting on the agent. Each Rime API key supports one Prism session at a time.

Two Gradium voices can share one reply. Set `Speakers`, and tell the LLM to write the speaker's name in braces before each part: `{Harper} Hi! {Nolan} Hello.`

After the session starts, stop it, read it and send it messages like any other session.

## Saving an agent

`Save` and `SavedAgent.Update` return a validation error for these providers, before sending a request:

```text
Rime Prism is currently available for ephemeral sessions only. Use agent.CreateSession(...).Start(ctx) to start a session without saving the agent.
```

## The routing header

The SDK sends the features a session needs in the `agora-feature` header of `POST /sessions/ephemeral`. If there are several, they're separated by commas, such as `gemini,avatar-actions`. The host, path, authentication and body don't change, and no other request carries the header.

The low-level client does the same, so `client.Sessions.StartEphemeral` works with a hand-written pipeline. If you set `agora-feature` yourself with `option.WithHTTPHeader`, your values are added to the detected ones. You need this only for a feature the SDK doesn't know yet.

`agora-feature` tells the Agora API how to route the session. It's unrelated to a vendor's `Headers` option, which Agora sends to the provider. Don't put `agora-feature` there.

`agentkit.RequiredPreviewFeatures(pipeline)` returns the features a pipeline needs.

## Moving from v2.21

- Move `Instructions`, `Messages` and `GreetingMessage` from the vendor to the agent. Realtime vendors have no failure message in v3.
- `WithMllmDirectAudio` has no v3 equivalent yet.
- `PreviewRequestOptions` is gone. Use `client.Sessions.Stop(ctx, sessionID)` or `client.StopAgent(ctx, sessionID)` to stop a session by ID.

## Maintaining the list

Every rule is one row of the `rules` table in `internal/preview/preview.go`. The request header, the save check and the `Is...PreviewModel` helpers all read it.

- **Add a provider:** add a row. Add a builder in `agentkit/vendors` if there isn't one, and a case in `agentkit/preview_providers_test.go`.
- **Release a provider:** delete its row. The header is no longer sent, and agents that use the provider can be saved. Update its tests and the table above.
