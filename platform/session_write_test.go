package platform

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v3/option"
)

func TestSessionStartEphemeralAndStopContracts(t *testing.T) {
	ctx := context.Background()
	calls := 0
	c := NewClient("app", option.WithBaseURL("https://staging.example"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		switch calls {
		case 1:
			if r.Method != http.MethodPost || r.URL.Path != "/conversational-ai/v1/projects/app/sessions" {
				t.Fatalf("start request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body["agent_id"] != "agent1" || body["client_reference"] != nil || r.Header.Get("Idempotency-Key") != "session-key" {
				t.Fatalf("saved session body: %#v", body)
			}
			return reply(201, `{"agent_session_id":"session1","status":"starting","create_ts":1781827200,"agent_id":"agent1","start_ts":null,"stop_ts":null,"labels":{"owner":"x"},"failure":null}`, http.Header{"Location": []string{"/sessions/session1"}, "Agora-Request-Id": []string{"req-start"}}), nil
		case 2:
			if r.Method != http.MethodPost || r.URL.Path != "/conversational-ai/v1/projects/app/sessions/ephemeral" {
				t.Fatalf("ephemeral request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if _, has := body["agent_id"]; has {
				t.Fatal("ephemeral request must not include agent_id")
			}
			agent := body["agent"].(map[string]any)
			if _, has := agent["agent_name"]; has {
				t.Fatal("ephemeral agent must not include agent_name")
			}
			if body["labels"].(map[string]any)["owner"] != "support" {
				t.Fatalf("ephemeral labels missing: %#v", body["labels"])
			}
			return reply(201, `{"agent_session_id":"session2","status":"RUNNING","created_at":1781827200,"agent_id":null,"start_ts":1781827201,"stop_ts":null,"failure":null}`, nil), nil
		case 3:
			if r.Method != http.MethodPost || r.URL.Path != "/conversational-ai/v1/projects/app/sessions/session1:stop" {
				t.Fatalf("stop request: %s %s", r.Method, r.URL.Path)
			}
			if r.Body != nil {
				body, _ := io.ReadAll(r.Body)
				if len(body) != 0 {
					t.Fatalf("stop request should have no body: %s", body)
				}
			}
			return reply(200, `{"agent_session_id":"session1","status":"stopping","create_ts":1,"agent_id":null,"start_ts":null,"stop_ts":null,"failure":null,"labels":{"team":"support"}}`, nil), nil
		default:
			t.Fatalf("unexpected request %d", calls)
			return nil, nil
		}
	})))
	transport := SessionTransport{Type: "rtc", Channel: "room", UID: "1001", SubscribeUIDs: []string{"1002"}}
	started, err := c.Sessions.Start(ctx, SessionStartRequest{AgentID: "agent1", Labels: map[string]string{"owner": "x"}, Values: map[string]any{"customer": "Ada"}, Transport: transport}, SessionWriteOptions{IdempotencyKey: "session-key"})
	if err != nil || started.StatusCode != http.StatusCreated || started.Body.AgentSessionID != "session1" || started.Body.Status != SessionStatusStarting || started.Body.CreateTS != 1781827200 || started.Body.AgentID == nil || *started.Body.AgentID != "agent1" || started.Body.Labels["owner"] != "x" || started.Body.StartTS != nil || started.Body.StopTS != nil || started.Body.Failure != nil || started.RequestID != "req-start" || started.Header.Get("Location") != "/sessions/session1" {
		t.Fatalf("start response: %#v err=%v", started, err)
	}
	ephemeral, err := c.Sessions.StartEphemeral(ctx, SessionStartEphemeralRequest{
		Agent:     EphemeralAgent{Instructions: strPtr("say hello"), Pipeline: &Pipeline{Mode: "cascaded", LLM: managedStage("openai"), TTS: managedStage("minimax")}},
		Labels:    map[string]string{"owner": "support"},
		Transport: transport,
	})
	if err != nil || ephemeral.StatusCode != http.StatusCreated || ephemeral.Body.AgentSessionID != "session2" || ephemeral.Body.Status != SessionStatusRunning || ephemeral.Body.CreateTS != 1781827200 || ephemeral.Body.AgentID != nil || ephemeral.Body.StartTS == nil || *ephemeral.Body.StartTS != 1781827201 {
		t.Fatalf("ephemeral response: %#v err=%v", ephemeral, err)
	}
	stopped, err := c.Sessions.Stop(ctx, "session1")
	if err != nil || stopped.Body.Status != SessionStatusStopping || stopped.Body.AgentSessionID != "session1" || stopped.Body.Labels["team"] != "support" || stopped.Body.StartTS != nil || calls != 3 {
		t.Fatalf("stop response: %#v err=%v calls=%d", stopped, err, calls)
	}
}

func TestSessionWritesRejectUnsupportedInputsBeforeHTTP(t *testing.T) {
	calls := 0
	c := NewClient("app", option.WithHTTPClient(httpFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return reply(201, `{}`, nil), nil
	})))
	transport := SessionTransport{Type: "rtc", Channel: "room", UID: "1001"}
	if _, err := c.Sessions.Start(context.Background(), SessionStartRequest{AgentID: "agent1", Transport: transport, Lifecycle: &SessionLifecycle{MaxDurationMS: intPtrTest(0)}}); err == nil {
		t.Fatal("expected invalid lifecycle error")
	}
	if calls != 0 {
		t.Fatalf("invalid requests reached transport: %d", calls)
	}
}

