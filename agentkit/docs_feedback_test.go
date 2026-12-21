package agentkit

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/option"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

func TestPlatformProviderMappingsFromDocs(t *testing.T) {
	ref := SecretRef("models", "key")
	for _, tc := range []struct {
		name   string
		config map[string]interface{}
		field  string
	}{
		{"deepgram", vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{APIKey: ref, Model: "nova-3", Language: "fr"}).ToConfig(), "api_key"},
		{"speechmatics", map[string]interface{}{"vendor": "speechmatics", "params": map[string]interface{}{"key": ref, "uri": "wss://speech.example", "language": "de"}}, "key"},
		{"assemblyai", map[string]interface{}{"vendor": "assemblyai", "params": map[string]interface{}{"api_key": ref, "ws_url": "wss://assembly.example"}}, "api_key"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, bad := convertModule("asr", tc.config)
			if len(bad) > 0 {
				t.Fatal(bad)
			}
			fields := got["credential"].(map[string]any)["fields"].(map[string]string)
			if fields[tc.field] != ref {
				t.Fatal(fields)
			}
			params, _ := got["params"].(map[string]any)
			if _, ok := params["language"]; ok && tc.name == "deepgram" {
				t.Fatal("duplicate language")
			}
			if tc.name == "deepgram" && got["language"] != "fr" {
				t.Fatal(got)
			}
			if tc.name != "deepgram" && got["url"] == nil {
				t.Fatal("endpoint missing", got)
			}
		})
	}
	got, bad := convertModule("asr", vendors.NewAresSTT(vendors.AresSTTOptions{Keywords: []string{"Agora"}}).ToConfig())
	if len(bad) > 0 || got["language"] != "en-US" {
		t.Fatal(got, bad)
	}
	if got["params"].(map[string]any)["keywords"].([]string)[0] != "Agora" {
		t.Fatal(got)
	}
	for _, endpoint := range []string{"", "https://gemini.example/generate?other=value&key=old"} {
		got, bad := convertModule("llm", vendors.NewGemini(vendors.GeminiOptions{APIKey: ref, Model: "gemini-model", URL: endpoint}).ToConfig())
		if len(bad) > 0 {
			t.Fatal(bad)
		}
		if got["credential"].(map[string]any)["fields"].(map[string]string)["api_key"] != ref {
			t.Fatal(got)
		}
		if strings.Contains(got["url"].(string), "key=") || strings.Contains(got["url"].(string), "secrets") {
			t.Fatal("key leaked into URL", got)
		}
	}
	got, bad = convertModule("avatar", map[string]interface{}{"vendor": "heygen", "params": map[string]interface{}{"api_key": ref}})
	if len(bad) > 0 || got["vendor"] != "liveavatar" {
		t.Fatal(got, bad)
	}
	managed, bad := convertModule("llm", vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-5.6-luna"}).ToConfig())
	if len(bad) > 0 || managed["vendor"] != "openai" || managed["credential"].(map[string]any)["mode"] != "managed" {
		t.Fatal(managed, bad)
	}
	bedrock, bad := convertModule("llm", vendors.NewAmazonBedrock(vendors.AmazonBedrockOptions{APIKey: ref, Region: "us-east-1", Model: "model"}).ToConfig())
	if len(bad) > 0 || bedrock["vendor"] != "amazon" || bedrock["credential"].(map[string]any)["fields"].(map[string]string)["api_key"] != ref {
		t.Fatal(bedrock, bad)
	}
}

func TestMiniMaxOptionsMergeWithoutMutation(t *testing.T) {
	extra := map[string]interface{}{"voice_setting": map[string]interface{}{"voice_id": "old", "speed": 0.8, "custom": true}, "audio_setting": map[string]interface{}{"format": "pcm"}}
	config := vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{Model: "speech-2.8-turbo", VoiceID: "new", Speed: Float64(1.2), SampleRate: Int(24000), AdditionalParams: extra}).ToConfig()
	got, bad := convertModule("tts", config)
	if len(bad) > 0 {
		t.Fatal(bad)
	}
	params := got["params"].(map[string]any)
	voice := params["voice_setting"].(map[string]any)
	if voice["voice_id"] != "new" || voice["speed"] != 1.2 || voice["custom"] != true {
		t.Fatal(voice)
	}
	if extra["voice_setting"].(map[string]any)["voice_id"] != "old" {
		t.Fatal("mutated input")
	}
	audio := params["audio_setting"].(map[string]any)
	if audio["format"] != "pcm" || audio["sample_rate"] != 24000 {
		t.Fatal(audio)
	}
	minimal, _ := convertModule("tts", vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{Model: "speech-2.8-turbo"}).ToConfig())
	if minimal["params"].(map[string]any)["voice_setting"].(map[string]any)["speed"] != 1.0 {
		t.Fatal(minimal)
	}
}

