package agentkit

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v3"
	"github.com/AgoraIO/agora-agents-go/v3/option"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

type lifecycleReply struct {
	code int
	body string
	err  error
}

// lifecycleAPI answers each kind of request from its own queue and records the order.
type lifecycleAPI struct {
	mu               sync.Mutex
	start, stop, get []lifecycleReply
	calls            []string
	keys             []string
}

func (a *lifecycleAPI) Do(r *http.Request) (*http.Response, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	kind, queue := "start", &a.start
	if r.Method == http.MethodGet {
		kind, queue = "get", &a.get
	} else if strings.HasSuffix(r.URL.Path, ":stop") {
		kind, queue = "stop", &a.stop
	}
	call := kind
	if kind != "start" {
		call += " " + strings.TrimSuffix(r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:], ":stop")
	} else {
		a.keys = append(a.keys, r.Header.Get("Idempotency-Key"))
	}
	a.calls = append(a.calls, call)
	if len(*queue) == 0 {
		return nil, errors.New("unexpected " + call)
	}
	next := (*queue)[0]
	*queue = (*queue)[1:]
	if next.err != nil {
		return nil, next.err
	}
	return v3Reply(next.code, next.body, ""), nil
}

func session(id, status string) lifecycleReply {
	return lifecycleReply{code: 200, body: `{"agent_session_id":"` + id + `","status":"` + status + `","create_ts":1}`}
}

func rejected(code int, reason string) lifecycleReply {
	return lifecycleReply{code: code, body: `{"detail":"rejected","reason":"` + reason + `"}`}
}

var offline = lifecycleReply{err: errors.New("connection reset")}

func rtcSession(t *testing.T, api *lifecycleAPI) *AgentSession {
	t.Helper()
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: api})
	return (&SavedAgent{ID: "saved", client: client}).CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}})
}

func phoneSession(t *testing.T, api *lifecycleAPI, key string) *AgentSession {
	t.Helper()
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", CustomerID: "id", CustomerSecret: "secret", HTTPClient: api})
	s := rtcSession(t, api)
	s.v3Sessions = client.Sessions
	s.telephony = &platform.SessionTransport{Type: "telephony", From: "11111111-1111-4111-8111-111111111111", To: "+14155550100"}
	s.idempotencyKey = key
	return s
}

func mustStart(t *testing.T, s *AgentSession) {
	t.Helper()
	if _, err := s.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func wantCalls(t *testing.T, api *lifecycleAPI, want ...string) {
	t.Helper()
	if got := strings.Join(api.calls, ", "); got != strings.Join(want, ", ") {
		t.Fatalf("requests = %s; want %s", got, strings.Join(want, ", "))
	}
}

func TestStopFollowsTheAPI(t *testing.T) {
	for _, tt := range []struct {
		name   string
		reply  lifecycleReply
		status AgentSessionLifecycle
		failed bool
	}{
		{"accepted", session("one", "stopping"), StatusStopping, false},
		{"already stopped in response", session("one", "stopped"), StatusStopped, false},
		{"not found", rejected(404, "TaskNotFound"), StatusStopped, false},
		{"not running", rejected(409, "TaskNotRunning"), StatusStopped, false},
		{"already stopping", rejected(409, "TaskConflict"), StatusStopping, false},
		{"unknown route", rejected(404, "NotFound"), StatusError, true},
		{"timeout", rejected(504, "TaskOperationTimeout"), StatusError, true},
		{"rate limit", rejected(429, "ConcurrencyLimitExceeded"), StatusError, true},
		{"connection", offline, StatusError, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			api := &lifecycleAPI{start: []lifecycleReply{session("one", "starting")}, stop: []lifecycleReply{tt.reply, session("one", "stopping")}}
			s := rtcSession(t, api)
			stopped, failed := 0, 0
			s.On("stopped", func(any) { stopped++ })
			s.On("error", func(any) { failed++ })
			mustStart(t, s)
			err := s.Stop(context.Background())
			if (err != nil) != tt.failed || s.Status() != tt.status || s.ID() != "one" {
				t.Fatalf("err=%v status=%s id=%q", err, s.Status(), s.ID())
			}
			if (stopped == 1) == tt.failed || (failed == 1) != tt.failed {
				t.Fatalf("events: stopped=%d error=%d", stopped, failed)
			}
			// Only a confirmed end blocks another stop.
			err = s.Stop(context.Background())
			if ended := tt.status == StatusStopped; ended != (err != nil) {
				t.Fatalf("second stop: %v", err)
			}
		})
	}
}