func TestSessionWritesAllowZeroLifecycleTimeout(t *testing.T) {
	calls := 0
	c := NewClient("app", option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		lifecycle := body["lifecycle"].(map[string]any)
		if lifecycle["idle_timeout_ms"] != float64(0) {
			t.Fatalf("zero timeout lost: %#v", lifecycle)
		}
		return reply(201, `{"agent_session_id":"session1","status":"running"}`, nil), nil
	})))
	zero := 0
	_, err := c.Sessions.Start(context.Background(), SessionStartRequest{
		AgentID: "agent1", Transport: SessionTransport{Type: "rtc", Channel: "room", UID: "1", SubscribeUIDs: []string{"2"}},
		Lifecycle: &SessionLifecycle{IdleTimeoutMS: &zero},
	})
	if err != nil || calls != 1 {
		t.Fatalf("zero timeout rejected: err=%v calls=%d", err, calls)
	}
}

func TestSessionWriteRejectsWhitespaceOnlyIdempotencyKey(t *testing.T) {
	calls := 0
	c := NewClient("app", option.WithHTTPClient(httpFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return reply(200, `{}`, nil), nil
	})))
	transport := SessionTransport{Type: "rtc", Channel: "room", UID: "1", SubscribeUIDs: []string{"2"}}
	if _, err := c.Sessions.Start(context.Background(), SessionStartRequest{AgentID: "agent", Transport: transport}, SessionWriteOptions{IdempotencyKey: " \t"}); err == nil {
		t.Fatal("whitespace-only session idempotency key should fail locally")
	}
	if _, err := c.Sessions.StartEphemeral(context.Background(), SessionStartEphemeralRequest{Agent: EphemeralAgent{}, Transport: transport}, SessionWriteOptions{IdempotencyKey: " \t"}); err == nil {
		t.Fatal("whitespace-only ephemeral idempotency key should fail locally")
	}
	if calls != 0 {
		t.Fatalf("invalid idempotency keys reached transport: calls=%d", calls)
	}
}

func TestSessionWriteIdempotencyKeyPreservesOpaqueNonblankValue(t *testing.T) {
	for _, key := range []string{"", "key:Opaque-!"} {
		headers, err := NewClient("app").Sessions.sessionWriteHeaders([]SessionWriteOptions{{IdempotencyKey: key}})
		if err != nil {
			t.Fatalf("sessionWriteHeaders(%q): %v", key, err)
		}
		if key == "" && len(headers) != 0 {
			t.Fatalf("empty default key should be omitted: %#v", headers)
		}
		if key != "" && headers.Get("Idempotency-Key") != key {
			t.Fatalf("opaque key was changed: got %q want %q", headers.Get("Idempotency-Key"), key)
		}
	}
}

func TestSessionUpdateUsesLimitedPatchWireShape(t *testing.T) {
	if encoded, err := json.Marshal(SessionModulePatch{}); err != nil || string(encoded) != `{}` {
		t.Fatalf("omitted params patch: %s %v", encoded, err)
	}
	if encoded, err := json.Marshal(SessionModulePatch{Params: map[string]any{}}); err != nil || string(encoded) != `{"params":{}}` {
		t.Fatalf("empty params replacement: %s %v", encoded, err)
	}
	calls := 0
	c := NewClient("app", option.WithBaseURL("https://stage.example"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != http.MethodPatch || r.URL.Path != "/conversational-ai/v1/projects/app/sessions/0123456789abcdef0123456789abcdef" {
			t.Fatalf("request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if len(body) != 2 || body["transport"].(map[string]any)["token"] != "rtc-token" {
			t.Fatalf("patch body: %#v", body)
		}
		params := body["agent"].(map[string]any)["overrides"].(map[string]any)["pipeline"].(map[string]any)["llm"].(map[string]any)["params"].(map[string]any)
		if len(params) != 1 || params["prompt"] != "updated" {
			t.Fatalf("params must replace: %#v", params)
		}
		return reply(200, `{"agent_session_id":"0123456789abcdef0123456789abcdef","create_ts":1,"status":"RUNNING"}`, http.Header{"ETag": []string{"s2"}}), nil
	})))
	_, err := c.Sessions.Update(context.Background(), "0123456789abcdef0123456789abcdef", SessionPatch{
		Transport: &SessionTransportPatch{Token: "rtc-token"},
		Agent:     &SessionAgentPatch{Overrides: &SessionAgentOverridesPatch{Pipeline: &SessionPipelinePatch{LLM: &SessionModulePatch{Params: map[string]any{"prompt": "updated"}}}}},
	})
	if err != nil || calls != 1 {
		t.Fatalf("update: calls=%d err=%v", calls, err)
	}
}

