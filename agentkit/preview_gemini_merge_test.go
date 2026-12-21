package agentkit_test

import (
	"testing"

	"github.com/AgoraIO/agora-agents-go/v3/agentkit"
	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
)

func TestGeminiAndGPTLiveStayOnProduction(t *testing.T) {
	for name, config := range map[string]map[string]interface{}{
		"gemini 3.8":     vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "test-key"}).ToConfig(),
		"unknown gemini": vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "test-key", Model: "future-live-model"}).ToConfig(),
		"gpt live":       vendors.NewOpenAIGPTLive(vendors.OpenAIGPTLiveOptions{APIKey: "test-key"}).ToConfig(),
	} {
		if got := agentkit.RequiredPreviewFeatures(map[string]interface{}{"mllm": config}); len(got) != 0 {
			t.Errorf("%s features = %v", name, got)
		}
	}
}