func TestStopAgentTreatsEndedSessionsAsSuccess(t *testing.T) {
	for _, tt := range []struct {
		reply  lifecycleReply
		failed bool
	}{
		{rejected(404, "TaskNotFound"), false},
		{rejected(409, "TaskNotRunning"), false},
		{rejected(409, "TaskConflict"), false},
		{rejected(404, "NotFound"), true},
		{rejected(504, "TaskOperationTimeout"), true},
	} {
		api := &lifecycleAPI{stop: []lifecycleReply{tt.reply}}
		client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: api})
		if err := client.StopAgent(context.Background(), "one"); (err != nil) != tt.failed {
			t.Fatalf("%s: %v", tt.reply.body, err)
		}
	}
}

func TestStartAfterUncertainStopChecksPreviousSession(t *testing.T) {
	unavailable := []lifecycleReply{offline, offline, offline}
	for _, tt := range []struct {
		name       string
		stop       lifecycleReply
		get        []lifecycleReply
		rtc, phone bool // whether the new start proceeds
	}{
		{"ended", session("one", "stopping"), []lifecycleReply{session("one", "stopped")}, true, true},
		{"failed", rejected(504, "TaskOperationTimeout"), []lifecycleReply{session("one", "failed")}, true, true},
		{"gone", offline, []lifecycleReply{rejected(404, "TaskNotFound")}, true, true},
		{"still stopping", session("one", "stopping"), []lifecycleReply{session("one", "stopping")}, false, false},
		{"not running yet", offline, []lifecycleReply{session("one", "idle")}, false, false},
		{"still running", offline, []lifecycleReply{session("one", "running")}, false, false},
		{"lookup failed", offline, unavailable, true, false},
	} {
		for _, phone := range []bool{false, true} {
			name, want := tt.name+"/rtc", tt.rtc
			if phone {
				name, want = tt.name+"/phone", tt.phone
			}
			t.Run(name, func(t *testing.T) {
				api := &lifecycleAPI{
					start: []lifecycleReply{session("one", "running"), session("two", "running")},
					stop:  []lifecycleReply{tt.stop, session("one", "stopping")},
					get:   append([]lifecycleReply(nil), tt.get...),
				}
				s := rtcSession(t, api)
				if phone {
					s = phoneSession(t, api, "")
				}
				mustStart(t, s)
				_ = s.Stop(context.Background())
				id, err := s.Start(context.Background())
				if want {
					if err != nil || id != "two" || s.ID() != "two" || s.Status() != StatusRunning {
						t.Fatalf("start: id=%q err=%v status=%s", id, err, s.Status())
					}
					return
				}
				if !errors.Is(err, platform.ErrValidation) || !strings.Contains(err.Error(), "one") || s.ID() != "one" || len(api.keys) != 1 {
					t.Fatalf("start: err=%v id=%q starts=%d", err, s.ID(), len(api.keys))
				}
				if err := s.Stop(context.Background()); err != nil {
					t.Fatalf("stop must still reach the session: %v", err)
				}
			})
		}
	}
}

func TestStartAfterConfirmedEndSendsNoLookup(t *testing.T) {
	api := &lifecycleAPI{start: []lifecycleReply{session("one", "running"), session("two", "running")}, stop: []lifecycleReply{session("one", "stopped")}}
	s := rtcSession(t, api)
	mustStart(t, s)
	if err := s.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	mustStart(t, s)
	wantCalls(t, api, "start", "stop one", "start")
}

func TestFailedRestartKeepsPreviousSession(t *testing.T) {
	api := &lifecycleAPI{
		start: []lifecycleReply{session("one", "running"), rejected(409, "TaskConflict")},
		stop:  []lifecycleReply{offline, session("one", "stopping")},
		get:   []lifecycleReply{offline, offline, offline},
	}
	s := rtcSession(t, api)
	mustStart(t, s)
	_ = s.Stop(context.Background())
	if _, err := s.Start(context.Background()); err == nil || s.ID() != "one" {
		t.Fatalf("restart: err=%v id=%q", err, s.ID())
	}
	if err := s.Stop(context.Background()); err != nil || api.calls[len(api.calls)-1] != "stop one" {
		t.Fatalf("stop: %v %v", err, api.calls)
	}
}