func TestSessionUpdateMakesOneAttempt(t *testing.T) {
	calls := 0
	c := NewClient("app", option.WithBaseURL("https://stage.example"), option.WithHTTPClient(httpFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return reply(503, `{"detail":"unavailable"}`, nil), nil
	})))
	_, err := c.Sessions.Update(context.Background(), "0123456789abcdef0123456789abcdef", SessionPatch{Transport: &SessionTransportPatch{Token: "token"}})
	if err == nil || calls != 1 {
		t.Fatalf("patch attempts=%d err=%v", calls, err)
	}
}

func TestSessionUpdateRejectsEndpointAliasParamsLocally(t *testing.T) {
	calls := 0
	c := NewClient("app", option.WithHTTPClient(httpFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, io.ErrUnexpectedEOF
	})))
	_, err := c.Sessions.Update(context.Background(), "0123456789abcdef0123456789abcdef", SessionPatch{Agent: &SessionAgentPatch{Overrides: &SessionAgentOverridesPatch{Pipeline: &SessionPipelinePatch{LLM: &SessionModulePatch{Params: map[string]any{"api_base_url": "https://elsewhere"}}}}}})
	if err == nil || calls != 0 {
		t.Fatalf("endpoint alias was sent: calls=%d err=%v", calls, err)
	}
}

func TestRTCUIDMayBeOmittedForServerAssignment(t *testing.T) {
	transport := SessionTransport{Type: "rtc", Channel: "support", SubscribeUIDs: []string{"100"}}
	if err := validateSessionTransport(transport); err != nil {
		t.Fatalf("auto-assigned UID rejected: %v", err)
	}
	encoded, err := json.Marshal(transport)
	if err != nil || strings.Contains(string(encoded), `"uid"`) {
		t.Fatalf("UID should be omitted: %s %v", encoded, err)
	}
}

func TestSessionTransportRTCUIDAndTelephonyVariants(t *testing.T) {
	cases := []struct {
		name      string
		transport SessionTransport
		valid     bool
	}{
		{name: "zero selects string UID", transport: SessionTransport{Type: "rtc", Channel: "room", UID: "0", SubscribeUIDs: []string{"agent-user"}}, valid: true},
		{name: "wildcard subscriber", transport: SessionTransport{Type: "rtc", Channel: "room", UID: "agent-user", SubscribeUIDs: []string{"*"}}},
		{name: "blank string UID", transport: SessionTransport{Type: "rtc", Channel: "room", UID: " ", SubscribeUIDs: []string{"user"}}},
		{name: "telephony", transport: SessionTransport{Type: "telephony", From: "number-uuid", To: "+12025550123", CallPolicy: &CampaignCallPolicy{}}, valid: true},
		{name: "invalid phone", transport: SessionTransport{Type: "telephony", From: "number-uuid", To: "2025550123"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateSessionTransport(tc.transport)
			if (err == nil) != tc.valid {
				t.Fatalf("validateSessionTransport(%#v) err=%v, valid=%t", tc.transport, err, tc.valid)
			}
		})
	}
}

func strPtr(s string) *string { return &s }
func intPtrTest(n int) *int   { return &n }

func TestPreviewRejectsIncompleteRealtimeBeforeHTTP(t *testing.T) {
	calls := 0
	c := NewClient("app", option.WithHTTPClient(httpFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, io.ErrUnexpectedEOF
	})))
	if _, err := c.Agents.Create(context.Background(), AgentCreate{AgentName: "Realtime", Pipeline: &Pipeline{Mode: "realtime"}}); err == nil {
		t.Fatal("realtime agent create accepted")
	}
	if _, err := c.Sessions.StartEphemeral(context.Background(), SessionStartEphemeralRequest{Agent: EphemeralAgent{Pipeline: &Pipeline{Mode: "realtime"}}}); err == nil {
		t.Fatal("realtime ephemeral accepted")
	}
	if calls != 0 {
		t.Fatalf("sent invalid requests: %d", calls)
	}
	var pipeline Pipeline
	if err := json.Unmarshal([]byte(`{"mode":"realtime","mllm":{"vendor":"openai"},"llm":{"vendor":"openai"}}`), &pipeline); err != nil || pipeline.MLLM == nil || pipeline.LLM == nil {
		t.Fatalf("lost saved profiles: %#v %v", pipeline, err)
	}
}

func TestPreviewPipelinePatchPreservesNullableMode(t *testing.T) {
	calls := 0
	c := NewClient("app", option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		var patch map[string]map[string]any
		if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
			t.Fatal(err)
		}
		if mode, ok := patch["pipeline"]["mode"]; !ok || mode != nil {
			t.Fatalf("null mode lost: %#v", patch)
		}
		return reply(200, `{"agent_id":"id"}`, nil), nil
	})))
	if _, err := c.Agents.Update(context.Background(), "id", "etag", AgentPatch{"pipeline": map[string]any{"mode": nil}}); err != nil || calls != 1 {
		t.Fatalf("nullable patch: %v calls=%d", err, calls)
	}
	for _, pipeline := range []any{nil, map[string]any{}, map[string]any{"llm": nil}, json.RawMessage(`{"mode":null}`)} {
		if err := validatePreviewPipeline(pipeline); err != nil {
			t.Fatalf("valid patch rejected: %#v %v", pipeline, err)
		}
	}
}

