package main

import (
	"context"
	"fmt"
	"os"
	"time"

	Agora "github.com/AgoraIO/agora-agents-go/v3"
	"github.com/AgoraIO/agora-agents-go/v3/agentkit"
	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/option"
)

const (
	agentPrompt = "You are a concise, technically credible voice assistant. Keep replies short unless the user asks for detail."
	greeting    = "Hi there! I am your Agora voice assistant. How can I help?"
)

func stringPtr(v string) *string    { return &v }
func intPtr(v int) *int             { return &v }
func float64Ptr(v float64) *float64 { return &v }
func boolPtr(v bool) *bool          { return &v }

func requireEnv(name string) (string, error) {
	value := os.Getenv(name)
	if value == "" {
		return "", fmt.Errorf("missing required environment variable: %s", name)
	}
	return value, nil
}

func startConversation(ctx context.Context) (string, error) {
	appID, err := requireEnv("AGORA_APP_ID")
	if err != nil {
		return "", err
	}
	appCertificate, err := requireEnv("AGORA_APP_CERTIFICATE")
	if err != nil {
		return "", err
	}
	// The UID your end user joins the channel with. The agent listens to this user only.
	userUID, err := requireEnv("AGORA_USER_UID")
	if err != nil {
		return "", err
	}

	client := agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
		Area:           option.AreaUS,
		AppID:          appID,
		AppCertificate: appCertificate,
	})

	agent := agentkit.NewAgent(client,
		agentkit.WithTurnDetectionConfig(&agentkit.TurnDetectionConfig{
			Language:        Agora.AsrLanguageEnUs.Ptr(),
			SpeechThreshold: float64Ptr(0.5),
			StartOfSpeech: &agentkit.StartOfSpeechConfig{
				Type:                agentkit.StartOfSpeechModeVad,
				InterruptDurationMs: intPtr(160),
				PrefixPaddingMs:     intPtr(300),
			},
			EndOfSpeech: &agentkit.EndOfSpeechConfig{
				Type:              agentkit.EndOfSpeechModeVad,
				SilenceDurationMs: intPtr(480),
			},
		}),
	).WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{
		Model:    "nova-3",
		Language: "en",
	})).WithInstructions(agentPrompt).WithGreeting(greeting).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
		Model:          "gpt-4o-mini",
		FailureMessage: "Please wait a moment.",
		MaxHistory:     intPtr(50),
		Params: map[string]interface{}{
			"max_tokens":  1024,
			"temperature": 0.7,
			"top_p":       0.95,
		},
	})).WithTts(vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{
		Model:   "speech_2_6_turbo",
		VoiceID: "English_captivating_female1",
	}))

	session := agent.CreateSession(agentkit.CreateSessionOptions{
		AudioScenario: agentkit.AudioScenarioChorus,
		Name:          fmt.Sprintf("conversation-%d", time.Now().UnixMilli()),
		Channel:       fmt.Sprintf("demo-channel-%d", time.Now().UnixMilli()),
		AgentUID:      "123456",
		RemoteUIDs:    []string{userUID},
		IdleTimeout:   intPtr(30),
		Debug:         true,
	})

	return session.Start(ctx)
}

func main() {
	agentID, err := startConversation(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println(agentID)
}