func TestNewHandleIsNotBlockedByAnotherSession(t *testing.T) {
	api := &lifecycleAPI{start: []lifecycleReply{session("one", "running"), session("two", "running")}, stop: []lifecycleReply{offline}}
	first := rtcSession(t, api)
	mustStart(t, first)
	_ = first.Stop(context.Background())
	mustStart(t, rtcSession(t, api))
	wantCalls(t, api, "start", "stop one", "start")
}

func TestAmbiguousFirstStart(t *testing.T) {
	for _, failure := range []lifecycleReply{offline, rejected(504, "TaskOperationTimeout")} {
		api := &lifecycleAPI{start: []lifecycleReply{failure, session("one", "running")}}
		s := rtcSession(t, api)
		_, _ = s.Start(context.Background())
		mustStart(t, s)

		api = &lifecycleAPI{start: []lifecycleReply{failure, session("one", "running")}}
		s = phoneSession(t, api, "")
		_, _ = s.Start(context.Background())
		if _, err := s.Start(context.Background()); !errors.Is(err, platform.ErrValidation) || len(api.keys) != 1 {
			t.Fatalf("phone redialed: err=%v starts=%d", err, len(api.keys))
		}

		api = &lifecycleAPI{start: []lifecycleReply{failure, session("one", "running")}}
		s = phoneSession(t, api, "call-1")
		_, _ = s.Start(context.Background())
		mustStart(t, s)
		if strings.Join(api.keys, ",") != "call-1,call-1" {
			t.Fatalf("keys = %v", api.keys)
		}
	}
	// A definite rejection placed no call.
	api := &lifecycleAPI{start: []lifecycleReply{rejected(429, "ConcurrencyLimitExceeded"), session("one", "running")}}
	s := phoneSession(t, api, "")
	_, _ = s.Start(context.Background())
	mustStart(t, s)
}

func TestStartResponseStatus(t *testing.T) {
	api := &lifecycleAPI{start: []lifecycleReply{session("one", "queued")}, stop: []lifecycleReply{session("one", "stopping")}}
	s := rtcSession(t, api)
	mustStart(t, s)
	if s.ID() != "one" || s.Status() != "queued" {
		t.Fatalf("id=%q status=%q", s.ID(), s.Status())
	}
	if _, err := s.Start(context.Background()); err == nil || len(api.keys) != 1 {
		t.Fatal("restarted a session with an unknown status")
	}
	if err := s.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}

	api = &lifecycleAPI{start: []lifecycleReply{session("one", "failed"), session("two", "running")}}
	s = rtcSession(t, api)
	mustStart(t, s)
	if s.ID() != "one" || s.Status() != StatusError || s.Stop(context.Background()) == nil {
		t.Fatalf("id=%q status=%q", s.ID(), s.Status())
	}
	mustStart(t, s)
	wantCalls(t, api, "start", "start")
}

func TestServerIdleIsStarting(t *testing.T) {
	api := &lifecycleAPI{start: []lifecycleReply{session("one", "idle")}, stop: []lifecycleReply{session("one", "stopping")}, get: []lifecycleReply{session("one", "IDLE"), session("one", "idle")}}
	s := rtcSession(t, api)
	if s.Status() != StatusIdle || s.Stop(context.Background()) == nil {
		t.Fatalf("new handle: status=%s", s.Status())
	}
	mustStart(t, s)
	if s.ID() != "one" || s.Status() != StatusStarting {
		t.Fatalf("id=%q status=%s", s.ID(), s.Status())
	}
	if _, err := s.Start(context.Background()); !errors.Is(err, platform.ErrValidation) {
		t.Fatalf("second start: %v", err)
	}
	if _, err := s.GetInfo(context.Background()); err != nil || s.Status() != StatusStarting {
		t.Fatalf("err=%v status=%s", err, s.Status())
	}
	retrieved, err := GetAgentSession(context.Background(), &AgoraClient{Sessions: s.v3Sessions}, "one")
	if err != nil || retrieved.Status() != StatusStarting {
		t.Fatalf("retrieved: %v %v", retrieved, err)
	}
	if err := s.Stop(context.Background()); err != nil || s.Status() != StatusStopping {
		t.Fatalf("err=%v status=%s", err, s.Status())
	}
	wantCalls(t, api, "start", "get one", "get one", "stop one")
}