func TestSemanticStartOfSpeechFieldsReachTheWire(t *testing.T) {
	turnDetection := map[string]any{
		"start_of_speech": map[string]any{"type": "semantic", "interrupt_duration_ms": 240, "prefix_padding_ms": 600},
	}
	calls := 0
	c := NewClient("app", option.WithBaseURL("https://staging.example"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		pipeline := body["pipeline"]
		if agent, ok := body["agent"].(map[string]any); ok {
			pipeline = agent["pipeline"]
		}
		start := pipeline.(map[string]any)["turn_detection"].(map[string]any)["start_of_speech"].(map[string]any)
		if start["type"] != "semantic" || start["interrupt_duration_ms"] != float64(240) || start["prefix_padding_ms"] != float64(600) {
			t.Fatalf("semantic start_of_speech: %#v", start)
		}
		if calls == 1 {
			return reply(201, `{"agent_id":"a1","agent_name":"Semantic","create_ts":1,"update_ts":1}`, nil), nil
		}
		return reply(201, `{"agent_session_id":"s1","status":"STARTING","create_ts":1}`, nil), nil
	})))
	pipeline := &Pipeline{Mode: "cascaded", LLM: managedStage("openai"), TTS: managedStage("minimax"), TurnDetection: turnDetection}
	if _, err := c.Agents.Create(context.Background(), AgentCreate{AgentName: "Semantic", Pipeline: pipeline}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Sessions.StartEphemeral(context.Background(), SessionStartEphemeralRequest{Agent: EphemeralAgent{Pipeline: pipeline}, Transport: SessionTransport{Type: "rtc", Channel: "room", SubscribeUIDs: []string{"1002"}}}); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d", calls)
	}
	var decoded Pipeline
	if err := json.Unmarshal([]byte(`{"mode":"cascaded","turn_detection":{"start_of_speech":{"type":"semantic","interrupt_duration_ms":160,"prefix_padding_ms":800}}}`), &decoded); err != nil {
		t.Fatal(err)
	}
	if start := decoded.TurnDetection["start_of_speech"].(map[string]any); start["interrupt_duration_ms"] != float64(160) || start["prefix_padding_ms"] != float64(800) {
		t.Fatalf("decoded semantic start_of_speech: %#v", start)
	}
}

