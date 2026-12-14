package vendors_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v2/agentkit"
	"github.com/AgoraIO/agora-agents-go/v2/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v2/option"
)

type aliasRecorder struct {
	requests []*http.Request
	bodies   [][]byte
}

func (r *aliasRecorder) Do(req *http.Request) (*http.Response, error) {
	body, _ := io.ReadAll(req.Body)
	r.requests = append(r.requests, req.Clone(req.Context()))
	r.bodies = append(r.bodies, body)
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"agent_id":"agent-1"}`)),
		Header:     make(http.Header),
	}, nil
}

// startAliasSession starts a session for model and returns the start request
// and its body with the time-dependent token removed.
func startAliasSession(t *testing.T, model string) (*http.Request, map[string]interface{}) {
	t.Helper()
	rec := &aliasRecorder{}
	client := agentkit.NewAgoraClient(agentkit.AgoraClientOptions{
		Area:           option.AreaUS,
		AppID:          "81190c52971d4004b7244bdcd93e2f34",
		AppCertificate: "0123456789abcdef0123456789abcdef",
		HTTPClient:     rec,
	})
	session := agentkit.NewAgent(client).
		WithGreeting("Hello").
		WithMllm(vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "fake-key", Model: model, Instructions: "Be brief."})).
		CreateSession(agentkit.CreateSessionOptions{Name: "alias-test", Channel: "c", AgentUID: "1", RemoteUIDs: []string{"100"}})
	if _, err := session.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.bodies[0], &body); err != nil {
		t.Fatal(err)
	}
	delete(body["properties"].(map[string]interface{}), "token")
	return rec.requests[0], body
}

// TestGeminiLiveModelAliasRoutesAndBuildsLikeItsTarget registers a future
// public name as an alias of an preview model and proves the alias resolves to
// the same table row: same route, same header, same body except params.model.
func TestGeminiLiveModelAliasRoutesAndBuildsLikeItsTarget(t *testing.T) {
	const alias = "gemini-live-public-name"
	if vendors.IsGeminiLivePreviewModel(alias) {
		t.Fatal("alias is routed before it is registered")
	}
	vendors.AddGeminiLiveModelAliasForTest(t, alias, vendors.GeminiLiveModel4Live)
	if !vendors.IsGeminiLivePreviewModel(alias) {
		t.Fatal("registered alias is not an preview model")
	}

	targetConfig := vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "k", Model: vendors.GeminiLiveModel4Live}).ToConfig()
	aliasConfig := vendors.NewGeminiLive(vendors.GeminiLiveOptions{APIKey: "k", Model: alias}).ToConfig()
	if got := aliasConfig["params"].(map[string]interface{})["model"]; got != alias {
		t.Fatalf("alias params.model = %v, want it sent as written", got)
	}
	aliasConfig["params"].(map[string]interface{})["model"] = vendors.GeminiLiveModel4Live
	if !reflect.DeepEqual(aliasConfig, targetConfig) {
		t.Fatalf("alias config = %#v, want %#v", aliasConfig, targetConfig)
	}

	targetReq, targetBody := startAliasSession(t, vendors.GeminiLiveModel4Live)
	aliasReq, aliasBody := startAliasSession(t, alias)
	if aliasReq.URL.String() != targetReq.URL.String() || !strings.HasPrefix(aliasReq.URL.String(), agentkit.PreviewAPIBaseURL+"/") {
		t.Fatalf("alias start used %s, target used %s", aliasReq.URL, targetReq.URL)
	}
	if got := aliasReq.Header.Get(agentkit.PreviewFeatureHeader); got != agentkit.PreviewFeatureGemini {
		t.Fatalf("alias %s = %q", agentkit.PreviewFeatureHeader, got)
	}
	aliasBody["properties"].(map[string]interface{})["mllm"].(map[string]interface{})["params"].(map[string]interface{})["model"] = vendors.GeminiLiveModel4Live
	if !reflect.DeepEqual(aliasBody, targetBody) {
		t.Fatalf("alias body = %#v, want %#v", aliasBody, targetBody)
	}
}
