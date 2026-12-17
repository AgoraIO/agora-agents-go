package agentkit

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
	agentcore "github.com/AgoraIO/agora-agents-go/v2/agentkit/core"
	"github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors"
	"github.com/stretchr/testify/require"
)

type startBody struct {
	Properties map[string]interface{} `json:"properties"`
}

func TestRimePrismSessionLifecycleUsesPreviewRoute(t *testing.T) {
	tests := []struct {
		name string
		mllm agentcore.MLLMVendor
	}{
		{name: "RimePrism vendor", mllm: vendors.NewRimePrism(vendors.RimePrismOptions{APIKey: "rime-key", Instructions: "system prompt"})},
		{name: "hand-written config", mllm: rawMLLM{
			"vendor": "rime", "api_key": "rime-key", "url": vendors.RimePrismURL,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &recordingClient{}
			client := newTestPreviewClient(rec)
			enableRTM := true
			session := NewAgent(client).
				WithMllm(tt.mllm).
				WithAdvancedFeatures(&AdvancedFeatures{EnableRtm: &enableRTM}).
				CreateSession(CreateSessionOptions{Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}})
			ctx := context.Background()
			_, err := session.Start(ctx)
			require.NoError(t, err)
			require.NoError(t, session.Say(ctx, "hello", nil, nil))
			require.NoError(t, session.Interrupt(ctx))
			require.NoError(t, session.Update(ctx, &Agora.UpdateAgentsRequestProperties{}))
			_, err = session.GetHistory(ctx)
			require.NoError(t, err)
			_, err = session.GetInfo(ctx)
			require.NoError(t, err)
			require.NoError(t, session.Stop(ctx))

			require.Len(t, rec.requests, 7)
			for _, req := range rec.requests {
				require.True(t, strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/"), "URL: %s", req.URL)
				require.Equal(t, "avatar-actions", req.Header.Get(PreviewFeatureHeader))
			}
			var body startBody
			require.NoError(t, json.Unmarshal(rec.bodies[0], &body))
			assertMLLMEnabledViaAdvancedFeatures(t, body.Properties, map[string]interface{}{"enable_rtm": true, "enable_mllm": true})
			require.Equal(t, "rime", body.Properties["mllm"].(map[string]interface{})["vendor"])
		})
	}
}

func TestRimePrismPreviewMatchesMllmVendorOnly(t *testing.T) {
	require.Equal(t, []string{PreviewFeatureRimePrism},
		RequiredPreviewFeatures(map[string]interface{}{"mllm": map[string]interface{}{"vendor": "rime"}}))
	require.Empty(t, RequiredPreviewFeatures(map[string]interface{}{"tts": map[string]interface{}{"vendor": "rime"}}))
	require.Equal(t, "avatar-actions", PreviewFeatureRimePrism)
}

func TestRimeTTSSessionStaysOnProduction(t *testing.T) {
	rec := &recordingClient{}
	session := NewAgent(newTestPreviewClient(rec)).
		WithLlm(stubLLM).
		WithTts(vendors.NewRimeTTS(vendors.RimeTTSOptions{
			CredentialMode: CredentialModeBYOK, Key: "rime-key", Speaker: "eva", ModelID: "mist",
		})).
		CreateSession(CreateSessionOptions{Channel: "production", AgentUID: "1", RemoteUIDs: []string{"100"}})
	_, _ = session.Start(context.Background())
	require.NotEmpty(t, rec.requests)
	require.Equal(t, "api-us-west-1.agora.io", rec.requests[0].URL.Host)
	require.Empty(t, rec.requests[0].Header.Get(PreviewFeatureHeader))
}

func TestRimePrismBodyOnTheWire(t *testing.T) {
	rec := &recordingClient{}
	_, err := NewAgent(newTestPreviewClient(rec)).
		WithMllm(vendors.NewRimePrism(vendors.RimePrismOptions{
			APIKey: "rime-key", Instructions: "system prompt", GreetingMessage: "Hi, I'm Emma. How can I help?",
		})).
		WithMllmDirectAudio(true).
		CreateSession(CreateSessionOptions{Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}}).
		Start(context.Background())
	require.NoError(t, err)
	var body startBody
	require.NoError(t, json.Unmarshal(rec.bodies[0], &body))
	require.Equal(t, map[string]interface{}{
		"vendor": "rime", "api_key": "rime-key", "url": "wss://prism.api.rime.ai/v1/realtime",
		"greeting_message": "Hi, I'm Emma. How can I help?",
		"messages":         []interface{}{map[string]interface{}{"role": "system", "content": "system prompt"}},
		"params":           map[string]interface{}{"voice": "aurora"},
		"turn_detection":   map[string]interface{}{"mode": "server_vad"},
	}, body.Properties["mllm"])
	require.Equal(t, true, body.Properties["parameters"].(map[string]interface{})["mllm_direct_audio"])
	require.Equal(t, true, body.Properties["advanced_features"].(map[string]interface{})["enable_mllm"])
}

func TestMllmDirectAudioNotSetByDefault(t *testing.T) {
	rec := &recordingClient{}
	_, err := NewAgent(newTestPreviewClient(rec)).
		WithMllm(vendors.NewRimePrism(vendors.RimePrismOptions{APIKey: "rime-key"})).
		CreateSession(CreateSessionOptions{Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}}).
		Start(context.Background())
	require.NoError(t, err)
	var body startBody
	require.NoError(t, json.Unmarshal(rec.bodies[0], &body))
	require.NotContains(t, body.Properties["parameters"], "mllm_direct_audio")
}