func TestSessionActionsSpeakInjectInterruptContracts(t *testing.T) {
	ctx := context.Background()
	calls := 0
	c := NewClient("app", option.WithBaseURL("https://staging.example"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		h := http.Header{"Agora-Request-Id": []string{"req-act"}}
		switch calls {
		case 1:
			if r.Method != http.MethodPost || r.URL.Path != "/conversational-ai/v1/projects/app/sessions/sess1:speak" {
				t.Fatalf("speak route: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body["text"] != "Your order is ready." || body["if_busy"] != "queue" || body["interruption"] != "off" {
				t.Fatalf("speak body: %#v", body)
			}
			return reply(200, `{"agent_session_id":"sess1","channel":"room","start_ts":1737111452}`, h), nil
		case 2:
			if r.Method != http.MethodPost || r.URL.Path != "/conversational-ai/v1/projects/app/sessions/sess1:inject" {
				t.Fatalf("inject route: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			msgs := body["messages"].([]any)
			msg := msgs[0].(map[string]any)
			if len(msgs) != 1 || msg["role"] != "user" || msg["content"] != "At downtown store." {
				t.Fatalf("inject messages: %#v", msgs)
			}
			busy := body["if_busy"].(map[string]any)
			if busy["listening"] != "merge" || busy["thinking"] != "queue" || busy["speaking"] != "queue" || body["interruption"] != "inherit" {
				t.Fatalf("inject body: %#v", body)
			}
			return reply(200, `{"agent_session_id":"sess1","channel":"room","start_ts":1737111452}`, h), nil
		case 3:
			if r.Method != http.MethodPost || r.URL.Path != "/conversational-ai/v1/projects/app/sessions/sess1:interrupt" {
				t.Fatalf("interrupt route: %s %s", r.Method, r.URL.Path)
			}
			if r.Body != nil {
				raw, _ := io.ReadAll(r.Body)
				if len(raw) != 0 {
					t.Fatalf("interrupt must be bodyless, got %q", string(raw))
				}
			}
			return reply(200, `{"agent_session_id":"sess1","channel":"room","start_ts":1737111452}`, h), nil
		case 4:
			return reply(409, `{"detail":"Session is not running.","reason":"TaskNotRunning"}`, h), nil
		default:
			t.Fatalf("unexpected call %d", calls)
			return nil, nil
		}
	})))

	speakResp, err := c.Sessions.Speak(ctx, "sess1", SpeakActionRequest{Text: "Your order is ready.", IfBusy: ActionIfBusyQueue, Interruption: ActionInterruptionOff})
	if err != nil || speakResp.RequestID != "req-act" || speakResp.Body.AgentSessionID != "sess1" || speakResp.Body.Channel != "room" || speakResp.Body.StartTS != 1737111452 {
		t.Fatalf("speak receipt: %#v err=%v", speakResp, err)
	}
	injectResp, err := c.Sessions.Inject(ctx, "sess1", InjectActionRequest{
		Messages:     []InjectMessage{{Role: "user", Content: "At downtown store."}},
		IfBusy:       InjectBusyPolicy{Listening: ActionIfBusyMerge, Thinking: ActionIfBusyQueue, Speaking: ActionIfBusyQueue},
		Interruption: ActionInterruptionInherit,
	})
	if err != nil || injectResp.Body.AgentSessionID != "sess1" {
		t.Fatalf("inject receipt: %#v err=%v", injectResp, err)
	}
	intResp, err := c.Sessions.Interrupt(ctx, "sess1")
	if err != nil || intResp.Body.AgentSessionID != "sess1" {
		t.Fatalf("interrupt receipt: %#v err=%v", intResp, err)
	}
	_, err = c.Sessions.Interrupt(ctx, "sess1")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !apiErr.IsConflict() || apiErr.Reason != "TaskNotRunning" || apiErr.RequestID != "req-act" {
		t.Fatalf("expected 409 TaskNotRunning, got %#v", err)
	}
	// Invalid action requests fail locally before HTTP.
	for _, fn := range []func() error{
		func() error { _, e := c.Sessions.Speak(ctx, "sess1", SpeakActionRequest{Text: "   "}); return e },
		func() error {
			_, e := c.Sessions.Speak(ctx, "sess1", SpeakActionRequest{Text: strings.Repeat("a", 513)})
			return e
		},
		func() error {
			_, e := c.Sessions.Speak(ctx, "sess1", SpeakActionRequest{Text: "hi", IfBusy: "merge"})
			return e
		},
		func() error {
			_, e := c.Sessions.Speak(ctx, "sess1", SpeakActionRequest{Text: "hi", Interruption: "on"})
			return e
		},
		func() error { _, e := c.Sessions.Inject(ctx, "sess1", InjectActionRequest{}); return e },
		func() error {
			_, e := c.Sessions.Inject(ctx, "sess1", InjectActionRequest{Messages: []InjectMessage{{Role: "system", Content: "hi"}}})
			return e
		},
		func() error {
			_, e := c.Sessions.Inject(ctx, "sess1", InjectActionRequest{Messages: []InjectMessage{{Role: "user", Content: "  "}}})
			return e
		},
		func() error {
			_, e := c.Sessions.Inject(ctx, "sess1", InjectActionRequest{Messages: []InjectMessage{{Role: "user", Content: "hi"}}, IfBusy: "merge"})
			return e
		},
		func() error {
			_, e := c.Sessions.Inject(ctx, "sess1", InjectActionRequest{Messages: []InjectMessage{{Role: "user", Content: "hi"}}, IfBusy: InjectBusyPolicy{Speaking: "merge"}})
			return e
		},
	} {
		if e := fn(); !errors.Is(e, ErrValidation) {
			t.Fatalf("expected validation error, got %v", e)
		}
	}
	if calls != 4 {
		t.Fatalf("calls = %d, want 4", calls)
	}
}

func TestSessionListCommaSeparatedStatusAndNoOrder(t *testing.T) {
	ctx := context.Background()
	var queries []string
	c := NewClient("app", option.WithBaseURL("https://staging.example"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		queries = append(queries, r.URL.RawQuery)
		if r.URL.Query().Has("order") {
			t.Fatalf("order must not be sent on GET /sessions: %s", r.URL.RawQuery)
		}
		return reply(200, `{"data":{"count":1,"list":[{"agent_session_id":"s1","status":"RUNNING","create_ts":10,"start_ts":11}]},"has_more":false,"next_cursor":null}`, nil), nil
	})))
	page, err := c.Sessions.List(ctx, SessionListOptions{ListOptions: ListOptions{Limit: 25}, Status: "RUNNING, stopped"})
	if err != nil || len(page.Body.Data.List) != 1 || page.Body.Data.List[0].Status != SessionStatusRunning {
		t.Fatalf("list with Status: %#v err=%v", page, err)
	}
	if _, err := c.Sessions.List(ctx, SessionListOptions{Statuses: []string{"running", "failed"}}); err != nil {
		t.Fatal(err)
	}
	if queries[0] != "limit=25&status=running%2Cstopped" || queries[1] != "status=running%2Cfailed" {
		t.Fatalf("queries = %#v", queries)
	}
	if _, err := c.Sessions.List(ctx, SessionListOptions{ListOptions: ListOptions{Order: "create_ts.desc"}}); !errors.Is(err, ErrValidation) {
		t.Fatalf("order on sessions list should fail locally: %v", err)
	}
	if _, err := c.Sessions.List(ctx, SessionListOptions{Status: "running", Statuses: []string{"stopped"}}); !errors.Is(err, ErrValidation) {
		t.Fatalf("ambiguous status filters should fail locally: %v", err)
	}
	if _, err := c.Sessions.List(ctx, SessionListOptions{Status: "unknown"}); !errors.Is(err, ErrValidation) {
		t.Fatalf("invalid status filter should fail locally: %v", err)
	}
}

