package agentkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v3"
	"github.com/AgoraIO/agora-agents-go/v3/agentkit/vendors"
	"github.com/AgoraIO/agora-agents-go/v3/option"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

type v3HTTPFunc func(*http.Request) (*http.Response, error)

func (f v3HTTPFunc) Do(r *http.Request) (*http.Response, error) { return f(r) }
func v3Reply(code int, body, etag string) *http.Response {
	h := http.Header{}
	if etag != "" {
		h.Set("ETag", etag)
	}
	return &http.Response{StatusCode: code, Header: h, Body: io.NopCloser(strings.NewReader(body))}
}

func TestSaveUpdateUsesFreshETagAndClearsStale(t *testing.T) {
	calls := 0
	httpClient := v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path != "/conversational-ai/v1/projects/app/agents/id" {
			t.Fatalf("path: %s", r.URL.Path)
		}
		switch calls {
		case 1:
			if r.Method != "GET" {
				t.Fatalf("first request: %s", r.Method)
			}
			return v3Reply(200, `{"agent_id":"id","agent_name":"Old","instructions":"old","create_ts":1,"update_ts":2,"pipeline":{"mode":"cascaded","llm":{"vendor":"openai"}}}`, "e1"), nil
		case 2:
			if r.Method != "PATCH" || r.Header.Get("If-Match") != "e1" {
				t.Fatalf("patch headers: %s %v", r.Method, r.Header)
			}
			b, _ := io.ReadAll(r.Body)
			var patch map[string]any
			if err := json.Unmarshal(b, &patch); err != nil {
				t.Fatal(err)
			}
			if _, ok := patch["pipeline"]; ok {
				t.Fatalf("omitted pipeline must not be sent as null: %s", b)
			}
			if v, ok := patch["instructions"]; !ok || v != nil {
				t.Fatalf("stale instructions not cleared: %s", b)
			}
			return v3Reply(200, `{"agent_id":"id","agent_name":"New","create_ts":1,"update_ts":3}`, "e2"), nil
		default:
			t.Fatalf("unexpected request %d", calls)
			return nil, nil
		}
	})
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: httpClient, V3: &V3Options{BaseURL: "https://stage.example"}})
	a := NewAgent(c)
	d, err := a.Save(context.Background(), SaveOptions{Name: "New", AgentID: "id"})
	if err != nil {
		t.Fatal(err)
	}
	if d.ID != "id" || d.ETag != "e2" || calls != 2 {
		t.Fatalf("saved: %#v calls=%d", d, calls)
	}
}

func TestAssignUnassignNumberRetriesOneConflict(t *testing.T) {
	calls := 0
	httpClient := v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		switch calls {
		case 1:
			if r.Method != "GET" || !strings.HasSuffix(r.URL.Path, "/numbers") {
				t.Fatalf("list: %s %s", r.Method, r.URL.Path)
			}
			return v3Reply(200, `{"data":{"count":1,"list":[{"number_id":"n1","number":"+12025550123","create_ts":1}]},"has_more":false,"next_cursor":null}`, ""), nil
		case 2, 4, 6:
			if r.Method != "GET" || !strings.HasSuffix(r.URL.Path, "/numbers/n1") {
				t.Fatalf("get: %s %s", r.Method, r.URL.Path)
			}
			etag := "e1"
			if calls == 4 {
				etag = "e2"
			}
			return v3Reply(200, `{"number_id":"n1","number":"+12025550123","create_ts":1}`, etag), nil
		case 3:
			if r.Method != "PATCH" {
				t.Fatalf("patch: %s", r.Method)
			}
			return v3Reply(412, `{"detail":"stale"}`, ""), nil
		case 5, 7:
			if calls == 5 && r.Header.Get("If-Match") != "e2" {
				t.Fatalf("retry used stale ETag: %q", r.Header.Get("If-Match"))
			}
			b, _ := io.ReadAll(r.Body)
			var body map[string]any
			json.Unmarshal(b, &body)
			in := body["inbound"].(map[string]any)
			if calls == 5 && in["agent_id"] != "a1" {
				t.Fatalf("assign: %s", b)
			}
			if calls == 7 {
				if v, ok := in["agent_id"]; !ok || v != nil {
					t.Fatalf("unassign: %s", b)
				}
			}
			if _, ok := in["sip_trunk"]; ok {
				t.Fatalf("echoed number details: %s", b)
			}
			return v3Reply(200, `{"number_id":"n1","number":"+12025550123","create_ts":1}`, "e2"), nil
		default:
			t.Fatalf("unexpected request %d", calls)
			return nil, nil
		}
	})
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", CustomerID: "id", CustomerSecret: "secret", HTTPClient: httpClient, V3: &V3Options{BaseURL: "https://stage.example"}})
	d := &SavedAgent{ID: "a1", Raw: c.Agents, client: c}
	if _, err := d.AssignNumber(context.Background(), "+1 (202) 555-0123", AssignNumberOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.UnassignNumber(context.Background(), platform.Number{NumberID: "n1"}); err != nil {
		t.Fatal(err)
	}
	if calls != 7 {
		t.Fatalf("requests: %d", calls)
	}
}

func TestListNumbersScansPagesWithoutDetailGets(t *testing.T) {
	calls := 0
	httpClient := v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "GET" || !strings.HasSuffix(r.URL.Path, "/numbers") {
			t.Fatalf("unexpected detail request: %s %s", r.Method, r.URL.Path)
		}
		if calls == 1 {
			if r.URL.Query().Get("cursor") != "" {
				t.Fatal("first cursor")
			}
			return v3Reply(200, `{"data":{"count":3,"list":[{"number_id":"n1","number":"+111","create_ts":1,"inbound":{"agent_id":"a1"}},{"number_id":"n2","number":"+222","create_ts":1,"inbound":{"agent_id":"other"}},{"number_id":"n3","number":"+333","create_ts":1,"inbound":null}]},"has_more":true,"next_cursor":"page2"}`, ""), nil
		}
		if calls == 2 {
			if r.URL.Query().Get("cursor") != "page2" {
				t.Fatal("second cursor")
			}
			return v3Reply(200, `{"data":{"count":1,"list":[{"number_id":"n4","number":"+444","create_ts":1,"inbound":{"agent_id":"a1"}}]},"has_more":false,"next_cursor":null}`, ""), nil
		}
		t.Fatal("unexpected third page")
		return nil, nil
	})
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", CustomerID: "id", CustomerSecret: "secret", HTTPClient: httpClient, V3: &V3Options{BaseURL: "https://stage.example"}})
	d := &SavedAgent{ID: "a1", Raw: c.Agents, client: c}
	numbers, err := d.ListNumbers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(numbers) != 2 || numbers[0].NumberID != "n1" || numbers[1].NumberID != "n4" {
		t.Fatalf("scan: calls=%d numbers=%#v", calls, numbers)
	}
}

func TestSavePreservesCascadedInteractionLanguage(t *testing.T) {
	for _, withVendor := range []bool{false, true} {
		t.Run(fmt.Sprintf("explicit_vendor_%t", withVendor), func(t *testing.T) {
			calls := 0
			c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", V3: &V3Options{BaseURL: "https://stage.example"}, HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				var body struct {
					Pipeline struct {
						ASR  map[string]any `json:"asr"`
						Turn map[string]any `json:"turn_detection"`
					} `json:"pipeline"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				wantVendor := "ares"
				if withVendor {
					wantVendor = "deepgram"
				}
				if body.Pipeline.ASR["language"] != "fr-FR" || body.Pipeline.ASR["vendor"] != wantVendor {
					t.Fatalf("ASR language mapping: %#v", body.Pipeline)
				}
				if _, exists := body.Pipeline.Turn["language"]; exists {
					t.Fatal("language leaked into v3 turn detection")
				}
				return v3Reply(201, `{"agent_id":"id","agent_name":"French","create_ts":1,"update_ts":1}`, "e1"), nil
			})})
			language := Agora.AsrLanguage("fr-FR")
			a := NewAgent(c).WithTurnDetection(&TurnDetectionConfig{Language: &language}).WithLlm(managedLLM()).WithTts(managedTTS())
			if withVendor {
				a = a.WithStt(vendors.NewDeepgramSTT(vendors.DeepgramSTTOptions{APIKey: SecretRef("prod", "asr"), Model: "nova-3"}))
			}
			if _, err := a.Save(context.Background(), SaveOptions{Name: "French"}); err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Fatalf("calls = %d", calls)
			}
		})
	}
}

func TestSaveRejectsRealtimeInteractionLanguage(t *testing.T) {
	calls := 0
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) { calls++; return nil, errors.New("unexpected request") })})
	language := Agora.AsrLanguage("fr-FR")
	a := NewAgent(c).WithMllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{APIKey: "key", TurnDetection: &Agora.MllmTurnDetection{Mode: Agora.MllmTurnDetectionModeAgoraVad.Ptr()}})).WithTurnDetection(&TurnDetectionConfig{Language: &language})
	_, err := a.Save(context.Background(), SaveOptions{Name: "French"})
	if !errors.Is(err, ErrUnsupportedField) || !strings.Contains(err.Error(), "MLLM") || calls != 0 {
		t.Fatalf("realtime language: err=%v calls=%d", err, calls)
	}
}

func TestVariableOptionSnapshotsAtConstructionAndCanBeReused(t *testing.T) {
	calls := 0
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", V3: &V3Options{BaseURL: "https://stage.example"}, HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		var body struct {
			Variables map[string]VariableDefinition `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if got := body.Variables["choice"].Options; len(got) != 1 || got[0] != "original" {
			t.Fatalf("caller mutation leaked: %#v", got)
		}
		return v3Reply(201, `{"agent_id":"id","agent_name":"Options","create_ts":1,"update_ts":1}`, "e1"), nil
	})})
	definition := VariableDefinition{Type: "str", Options: []any{"original"}}
	variable := WithVariable("choice", definition)
	definition.Options[0] = "changed before application"
	first := NewAgent(c, variable)
	definition.Options[0] = "changed before reuse"
	second := NewAgent(c, variable)
	for _, agent := range []*Agent{first, second} {
		if _, err := agent.Save(context.Background(), SaveOptions{Name: "Options"}); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 2 {
		t.Fatalf("calls = %d", calls)
	}
}