func TestGracefulStopOptions(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input *GracefulStopOptions
		want  string
	}{
		{"omitted", nil, "null"},
		{"empty", &GracefulStopOptions{}, `{"enabled":true}`},
		{"timeout", &GracefulStopOptions{TimeoutMS: Int(0)}, `{"enabled":true,"timeout_ms":0}`},
		{"enabled", &GracefulStopOptions{Enabled: Bool(true)}, `{"enabled":true}`},
		{"disabled", &GracefulStopOptions{Enabled: Bool(false), TimeoutMS: Int(5000)}, `{"enabled":false,"timeout_ms":5000}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stop := resolveGracefulStop(tc.input)
			if tc.input != nil && tc.input.TimeoutMS != nil {
				*tc.input.TimeoutMS = 123
			}
			got, err := json.Marshal(stop)
			if err != nil || string(got) != tc.want {
				t.Fatalf("got %s, %v want %s", got, err, tc.want)
			}
		})
	}
}

func TestInlineAndSavedSessionsAfterSave(t *testing.T) {
	var paths []string
	var bodies []map[string]any
	httpClient := v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		if id, secret, ok := r.BasicAuth(); !ok || id != "id" || secret != "secret" {
			t.Fatal("expected Basic authentication")
		}
		if strings.HasSuffix(r.URL.Path, "/agents") {
			return v3Reply(201, `{"agent_id":"saved","agent_name":"Support","create_ts":1,"update_ts":1}`, "e1"), nil
		}
		paths = append(paths, r.URL.Path)
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		bodies = append(bodies, body)
		return v3Reply(200, `{"agent_session_id":"session","status":"RUNNING"}`, ""), nil
	})
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", CustomerID: "id", CustomerSecret: "secret", HTTPClient: httpClient})
	config := NewAgent(client).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-5.6-luna"}))
	saved, err := config.Save(context.Background(), SaveOptions{Name: "Support"})
	if err != nil {
		t.Fatal(err)
	}
	encryption := &RTCEncryption{Mode: "aes_128_gcm", Key: "key"}
	if _, err := config.CreateSession(CreateSessionOptions{
		Channel: "room", RemoteUIDs: []string{"2"}, AudioScenario: AudioScenarioChorus, Encryption: encryption,
		Geofence: &SessionGeofence{Area: GeofenceAreaEurope},
	}).Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	policy := &CallPolicy{EndCall: &EndCallPolicy{OnUserRequest: true}}
	call := config.Call(CallOptions{CreateSessionOptions: CreateSessionOptions{GracefulStop: &GracefulStopOptions{Enabled: Bool(false)}, DataPolicy: &SessionDataPolicy{Retention: "none"}, Labels: Labels{"team": "support"}}, From: "number", To: "+12025550123", CallPolicy: policy})
	policy.EndCall.OnUserRequest = false
	if _, err := call.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := saved.CreateSession(CreateSessionOptions{Channel: "room", RemoteUIDs: []string{"2"}}).Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if bodies[0]["agent"] == nil || bodies[2]["agent_id"] != "saved" || !strings.HasSuffix(paths[2], "/sessions") {
		t.Fatal(paths)
	}
	if _, err := saved.Call(CallOptions{CreateSessionOptions: CreateSessionOptions{Labels: Labels{"team": "support"}}, From: "number", To: "+12025550123"}).Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(paths[0], "/sessions/ephemeral") || !strings.HasSuffix(paths[1], "/sessions/ephemeral") || !strings.HasSuffix(paths[3], "/sessions") {
		t.Fatal(paths)
	}
	if bodies[0]["transport"].(map[string]any)["encryption"].(map[string]any)["key"] != "key" {
		t.Fatal("missing RTC encryption")
	}
	if _, ok := bodies[2]["transport"].(map[string]any)["encryption"]; ok {
		t.Fatal("encryption carried over to a new session")
	}
	mixed := CallOptions{From: "number", To: "+12025550123", CreateSessionOptions: CreateSessionOptions{Encryption: encryption}}
	if _, err := saved.Call(mixed).Start(context.Background()); err == nil {
		t.Fatal("phone call accepted RTC encryption")
	}
	if bodies[0]["transport"].(map[string]any)["geofence"].(map[string]any)["area"] != "europe" {
		t.Fatal("missing RTC geofence")
	}
	if _, ok := bodies[0]["agent"].(map[string]any)["geofence"]; ok {
		t.Fatal("geofence in agent")
	}
	if _, ok := bodies[2]["transport"].(map[string]any)["geofence"]; ok {
		t.Fatal("unexpected geofence")
	}
	mixed.Encryption = nil
	mixed.Geofence = &SessionGeofence{Area: GeofenceAreaEurope}
	if _, err := saved.Call(mixed).Start(context.Background()); err == nil {
		t.Fatal("phone call accepted RTC geofence")
	}
	if bodies[0]["transport"].(map[string]any)["audio_scenario"] != AudioScenarioChorus {
		t.Fatal(bodies[0])
	}
	if _, ok := bodies[2]["transport"].(map[string]any)["audio_scenario"]; ok {
		t.Fatal("unexpected RTC default")
	}
	if bodies[1]["lifecycle"].(map[string]any)["graceful_stop"].(map[string]any)["enabled"] != false {
		t.Fatal("explicit false lost")
	}
	for _, i := range []int{0, 2, 3} {
		if _, ok := bodies[i]["data_policy"]; ok {
			t.Fatal("unexpected retention override")
		}
	}
	if bodies[1]["data_policy"].(map[string]any)["retention"] != "none" {
		t.Fatal("missing explicit retention")
	}
	for _, i := range []int{1, 3} {
		if bodies[i]["labels"].(map[string]any)["team"] != "support" {
			t.Fatal(bodies[i])
		}
	}
	if _, ok := bodies[2]["labels"]; ok {
		t.Fatal("labels leaked to next session")
	}
	transport := bodies[1]["transport"].(map[string]any)
	if transport["type"] != "telephony" || transport["from"] != "number" {
		t.Fatal(transport)
	}
	if _, ok := transport["channel"]; ok {
		t.Fatal(transport)
	}
	if transport["call_policy"].(map[string]any)["end_call"].(map[string]any)["on_user_request"] != true {
		t.Fatal("call policy not snapshotted")
	}
	if _, err := config.Call(CallOptions{From: "number", To: "+12025550123", CreateSessionOptions: CreateSessionOptions{Channel: "bad"}}).Start(context.Background()); err == nil {
		t.Fatal("mixed transport accepted")
	}
}

func TestPlatformTokenGenerationOnlyWithExplicitUID(t *testing.T) {
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: strings.Repeat("a", 32), AppCertificate: strings.Repeat("b", 32), Token: "rest"})
	saved := &SavedAgent{ID: "saved", client: client}
	for _, uid := range []string{"", "0", "1", "agent-name"} {
		session := saved.CreateSession(CreateSessionOptions{Channel: "room", AgentUID: uid, RemoteUIDs: []string{"2"}, IdempotencyKey: "retry"})
		transport, _, _, err := session.v3StartRequestParts()
		if err != nil {
			t.Fatal(err)
		}
		if (uid == "" || uid == "0") != (transport.Token == "") {
			t.Fatal(uid, transport.Token)
		}
		again, _, _, err := session.v3StartRequestParts()
		if err != nil || again.Token != transport.Token {
			t.Fatal("retry token changed")
		}
	}
}

func TestInboundEndCallPolicy(t *testing.T) {
	calls := 0
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", CustomerID: "id", CustomerSecret: "secret", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method == "GET" {
			return v3Reply(200, `{"number_id":"number","number":"+12025550123"}`, "etag"), nil
		}
		var b map[string]any
		json.NewDecoder(r.Body).Decode(&b)
		p := b["inbound"].(map[string]any)["call_policy"].(map[string]any)["end_call"].(map[string]any)
		// Only enabled conditions are sent; inbound numbers reject
		// on_conversation_complete and on_fax.
		if len(p) != 2 || p["on_user_request"] != true || p["on_voicemail"] != true {
			t.Fatal(p)
		}
		return v3Reply(200, `{"number_id":"number"}`, "next"), nil
	})})
	_, err := (&SavedAgent{ID: "saved", client: client}).AssignNumber(context.Background(), "number", AssignNumberOptions{CallPolicy: &InboundCallPolicy{EndCall: &InboundEndCallPolicy{OnUserRequest: true, OnVoicemail: true}}})
	if err != nil || calls != 2 {
		t.Fatal(err, calls)
	}
}

func TestSessionAnalysisAndSecretKeyMetadata(t *testing.T) {
	var response platform.Session
	if err := json.Unmarshal([]byte(`{"agent_session_id":"s","analysis":{"status":"completed","result":{"resolved":true},"complete_ts":123}}`), &response); err != nil {
		t.Fatal(err)
	}
	if response.Analysis == nil || response.Analysis.Result["resolved"] != true {
		t.Fatal(response)
	}
	var secret platform.SecretSet
	if err := json.Unmarshal([]byte(`{"name":"prod","keys":["old",{"key":"new","create_ts":1,"update_ts":2}]}`), &secret); err != nil {
		t.Fatal(err)
	}
	if secret.Keys[0].Key != "old" || secret.Keys[0].CreateTS != nil || *secret.Keys[1].UpdateTS != 2 {
		t.Fatal(secret)
	}
}

func TestInboundExplicitEmptyPolicyIsSent(t *testing.T) {
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", CustomerID: "id", CustomerSecret: "secret", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method == "GET" {
			return v3Reply(200, `{"number_id":"number"}`, "etag"), nil
		}
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		inbound := body["inbound"].(map[string]any)
		if policy, ok := inbound["call_policy"].(map[string]any); !ok || len(policy) != 0 {
			t.Fatal(body)
		}
		return v3Reply(200, `{"number_id":"number"}`, "next"), nil
	})})
	_, err := (&SavedAgent{ID: "saved", client: client}).AssignNumber(context.Background(), "number", AssignNumberOptions{CallPolicy: &InboundCallPolicy{}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestManualGeminiQueryCredentialIsPreserved(t *testing.T) {
	got, bad := convertModule("llm", map[string]any{"vendor": "gemini", "url": "https://gemini.example?key=%24secrets.prod.gemini&alt=sse"})
	if len(bad) > 0 || got["credential"].(map[string]any)["fields"].(map[string]string)["api_key"] != "$secrets.prod.gemini" || strings.Contains(got["url"].(string), "key=") {
		t.Fatal(got, bad)
	}
}
func TestUnkeyedPlatformSessionRefreshesGeneratedToken(t *testing.T) {
	var tokens []string
	fail := false
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: strings.Repeat("a", 32), AppCertificate: strings.Repeat("b", 32), Token: "rest", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		tokens = append(tokens, body["transport"].(map[string]any)["token"].(string))
		if fail {
			return v3Reply(500, `{"reason":"failure"}`, ""), nil
		}
		return v3Reply(200, `{"agent_session_id":"s","status":"RUNNING"}`, ""), nil
	})})
	session := (&SavedAgent{ID: "saved", client: client}).CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}})
	session.token = "old-generated"
	session.generatedRTCToken = true
	session.refreshRTCToken = true
	if _, err := session.Start(context.Background()); err != nil || tokens[0] == "old-generated" {
		t.Fatal(tokens, err)
	}
	session.status, session.v3Ended = StatusStopped, true
	fail = true
	if _, err := session.Start(context.Background()); err == nil {
		t.Fatal("expected failure")
	}
	if _, err := session.Start(context.Background()); err == nil {
		t.Fatal("expected retry failure")
	}
	if tokens[1] != tokens[2] {
		t.Fatal("failed retry changed token")
	}
	session.token = "explicit"
	session.generatedRTCToken = false
	if _, err := session.Start(context.Background()); err == nil || tokens[3] != "explicit" {
		t.Fatal(tokens, err)
	}
}

func TestPhoneCallsRequireBasicCredentials(t *testing.T) {
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: strings.Repeat("a", 32), AppCertificate: strings.Repeat("b", 32), HTTPClient: v3HTTPFunc(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected HTTP request"); return nil, nil })})
	opts := CallOptions{From: "12345678-1234-1234-1234-123456789abc", To: "+12025550123"}
	for _, session := range []*AgentSession{NewAgent(client).Call(opts), (&SavedAgent{ID: "saved", client: client}).Call(opts)} {
		if _, err := session.Start(context.Background()); err == nil || !strings.Contains(err.Error(), "CustomerID and CustomerSecret") {
			t.Fatal(err)
		}
	}
}