func TestRealtimePipelineUnionTurnDetectionAndSessionMllmParams(t *testing.T) {
	ctx := context.Background()
	calls := 0
	c := NewClient("app", option.WithBaseURL("https://staging.example"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if calls == 1 {
			pipe := body["pipeline"].(map[string]any)
			mllm := pipe["mllm"].(map[string]any)
			if _, nested := mllm["turn_detection"]; nested {
				t.Fatalf("turn_detection must not be nested under mllm: %#v", mllm)
			}
			if mllm["max_history"] != float64(20) || mllm["headers"].(map[string]any)["X-Trace"] != "1" {
				t.Fatalf("mllm headers/max_history missing: %#v", mllm)
			}
			td := pipe["turn_detection"].(map[string]any)
			if td["type"] != "agora_vad" || td["speaking_interrupt_duration_ms"] != float64(220) {
				t.Fatalf("realtime turn_detection: %#v", td)
			}
			sc := pipe["silence_config"].(map[string]any)
			if sc["enabled"] != true || sc["timeout_ms"] != float64(5000) {
				t.Fatalf("realtime silence_config: %#v", sc)
			}
			return reply(201, `{"agent_id":"a1","agent_name":"RT","create_ts":1,"update_ts":1}`, nil), nil
		}
		if calls == 2 {
			pipe := body["agent"].(map[string]any)["pipeline"].(map[string]any)
			td := pipe["turn_detection"].(map[string]any)
			if td["type"] != "server_vad" || td["start_of_speech_sensitivity"] != "high" || td["end_of_speech_sensitivity"] != "low" {
				t.Fatalf("server_vad sensitivity: %#v", td)
			}
			httpOpts := pipe["mllm"].(map[string]any)["params"].(map[string]any)["http_options"].(map[string]any)
			if httpOpts["api_version"] != "v1beta" {
				t.Fatalf("http_options: %#v", httpOpts)
			}
			return reply(201, `{"agent_session_id":"s1","status":"running","create_ts":1,"stop_ts":null,"failure":null}`, nil), nil
		}
		if calls == 3 {
			params := body["agent"].(map[string]any)["overrides"].(map[string]any)["pipeline"].(map[string]any)["mllm"].(map[string]any)["params"].(map[string]any)
			if params["voice"] != "coral" || params["temperature"] != 0.7 {
				t.Fatalf("session mllm params: %#v", params)
			}
			return reply(200, `{"agent_session_id":"s1","status":"running","create_ts":1,"start_ts":null,"stop_ts":null,"failure":null}`, nil), nil
		}
		// call 4: omitted pipeline on create
		if _, has := body["pipeline"]; has {
			t.Fatalf("omitted pipeline should not appear on wire: %#v", body)
		}
		return reply(201, `{"agent_id":"a2","agent_name":"Default","create_ts":1,"update_ts":1}`, nil), nil
	})))

	maxHist := 20
	rtPipe, err := RealtimePipeline{
		MLLM: Mllm{
			Vendor:     "openai",
			Model:      "gpt-realtime",
			Credential: &Credential{Mode: "byok", Fields: map[string]string{"api_key": "$secrets.prod.openai"}},
			Headers:    map[string]string{"X-Trace": "1"},
			MaxHistory: &maxHist,
		},
		TurnDetection: AgoraVad{SpeakingInterruptDurationMs: intPtrTest(220)},
		SilenceConfig: SilenceConfig{Enabled: true, TimeoutMS: 5000, Action: "speak", Content: "Still there?"},
	}.ToPipeline()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := rtPipe.AsRealtime(); !ok {
		t.Fatal("AsRealtime failed")
	}
	if _, err := c.Agents.Create(ctx, AgentCreate{AgentName: "RT", Pipeline: rtPipe}); err != nil {
		t.Fatal(err)
	}
	geminiPipe, err := RealtimePipeline{
		MLLM: Mllm{
			Vendor:     "gemini",
			Model:      "gemini-3.1-flash-live-preview",
			Credential: &Credential{Mode: "byok", Fields: map[string]string{"api_key": "inline-key"}},
			Params:     MllmParams{Voice: "Puck", HttpOptions: &MllmHTTPOptions{APIVersion: "v1beta"}},
		},
		TurnDetection: RealtimeServerVad{StartOfSpeechSensitivity: RealtimeSensitivityHigh, EndOfSpeechSensitivity: RealtimeSensitivityLow},
	}.ToPipeline()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Sessions.StartEphemeral(ctx, SessionStartEphemeralRequest{
		Agent:     EphemeralAgent{Pipeline: geminiPipe},
		Transport: SessionTransport{Type: "rtc", Channel: "room", SubscribeUIDs: []string{"1002"}},
	}); err != nil {
		t.Fatal(err)
	}
	temp := 0.7
	liveParams, err := SessionMllmParams{Voice: "coral", Temperature: &temp}.ToMap()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Sessions.Update(ctx, "s1", SessionPatch{
		Agent: &SessionAgentPatch{Overrides: &SessionAgentOverridesPatch{Pipeline: &SessionPipelinePatch{MLLM: &SessionRealtimePatch{Params: &liveParams}}}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Agents.Create(ctx, AgentCreate{AgentName: "Default"}); err != nil {
		t.Fatal(err)
	}
	if calls != 4 {
		t.Fatalf("calls = %d, want 4", calls)
	}
	// Reject nested mllm.turn_detection, invalid sensitivity, http_options live update, empty pipeline, and null pipeline patch.
	badHTTP := map[string]any{"http_options": map[string]any{"api_version": "v1beta"}}
	for _, fn := range []func() error{
		func() error {
			_, e := c.Agents.Create(ctx, AgentCreate{AgentName: "x", Pipeline: &Pipeline{Mode: "realtime", MLLM: map[string]any{"vendor": "openai", "credential": map[string]any{"mode": "byok", "fields": map[string]string{"api_key": "$secrets.a.b"}}, "turn_detection": map[string]any{"type": "server_vad"}}}})
			return e
		},
		func() error {
			_, e := c.Agents.Create(ctx, AgentCreate{AgentName: "x", Pipeline: &Pipeline{Mode: "realtime", MLLM: map[string]any{"vendor": "gemini", "credential": map[string]any{"mode": "byok", "fields": map[string]string{"api_key": "$secrets.a.b"}}}, TurnDetection: map[string]any{"type": "server_vad", "start_of_speech_sensitivity": "START_SENSITIVITY_HIGH"}}})
			return e
		},
		func() error {
			_, e := c.Sessions.Update(ctx, "s1", SessionPatch{Agent: &SessionAgentPatch{Overrides: &SessionAgentOverridesPatch{Pipeline: &SessionPipelinePatch{MLLM: &SessionRealtimePatch{Params: &badHTTP}}}}})
			return e
		},
		func() error {
			_, e := c.Sessions.StartEphemeral(ctx, SessionStartEphemeralRequest{Agent: EphemeralAgent{Pipeline: &Pipeline{}}, Transport: SessionTransport{Type: "rtc", Channel: "room", SubscribeUIDs: []string{"2"}}})
			return e
		},
		func() error {
			_, e := c.Agents.Update(ctx, "a1", "etag", AgentPatch{"pipeline": nil})
			return e
		},
	} {
		if e := fn(); !errors.Is(e, ErrValidation) {
			t.Fatalf("expected validation error, got %v", e)
		}
	}
	if calls != 4 {
		t.Fatalf("invalid requests reached HTTP: %d", calls)
	}
}

func TestTransportUIDChannelAnd72hLimits(t *testing.T) {
	if err := validateSessionTransport(SessionTransport{Type: "rtc", Channel: strings.Repeat("a", 65), SubscribeUIDs: []string{"1"}}); !errors.Is(err, ErrValidation) {
		t.Fatalf("channel > 64 bytes accepted: %v", err)
	}
	if err := validateSessionTransport(SessionTransport{Type: "rtc", Channel: "ok", UID: "2147483648", SubscribeUIDs: []string{"1"}}); !errors.Is(err, ErrValidation) {
		t.Fatalf("numeric UID > 2147483647 accepted: %v", err)
	}
	if err := validateSessionTransport(SessionTransport{Type: "rtc", Channel: "ok", UID: "2147483647", SubscribeUIDs: []string{"1"}}); err != nil {
		t.Fatalf("max valid int32 UID rejected: %v", err)
	}
	seventyTwoHours := 259200000
	if err := validateSessionLifecycle(&SessionLifecycle{MaxDurationMS: &seventyTwoHours, IdleTimeoutMS: &seventyTwoHours}); err != nil {
		t.Fatalf("72h lifecycle rejected: %v", err)
	}
	overLimit := 259200001
	if err := validateSessionLifecycle(&SessionLifecycle{MaxDurationMS: &overLimit}); !errors.Is(err, ErrValidation) {
		t.Fatalf(">72h lifecycle accepted: %v", err)
	}
	enabled := true
	if err := validateSessionTransport(SessionTransport{Type: "telephony", From: "num-1", To: "+12025550123", CallPolicy: &CampaignCallPolicy{TransferEnabled: &enabled}}); !errors.Is(err, ErrValidation) {
		t.Fatalf("transfer_enabled without rules accepted: %v", err)
	}
	if err := validateSessionTransport(SessionTransport{Type: "telephony", From: "num-1", To: "+12025550123", CallPolicy: &CampaignCallPolicy{MaxCallDurationMS: &seventyTwoHours, TransferEnabled: &enabled, Transfer: []TransferRule{{To: "+12025550199", Condition: "Caller asks for human", Mode: "refer"}}}}); err != nil {
		t.Fatalf("valid telephony transfer rejected: %v", err)
	}
}

func TestMLLMVendorIsExtensibleString(t *testing.T) {
	calls := 0
	client := NewClient("app", option.WithBaseURL("https://agents.api.agora.io"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if calls == 1 {
			mllm := body["agent"].(map[string]any)["pipeline"].(map[string]any)["mllm"].(map[string]any)
			if mllm["vendor"] != "rime" || mllm["url"] != "wss://prism.api.rime.ai/v1/realtime" {
				t.Fatalf("unexpected ephemeral mllm: %#v", mllm)
			}
			return reply(201, `{"agent_session_id":"s1","status":"running","create_ts":1,"stop_ts":null,"failure":null}`, nil), nil
		}
		mllm := body["pipeline"].(map[string]any)["mllm"].(map[string]any)
		if mllm["vendor"] != "soniox" || mllm["model"] != "omnio-v1" {
			t.Fatalf("unexpected saved mllm: %#v", mllm)
		}
		return reply(201, `{"agent_id":"a1","agent_name":"Soniox Agent","create_ts":1,"update_ts":1,"pipeline":{"mode":"realtime","mllm":{"vendor":"soniox","model":"omnio-v1","credential":{"mode":"byok"}}}}`, http.Header{"ETag": {`"1"`}}), nil
	})))

	rimePipe, err := RealtimePipeline{
		MLLM: Mllm{
			Vendor:     "rime",
			URL:        "wss://prism.api.rime.ai/v1/realtime",
			Credential: &Credential{Mode: "byok", Fields: map[string]string{"api_key": "rime-inline-key"}},
			Params:     map[string]any{"voice": "aurora"},
		},
		TurnDetection: RealtimeServerVad{},
	}.ToPipeline()
	if err != nil {
		t.Fatal(err)
	}
	instructions := "Help the caller."
	if _, err := client.Sessions.StartEphemeral(context.Background(), SessionStartEphemeralRequest{
		Agent:     EphemeralAgent{Instructions: &instructions, Pipeline: rimePipe},
		Transport: SessionTransport{Type: "rtc", Channel: "support", UID: "1002", SubscribeUIDs: []string{"1001"}},
	}); err != nil {
		t.Fatalf("extensible ephemeral mllm vendor rejected: %v", err)
	}

	sonioxPipe, err := RealtimePipeline{
		MLLM: Mllm{
			Vendor:     "soniox",
			Model:      "omnio-v1",
			URL:        "wss://interactions-rt.soniox.com/v1/interactions-websocket",
			Credential: &Credential{Mode: "byok", Fields: map[string]string{"custom_token": "$secrets.prod.soniox"}},
		},
	}.ToPipeline()
	if err != nil {
		t.Fatal(err)
	}
	created, err := client.Agents.Create(context.Background(), AgentCreate{AgentName: "Soniox Agent", Pipeline: sonioxPipe})
	if err != nil {
		t.Fatalf("extensible saved mllm vendor rejected: %v", err)
	}
	var resolvedPipe Pipeline
	if err := json.Unmarshal(created.Body.Pipeline, &resolvedPipe); err != nil {
		t.Fatalf("unmarshal resolved pipeline: %v", err)
	}
	if resolvedPipe.MLLM["vendor"] != "soniox" {
		t.Fatalf("unexpected resolved mllm: %#v", resolvedPipe)
	}

	for _, blank := range []string{"", "   "} {
		badPipe := &Pipeline{
			Mode: "realtime",
			MLLM: map[string]any{
				"vendor":     blank,
				"credential": map[string]any{"mode": "byok", "fields": map[string]any{"api_key": "$secrets.prod.key"}},
			},
		}
		if _, err := client.Agents.Create(context.Background(), AgentCreate{AgentName: "Blank", Pipeline: badPipe}); !errors.Is(err, ErrValidation) {
			t.Fatalf("blank vendor %q should fail validation, got %v", blank, err)
		}
	}
	if calls != 2 {
		t.Fatalf("expected 2 HTTP calls, got %d", calls)
	}
}

