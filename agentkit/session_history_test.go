package agentkit

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v3/option"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

func TestAgentSessionHistoryDelegatesToV3(t *testing.T) {
	const sessionPath = "/conversational-ai/v1/projects/app/sessions/run"
	var calls []string
	historyCode, historyBody := 200, `{"agent_session_id":"run","status":"running","start_ts":1737111452,"items":[{"role":"user","content":"Is my order ready?","turn_id":1,"audio_processing_delay_ms":38},{"role":"assistant","content":"Let me check.","turn_id":1}]}`
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case sessionPath:
			return v3Reply(200, `{"agent_session_id":"run","status":"RUNNING","create_ts":1}`, ""), nil
		case sessionPath + "/history":
			if r.Method != http.MethodGet || r.URL.RawQuery != "" {
				t.Fatalf("history request: %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			}
			return v3Reply(historyCode, historyBody, ""), nil
		}
		t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		return nil, nil
	})})
	ctx := context.Background()
	session, err := GetAgentSession(ctx, client, "run")
	if err != nil {
		t.Fatal(err)
	}
	history, err := session.History(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if history.AgentSessionID != "run" || history.Status != platform.SessionStatusRunning || history.StartTS == nil || *history.StartTS != 1737111452 || len(history.Items) != 2 {
		t.Fatalf("history: %+v", history)
	}
	if user := history.Items[0]; user.Role != platform.HistoryRoleUser || user.AudioProcessingDelayMs == nil || *user.AudioProcessingDelayMs != 38 {
		t.Fatalf("user item: %+v", user)
	}
	if len(calls) != 2 || calls[1] != "GET "+sessionPath+"/history" {
		t.Fatal(calls)
	}

	// The server decides availability, so typed errors pass through unchanged.
	for _, tc := range []struct {
		code   int
		reason string
	}{
		{http.StatusForbidden, "HistoryDisabled"},
		{http.StatusNotFound, "TaskNotFound"},
		{http.StatusConflict, "TaskNotRunning"},
	} {
		historyCode, historyBody = tc.code, `{"reason":"`+tc.reason+`","detail":"unavailable"}`
		got, err := session.History(ctx)
		var api *platform.APIError
		if got != nil || !errors.As(err, &api) || api.StatusCode != tc.code || api.Reason != tc.reason || api.Detail != "unavailable" {
			t.Fatalf("%s: %v, %v", tc.reason, got, err)
		}
		if api.IsHistoryDisabled() != (tc.reason == "HistoryDisabled") {
			t.Fatalf("%s: IsHistoryDisabled=%v", tc.reason, api.IsHistoryDisabled())
		}
	}
}

func TestAgentSessionHistoryGuards(t *testing.T) {
	calls := 0
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		return nil, errors.New("unexpected request")
	})})
	ctx := context.Background()
	notStarted := (&SavedAgent{ID: "saved", client: client}).CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}})
	if _, err := notStarted.History(ctx); !errors.Is(err, platform.ErrValidation) {
		t.Fatalf("not-started History() = %v, want validation error", err)
	}
	legacy := &AgentSession{backend: sessionBackendV2, agentID: "legacy"}
	if _, err := legacy.History(ctx); !errors.Is(err, platform.ErrValidation) {
		t.Fatalf("v2 History() = %v, want validation error", err)
	}
	missingClient := &AgentSession{backend: sessionBackendRetrieved, agentID: "run", status: StatusRunning}
	if _, err := missingClient.History(ctx); !errors.Is(err, platform.ErrConfiguration) {
		t.Fatalf("missing client History() = %v, want configuration error", err)
	}
	if calls != 0 {
		t.Fatalf("guards must not send requests: calls=%d", calls)
	}
}
