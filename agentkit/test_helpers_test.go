package agentkit

import (
	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/option"
)

func testAgoraClient() *AgoraClient {
	return NewAgoraClient(AgoraClientOptions{
		Area:           option.AreaUS,
		AppID:          "test-app-id",
		AppCertificate: "test-app-certificate",
	})
}

// managedLLM and managedTTS complete a cascaded pipeline, which needs both.
func managedLLM() *vendors.OpenAI {
	return vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-5.6-luna"})
}

func managedTTS() *vendors.MiniMaxTTS {
	return vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{Model: "speech-2.6-turbo", VoiceID: "English_captivating_female1"})
}
