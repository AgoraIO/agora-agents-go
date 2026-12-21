package agentkit

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/option"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type captureStartHTTPClient struct {
	lastRequest *http.Request
	lastBody    []byte
}

func (c *captureStartHTTPClient) Do(req *http.Request) (*http.Response, error) {
	body, _ := io.ReadAll(req.Body)
	c.lastRequest = req.Clone(req.Context())
	c.lastBody = body

	return &http.Response{
		StatusCode: http.StatusCreated,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"create_ts":1,"agent_session_id":"agent_123","status":"running"}`)),
	}, nil
}

func TestRTCStartUsesPlatformPathAndAppCredentialsAuth(t *testing.T) {
	httpClient := &captureStartHTTPClient{}
	agoraClient := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "0123456789abcdef0123456789abcdef", AppCertificate: "fedcba9876543210fedcba9876543210", HTTPClient: httpClient, V3: &V3Options{BaseURL: "https://agents.api.agora.io"}})
	agent := NewAgent(agoraClient)
	session := agent.CreateSession(CreateSessionOptions{
		Channel:    "room-1",
		Token:      "rtc-token",
		AgentUID:   "1",
		RemoteUIDs: []string{"100"},
	})

	_, err := session.Start(context.Background())
	require.NoError(t, err)
	require.NotNil(t, httpClient.lastRequest)

	assert.Equal(t, "/v1/projects/0123456789abcdef0123456789abcdef/sessions/ephemeral", httpClient.lastRequest.URL.Path)
	assert.Contains(t, httpClient.lastRequest.Header.Get("Authorization"), "agora token=")
	assert.NotEqual(t, "agora token=rtc-token", httpClient.lastRequest.Header.Get("Authorization"))

	var payload map[string]interface{}
	require.NoError(t, json.Unmarshal(httpClient.lastBody, &payload))
	properties, ok := payload["transport"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "rtc-token", properties["token"])
	remoteUIDs, ok := properties["subscribe_uids"].([]interface{})
	require.True(t, ok)
	require.Len(t, remoteUIDs, 1)
	assert.Equal(t, "100", remoteUIDs[0])

}

func TestSessionStartAutoGeneratesRESTAuthTokenWhenSessionTokenMissing(t *testing.T) {
	httpClient := &captureStartHTTPClient{}
	agoraClient := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "0123456789abcdef0123456789abcdef", AppCertificate: "fedcba9876543210fedcba9876543210", HTTPClient: httpClient, V3: &V3Options{BaseURL: "https://agents.api.agora.io"}})
	agent := NewAgent(agoraClient)
	session := agent.CreateSession(CreateSessionOptions{
		Channel:    "room-1",
		AgentUID:   "1",
		RemoteUIDs: []string{"100"},
	})

	_, err := session.Start(context.Background())
	require.NoError(t, err)
	require.NotNil(t, httpClient.lastRequest)

	assert.Equal(t, "/v1/projects/0123456789abcdef0123456789abcdef/sessions/ephemeral", httpClient.lastRequest.URL.Path)
	assert.Contains(t, httpClient.lastRequest.Header.Get("Authorization"), "agora token=")
	assert.NotEqual(t, "agora token=", httpClient.lastRequest.Header.Get("Authorization"))
}

func TestGeminiASRUsesProductionRouting(t *testing.T) {
	httpClient := &captureStartHTTPClient{}
	agoraClient := NewAgoraClient(AgoraClientOptions{
		Area:           option.AreaUS,
		AppID:          "81190c52971d4004b7244bdcd93e2f34",
		AppCertificate: "0123456789abcdef0123456789abcdef",
		HTTPClient:     httpClient,
	})
	agent := NewAgent(agoraClient).
		WithStt(vendors.NewGeminiSTT(vendors.GeminiSTTOptions{APIKey: "google-key"})).
		WithLlm(vendors.NewGemini(vendors.GeminiOptions{
			APIKey: "google-key",
			Model:  "gemini-2.0-flash",
		})).
		WithTts(vendors.NewGoogleTTS(vendors.GoogleTTSOptions{
			Key:          "google-key",
			VoiceName:    "en-US-Chirp3-HD-Charon",
			LanguageCode: "en-US",
		}))
	session := agent.CreateSession(CreateSessionOptions{
		Channel:    "routing-test",
		AgentUID:   "1",
		RemoteUIDs: []string{"100"},
	})

	_, err := session.Start(context.Background())

	require.NoError(t, err)
	require.NotNil(t, httpClient.lastRequest)
	assert.True(t, strings.HasPrefix(httpClient.lastRequest.URL.String(), "https://agents.api.agora.io/v1/projects/"))
	assert.Empty(t, httpClient.lastRequest.Header.Get(PreviewFeatureHeader))
}
