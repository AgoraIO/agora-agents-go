package agentkit

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v3/core"
	"github.com/AgoraIO/agora-agents-go/v3/option"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

func TestHostFollowsArea(t *testing.T) {
	const global, gateway = "agents.api.agora.io", "gateway.example.test"
	for _, tt := range []struct {
		name                string
		area                option.Area
		explicit, env, host string
	}{
		{"unset", option.AreaUnknown, "", "", global},
		{"US", option.AreaUS, "", "", global},
		{"EU", option.AreaEU, "", "", global},
		{"AP", option.AreaAP, "", "", global},
		{"CN", option.AreaCN, "", "", ""},
		{"CN blank", option.AreaCN, " ", " ", ""},
		{"CN option", option.AreaCN, "https://" + gateway, "", gateway},
		{"CN env", option.AreaCN, "", "https://" + gateway, gateway},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("AGORA_AGENTS_V3_BASE_URL", tt.env)
			var hosts []string
			transport := v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
				hosts = append(hosts, r.URL.Host)
				return v3Reply(200, `{"agent_id":"a1","agent_name":"a","agent_session_id":"s1","status":"running","create_ts":1,"data":{"list":[],"count":0}}`, `"1"`), nil
			})
			client := NewAgoraClient(AgoraClientOptions{Area: tt.area, AppID: "app", CustomerID: "id", CustomerSecret: "secret", HTTPClient: transport, V3: &V3Options{BaseURL: tt.explicit}})
			// The low-level client follows the same rule, whatever the option order.
			lowOptions := []option.RequestOption{option.WithBaseURL(tt.explicit), option.WithHTTPClient(transport), option.WithToken("token")}
			if tt.area != option.AreaUnknown {
				lowOptions = append(lowOptions, option.WithArea(tt.area))
			}
			low := platform.NewClient("app", lowOptions...)
			ctx := context.Background()
			agent := NewAgent(client).WithLlm(managedLLM()).WithTts(managedTTS())
			room := CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}}
			operations := map[string]func() error{
				"save":      func() error { _, err := agent.Save(ctx, SaveOptions{Name: "a"}); return err },
				"load":      func() error { _, err := GetSavedAgent(ctx, client, "a1"); return err },
				"ephemeral": func() error { _, err := agent.CreateSession(room).Start(ctx); return err },
				"saved": func() error {
					_, err := (&SavedAgent{ID: "a1", client: client}).CreateSession(room).Start(ctx)
					return err
				},
				"retrieve": func() error { _, err := GetAgentSession(ctx, client, "s1"); return err },
				"stop":     func() error { return client.StopAgent(ctx, "s1") },
				"call": func() error {
					_, err := agent.Call(CallOptions{From: "11111111-1111-4111-8111-111111111111", To: "+14155550100"}).Start(ctx)
					return err
				},
				"secrets":   func() error { _, err := client.Secrets.List(ctx, platform.ListOptions{}); return err },
				"numbers":   func() error { _, err := client.Numbers.List(ctx, platform.ListOptions{}); return err },
				"campaigns": func() error { _, err := client.Campaigns.List(ctx, platform.CampaignListOptions{}); return err },
				"low-level": func() error { _, err := low.Sessions.Get(ctx, "s1"); return err },
			}
			for name, run := range operations {
				hosts = nil
				err := run()
				if tt.host == "" {
					if !errors.Is(err, platform.ErrConfiguration) || !strings.Contains(err.Error(), "isn't available in mainland China yet") || len(hosts) != 0 {
						t.Fatalf("%s: err=%v hosts=%v", name, err, hosts)
					}
				} else if err != nil || len(hosts) != 1 || hosts[0] != tt.host {
					t.Fatalf("%s: err=%v hosts=%v", name, err, hosts)
				}
			}
		})
	}
}

func TestAreaKeepsV2Routing(t *testing.T) {
	t.Setenv("AGORA_AGENTS_API_BASE_URL", "")
	if got := core.NewRequestOptions(option.WithArea(option.AreaCN)).BaseURL; got != "https://api-cn-east-1.sd-rtn.com/cn/api/conversational-ai-agent" {
		t.Fatal(got)
	}
}
