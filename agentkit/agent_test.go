package agentkit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAgentDoesNotInjectLegacyParameters(t *testing.T) {
	agent := NewAgent(testAgoraClient()).WithStt(stubASR).WithLlm(stubLLM).WithTts(stubTTS)
	props, err := agent.ToPropertiesMap(basePropertiesOpts())
	require.NoError(t, err)
	require.NotContains(t, props, "parameters")
}

func TestNewAgentRequiresClient(t *testing.T) {
	require.PanicsWithValue(t, "NewAgent requires AgoraClient", func() {
		NewAgent(nil)
	})
}

func TestValidateAvatarConfigAllowsSensetimeWithoutSceneList(t *testing.T) {
	err := ValidateAvatarConfig("sensetime", map[string]interface{}{
		"agora_uid": "2001",
		"appId":     "sensetime-app",
		"app_key":   "sensetime-key",
	})
	require.NoError(t, err)
}