func TestV3ManualSpeechBoundaries(t *testing.T) {
	var body map[string]any
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token",
		V3: &V3Options{BaseURL: "https://stage.example"}, HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			return v3Reply(201, `{"agent_id":"id","agent_name":"Manual","create_ts":1,"update_ts":1}`, "e1"), nil
		})})
	a := NewAgent(c).WithLlm(managedLLM()).WithTts(managedTTS()).WithTurnDetection(&TurnDetectionConfig{
		StartOfSpeech: &StartOfSpeechConfig{Type: StartOfSpeechModeManual},
		EndOfSpeech:   &EndOfSpeechConfig{Type: EndOfSpeechModeManual},
		Interruption:  &TurnInterruption{Mode: "start_of_speech"},
	})
	a = a.WithFillerWords(&FillerWordsConfig{Trigger: &FillerWordsTrigger{ResponseWaitMs: 100}, Content: &FillerWordsContent{Mode: "static", Phrases: []string{"One moment."}}})
	a = a.WithSilence(SilenceConfig{TimeoutMs: 0, Action: SilenceActionThink, Content: "Help"})
	if _, err := a.Save(context.Background(), SaveOptions{Name: "Manual"}); err != nil {
		t.Fatal(err)
	}
	if body["advanced_features"] != nil || body["parameters"] != nil {
		t.Fatal(body)
	}
	pipeline, ok := body["pipeline"].(map[string]any)
	if !ok {
		t.Fatal(body)
	}
	assertJSONEqual(t, body["filler_words"], `{"enabled":true,"trigger":{"mode":"fixed_time","response_wait_ms":100},"content":{"mode":"static","phrases":["One moment."],"selection_rule":"shuffle"}}`)
	assertJSONEqual(t, pipeline["silence_config"], `{"enabled":true,"timeout_ms":0,"action":"think","content":"Help"}`)
	assertJSONEqual(t, pipeline["turn_detection"], `{"start_of_speech":{"type":"manual"},"end_of_speech":{"type":"manual"},"interruption":{"mode":"start_of_speech"}}`)
}

func TestSaveVendorHistoryAndFailureMessage(t *testing.T) {
	var body map[string]any
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", V3: &V3Options{BaseURL: "https://stage.example"}, HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		return v3Reply(201, `{"agent_id":"id","agent_name":"Support","create_ts":1,"update_ts":1}`, "e1"), nil
	})})
	agent := NewAgent(c).WithLlm(vendors.NewSpekoLLM(vendors.SpekoLLMOptions{APIKey: SecretRef("prod", "speko"), MaxHistory: Agora.Int(12), FailureMessage: "Please try again."})).WithTts(managedTTS())
	if _, err := agent.Save(context.Background(), SaveOptions{Name: "Support"}); err != nil {
		t.Fatal(err)
	}
	llm := body["pipeline"].(map[string]any)["llm"].(map[string]any)
	if llm["max_history"] != float64(12) || body["max_history"] != nil {
		t.Fatal("expected history limit only on pipeline.llm")
	}
	if llm["failure_message"] != "Please try again." || body["failure_message"] != nil {
		t.Fatal("expected LLM fallback only on pipeline.llm")
	}
}

func TestV3HistoryLimitFollowsLLM(t *testing.T) {
	base := NewAgent(testAgoraClient()).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-4o-mini", MaxHistory: Agora.Int(12)}))
	changed := base.WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-4o", MaxHistory: Agora.Int(20)}))
	reset := changed.WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-4o-mini"}))
	for _, tc := range []struct {
		agent *Agent
		want  any
	}{{base, 12}, {changed, 20}, {reset, nil}} {
		body, err := tc.agent.toV3("Support")
		if err != nil {
			t.Fatal(err)
		}
		if got := body.Pipeline.LLM["max_history"]; got != tc.want {
			t.Fatalf("max_history = %v, want %v", got, tc.want)
		}
	}
}

func TestSaveGreetingOptions(t *testing.T) {
	cases := []struct {
		name   string
		config GreetingOptions
		want   string
		bad    bool
	}{
		{"each", GreetingOptions{On: EachJoin}, "each_join", false},
		{"first", GreetingOptions{On: FirstJoin, DelayMs: 5000}, "first_join", false},
		{"unknown", GreetingOptions{On: "single_every"}, "", true},
		{"late", GreetingOptions{DelayMs: 5001}, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", V3: &V3Options{BaseURL: "https://stage.example"}, HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				var body struct {
					Greeting map[string]any `json:"greeting"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if tc.config.DelayMs != 0 && body.Greeting["delay_ms"] != float64(tc.config.DelayMs) {
					t.Fatal(body.Greeting)
				}
				if body.Greeting["mode"] != "text" || body.Greeting["text"] != "Hello" || body.Greeting["on"] != tc.want {
					t.Fatalf("greeting: %#v", body.Greeting)
				}
				return v3Reply(201, `{"agent_id":"id","agent_name":"Greeting","create_ts":1,"update_ts":1}`, "e1"), nil
			})})
			a := NewAgent(c).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{APIKey: SecretRef("prod", "openai"), BaseURL: "https://api.openai.com/v1/chat/completions", Model: "gpt-4o-mini"})).WithTts(managedTTS()).WithGreeting("Hello", tc.config)
			_, err := a.Save(context.Background(), SaveOptions{Name: "Greeting"})
			if tc.bad {
				if !errors.Is(err, ErrUnsupportedField) || calls != 0 {
					t.Fatalf("expected local rejection: err=%v calls=%d", err, calls)
				}
			} else if err != nil || calls != 1 {
				t.Fatalf("save: err=%v calls=%d", err, calls)
			}
		})
	}
}

func TestSaveUnicodeDescriptionsAndEmptyMessages(t *testing.T) {
	for _, length := range []int{1000, 2000} {
		t.Run(fmt.Sprintf("description_%d_characters", length), func(t *testing.T) {
			description := strings.Repeat("解", length)
			calls := 0
			c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", V3: &V3Options{BaseURL: "https://stage.example"}, HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				var body struct {
					Instructions *string                       `json:"instructions"`
					Messages     []platform.Message            `json:"messages"`
					Variables    map[string]VariableDefinition `json:"variables"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if body.Variables["outcome"].Description != description {
					t.Fatal("Unicode description changed")
				}
				if body.Instructions == nil || *body.Instructions != "" {
					t.Fatalf("empty system message lost: %#v", body.Instructions)
				}
				if len(body.Messages) != 1 || body.Messages[0].Role != "user" || body.Messages[0].Content != "" {
					t.Fatalf("empty user content lost: %#v", body.Messages)
				}
				return v3Reply(201, `{"agent_id":"id","agent_name":"Unicode","create_ts":1,"update_ts":1}`, "e1"), nil
			})})
			a := NewAgent(c, WithVariable("outcome", VariableDefinition{Type: "str", Extract: true, Description: description})).WithInstructions("").WithMessages([]Message{{Role: "user", Content: ""}}).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
				APIKey: SecretRef("prod", "openai"), BaseURL: "https://api.openai.com/v1/chat/completions", Model: "gpt-4o-mini",
			})).WithTts(managedTTS())
			if _, err := a.Save(context.Background(), SaveOptions{Name: "Unicode"}); err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Fatalf("calls=%d", calls)
			}
		})
	}
	t.Run("over limit", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("accepted description longer than 2000 Unicode characters")
			}
		}()
		WithVariable("outcome", VariableDefinition{Type: "str", Description: strings.Repeat("解", 2001)})
	})
}

