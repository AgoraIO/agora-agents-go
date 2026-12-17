package vendors

import (
	"encoding/json"
	"reflect"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
)

func TestRimePrismDefaultConfig(t *testing.T) {
	got := NewRimePrism(RimePrismOptions{APIKey: "k"}).ToConfig()
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"api_key":"k","params":{"voice":"aurora"},"turn_detection":{"mode":"server_vad"},` +
		`"url":"wss://prism.api.rime.ai/v1/realtime","vendor":"rime"}`
	if string(raw) != want {
		t.Fatalf("config JSON = %s, want %s", raw, want)
	}
	if _, ok := got["enable"]; ok {
		t.Fatal("enable must not be sent")
	}
}

func TestRimePrismFullConfig(t *testing.T) {
	tools := []*Agora.LlmTool{{Function: &Agora.LlmToolFunction{Name: "lookup"}}}
	mcp := []*Agora.McpServer{{Name: "docs", Endpoint: "https://mcp.example.com"}}
	mode := Agora.MllmTurnDetectionModeServerVad
	td := &Agora.MllmTurnDetection{Mode: &mode}
	got := NewRimePrism(RimePrismOptions{
		APIKey: "k", URL: "wss://proxy.example.com/prism", Voice: "luna",
		Instructions:    "system prompt",
		Messages:        []map[string]interface{}{{"role": "user", "content": "hi"}},
		GreetingMessage: "hello", FailureMessage: "sorry",
		TurnDetection: td,
		Params:        map[string]interface{}{"voice": "ignored", "extra": 1},
		Tools:         tools, McpServers: mcp,
	}).ToConfig()
	want := map[string]interface{}{
		"vendor": "rime", "api_key": "k", "url": "wss://proxy.example.com/prism",
		"greeting_message": "hello", "failure_message": "sorry",
		"messages": []map[string]interface{}{
			{"role": "system", "content": "system prompt"},
			{"role": "user", "content": "hi"},
		},
		"params":         map[string]interface{}{"voice": "luna", "extra": 1},
		"turn_detection": td,
		"tools":          tools, "mcp_servers": mcp,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("config = %#v, want %#v", got, want)
	}
}

func TestRimePrismBlankValuesUseDefaults(t *testing.T) {
	for _, blank := range []string{"", "   ", "\t\n"} {
		got := NewRimePrism(RimePrismOptions{
			APIKey: "k", URL: blank, Voice: blank, Messages: []map[string]interface{}{},
		}).ToConfig()
		if got["url"] != RimePrismURL {
			t.Fatalf("blank %q: url = %v", blank, got["url"])
		}
		if got["params"].(map[string]interface{})["voice"] != "aurora" {
			t.Fatalf("blank %q: params = %v", blank, got["params"])
		}
		if _, ok := got["messages"]; ok {
			t.Fatalf("blank %q: messages must be omitted", blank)
		}
	}
}

func TestRimePrismRequiresAPIKey(t *testing.T) {
	for _, key := range []string{"", "  \t"} {
		func() {
			defer func() {
				if r := recover(); r != "RimePrism requires APIKey" {
					t.Fatalf("key %q: panic = %v", key, r)
				}
			}()
			NewRimePrism(RimePrismOptions{APIKey: key})
		}()
	}
}

func TestRimePrismInstructionsBeforeMessages(t *testing.T) {
	got := NewRimePrism(RimePrismOptions{
		APIKey: "k", Instructions: "sys",
		Messages: []map[string]interface{}{{"role": "assistant", "content": "a"}},
	}).ToConfig()["messages"].([]map[string]interface{})
	if len(got) != 2 || got[0]["role"] != "system" || got[0]["content"] != "sys" || got[1]["role"] != "assistant" {
		t.Fatalf("messages = %#v", got)
	}
	only := NewRimePrism(RimePrismOptions{APIKey: "k", Messages: []map[string]interface{}{{"role": "user", "content": "u"}}}).ToConfig()["messages"].([]map[string]interface{})
	if len(only) != 1 || only[0]["role"] != "user" {
		t.Fatalf("messages = %#v", only)
	}
}

func TestRimePrismParamsMergePrecedence(t *testing.T) {
	got := NewRimePrism(RimePrismOptions{
		APIKey: "k", Voice: "typed", Params: map[string]interface{}{"voice": "extra", "speed": 1.2},
	}).ToConfig()["params"]
	want := map[string]interface{}{"voice": "typed", "speed": 1.2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("params = %#v, want %#v", got, want)
	}
}

func TestRimePrismVoiceFromParams(t *testing.T) {
	cases := []struct {
		name   string
		voice  string
		params map[string]interface{}
		want   string
	}{
		{"params voice used", "", map[string]interface{}{"voice": "x"}, "x"},
		{"blank params voice defaults", "", map[string]interface{}{"voice": "  "}, "aurora"},
		{"non-string params voice defaults", "", map[string]interface{}{"voice": 1}, "aurora"},
		{"blank voice uses params", "  ", map[string]interface{}{"voice": "x"}, "x"},
		{"typed wins", "typed", map[string]interface{}{"voice": "x"}, "typed"},
	}
	for _, c := range cases {
		got := NewRimePrism(RimePrismOptions{APIKey: "k", Voice: c.voice, Params: c.params}).ToConfig()["params"].(map[string]interface{})["voice"]
		if got != c.want {
			t.Fatalf("%s: voice = %v, want %s", c.name, got, c.want)
		}
	}
}
