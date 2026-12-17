package agentkit

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
	"github.com/AgoraIO/agora-agents-go/v2/option"
)

func TestGetAgentSession(t *testing.T) {
	for status, expected := range map[string]AgentSessionLifecycle{
		"RUNNING": StatusRunning,
		"STOPPED": StatusStopped,
		"FAILED":  StatusError,
		"missing": StatusIdle,
	} {
		t.Run(status, func(t *testing.T) {
			var calls []string
			client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
				calls = append(calls, r.Method+" "+r.URL.Path)
				if status == "missing" {
					return v3Reply(404, `{"reason":"TaskNotFound","detail":"unknown session"}`, ""), nil
				}
				return v3Reply(200, `{"agent_session_id":"run","status":"`+status+`","create_ts":1}`, ""), nil
			})})
			ctx := context.Background()
			s, err := GetAgentSession(ctx, client, "run")
			if status == "missing" {
				if err == nil || s != nil {
					t.Fatal("expected lookup failure")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if s.ID() != "run" || s.Status() != expected {
				t.Fatal(s.ID(), s.Status())
			}
			token := "renewed"
			patch := &Agora.UpdateAgentsRequestProperties{Token: &token}
			path := "/conversational-ai/v1/projects/app/sessions/run"
			if expected == StatusRunning {
				if err := s.Update(ctx, patch); err != nil {
					t.Fatal(err)
				}
				if err := s.Stop(ctx); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(calls, []string{"GET " + path, "PATCH " + path, "POST " + path + "/stop"}) {
					t.Fatal(calls)
				}
			} else {
				if _, err := s.Start(ctx); err == nil || s.Stop(ctx) == nil || s.Update(ctx, patch) == nil || len(calls) != 1 {
					t.Fatal(calls)
				}
				if _, err := s.GetInfo(ctx); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