func TestSaveRejectsInvalidHistoryRoles(t *testing.T) {
	for _, message := range []Message{{Role: "system"}, {Role: "tool"}} {
		calls := 0
		c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) { calls++; return nil, errors.New("unexpected request") })})
		a := NewAgent(c).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{APIKey: SecretRef("prod", "openai"), BaseURL: "https://api.openai.com/v1/chat/completions", Model: "gpt-4o-mini"})).WithMessages([]Message{message})
		_, err := a.Save(context.Background(), SaveOptions{Name: "Missing content"})
		if !errors.Is(err, ErrUnsupportedField) || calls != 0 {
			t.Fatalf("message=%#v err=%v calls=%d", message, err, calls)
		}
	}
}

func TestManagedProviderOmitsURLsButBYOKRetainsThem(t *testing.T) {
	managed, bad := convertModule("llm", map[string]interface{}{"vendor": "openai", "url": "https://managed.invalid", "params": map[string]interface{}{"base_url": "https://also.invalid", "temperature": 0.3}})
	if len(bad) > 0 {
		t.Fatalf("managed module conversion: %v", bad)
	}
	if _, ok := managed["url"]; ok {
		t.Fatalf("managed top-level URL should be omitted: %#v", managed)
	}
	if _, ok := managed["params"].(map[string]interface{})["url"]; ok {
		t.Fatalf("managed params URL should be omitted: %#v", managed)
	}
	byok, bad := convertModule("llm", map[string]interface{}{"vendor": "openai", "api_key": "secret", "url": "https://byok.example/v1", "params": map[string]interface{}{"temperature": 0.3}})
	if len(bad) > 0 {
		t.Fatalf("BYOK module conversion: %v", bad)
	}
	if byok["url"] != "https://byok.example/v1" || byok["credential"].(map[string]any)["mode"] != "byok" {
		t.Fatalf("BYOK URL/credential lost: %#v", byok)
	}
}

func TestSavedAgentDataIsDetached(t *testing.T) {
	instructions := "Support"
	agent := platform.Agent{
		Instructions: &instructions,
		Messages:     []platform.Message{{Role: "user", Content: "Hi"}},
		Pipeline:     json.RawMessage(`{"mode":"cascaded"}`),
		Greeting:     json.RawMessage(`{"text":"Hello"}`),
		FillerWords:  json.RawMessage(`{"enabled":false}`),
		Variables:    map[string]platform.VariableDefinition{"priority": {Type: "str", Options: []any{"low", "high"}}},
	}
	saved := newSavedAgent(&AgoraClient{}, &platform.Response[platform.Agent]{Body: agent})
	data := saved.Data()
	*data.Instructions = "Changed"
	data.Messages[0].Content = "Changed"
	data.Pipeline[0], data.Greeting[0], data.FillerWords[0] = 0, 0, 0
	data.Variables["priority"].Options[0] = "Changed"
	delete(data.Variables, "priority")
	fresh := saved.Data()
	if *fresh.Instructions != "Support" || fresh.Messages[0].Content != "Hi" ||
		fresh.Pipeline[0] != '{' || fresh.Greeting[0] != '{' || fresh.FillerWords[0] != '{' ||
		fresh.Variables["priority"].Options[0] != "low" {
		t.Fatal("mutating Data changed the saved snapshot")
	}
}

func TestSaveLoadAndUpdateAgent(t *testing.T) {
	calls := 0
	httpClient := v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		switch calls {
		case 1:
			if r.Method != "POST" || !strings.HasSuffix(r.URL.Path, "/agents") {
				t.Fatalf("create request: %s %s", r.Method, r.URL.Path)
			}
			return v3Reply(201, `{"agent_id":"a1","agent_name":"Support","create_ts":1,"update_ts":1}`, "e1"), nil
		case 2, 3:
			if r.Method != "GET" || !strings.HasSuffix(r.URL.Path, "/agents/a1") {
				t.Fatalf("get request: %s %s", r.Method, r.URL.Path)
			}
			return v3Reply(200, `{"agent_id":"a1","agent_name":"Support","create_ts":1,"update_ts":1}`, "e1"), nil
		case 4:
			if r.Method != "PATCH" || r.Header.Get("If-Match") != "e1" {
				t.Fatalf("update request: %s %v", r.Method, r.Header)
			}
			var patch map[string]any
			if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
				t.Fatal(err)
			}
			if patch["agent_name"] != "Support" {
				t.Fatalf("update did not retain saved name: %#v", patch)
			}
			return v3Reply(200, `{"agent_id":"a1","agent_name":"Support","create_ts":1,"update_ts":2}`, "e2"), nil
		default:
			t.Fatalf("unexpected request %d", calls)
			return nil, nil
		}
	})
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: httpClient, V3: &V3Options{BaseURL: "https://stage.example"}})
	if c.Secrets == nil || c.Numbers == nil || c.Agents == nil || c.Sessions == nil || c.Campaigns == nil {
		t.Fatal("all five project resources are required")
	}
	a := NewAgent(c)
	saved, err := a.Save(context.Background(), SaveOptions{Name: "Support"})
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := GetSavedAgent(context.Background(), c, saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID != saved.ID || loaded.Name != saved.Name || loaded.ETag != saved.ETag {
		t.Fatalf("loaded handle differs from saved handle: %#v", loaded)
	}
	updated, err := loaded.Update(context.Background(), a.WithVariable("priority", VariableDefinition{Type: "str"}))
	if err != nil {
		t.Fatal(err)
	}
	if saved.Data().UpdateTS != 1 || loaded.Data().UpdateTS != 1 || updated.Data().UpdateTS != 2 {
		t.Fatal("each handle must reflect its own response")
	}
	if saved.ID != "a1" || saved.ETag != "e1" || updated.ID != "a1" || updated.ETag != "e2" || updated.Name != "Support" || calls != 4 {
		t.Fatalf("save/update handles: saved=%#v updated=%#v calls=%d", saved, updated, calls)
	}
	if a.base.Variables != nil {
		t.Fatal("Update mutated the original Agent config")
	}
}

func TestSavedAgentUpdateRejectsDifferentClient(t *testing.T) {
	calls := 0
	transport := v3HTTPFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, errors.New("unexpected request")
	})
	first := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: transport})
	second := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: transport})
	saved := &SavedAgent{ID: "a1", Name: "Support", client: first}
	_, err := saved.Update(context.Background(), NewAgent(second))
	if err == nil || !strings.Contains(err.Error(), "same AgoraClient instance") || calls != 0 {
		t.Fatalf("cross-client update: err=%v requests=%d", err, calls)
	}
}

