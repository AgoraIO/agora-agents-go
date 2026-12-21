package agentkit

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/option"
)

func TestSessionDebugPrintsRedactedRequests(t *testing.T) {
	for _, debug := range []bool{true, false} {
		var output bytes.Buffer
		previous := log.Writer()
		log.SetOutput(&output)
		t.Cleanup(func() { log.SetOutput(previous) })

		var sent []string
		client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "abcdef0123456789abcdef0123456789", AppCertificate: strings.Repeat("1", 32), HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
			if r.Body != nil {
				body, _ := io.ReadAll(r.Body)
				sent = append(sent, string(body))
			}
			return v3Reply(200, `{"agent_session_id":"run","status":"RUNNING","create_ts":1}`, ""), nil
		})})
		session := NewAgent(client).
			WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{Model: "nova-3", Language: "en"})).
			WithLlm(vendors.NewAmazonBedrock(vendors.AmazonBedrockOptions{
				AccessKey: "secret-llm-access", SecretKey: "secret-llm-key", Region: "us-east-1", Model: "m",
				Headers: map[string]string{"X-Custom": "secret-header"},
			})).
			WithTts(vendors.NewAmazonTTS(vendors.AmazonTTSOptions{AccessKey: "secret-tts-access", SecretKey: "secret-tts-key", Region: "us-east-1", VoiceID: "Joanna", Engine: "neural"})).
			CreateSession(CreateSessionOptions{Channel: "demo", AgentUID: "1", RemoteUIDs: []string{"100"}, Debug: debug})
		if _, err := session.Start(context.Background()); err != nil {
			t.Fatal(err)
		}
		if err := session.Stop(context.Background()); err != nil {
			t.Fatal(err)
		}

		got := output.String()
		if !debug {
			if got != "" {
				t.Fatalf("Debug: false printed %s", got)
			}
			continue
		}
		for _, want := range []string{"/sessions/ephemeral", "/sessions/run", `"channel":"demo"`, `"voice":"Joanna"`, `"authorization":["[REDACTED]"]`} {
			if !strings.Contains(got, want) {
				t.Errorf("debug output is missing %q: %s", want, got)
			}
		}
		for _, secret := range []string{"secret-llm-access", "secret-llm-key", "secret-header", "secret-tts-access", "secret-tts-key"} {
			if strings.Contains(got, secret) {
				t.Errorf("debug output leaked %q", secret)
			}
			if !strings.Contains(sent[0], secret) {
				t.Errorf("the request lost %q", secret)
			}
		}
		if strings.Contains(got, "abcdef0123456789abcdef0123456789") {
			t.Error("debug output leaked the App ID")
		}
	}
}

func TestRedactSecretsCoversCustomNames(t *testing.T) {
	input := map[string]interface{}{
		"aws_access_key_id": "a", "aws_secret_access_key": "b", "secret_key": "c", "access_key": "d",
		"max_tokens": 5, "secrets": map[string]interface{}{"mine": "e", "unset": ""},
		"headers": map[string]string{"X-Mine": "f"}, "credential": map[string]interface{}{"mode": "byok", "fields": map[string]interface{}{"other": "g"}},
	}
	got := RedactSecrets(input).(map[string]interface{})
	for _, key := range []string{"aws_access_key_id", "aws_secret_access_key", "secret_key", "access_key"} {
		if got[key] != Redacted {
			t.Errorf("%s = %v", key, got[key])
		}
	}
	secrets, headers, credential := got["secrets"].(map[string]interface{}), got["headers"].(map[string]interface{}), got["credential"].(map[string]interface{})
	if got["max_tokens"] != 5 || secrets["mine"] != Redacted || secrets["unset"] != "" || headers["X-Mine"] != Redacted ||
		credential["mode"] != "byok" || credential["fields"].(map[string]interface{})["other"] != Redacted || input["access_key"] != "d" {
		t.Errorf("RedactSecrets = %v", got)
	}
}
