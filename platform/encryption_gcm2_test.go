package platform

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v3/option"
)

// GO-23: the GCM2 RTC encryption modes must be accepted and serialized with
// mode, key and the 32-byte base64 salt on the wire.
func TestSessionStartSerializesGCM2Encryption(t *testing.T) {
	salt := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("s", 32)))
	for _, mode := range []string{"aes_128_gcm2", "aes_256_gcm2"} {
		t.Run(mode, func(t *testing.T) {
			var encryption map[string]any
			calls := 0
			c := NewClient("app", option.WithBaseURL("https://staging.example"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				encryption, _ = body["transport"].(map[string]any)["encryption"].(map[string]any)
				return reply(201, `{"agent_session_id":"s1","status":"starting","create_ts":1,"agent_id":"a1"}`, nil), nil
			})))
			_, err := c.Sessions.Start(context.Background(), SessionStartRequest{
				AgentID: "a1",
				Transport: SessionTransport{
					Type: "rtc", Channel: "room", UID: "1", SubscribeUIDs: []string{"2"},
					Encryption: &RTCEncryption{Mode: mode, Key: "encryption-key", Salt: salt},
				},
			})
			if err != nil {
				t.Fatalf("%s rejected: %v", mode, err)
			}
			if calls != 1 {
				t.Fatalf("calls = %d, want 1", calls)
			}
			want := map[string]any{"mode": mode, "key": "encryption-key", "salt": salt}
			if len(encryption) != len(want) {
				t.Fatalf("encryption = %#v, want %#v", encryption, want)
			}
			for k, v := range want {
				if encryption[k] != v {
					t.Fatalf("encryption[%q] = %#v, want %#v", k, encryption[k], v)
				}
			}
		})
	}
}

// GCM2 modes require a salt; without one the SDK rejects locally.
func TestSessionStartGCM2RequiresSalt(t *testing.T) {
	for _, mode := range []string{"aes_128_gcm2", "aes_256_gcm2"} {
		calls := 0
		c := NewClient("app", option.WithBaseURL("https://staging.example"), option.WithHTTPClient(httpFunc(func(*http.Request) (*http.Response, error) {
			calls++
			return reply(201, `{}`, nil), nil
		})))
		_, err := c.Sessions.Start(context.Background(), SessionStartRequest{
			AgentID: "a1",
			Transport: SessionTransport{
				Type: "rtc", Channel: "room", SubscribeUIDs: []string{"2"},
				Encryption: &RTCEncryption{Mode: mode, Key: "encryption-key"},
			},
		})
		if !errors.Is(err, ErrValidation) || calls != 0 {
			t.Fatalf("%s without salt: err=%v calls=%d", mode, err, calls)
		}
	}
}