func managedStage(vendor string) map[string]any {
	return map[string]any{"vendor": vendor, "credential": map[string]any{"mode": "managed"}}
}

func TestCascadedPipelineRequiresLLMAndTTS(t *testing.T) {
	calls := 0
	c := NewClient("app", option.WithToken("t"), option.WithHTTPClient(httpFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return reply(200, `{"agent_id":"a1"}`, http.Header{"ETag": {`"1"`}}), nil
	})))
	ctx := context.Background()
	for missing, p := range map[string]*Pipeline{
		"llm": {Mode: "cascaded", TTS: managedStage("minimax")},
		"tts": {Mode: "cascaded", LLM: managedStage("openai")},
	} {
		_, createErr := c.Agents.Create(ctx, AgentCreate{AgentName: "a", Pipeline: p})
		_, startErr := c.Sessions.StartEphemeral(ctx, SessionStartEphemeralRequest{Agent: EphemeralAgent{Pipeline: p}, Transport: SessionTransport{Type: "rtc", Channel: "room", SubscribeUIDs: []string{"1"}}})
		for _, err := range []error{createErr, startErr} {
			if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "required "+missing+" stage") {
				t.Errorf("missing %s: %v", missing, err)
			}
		}
	}
	if calls != 0 {
		t.Fatalf("invalid pipelines reached the API: %d", calls)
	}
	// An update sends only what changes.
	if _, err := c.Agents.Update(ctx, "a1", `"1"`, AgentPatch{"pipeline": map[string]any{"mode": "cascaded", "tts": map[string]any{"params": map[string]any{"speed": 1}}}}); err != nil || calls != 1 {
		t.Fatalf("partial update: %v calls=%d", err, calls)
	}
}
