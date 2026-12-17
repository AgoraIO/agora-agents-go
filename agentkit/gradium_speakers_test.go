package agentkit

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	agentcore "github.com/AgoraIO/agora-agents-go/v2/agentkit/core"
	"github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors"
	"github.com/stretchr/testify/require"
)

type rawTTS map[string]interface{}

func (r rawTTS) ToConfig() map[string]interface{}   { return r }
func (r rawTTS) GetSampleRate() *vendors.SampleRate { return nil }

var gradiumSpeakersTTS = map[string]interface{}{
	"vendor": "gradium",
	"params": map[string]interface{}{
		"api_key": "gradium-key",
		"speakers": []interface{}{
			map[string]interface{}{"name": "Harper", "voice_id": "voice-harper"},
			map[string]interface{}{"name": "Nolan", "voice_id": "voice-nolan"},
		},
	},
}

func TestGradiumSpeakersSessionUsesPreviewRoute(t *testing.T) {
	tests := []struct {
		name string
		tts  agentcore.TTSVendor
	}{
		{name: "GradiumTTS vendor", tts: vendors.NewGradiumTTS(vendors.GradiumTTSOptions{
			APIKey: "gradium-key",
			Speakers: []vendors.GradiumSpeaker{
				{Name: "Harper", VoiceID: "voice-harper"},
				{Name: "Nolan", VoiceID: "voice-nolan"},
			},
		})},
		{name: "hand-written config", tts: rawTTS(gradiumSpeakersTTS)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &recordingClient{}
			session := NewAgent(newTestPreviewClient(rec)).
				WithLlm(stubLLM).
				WithTts(tt.tts).
				CreateSession(CreateSessionOptions{Channel: "preview", AgentUID: "1", RemoteUIDs: []string{"100"}})
			ctx := context.Background()
			_, err := session.Start(ctx)
			require.NoError(t, err)
			require.NoError(t, session.Stop(ctx))

			require.Len(t, rec.requests, 2)
			for _, req := range rec.requests {
				require.True(t, strings.HasPrefix(req.URL.String(), PreviewAPIBaseURL+"/"), "URL: %s", req.URL)
				require.Equal(t, PreviewFeatureGradiumSpeakers, req.Header.Get(PreviewFeatureHeader))
			}
			var body startBody
			require.NoError(t, json.Unmarshal(rec.bodies[0], &body))
			require.Equal(t, gradiumSpeakersTTS, body.Properties["tts"])
		})
	}
}

func TestGradiumSpeakersPreviewDetection(t *testing.T) {
	require.Equal(t, "avatar-actions", PreviewFeatureGradiumSpeakers)
	speakerMaps := []map[string]interface{}{{"name": "Harper", "voice_id": "v"}}
	typedSpeakers := []vendors.GradiumSpeaker{{Name: "Harper", VoiceID: "v"}}
	preview := []map[string]interface{}{
		gradiumSpeakersTTS,
		{"vendor": "gradium", "params": map[string]interface{}{"speakers": speakerMaps}},
		{"vendor": "gradium", "params": map[string]interface{}{"speakers": typedSpeakers}},
	}
	for _, tts := range preview {
		require.Equal(t, []string{PreviewFeatureGradiumSpeakers}, RequiredPreviewFeatures(map[string]interface{}{"tts": tts}), "%v", tts)
	}
	production := []map[string]interface{}{
		{"vendor": "gradium"},
		{"vendor": "gradium", "params": map[string]interface{}{"api_key": "k"}},
		{"vendor": "gradium", "params": map[string]interface{}{"api_key": "k", "voice_id": "v"}},
		{"vendor": "gradium", "params": map[string]interface{}{"speakers": []interface{}{}}},
		{"vendor": "gradium", "params": map[string]interface{}{"speakers": "Harper"}},
		{"vendor": "gradium", "params": map[string]interface{}{"speakers": nil}},
		{"vendor": "rime", "params": map[string]interface{}{"speakers": speakerMaps}},
	}
	for _, tts := range production {
		require.Empty(t, RequiredPreviewFeatures(map[string]interface{}{"tts": tts}), "%v", tts)
	}
	// Gradium speakers and Rime Prism share one gate value; it is sent once.
	require.Equal(t, []string{"avatar-actions"}, RequiredPreviewFeatures(map[string]interface{}{
		"tts": gradiumSpeakersTTS, "mllm": map[string]interface{}{"vendor": "rime"},
	}))
}

func TestSingleVoiceGradiumSessionStaysOnProduction(t *testing.T) {
	rec := &recordingClient{}
	session := NewAgent(newTestPreviewClient(rec)).
		WithLlm(stubLLM).
		WithTts(vendors.NewGradiumTTS(vendors.GradiumTTSOptions{APIKey: "gradium-key", VoiceID: "voice"})).
		CreateSession(CreateSessionOptions{Channel: "production", AgentUID: "1", RemoteUIDs: []string{"100"}})
	_, _ = session.Start(context.Background())
	require.NotEmpty(t, rec.requests)
	require.Equal(t, "api-us-west-1.agora.io", rec.requests[0].URL.Host)
	require.Empty(t, rec.requests[0].Header.Get(PreviewFeatureHeader))
}