func TestInlineConfigCanStartSessionAndSaveWithoutMutation(t *testing.T) {
	calls := 0
	inlineKey := "inline-provider-key"
	storedAgent := `{"agent_id":"saved1","agent_name":"Support","create_ts":1,"update_ts":1,"pipeline":{"mode":"cascaded","llm":{"vendor":"openai","credential":{"mode":"byok"},"url":"https://api.openai.com/v1/chat/completions","model":"gpt-4o"}}}`
	httpClient := v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		switch calls {
		case 1:
			if r.Method != "POST" || !strings.HasSuffix(r.URL.Path, "/sessions/ephemeral") {
				t.Fatalf("session request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			properties := body["agent"].(map[string]any)["pipeline"].(map[string]any)
			llm := properties["llm"].(map[string]any)
			if llm["credential"].(map[string]any)["fields"].(map[string]any)["api_key"] != inlineKey {
				t.Fatalf("inline key missing from ephemeral session request: %#v", llm)
			}
			return v3Reply(200, `{"agent_session_id":"session1","status":"RUNNING","create_ts":1}`, ""), nil
		case 2:
			if r.Method != "POST" || !strings.HasSuffix(r.URL.Path, "/agents") {
				t.Fatalf("save request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			pipeline := body["pipeline"].(map[string]any)
			llm := pipeline["llm"].(map[string]any)
			credential := llm["credential"].(map[string]any)
			fields := credential["fields"].(map[string]any)
			if fields["api_key"] != "$secrets.prod.openai" {
				t.Fatalf("saved config did not use secret reference: %#v", llm)
			}
			return v3Reply(201, storedAgent, "e1"), nil
		case 3:
			if r.Method != "GET" || !strings.HasSuffix(r.URL.Path, "/agents/saved1") {
				t.Fatalf("get request: %s %s", r.Method, r.URL.Path)
			}
			return v3Reply(200, storedAgent, "e1"), nil
		case 4:
			if r.Method != "PATCH" || r.Header.Get("If-Match") != "e1" {
				t.Fatalf("update request: %s %v", r.Method, r.Header)
			}
			var patch map[string]any
			if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
				t.Fatal(err)
			}
			pipeline := patch["pipeline"].(map[string]any)
			llm := pipeline["llm"].(map[string]any)
			credential := llm["credential"].(map[string]any)
			fields := credential["fields"].(map[string]any)
			if fields["api_key"] != "$secrets.prod.openai" {
				t.Fatalf("updated config did not use secret reference: %#v", llm)
			}
			return v3Reply(200, storedAgent, "e2"), nil
		default:
			t.Fatalf("unexpected request %d", calls)
			return nil, nil
		}
	})
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: httpClient, V3: &V3Options{BaseURL: "https://stage.example"}})
	config := NewAgent(c).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
		BaseURL: "https://api.openai.com/v1/chat/completions",
		APIKey:  inlineKey,
		Model:   "gpt-4o",
	})).WithTts(vendors.NewOpenAITTS(vendors.OpenAITTSOptions{Voice: "alloy"}))
	session := config.CreateSession(CreateSessionOptions{Channel: "support", Token: "rtc-token", AgentUID: "1", RemoteUIDs: []string{"100"}})
	if _, err := session.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	savedConfig := config.WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{
		BaseURL: "https://api.openai.com/v1/chat/completions", APIKey: SecretRef("prod", "openai"), Model: "gpt-4o",
	}))
	saved, err := savedConfig.Save(context.Background(), SaveOptions{Name: "Support"})
	if err != nil {
		t.Fatal(err)
	}
	updated, err := saved.Update(context.Background(), savedConfig)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != "saved1" || updated.ETag != "e2" || calls != 4 {
		t.Fatalf("update result: %#v calls=%d", updated, calls)
	}
	properties, err := config.ToPropertiesMap(basePropertiesOpts())
	if err != nil {
		t.Fatal(err)
	}
	llm := properties["llm"].(map[string]any)
	if llm["api_key"] != inlineKey {
		t.Fatalf("session/save/update mutated the source config: %#v", llm)
	}
}

func TestSaveRejectsInlineProviderSecretsBeforeHTTP(t *testing.T) {
	calls := 0
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, errors.New("unexpected request")
	}), V3: &V3Options{BaseURL: "https://stage.example"}})
	config := NewAgent(c).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{APIKey: "inline-secret", Model: "gpt-4o", BaseURL: "https://api.openai.com/v1/chat/completions"}))
	if _, err := config.Save(context.Background(), SaveOptions{Name: "Unsafe"}); err == nil || calls != 0 {
		t.Fatalf("inline BYOK credential saved: err=%v calls=%d", err, calls)
	}
}

func TestSavedAgentCreateSessionUsesV3SessionLifecycle(t *testing.T) {
	calls := 0
	httpClient := v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		switch calls {
		case 1:
			if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/sessions") {
				t.Fatalf("start request: %s %s", r.Method, r.URL.Path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if r.Header.Get("Idempotency-Key") != "session-key" {
				t.Fatalf("idempotency header: %v", r.Header)
			}
			if body["agent_id"] != "saved1" || body["client_reference"] != nil || body["labels"].(map[string]any)["team"] != "support" || body["values"].(map[string]any)["customer"] != "Ada" {
				t.Fatalf("start body: %#v", body)
			}
			transport := body["transport"].(map[string]any)
			if transport["type"] != "rtc" || transport["uid"] != "1001" || transport["channel"] != "support" || transport["token"] != "rtc-token" || transport["audio_scenario"] != "chorus" || transport["encryption"].(map[string]any)["mode"] != "aes_128_gcm" || transport["geofence"].(map[string]any)["exclude_area"] != "india" {
				t.Fatalf("transport: %#v", transport)
			}
			lifecycle := body["lifecycle"].(map[string]any)
			if lifecycle["idle_timeout_ms"] != float64(60000) || lifecycle["max_duration_ms"] != float64(120000) || lifecycle["graceful_stop"].(map[string]any)["timeout_ms"] != float64(5000) || lifecycle["graceful_stop"].(map[string]any)["enabled"] != true {
				t.Fatalf("lifecycle unit conversion: %#v", lifecycle)
			}
			if body["data_policy"].(map[string]any)["retention"] != "none" {
				t.Fatalf("data policy: %#v", body["data_policy"])
			}
			return v3Reply(201, `{"agent_session_id":"sess1","status":"starting","create_ts":1781827200,"agent_id":"saved1","start_ts":null,"stop_ts":null,"failure":null}`, ""), nil
		case 2:
			if r.Method != http.MethodGet || !strings.HasSuffix(r.URL.Path, "/sessions/sess1") {
				t.Fatalf("get session request: %s %s", r.Method, r.URL.Path)
			}
			return v3Reply(200, `{"agent_session_id":"sess1","status":"running","create_ts":1781827200,"start_ts":1781827200,"stop_ts":null,"failure":null}`, ""), nil
		case 3:
			if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/sessions/sess1:stop") {
				t.Fatalf("stop request: %s %s", r.Method, r.URL.Path)
			}
			if r.Body != nil {
				body, _ := io.ReadAll(r.Body)
				if len(body) != 0 {
					t.Fatalf("stop body must be empty: %s", body)
				}
			}
			return v3Reply(200, `{}`, ""), nil
		default:
			t.Fatalf("unexpected request %d", calls)
			return nil, nil
		}
	})
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: httpClient, V3: &V3Options{BaseURL: "https://stage.example"}})
	idle, max := 60, 120
	session := (&SavedAgent{ID: "saved1", Name: "Support", client: c}).CreateSession(CreateSessionOptions{
		Channel: "support", Token: "rtc-token", AgentUID: "1001", RemoteUIDs: []string{"1002"},
		IdleTimeout: &idle, MaxDuration: &max, Labels: map[string]string{"team": "support"},
		IdempotencyKey: "session-key", Values: map[string]any{"customer": "Ada"},
		Encryption: &RTCEncryption{Mode: "aes_128_gcm", Key: "encryption-key"}, AudioScenario: "chorus",
		Geofence: &SessionGeofence{Area: "global", ExcludeArea: "india"}, GracefulStop: &GracefulStopOptions{TimeoutMS: ptrInt(5000)},
		DataPolicy: &SessionDataPolicy{Retention: "none"},
	})
	id, err := session.Start(context.Background())
	if err != nil || id != "sess1" || session.ID() != "sess1" || session.Status() != StatusStarting {
		t.Fatalf("session start: id=%q status=%q err=%v", id, session.Status(), err)
	}
	info, err := session.GetInfo(context.Background())
	if err != nil || info.GetAgentSessionID() == nil || *info.GetAgentSessionID() != "sess1" || info.GetAgentID() != nil || info.GetStatus() == nil || string(*info.GetStatus()) != "running" || session.Status() != StatusRunning {
		t.Fatalf("session info: %#v err=%v", info, err)
	}
	if err := session.Stop(context.Background()); err != nil || session.Status() != StatusStopping || calls != 3 {
		t.Fatalf("session stop: status=%q err=%v calls=%d", session.Status(), err, calls)
	}
	if _, err := session.Start(context.Background()); err == nil || calls != 3 {
		t.Fatalf("idempotent session restart should fail locally: err=%v calls=%d", err, calls)
	}
}

func TestAgentSessionUpdateUsesLimitedV3Patch(t *testing.T) {
	calls := 0
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", V3: &V3Options{BaseURL: "https://stage.example"}, HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/sessions") {
				t.Fatalf("start: %s %s", r.Method, r.URL.Path)
			}
			return v3Reply(200, `{"agent_session_id":"0123456789abcdef0123456789abcdef","status":"RUNNING"}`, ""), nil
		}
		if r.Method != http.MethodPatch || !strings.HasSuffix(r.URL.Path, "/sessions/0123456789abcdef0123456789abcdef") {
			t.Fatalf("update: %s %s", r.Method, r.URL.Path)
		}
		var body platform.SessionPatch
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Transport == nil || body.Transport.Token != "new-token" || body.Agent == nil {
			t.Fatalf("patch body: %#v", body)
		}
		overrides := body.Agent.Overrides
		if overrides == nil || overrides.Messages == nil || len(*overrides.Messages) != 1 || overrides.Pipeline == nil || overrides.Pipeline.LLM == nil || overrides.Pipeline.LLM.Params["prompt"] != "updated" {
			t.Fatalf("legacy update fields did not map into the v3 session patch: %#v", overrides)
		}
		return v3Reply(200, `{"agent_session_id":"0123456789abcdef0123456789abcdef","create_ts":1,"status":"RUNNING"}`, ""), nil
	})})
	session := (&SavedAgent{ID: "agent", client: c}).CreateSession(CreateSessionOptions{Channel: "room", RemoteUIDs: []string{"2"}})
	if _, err := session.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	token := "new-token"
	legacyLLM := &Agora.UpdateAgentsRequestPropertiesLlm{}
	legacyLLM.SetSystemMessages([]map[string]interface{}{{"role": "user", "content": "hello"}})
	legacyLLM.SetParams(map[string]interface{}{"prompt": "updated"})
	properties := &Agora.UpdateAgentsRequestProperties{}
	properties.SetToken(&token)
	properties.SetLlm(legacyLLM)
	if err := session.Update(context.Background(), properties); err != nil || calls != 2 {
		t.Fatalf("update calls=%d err=%v", calls, err)
	}
}

