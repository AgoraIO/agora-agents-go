package agentkit

import (
	"context"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOmitAudioScenarioWhenUnset(t *testing.T) {
	props, err := NewAgent(testAgoraClient()).
		WithLlm(stubLLM).
		WithTts(stubTTS).
		ToPropertiesMap(basePropertiesOpts())
	require.NoError(t, err)

	params, _ := props["parameters"].(map[string]interface{})
	assert.NotContains(t, params, "audio_scenario")
}

func TestAudioScenarioRejectedForCalls(t *testing.T) {
	agent := NewAgent(testAgoraClient())
	call := agent.Call(CallOptions{From: "number", To: "+12025550123", CreateSessionOptions: CreateSessionOptions{AudioScenario: AudioScenarioChorus}})
	_, err := call.Start(context.Background())
	require.ErrorContains(t, err, "RTC")
}

func TestOmitAudioScenarioForMLLM(t *testing.T) {
	props, err := NewAgent(testAgoraClient()).
		WithMllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{
			APIKey: "rt-key",
			Model:  "gpt-4o-realtime-preview",
		})).
		ToPropertiesMap(basePropertiesOpts())
	require.NoError(t, err)

	params, _ := props["parameters"].(map[string]interface{})
	assert.NotContains(t, params, "audio_scenario")
}
