package agentkit

import (
	"github.com/AgoraIO/agora-agents-go/v3/internal/preview"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

// PreviewFeatureHeader names the request header that turns on early access
// providers. The SDK sets it when it starts an ephemeral session that needs it.
const PreviewFeatureHeader = preview.Header

// Values of PreviewFeatureHeader. The SDK selects them automatically.
const (
	// PreviewFeatureGemini covers Gemini speech recognition and Live preview
	// models, and Gemini Live Duplex.
	PreviewFeatureGemini = preview.FeatureGemini
	// PreviewFeatureFishAudio covers Fish Audio Realtime-1 Mini.
	PreviewFeatureFishAudio = preview.FeatureFishAudio
	// PreviewFeatureSonioxOmnio covers Soniox Omnio.
	PreviewFeatureSonioxOmnio = preview.FeatureAvatarActions
	// PreviewFeatureRimePrism covers Rime Prism, not Rime TTS.
	PreviewFeatureRimePrism = preview.FeatureAvatarActions
	// PreviewFeatureGradiumSpeakers covers Gradium TTS with a speaker list.
	PreviewFeatureGradiumSpeakers = preview.FeatureAvatarActions
)

// RequiredPreviewFeatures returns the early access features a pipeline needs.
// Its asr, mllm and tts stages are read as they appear in a request body.
func RequiredPreviewFeatures(pipeline map[string]interface{}) []string {
	return preview.Features(pipeline)
}

// rejectPreviewProviders keeps early access providers out of saved agents.
func rejectPreviewProviders(pipeline *platform.Pipeline) error {
	if required := preview.Requirements(pipeline); len(required) > 0 {
		return invalidV3f("agentkit: %s is currently available for ephemeral sessions only. Use agent.CreateSession(...).Start(ctx) to start a session without saving the agent.", required[0].Name)
	}
	return nil
}