func TestV3UpdateMLLMParams(t *testing.T) {
	properties := &Agora.UpdateAgentsRequestProperties{}
	mllm := &Agora.UpdateAgentsRequestPropertiesMllm{}
	mllm.SetParams(map[string]interface{}{"temperature": 0.2})
	properties.SetMllm(mllm)
	if patch, err := sessionPatchFromLegacyProperties(properties); err != nil || (*patch.Agent.Overrides.Pipeline.MLLM.Params)["temperature"] != 0.2 {
		t.Fatal("missing MLLM update")
	}
	bad := &Agora.UpdateAgentsRequestPropertiesLlm{}
	bad.SetSystemMessages([]map[string]interface{}{{"role": "user", "content": "hi", "name": "unsupported"}})
	invalid := &Agora.UpdateAgentsRequestProperties{}
	invalid.SetLlm(bad)
	if _, err := sessionPatchFromLegacyProperties(invalid); err == nil {
		t.Fatal("unsupported legacy message fields were silently discarded")
	}
}

func TestAgentConfigWithSecretRefStartsEphemeralV3Session(t *testing.T) {
	calls := 0
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", V3: &V3Options{BaseURL: "https://stage.example"}, HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/sessions/ephemeral1") {
			return v3Reply(200, `{"agent_session_id":"ephemeral1","status":"running","create_ts":1,"stop_ts":null,"failure":null}`, ""), nil
		}
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/sessions/ephemeral1:speak") {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body["text"] != "hello" || body["if_busy"] != "queue" || body["interruption"] != "off" {
				t.Fatalf("speak body: %#v", body)
			}
			return v3Reply(200, `{"agent_session_id":"ephemeral1","channel":"support","start_ts":1781827200}`, ""), nil
		}
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/sessions/ephemeral1:inject") {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			msgs := body["messages"].([]any)
			if len(msgs) != 1 || msgs[0].(map[string]any)["content"] != "status?" {
				t.Fatalf("inject body: %#v", body)
			}
			return v3Reply(200, `{"agent_session_id":"ephemeral1","channel":"support","start_ts":1781827200}`, ""), nil
		}
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/sessions/ephemeral1:interrupt") {
			return v3Reply(200, `{"agent_session_id":"ephemeral1","channel":"support","start_ts":1781827200}`, ""), nil
		}
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/sessions/ephemeral") {
			t.Fatalf("ephemeral request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		agent := body["agent"].(map[string]any)
		pipeline := agent["pipeline"].(map[string]any)
		llm := pipeline["llm"].(map[string]any)
		assertJSONEqual(t, pipeline["turn_detection"], `{"interruption":{"mode":"keywords","keywords":["stop","wait"]}}`)
		assertJSONEqual(t, pipeline["silence_config"], `{"enabled":true,"timeout_ms":60000,"action":"speak","content":"Hello?"}`)
		assertJSONEqual(t, agent["filler_words"], `{"enabled":false,"trigger":{"mode":"fixed_time","response_wait_ms":10000},"content":{"mode":"generated","instructions":"Be brief.","fallback_strategy":"static"}}`)
		if _, ok := agent["interruption"]; ok {
			t.Fatal("unexpected agent-level interruption")
		}
		assertJSONEqual(t, agent["messages"], `[{"role":"user","content":"Hello"}]`)
		if llm["max_history"] != float64(12) || agent["max_history"] != nil {
			t.Fatal("expected history limit only on pipeline.llm")
		}
		if llm["failure_message"] != "Please try again." || agent["failure_message"] != nil {
			t.Fatal("expected LLM fallback only on pipeline.llm")
		}
		if _, ok := llm["messages"]; ok {
			t.Fatal("history leaked into LLM config")
		}
		credential := llm["credential"].(map[string]any)
		if credential["fields"].(map[string]any)["api_key"] != "$secrets.prod.openai" {
			t.Fatalf("secret reference lost: %#v", llm)
		}
		if len(agent["variables"].(map[string]any)) != 1 {
			t.Fatalf("variable missing from ephemeral agent: %#v", agent)
		}
		return v3Reply(201, `{"agent_session_id":"ephemeral1","status":"running","created_at":1781827200}`, ""), nil
	})})
	config := NewAgent(c).WithMessages([]Message{{Role: "user", Content: "Hello"}}).
		WithFillerWords(&FillerWordsConfig{Enabled: Agora.Bool(false), Trigger: &FillerWordsTrigger{Mode: "fixed_time", ResponseWaitMs: 10000}, Content: &FillerWordsContent{Mode: "generated", Instructions: "Be brief.", FallbackStrategy: "static"}}).
		WithSilence(SilenceConfig{TimeoutMs: 60000, Action: SilenceActionSpeak, Content: "Hello?"}).
		WithTurnDetection(&TurnDetectionConfig{Interruption: &TurnInterruption{Mode: "keywords", Keywords: []string{"stop", "wait"}}}).
		WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{MaxHistory: Agora.Int(12), FailureMessage: "Please try again.", APIKey: SecretRef("prod", "openai"), Model: "gpt-4o", BaseURL: "https://api.openai.com/v1/chat/completions"})).
		WithTts(managedTTS()).
		WithVariable("priority", VariableDefinition{Type: "str", Description: "Main priority"})
	session := config.CreateSession(CreateSessionOptions{
		Channel: "support", AgentUID: "1001", RemoteUIDs: []string{"1002"},
	})
	id, err := session.Start(context.Background())
	if err != nil || id != "ephemeral1" || calls != 1 {
		t.Fatalf("ephemeral start: id=%q err=%v calls=%d", id, err, calls)
	}
	if err := session.Say(context.Background(), "hello", SpeakPriorityAppend.Ptr(), Bool(false)); err != nil {
		t.Fatalf("Say should dispatch v3 :speak: %v", err)
	}
	if receipt, err := session.Inject(context.Background(), InjectActionRequest{Messages: []InjectMessage{{Role: "user", Content: "status?"}}}); err != nil || receipt.AgentSessionID != "ephemeral1" {
		t.Fatalf("Inject failed: %#v %v", receipt, err)
	}
	if err := session.Interrupt(context.Background()); err != nil {
		t.Fatalf("Interrupt failed: %v", err)
	}
	if _, err := session.GetHistory(context.Background()); !errors.Is(err, ErrUnsupportedSessionOperation) {
		t.Fatalf("GetHistory should be rejected locally for v3 session: %v", err)
	}
	info, err := session.GetInfo(context.Background())
	if err != nil || info.GetAgentSessionID() == nil || *info.GetAgentSessionID() != "ephemeral1" {
		t.Fatalf("GetInfo should retain the unified session interface: %#v %v", info, err)
	}
	if calls != 5 {
		t.Fatalf("expected start, speak, inject, interrupt, and info requests: %d", calls)
	}
}

func boolPtrTest(v bool) *bool { return &v }

func TestV3SessionSnapshotsOptionsAndRejectsCN(t *testing.T) {
	calls := 0
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", V3: &V3Options{BaseURL: "https://stage.example"}, HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		transport := body["transport"].(map[string]any)
		if transport["subscribe_uids"].([]any)[0] != "original" {
			t.Fatalf("remote UIDs were not snapshotted: %#v", transport)
		}
		lifecycle := body["lifecycle"].(map[string]any)
		if lifecycle["idle_timeout_ms"] != float64(5000) {
			t.Fatalf("timeout was not snapshotted: %#v", lifecycle)
		}
		return v3Reply(201, `{"agent_session_id":"snapshot","status":"RUNNING"}`, ""), nil
	})})
	idle := 5
	remoteUIDs := []string{"original"}
	session := (&SavedAgent{ID: "saved", client: c}).CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "agent-original", RemoteUIDs: remoteUIDs, IdleTimeout: &idle})
	remoteUIDs[0] = "mutated"
	idle = 100
	if _, err := session.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if session.Raw() != nil || session.RawAgentManagement() != nil {
		t.Fatal("v3 session exposed legacy raw clients")
	}

}

