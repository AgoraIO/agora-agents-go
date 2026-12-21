package platform

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v3/option"
)

func historyClient(t *testing.T, calls *int, code int, body string, opts ...option.RequestOption) *Client {
	t.Helper()
	return NewClient("app", append([]option.RequestOption{option.WithBaseURL("https://staging.example"), option.WithToken("token"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		*calls++
		if r.Method != http.MethodGet || r.URL.EscapedPath() != "/conversational-ai/v1/projects/app/sessions/session1/history" {
			t.Fatalf("history request: %s %s", r.Method, r.URL.EscapedPath())
		}
		if r.URL.RawQuery != "" {
			t.Fatalf("history request must not send query parameters: %q", r.URL.RawQuery)
		}
		if r.Body != nil && r.Body != http.NoBody {
			t.Fatal("history request must not send a body")
		}
		return reply(code, body, http.Header{"Agora-Request-Id": []string{"req-history"}, "Cache-Control": []string{"no-store"}}), nil
	}))}, opts...)...)
}

func TestSessionHistoryDecodesConversation(t *testing.T) {
	calls := 0
	// Greeting, a voice turn with timing, a :speak line, an :inject turn, and
	// unknown additive fields at both levels.
	body := `{
		"agent_session_id": "session1",
		"status": "running",
		"start_ts": 1737111452,
		"retained": true,
		"items": [
			{"role": "assistant", "content": "Hi! How can I help?", "turn_id": 1, "speech_started_ms": 1737111453000, "speech_ended_ms": 1737111454000},
			{"role": "user", "content": "Is my order ready?", "turn_id": 2, "speech_started_ms": 1737111454100, "speech_ended_ms": 1737111455500, "audio_processing_delay_ms": 38, "language": "en"},
			{"role": "assistant", "content": "Let me check.", "turn_id": 2},
			{"role": "assistant", "content": "Your order shipped today."},
			{"role": "user", "content": "Track it for me", "turn_id": 3, "audio_processing_delay_ms": 0},
			{"role": "assistant", "content": "Tracking now."}
		]
	}`
	c := historyClient(t, &calls, 200, body)
	got, err := c.Sessions.History(context.Background(), "session1")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || got.StatusCode != 200 || got.RequestID != "req-history" || got.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("response metadata: calls=%d %+v", calls, got)
	}
	h := got.Body
	if h.AgentSessionID != "session1" || h.Status != SessionStatusRunning || h.StartTS == nil || *h.StartTS != 1737111452 || len(h.Items) != 6 {
		t.Fatalf("history: %+v", h)
	}
	greeting := h.Items[0]
	if greeting.Role != HistoryRoleAssistant || greeting.Content != "Hi! How can I help?" || greeting.TurnID == nil || *greeting.TurnID != 1 || greeting.SpeechStartedMs == nil || *greeting.SpeechStartedMs != 1737111453000 || greeting.SpeechEndedMs == nil || *greeting.SpeechEndedMs != 1737111454000 || greeting.AudioProcessingDelayMs != nil {
		t.Fatalf("greeting: %+v", greeting)
	}
	voice := h.Items[1]
	if voice.Role != HistoryRoleUser || voice.TurnID == nil || *voice.TurnID != 2 || voice.SpeechStartedMs == nil || *voice.SpeechStartedMs != 1737111454100 || voice.SpeechEndedMs == nil || *voice.SpeechEndedMs != 1737111455500 || voice.AudioProcessingDelayMs == nil || *voice.AudioProcessingDelayMs != 38 {
		t.Fatalf("voice turn: %+v", voice)
	}
	spoken := h.Items[3]
	if spoken.Role != HistoryRoleAssistant || spoken.Content != "Your order shipped today." || spoken.TurnID != nil || spoken.SpeechStartedMs != nil || spoken.SpeechEndedMs != nil || spoken.AudioProcessingDelayMs != nil {
		t.Fatalf(":speak item: %+v", spoken)
	}
	injected := h.Items[4]
	if injected.Role != HistoryRoleUser || injected.AudioProcessingDelayMs == nil || *injected.AudioProcessingDelayMs != 0 {
		t.Fatalf("zero audio delay must be preserved: %+v", injected)
	}
}

