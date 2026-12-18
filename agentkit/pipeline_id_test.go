package agentkit

import (
	"testing"

	"github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors"

	"github.com/stretchr/testify/require"
)

func basePipelineSessionOptions() CreateSessionOptions {
	return CreateSessionOptions{
		Name:       "support",
		Channel:    "channel",
		Token:      "token",
		AgentUID:   "1",
		RemoteUIDs: []string{"100"},
	}
}

func TestRejectSessionPipelineIDOverride(t *testing.T) {
	opts := basePipelineSessionOptions()
	opts.PipelineID = "session-pipeline"

	_, err := startPresetValidationSession(t, NewAgent(testAgoraClient(), WithPipelineID("agent-pipeline")), opts)
	require.ErrorContains(t, err, "PipelineID")
}

func TestRejectPipelineIDWithoutStages(t *testing.T) {
	_, err := startPresetValidationSession(t, NewAgent(testAgoraClient(), WithPipelineID("studio-pipeline-id")), basePipelineSessionOptions())
	require.ErrorContains(t, err, "pipelineId")
}

func TestRejectPipelineIDWithLLM(t *testing.T) {
	agent := NewAgent(testAgoraClient(), WithPipelineID("studio-pipeline-id")).WithLlm(
		vendors.NewOpenAI(vendors.OpenAIOptions{
			APIKey:  "openai-key",
			BaseURL: "https://api.openai.com/v1/chat/completions",
			Model:   "gpt-4o",
		}),
	)

	_, err := startPresetValidationSession(t, agent, basePipelineSessionOptions())
	require.ErrorContains(t, err, "pipelineId")
}

func TestRejectPipelineIDWithMultipleStages(t *testing.T) {
	agent := NewAgent(testAgoraClient(), WithPipelineID("studio-pipeline-id")).
		WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
			APIKey:  "openai-key",
			BaseURL: "https://api.openai.com/v1/chat/completions",
			Model:   "gpt-4o",
		})).
		WithTts(vendors.NewOpenAITTS(vendors.OpenAITTSOptions{
			APIKey:  "tts-key",
			BaseURL: "https://api.openai.com/v1/audio/speech",
			Model:   "tts-1-hd",
			Voice:   "alloy",
		}))

	_, err := startPresetValidationSession(t, agent, basePipelineSessionOptions())
	require.ErrorContains(t, err, "pipelineId")
}

func TestAgentPipelineIDSurvivesBuilderClone(t *testing.T) {
	agent := NewAgent(testAgoraClient(), WithPipelineID("studio-pipeline-id")).WithInstructions("Hello")

	require.Equal(t, "studio-pipeline-id", agent.PipelineID())
	_, err := startPresetValidationSession(t, agent, basePipelineSessionOptions())
	require.ErrorContains(t, err, "pipelineId")
}