func TestV3SessionRejectsLegacyAndUndocumentedOptionsLocally(t *testing.T) {
	calls := 0
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", V3: &V3Options{BaseURL: "https://stage.example"}, HTTPClient: v3HTTPFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, errors.New("unexpected request")
	})})
	saved := &SavedAgent{ID: "saved1", Name: "Support", client: c}
	cases := []struct {
		name string
		opts CreateSessionOptions
	}{
		{"client reference", CreateSessionOptions{Channel: "c", AgentUID: "1", ClientReference: "stale"}},
		{"expires in", CreateSessionOptions{Channel: "c", AgentUID: "1", ExpiresIn: 60}},
		{"preset", CreateSessionOptions{Channel: "c", AgentUID: "1", Preset: []string{"llm.openai.gpt-4o-mini"}}},
		{"pipeline override", CreateSessionOptions{Channel: "c", AgentUID: "1", PipelineID: "pipeline"}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			tt.opts.AgentUID = "1"
			session := saved.CreateSession(tt.opts)
			if _, err := session.Start(context.Background()); err == nil {
				t.Fatal("expected local unsupported-option error")
			}
		})
	}
	if calls != 0 {
		t.Fatalf("unsupported options reached transport: %d", calls)
	}
}

func TestAvatarOnlySecretReferenceSelectsEphemeralSession(t *testing.T) {
	calls := 0
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path != "/v1/projects/app/sessions/ephemeral" {
			t.Fatalf("avatar reference routed to %s", r.URL.Path)
		}
		var body struct {
			Agent struct {
				Pipeline struct {
					Avatar struct {
						Credential struct {
							Fields map[string]string `json:"fields"`
						} `json:"credential"`
					} `json:"avatar"`
				} `json:"pipeline"`
			} `json:"agent"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Agent.Pipeline.Avatar.Credential.Fields["api_key"] != "$secrets.avatars.anam" {
			t.Fatalf("avatar reference lost: %#v", body)
		}
		return v3Reply(200, `{"agent_session_id":"avatar-session","status":"RUNNING","create_ts":1}`, ""), nil
	})})
	config := NewAgent(client).WithLlm(vendors.NewOpenAI(vendors.OpenAIOptions{Model: "gpt-4o-mini"})).WithTts(vendors.NewOpenAITTS(vendors.OpenAITTSOptions{Voice: "alloy"})).WithAvatar(vendors.NewAnamAvatar(vendors.AnamAvatarOptions{APIKey: SecretRef("avatars", "anam"), AvatarID: "avatar"}))
	session := config.CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}})
	id, err := session.Start(context.Background())
	if err != nil || id != "avatar-session" || calls != 1 {
		t.Fatalf("avatar reference start failed: id=%q error=%v calls=%d", id, err, calls)
	}
}

func TestEphemeralSessionLabels(t *testing.T) {
	for _, labeled := range []bool{false, true} {
		t.Run(fmt.Sprint(labeled), func(t *testing.T) {
			client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if _, ok := body["labels"]; ok != labeled || (labeled && body["labels"].(map[string]any)["source"] != "session") {
					t.Fatalf("labels lost: %#v", body)
				}
				if _, ok := body["agent"].(map[string]any)["labels"]; ok {
					t.Fatal("session labels leaked into stored shape")
				}
				return v3Reply(200, `{"agent_session_id":"s","status":"RUNNING","create_ts":1}`, ""), nil
			})})
			config := NewAgent(client).WithVariable("value", VariableDefinition{Type: "str"})
			opts := CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}}
			if labeled {
				opts.Labels = map[string]string{"source": "session"}
			}
			session := config.CreateSession(opts)
			if _, err := session.Start(context.Background()); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSessionInfoCannotOverwriteCompletedStopOrRestart(t *testing.T) {
	for _, restart := range []bool{false, true} {
		t.Run(fmt.Sprint(restart), func(t *testing.T) {
			readEntered := make(chan struct{})
			releaseRead := make(chan struct{})
			readDone := make(chan error, 1)
			starts := 0
			client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
				if r.Method == http.MethodGet {
					close(readEntered)
					<-releaseRead
					status := "RUNNING"
					if restart {
						status = "STOPPED"
					}
					return v3Reply(200, fmt.Sprintf(`{"agent_session_id":"first","status":%q}`, status), ""), nil
				}
				if strings.HasSuffix(r.URL.Path, ":stop") {
					return v3Reply(200, `{"agent_session_id":"first","status":"stopped"}`, ""), nil
				}
				starts++
				id := "first"
				if starts > 1 {
					id = "second"
				}
				return v3Reply(200, fmt.Sprintf(`{"agent_session_id":%q,"status":"RUNNING","create_ts":1}`, id), ""), nil
			})})
			saved := &SavedAgent{client: client, ID: "saved"}
			session := saved.CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}})
			if _, err := session.Start(context.Background()); err != nil {
				t.Fatal(err)
			}
			go func() { _, err := session.GetInfo(context.Background()); readDone <- err }()
			<-readEntered
			if err := session.Stop(context.Background()); err != nil {
				t.Fatal(err)
			}
			expected := StatusStopped
			if restart {
				if _, err := session.Start(context.Background()); err != nil {
					t.Fatal(err)
				}
				expected = StatusRunning
			}
			close(releaseRead)
			if err := <-readDone; err != nil {
				t.Fatal(err)
			}
			if session.Status() != expected {
				t.Fatalf("stale read replaced lifecycle: got %s want %s", session.Status(), expected)
			}
		})
	}
}

func TestRestartDoesNotControlPreviousSessionWhileAwaitingIdentity(t *testing.T) {
	restartEntered := make(chan struct{})
	releaseRestart := make(chan struct{})
	restartDone := make(chan error, 1)
	starts, stops, reads := 0, 0, 0
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodGet {
			reads++
			return v3Reply(200, `{}`, ""), nil
		}
		if strings.HasSuffix(r.URL.Path, ":stop") {
			stops++
			return v3Reply(200, `{"agent_session_id":"first","status":"stopped"}`, ""), nil
		}
		starts++
		id := "first"
		if starts == 2 {
			close(restartEntered)
			<-releaseRestart
			id = "second"
		}
		return v3Reply(200, fmt.Sprintf(`{"agent_session_id":%q,"status":"RUNNING","create_ts":1}`, id), ""), nil
	})})
	session := (&SavedAgent{client: client, ID: "saved"}).CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}})
	if _, err := session.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := session.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	go func() { _, err := session.Start(context.Background()); restartDone <- err }()
	<-restartEntered
	if err := session.Stop(context.Background()); err == nil {
		t.Error("stop during pending restart should have no identity")
	}
	if _, err := session.GetInfo(context.Background()); err == nil {
		t.Error("get during pending restart should have no identity")
	}
	close(releaseRestart)
	if err := <-restartDone; err != nil {
		t.Fatal(err)
	}
	if starts != 2 || stops != 1 || reads != 0 {
		t.Fatalf("previous identity controlled during restart: starts=%d stops=%d reads=%d", starts, stops, reads)
	}
	if session.ID() != "second" || session.Status() != StatusRunning {
		t.Fatalf("restart did not establish new identity: %q %s", session.ID(), session.Status())
	}
}

func TestInfoDuringStopCannotSupersedeWriteAndConflictCanBePolled(t *testing.T) {
	for _, conflict := range []bool{false, true} {
		t.Run(fmt.Sprint(conflict), func(t *testing.T) {
			stopEntered := make(chan struct{})
			releaseStop := make(chan struct{})
			stopDone := make(chan error, 1)
			readStatus := "RUNNING"
			client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
				if r.Method == http.MethodGet {
					return v3Reply(200, fmt.Sprintf(`{"agent_session_id":"s","status":%q}`, readStatus), ""), nil
				}
				if strings.HasSuffix(r.URL.Path, ":stop") {
					close(stopEntered)
					<-releaseStop
					if conflict {
						return v3Reply(409, `{"reason":"TaskConflict"}`, ""), nil
					}
					return v3Reply(200, `{"agent_session_id":"s","status":"stopped"}`, ""), nil
				}
				return v3Reply(200, `{"agent_session_id":"s","status":"RUNNING","create_ts":1}`, ""), nil
			})})
			session := (&SavedAgent{client: client, ID: "saved"}).CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}})
			if _, err := session.Start(context.Background()); err != nil {
				t.Fatal(err)
			}
			go func() { stopDone <- session.Stop(context.Background()) }()
			<-stopEntered
			if err := session.Stop(context.Background()); err == nil {
				t.Error("concurrent stop should fail locally")
			}
			if _, err := session.Start(context.Background()); err == nil {
				t.Error("start during pending stop should fail locally")
			}

			if _, err := session.GetInfo(context.Background()); err != nil {
				t.Fatal(err)
			}
			if session.Status() != StatusStopping {
				t.Errorf("read overrode pending stop: %s", session.Status())
			}
			close(releaseStop)
			err := <-stopDone
			if conflict {
				if err != nil || session.Status() != StatusStopping {
					t.Fatalf("conflict state: %v %s", err, session.Status())
				}
			} else if err != nil || session.Status() != StatusStopped {
				t.Fatalf("stop result: %v %s", err, session.Status())
			}
			if !conflict {
				if err := session.Stop(context.Background()); err == nil {
					t.Error("already stopped session issued another stop")
				}
			}
			readStatus = "STOPPED"
			if _, err := session.GetInfo(context.Background()); err != nil {
				t.Fatal(err)
			}
			if session.Status() != StatusStopped {
				t.Fatalf("completed conflict prevented polling: %s", session.Status())
			}
		})
	}
}

func TestLatestIssuedSessionReadWins(t *testing.T) {
	firstReadEntered := make(chan struct{})
	releaseFirstRead := make(chan struct{})
	firstDone := make(chan error, 1)
	reads := 0
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodGet {
			reads++
			if reads == 1 {
				close(firstReadEntered)
				<-releaseFirstRead
				return v3Reply(200, `{"agent_session_id":"s","status":"RUNNING"}`, ""), nil
			}
			return v3Reply(200, `{"agent_session_id":"s","status":"STOPPED"}`, ""), nil
		}
		return v3Reply(200, `{"agent_session_id":"s","status":"RUNNING","create_ts":1}`, ""), nil
	})})
	session := (&SavedAgent{client: client, ID: "saved"}).CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", RemoteUIDs: []string{"2"}})
	if _, err := session.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	go func() { _, err := session.GetInfo(context.Background()); firstDone <- err }()
	<-firstReadEntered
	if _, err := session.GetInfo(context.Background()); err != nil {
		t.Fatal(err)
	}
	close(releaseFirstRead)
	if err := <-firstDone; err != nil {
		t.Fatal(err)
	}
	if session.Status() != StatusStopped {
		t.Fatalf("older read overwrote newer read: %s", session.Status())
	}
}

func TestAppCredentialsSignSessionsAndAgentsAndPreserveExplicitTokens(t *testing.T) {
	calls := 0
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: strings.Repeat("a", 32), AppCertificate: strings.Repeat("b", 32), HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		auth := r.Header.Get("Authorization")
		if calls == 2 {
			if auth != `agora token="per-call-token"` {
				t.Fatalf("per-call token overwritten: %q", auth)
			}
		} else if !strings.HasPrefix(auth, "agora token=") || len(auth) < 30 {
			t.Fatalf("app credentials did not sign call %d: %q", calls, auth)
		}
		return v3Reply(200, `{}`, ""), nil
	})})
	if _, err := client.Sessions.Get(context.Background(), "running"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Sessions.Start(context.Background(), platform.SessionStartRequest{AgentID: "saved", Transport: platform.SessionTransport{Type: "rtc", Channel: "room", SubscribeUIDs: []string{"2"}}}, platform.SessionWriteOptions{ConvoAIToken: "per-call-token"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Agents.Get(context.Background(), "saved"); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatalf("expected session+override+agent calls, got %d", calls)
	}
}

func TestTokenOnlyPublicClientRejectsOtherSchemesAcrossResources(t *testing.T) {
	for _, opts := range [][]option.RequestOption{
		{option.WithAuthorization("")},
		{option.WithHTTPHeader(http.Header{"authorization": []string{""}})},
		{option.WithAuthorization("Bearer obsolete")},
		{option.WithHTTPHeader(http.Header{"authorization": []string{"Digest obsolete"}})},
		{option.WithHTTPHeader(http.Header{"Authorization": []string{"agora token=valid", "Bearer obsolete"}})},
	} {
		calls := 0
		transport := v3HTTPFunc(func(*http.Request) (*http.Response, error) { calls++; return v3Reply(200, `{}`, ""), nil })
		preview := platform.NewClient("app", append(opts, option.WithHTTPClient(transport))...)
		if _, err := preview.Agents.Get(context.Background(), "id"); err == nil {
			t.Error("preview resource accepted non-Agora auth")
		}
		if calls != 0 {
			t.Fatalf("invalid authorization sent %d requests", calls)
		}
	}
}

func TestAppCredentialSignerPreservesCaseVariantExplicitToken(t *testing.T) {
	calls := 0
	signer := &appCredentialsHTTPClient{transport: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if values := r.Header["authorization"]; len(values) != 1 || values[0] != "agora token=explicit" {
			t.Fatalf("explicit token lost: %v", r.Header)
		}
		if _, exists := r.Header["Authorization"]; exists {
			t.Fatalf("signer injected a second token: %v", r.Header)
		}
		return v3Reply(200, `{}`, ""), nil
	})}
	req, _ := http.NewRequest(http.MethodGet, "https://example.test", nil)
	req.Header["authorization"] = []string{"agora token=explicit"}
	if _, err := signer.Do(req); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("explicit token request was not sent: %d", calls)
	}
}

func TestRealtimeSavedAndInline(t *testing.T) {
	calls := 0
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", V3: &V3Options{BaseURL: "https://agents.api.agora.io"}, HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if r.URL.Host != "agents.api.agora.io" {
			t.Fatal(r.URL)
		}
		key := "$secrets.prod.key"
		if r.URL.Path == "/v1/projects/app/sessions/ephemeral" {
			payload = payload["agent"].(map[string]any)
			key = "inline"
		} else if r.URL.Path != "/v1/projects/app/agents" {
			t.Fatal(r.URL)
		}
		pipeline := payload["pipeline"].(map[string]any)
		stage := pipeline["mllm"].(map[string]any)
		if pipeline["mode"] != "realtime" || stage["enable"] != nil || stage["api_key"] != nil || stage["credential"].(map[string]any)["fields"].(map[string]any)["api_key"] != key {
			t.Fatalf("pipeline: %#v", pipeline)
		}
		if calls == 1 {
			return v3Reply(201, `{"agent_id":"a","agent_name":"test","create_ts":1,"update_ts":1}`, "etag"), nil
		}
		return v3Reply(200, `{"agent_session_id":"s","status":"RUNNING","create_ts":1}`, ""), nil
	})})
	a := NewAgent(c).WithMllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{APIKey: "inline"}))
	if _, err := a.Save(context.Background(), SaveOptions{Name: "test"}); err == nil || calls != 0 {
		t.Fatal("saved raw key")
	}
	if _, err := a.WithMllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{APIKey: SecretRef("prod", "key")})).Save(context.Background(), SaveOptions{Name: "test"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.CreateSession(CreateSessionOptions{Channel: "room", AgentUID: "1", Token: "rtc", RemoteUIDs: []string{"2"}}).Start(context.Background()); err != nil || calls != 2 {
		t.Fatalf("start: %v calls=%d", err, calls)
	}
}

func TestBlankV3BaseURLUsesV3OriginNotAreaGateway(t *testing.T) {
	for _, tc := range []struct{ name, option, env, wantHost string }{
		{"blank option and env", "", "", "agents.api.agora.io"},
		{"whitespace option and env", "  ", " ", "agents.api.agora.io"},
		{"blank option with env override", " ", "https://env.example", "env.example"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("AGORA_AGENTS_V3_BASE_URL", tc.env)
			var host string
			c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", V3: &V3Options{BaseURL: tc.option}, HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
				host = r.URL.Host
				return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"data":{"count":0,"list":[]},"has_more":false}`))}, nil
			})})
			if _, err := c.Agents.List(context.Background(), platform.ListOptions{}); err != nil {
				t.Fatal(err)
			}
			if host != tc.wantHost {
				t.Fatalf("v3 request host = %q, want %q", host, tc.wantHost)
			}
		})
	}
}