func TestActionsWhileStarting(t *testing.T) {
	ctx := context.Background()
	token := "renewed"
	actions := map[string]func(*AgentSession) error{
		"POST one:speak": func(s *AgentSession) error { return s.Say(ctx, "Hi", nil, nil) },
		"POST one:inject": func(s *AgentSession) error {
			_, err := s.Inject(ctx, platform.InjectActionRequest{Messages: []platform.InjectMessage{{Role: "user", Content: "Hi"}}})
			return err
		},
		"POST one:interrupt": func(s *AgentSession) error { return s.Interrupt(ctx) },
		"PATCH one":          func(s *AgentSession) error { return s.Update(ctx, &Agora.UpdateAgentsRequestProperties{Token: &token}) },
	}
	for want, act := range actions {
		for _, ready := range []bool{true, false} {
			var got string
			client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
				if strings.HasSuffix(r.URL.Path, "/sessions") {
					return v3Reply(201, session("one", "idle").body, ""), nil
				}
				got = r.Method + " " + r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
				if !ready {
					return v3Reply(409, rejected(409, "TaskNotRunning").body, ""), nil
				}
				return v3Reply(200, session("one", "idle").body, ""), nil
			})})
			s := (&SavedAgent{ID: "saved", client: client}).CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}})
			if err := act(s); !errors.Is(err, platform.ErrValidation) || got != "" {
				t.Fatalf("%s before start: %v", want, err)
			}
			mustStart(t, s)
			err := act(s)
			var apiErr *platform.APIError
			if got != want || ready && err != nil || !ready && (!errors.As(err, &apiErr) || apiErr.Reason != "TaskNotRunning") {
				t.Fatalf("%s ready=%v: request=%q err=%v", want, ready, got, err)
			}
			if s.Status() != StatusStarting {
				t.Fatalf("status = %s", s.Status())
			}
		}
	}
}

func TestSessionUIDsAreStrings(t *testing.T) {
	for _, uids := range [][]string{{"1002", "1001"}, {"agent-bot", "user-1"}} {
		var transport map[string]any
		client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
			var body struct{ Transport map[string]any }
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			transport = body.Transport
			return v3Reply(201, session("one", "running").body, ""), nil
		})})
		mustStart(t, (&SavedAgent{ID: "saved", client: client}).CreateSession(CreateSessionOptions{Channel: "room", AgentUID: uids[0], RemoteUIDs: uids[1:]}))
		subscribers, _ := transport["subscribe_uids"].([]any)
		if transport["uid"] != uids[0] || len(subscribers) != 1 || subscribers[0] != uids[1] {
			t.Fatalf("transport = %v", transport)
		}
	}
}

func TestConcurrentStartAndStop(t *testing.T) {
	var mu sync.Mutex
	active, starts := 0, 0
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		defer mu.Unlock()
		status := "stopped"
		switch {
		case r.Method == http.MethodGet:
			if active > 0 {
				status = "running"
			}
		case strings.HasSuffix(r.URL.Path, ":stop"):
			active--
		default:
			starts++
			active++
			status = "running"
			if active > 1 {
				t.Error("started while the previous session was active")
			}
		}
		return v3Reply(200, session("one", status).body, ""), nil
	})})
	s := (&SavedAgent{ID: "saved", client: client}).CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}})
	var wg sync.WaitGroup
	for range [8]int{} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range [20]int{} {
				_, _ = s.Start(context.Background())
				_, _ = s.GetInfo(context.Background())
				_ = s.Stop(context.Background())
				_, _ = s.Status(), s.ID()
			}
		}()
	}
	wg.Wait()
	if starts == 0 || active < 0 || active > 1 {
		t.Fatalf("starts=%d active=%d", starts, active)
	}
}
