package agentkit

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/option"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func startPresetValidationSession(t *testing.T, agent *Agent, opts CreateSessionOptions) (map[string]interface{}, error) {
	t.Helper()

	httpClient := &captureStartHTTPClient{}
	rawClient := platform.NewClient("app",
		option.WithBaseURL("https://api.example.test"),
		option.WithHTTPClient(httpClient),
	)
	agoraClient := &AgoraClient{
		Sessions: rawClient.Sessions,
		appID:    "appid",
	}

	agent.base.Client = agoraClient
	session := agent.CreateSession(opts)
	_, err := session.Start(context.Background())
	if err != nil {
		return nil, err
	}

	var payload map[string]interface{}
	require.NoError(t, json.Unmarshal(httpClient.lastBody, &payload))
	return payload, nil
}

func TestV3RejectsExplicitASRPreset(t *testing.T) {
	opts := basePipelineSessionOptions()
	opts.Preset = []string{AgentPresets.Asr.DeepgramNova3}

	_, err := startPresetValidationSession(t, NewAgent(testAgoraClient()), opts)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "do not support presets")
}

func TestV3RejectsExplicitLLMPreset(t *testing.T) {
	opts := basePipelineSessionOptions()
	opts.Preset = []string{AgentPresets.Llm.OpenAIGpt4oMini}

	_, err := startPresetValidationSession(t, NewAgent(testAgoraClient()), opts)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "do not support presets")
}

func TestV3RejectsExplicitTTSPreset(t *testing.T) {
	opts := basePipelineSessionOptions()
	opts.Preset = []string{AgentPresets.Tts.OpenAITts1}

	_, err := startPresetValidationSession(t, NewAgent(testAgoraClient()), opts)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "do not support presets")
}

func TestSessionStartUsesManagedStages(t *testing.T) {
	agent := NewAgent(testAgoraClient()).
		WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{Model: "nova-3", Language: "en-US"})).
		WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-4o-mini"})).
		WithTts(vendors.NewOpenAITTS(vendors.OpenAITTSOptions{Voice: "alloy"}))

	payload, err := startPresetValidationSession(t, agent, basePipelineSessionOptions())
	require.NoError(t, err)

	assert.NotContains(t, payload, "preset")
	properties := payload["agent"].(map[string]any)["pipeline"].(map[string]interface{})
	assert.Equal(t, "en-US", properties["asr"].(map[string]interface{})["language"])
	assert.Equal(t, map[string]interface{}{"voice": "alloy"}, properties["tts"].(map[string]interface{})["params"])
}

func TestSessionStartPreservesMiniMaxModel(t *testing.T) {
	agent := NewAgent(testAgoraClient()).
		WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-4o-mini"})).
		WithTts(vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{
			Model:   "speech-2.6-turbo",
			VoiceID: "English_captivating_female1",
		}))

	payload, err := startPresetValidationSession(t, agent, basePipelineSessionOptions())
	require.NoError(t, err)

	assert.NotContains(t, payload, "preset")
	properties := payload["agent"].(map[string]any)["pipeline"].(map[string]interface{})
	ttsParams := properties["tts"].(map[string]interface{})["params"].(map[string]interface{})
	// voice_setting.voice_id must be present for both preset and BYOK paths
	assert.Equal(t, map[string]interface{}{"voice_id": "English_captivating_female1", "speed": float64(1)}, ttsParams["voice_setting"])
	// Keep the model and omit BYOK credentials.
	assert.Equal(t, "speech-2.6-turbo", ttsParams["model"])
	assert.NotContains(t, ttsParams, "key")
	assert.NotContains(t, ttsParams, "group_id")
	assert.NotContains(t, ttsParams, "url")
	// _minimax_preset_model hint must be stripped before wire
	assert.NotContains(t, properties["tts"].(map[string]interface{}), "_minimax_preset_model")
}

func TestMiniMaxSpeech02TurboRequiresBYOK(t *testing.T) {
	assert.PanicsWithValue(t, "MiniMaxTTS requires Key unless using a supported Agora-managed model", func() {
		vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{
			Model:   "speech-02-turbo",
			VoiceID: "English_captivating_female1",
		})
	})
}