func TestAssignNumberMaxCallDurationMSConversionAndTransfer(t *testing.T) {
	calls := 0
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", CustomerID: "id", CustomerSecret: "secret", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method == http.MethodGet {
			return v3Reply(200, `{"number_id":"n1","number":"+12025550123","create_ts":1}`, "e1"), nil
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		in := body["inbound"].(map[string]any)
		policy := in["call_policy"].(map[string]any)
		if in["agent_id"] != "a1" {
			t.Fatalf("inbound.agent_id missing: %#v", in)
		}
		if calls == 2 {
			if policy["max_call_duration_ms"] != float64(600000) || policy["transfer_enabled"] != true || len(policy["transfer"].([]any)) != 1 {
				t.Fatalf("inbound call policy: %#v", policy)
			}
		} else {
			if policy["max_call_duration_ms"] != float64(120000) {
				t.Fatalf("seconds-to-ms conversion failed: %#v", policy)
			}
		}
		return v3Reply(200, `{"number_id":"n1","number":"+12025550123","create_ts":1}`, "e2"), nil
	})})
	saved := &SavedAgent{ID: "a1", Raw: c.Agents, client: c}
	if _, err := saved.AssignNumber(context.Background(), "n1", AssignNumberOptions{
		MaxCallDurationMS: Int(600000),
		TransferEnabled:   Bool(true),
		Transfer:          []TransferRule{{To: "+12025550199", Condition: "Caller requests a human", Mode: "refer"}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := saved.AssignNumber(context.Background(), "n1", AssignNumberOptions{
		MaxCallDurationSeconds: Int(120),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := saved.AssignNumber(context.Background(), "n1", AssignNumberOptions{
		MaxCallDurationMS:      Int(10000),
		MaxCallDurationSeconds: Int(10),
	}); !errors.Is(err, platform.ErrValidation) {
		t.Fatalf("conflicting duration units should fail locally: %v", err)
	}
	if _, err := saved.AssignNumber(context.Background(), "n1", AssignNumberOptions{
		TransferEnabled: Bool(true),
	}); !errors.Is(err, platform.ErrValidation) {
		t.Fatalf("transfer_enabled without rules should fail locally: %v", err)
	}
}

func TestCustomLLMGenericTTSAresSarvamAndMiniMaxV3Mapping(t *testing.T) {
	c := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token"})
	ref := SecretRef("prod", "key")
	// Custom LLM without model + Generic HTTP TTS + ARES keywords
	agent := NewAgent(c).
		WithStt(vendors.NewAresSTT(vendors.AresSTTOptions{Keywords: []string{"Agora", "Convo"}})).
		WithLlm(vendors.NewCustomLLM(vendors.CustomLLMOptions{APIKey: ref, BaseURL: "https://custom.example.com/v1/chat/completions"})).
		WithTts(vendors.NewGenericTTS(vendors.GenericTTSOptions{URL: "https://tts.example.com/synthesize", APIKey: ref, Headers: map[string]string{"X-Client": "go"}}))
	created, err := agent.toV3("Custom")
	if err != nil {
		t.Fatal(err)
	}
	if created.Pipeline.LLM["vendor"] != "custom" || created.Pipeline.LLM["style"] != "openai" || created.Pipeline.LLM["model"] != nil {
		t.Fatalf("custom llm: %#v", created.Pipeline.LLM)
	}
	if created.Pipeline.TTS["vendor"] != "generic_http" || created.Pipeline.TTS["url"] != "https://tts.example.com/synthesize" {
		t.Fatalf("generic_http tts: %#v", created.Pipeline.TTS)
	}
	if kws := created.Pipeline.ASR["params"].(map[string]any)["keywords"].([]string); len(kws) != 2 || kws[0] != "Agora" {
		t.Fatalf("ares keywords: %#v", created.Pipeline.ASR)
	}
	// Sarvam bulbul:v3 default + MiniMax voice_setting.speed
	sarvamAgent := NewAgent(c).WithTts(vendors.NewSarvamTTS(vendors.SarvamTTSOptions{Key: ref, Speaker: "anushka", TargetLanguageCode: vendors.SarvamTTSLanguageEnIN}))
	sarvamCreated, err := sarvamAgent.toV3("Sarvam")
	if err != nil || sarvamCreated.Pipeline.TTS["params"].(map[string]any)["model"] != "bulbul:v3" {
		t.Fatalf("sarvam tts: %#v err=%v", sarvamCreated.Pipeline, err)
	}
	minimaxAgent := NewAgent(c).WithTts(vendors.NewMiniMaxTTS(vendors.MiniMaxTTSOptions{Model: "speech-2.8-turbo", Speed: Float64(1.15)}))
	minimaxCreated, err := minimaxAgent.toV3("MiniMax")
	if err != nil || minimaxCreated.Pipeline.TTS["params"].(map[string]any)["voice_setting"].(map[string]any)["speed"] != 1.15 {
		t.Fatalf("minimax tts: %#v err=%v", minimaxCreated.Pipeline, err)
	}
}

func TestSaveByIDWithoutNameKeepsStoredName(t *testing.T) {
	for _, tt := range []struct{ name, want string }{{"", ""}, {"Renamed", "Renamed"}} {
		var patch map[string]any
		client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method == http.MethodPatch {
				if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
					t.Fatal(err)
				}
			}
			return v3Reply(200, `{"agent_id":"id","agent_name":"Support","instructions":"Old","create_ts":1,"update_ts":1}`, `"1"`), nil
		})})
		if _, err := NewAgent(client).WithInstructions("New").Save(context.Background(), SaveOptions{AgentID: "id", Name: tt.name}); err != nil {
			t.Fatal(err)
		}
		if patch["instructions"] != "New" {
			t.Fatalf("patch = %v", patch)
		}
		got, sent := patch["agent_name"]
		if tt.want == "" && sent && got != "Support" || tt.want != "" && got != tt.want {
			t.Fatalf("name %q: agent_name = %v", tt.name, got)
		}
	}
}