func TestSessionHistoryStatusesAndEmptyItems(t *testing.T) {
	for _, tc := range []struct {
		name, body, status string
		startTS            *int64
	}{
		{"running empty", `{"agent_session_id":"session1","status":"running","start_ts":1737111452,"items":[]}`, SessionStatusRunning, historyTS(1737111452)},
		{"stopped retained", `{"agent_session_id":"session1","status":"stopped","start_ts":1737111452,"items":[{"role":"user","content":"bye"}]}`, SessionStatusStopped, historyTS(1737111452)},
		{"failed uppercase", `{"agent_session_id":"session1","status":"FAILED","items":[]}`, SessionStatusFailed, nil},
		{"items omitted", `{"agent_session_id":"session1","status":"running"}`, SessionStatusRunning, nil},
		{"items null", `{"agent_session_id":"session1","status":"running","items":null}`, SessionStatusRunning, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			got, err := historyClient(t, &calls, 200, tc.body).Sessions.History(context.Background(), "session1")
			if err != nil {
				t.Fatal(err)
			}
			h := got.Body
			if h.Status != tc.status || h.Items == nil {
				t.Fatalf("history: %+v", h)
			}
			if (tc.startTS == nil) != (h.StartTS == nil) || (tc.startTS != nil && *h.StartTS != *tc.startTS) {
				t.Fatalf("start_ts: %v", h.StartTS)
			}
		})
	}
}

func TestSessionHistoryBasicAuth(t *testing.T) {
	calls := 0
	c := NewClient("app", option.WithBaseURL("https://staging.example"), option.WithBasicAuth("customer", "secret"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if user, password, ok := r.BasicAuth(); !ok || user != "customer" || password != "secret" {
			t.Fatalf("basic auth missing: %v", r.Header)
		}
		return reply(200, `{"agent_session_id":"session1","status":"running","items":[]}`, nil), nil
	})))
	if _, err := c.Sessions.History(context.Background(), "session1"); err != nil || calls != 1 {
		t.Fatalf("basic auth history: %v calls=%d", err, calls)
	}
}

func TestSessionHistoryEscapesSessionID(t *testing.T) {
	calls := 0
	c := NewClient("app", option.WithBaseURL("https://staging.example"), option.WithToken("token"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.EscapedPath() != "/conversational-ai/v1/projects/app/sessions/a%2Fb%3Fc/history" || r.URL.RawQuery != "" {
			t.Fatalf("session ID not escaped: %s ? %s", r.URL.EscapedPath(), r.URL.RawQuery)
		}
		return reply(200, `{"agent_session_id":"a/b?c","status":"running","items":[]}`, nil), nil
	})))
	if _, err := c.Sessions.History(context.Background(), "a/b?c"); err != nil || calls != 1 {
		t.Fatalf("escaped history: %v calls=%d", err, calls)
	}
	for _, id := range []string{"", " ", ".", ".."} {
		if _, err := c.Sessions.History(context.Background(), id); !errors.Is(err, ErrValidation) {
			t.Fatalf("History(%q) = %v, want validation error", id, err)
		}
	}
	if calls != 1 {
		t.Fatalf("invalid IDs must not send requests: calls=%d", calls)
	}
}

func TestSessionHistoryErrors(t *testing.T) {
	for _, tc := range []struct {
		code            int
		reason, detail  string
		historyDisabled bool
		conflict        bool
	}{
		{http.StatusForbidden, "HistoryDisabled", "This session does not allow history retrieval.", true, false},
		{http.StatusNotFound, "TaskNotFound", "No accessible session remains in this project.", false, false},
		{http.StatusConflict, "TaskNotRunning", "This view is available only while the session is running.", false, true},
		{http.StatusForbidden, "InvalidPermission", "Not allowed.", false, false},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			calls := 0
			c := historyClient(t, &calls, tc.code, `{"reason":"`+tc.reason+`","detail":"`+tc.detail+`"}`)
			got, err := c.Sessions.History(context.Background(), "session1")
			if got != nil || !errors.Is(err, ErrAPI) {
				t.Fatalf("History() = %v, %v", got, err)
			}
			var api *APIError
			if !errors.As(err, &api) {
				t.Fatalf("want *APIError, got %T", err)
			}
			if api.StatusCode != tc.code || api.Reason != tc.reason || api.Detail != tc.detail || api.RequestID != "req-history" {
				t.Fatalf("api error: %+v", api)
			}
			if api.IsHistoryDisabled() != tc.historyDisabled || api.IsConflict() != tc.conflict {
				t.Fatalf("predicates: historyDisabled=%v conflict=%v", api.IsHistoryDisabled(), api.IsConflict())
			}
			if calls != 1 {
				t.Fatalf("%d responses must not be retried: calls=%d", tc.code, calls)
			}
		})
	}
	var nilErr *APIError
	if nilErr.IsHistoryDisabled() {
		t.Fatal("nil APIError must not report HistoryDisabled")
	}
}

func historyTS(v int64) *int64 { return &v }