// updatePatch updates an agent saved with the given pipeline and returns the PATCH body.
func updatePatch(t *testing.T, savedPipeline string, config func(*AgoraClient) *Agent) map[string]any {
	t.Helper()
	agent := `{"agent_id":"a1","agent_name":"Support","instructions":null,"messages":null,"pipeline":` + savedPipeline + `}`
	var patch map[string]any
	client := NewAgoraClient(AgoraClientOptions{Area: option.AreaUS, AppID: "app", Token: "token", HTTPClient: v3HTTPFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodPatch {
			if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
				t.Error(err)
			}
		}
		return v3Reply(200, agent, `"v1"`), nil
	})})
	if _, err := (&SavedAgent{ID: "a1", Name: "Support", client: client}).Update(context.Background(), config(client)); err != nil {
		t.Fatal(err)
	}
	return patch
}

func TestUpdateKeepsOmittedStages(t *testing.T) {
	saved := `{"mode":"cascaded","llm":{"vendor":"openai"},"tts":{"vendor":"minimax"},"avatar":{"vendor":"anam"}}`
	for omitted, config := range map[string]func(*AgoraClient) *Agent{
		"llm": func(c *AgoraClient) *Agent { return NewAgent(c).WithTts(managedTTS()) },
		"tts": func(c *AgoraClient) *Agent { return NewAgent(c).WithLlm(managedLLM()) },
	} {
		pipeline, _ := updatePatch(t, saved, config)["pipeline"].(map[string]any)
		if _, sent := pipeline[omitted]; sent || len(pipeline) != 3 {
			t.Fatalf("omitted %s: %v", omitted, pipeline)
		}
		if avatar, sent := pipeline["avatar"]; !sent || avatar != nil {
			t.Fatalf("avatar must be cleared: %v", pipeline)
		}
	}
	patch := clearMissing(map[string]any{"mode": "realtime", "mllm": map[string]any{}}, map[string]any{"mode": "realtime"}, "pipeline")
	if len(patch) != 1 {
		t.Fatalf("omitted mllm: %v", patch)
	}
}

func TestUpdateRealtimeTurnDetection(t *testing.T) {
	for name, tt := range map[string]struct{ saved, want string }{
		"same type clears dropped fields": {`{"type":"server_vad","threshold":0.5,"silence_duration_ms":500}`, `{"type":"server_vad","threshold":0.5,"silence_duration_ms":null}`},
		"unchanged":                       {`{"type":"server_vad","threshold":0.5,"idle_timeout_ms":null}`, `{"type":"server_vad","threshold":0.5}`},
		"new type replaces":               {`{"type":"semantic_vad","eagerness":"low"}`, `{"type":"server_vad","threshold":0.5}`},
	} {
		t.Run(name, func(t *testing.T) {
			patch := updatePatch(t, `{"mode":"realtime","mllm":{"vendor":"openai"},"turn_detection":`+tt.saved+`}`, func(c *AgoraClient) *Agent {
				return NewAgent(c).WithMllm(vendors.NewOpenAIRealtime(vendors.OpenAIRealtimeOptions{APIKey: SecretRef("prod", "openai")})).
					WithRealtimeTurnDetection(&RealtimeTurnDetection{Type: "server_vad", Threshold: Float64(0.5)})
			})
			assertJSONEqual(t, patch["pipeline"].(map[string]any)["turn_detection"], tt.want)
			for _, field := range []string{"instructions", "messages"} {
				if _, sent := patch[field]; sent {
					t.Fatalf("%s sent needlessly: %v", field, patch)
				}
			}
		})
	}
}
