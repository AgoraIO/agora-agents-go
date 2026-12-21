package platform

import (
	"encoding/json"
	"os"
	"testing"
)

// The v3 package is handwritten. Keep this small contract check tied to the
// checked-in canonical snapshot so resource updates do not drift silently.
func TestHandwrittenResourcesMatchOpenAPISnapshot(t *testing.T) {
	data, err := os.ReadFile("../openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Info struct {
			Version string `json:"version"`
		} `json:"info"`
		Security   []map[string][]string                 `json:"security"`
		Paths      map[string]map[string]json.RawMessage `json:"paths"`
		Components struct {
			Schemas         map[string]map[string]any `json:"schemas"`
			SecuritySchemes map[string]map[string]any `json:"securitySchemes"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Info.Version != "3.0.0" {
		t.Fatalf("unexpected OpenAPI version: %q", doc.Info.Version)
	}
	if _, ok := doc.Components.SecuritySchemes["AgoraTokenAuth"]; !ok {
		t.Fatal("snapshot must use the existing Agora token authorization")
	}
	if basic := doc.Components.SecuritySchemes["BasicAuth"]; basic["type"] != "http" || basic["scheme"] != "basic" {
		t.Fatal("snapshot must include HTTP Basic authentication")
	}
	assertAuthAlternatives := func(security []map[string][]string) {
		t.Helper()
		if len(security) != 2 {
			t.Fatal("authentication requires two OR alternatives")
		}
		seen := map[string]bool{}
		for _, alternative := range security {
			if len(alternative) != 1 {
				t.Fatal("authentication modes must be separate OR alternatives")
			}
			for name, scopes := range alternative {
				if len(scopes) != 0 || (name != "AgoraTokenAuth" && name != "BasicAuth") {
					t.Fatalf("unexpected security requirement: %s", name)
				}
				seen[name] = true
			}
		}
		if !seen["AgoraTokenAuth"] || !seen["BasicAuth"] {
			t.Fatal("token and Basic alternatives are both required")
		}
	}
	assertAuthAlternatives(doc.Security)
	for _, path := range doc.Paths {
		for _, method := range []string{"get", "post", "put", "patch", "delete", "head", "options", "trace"} {
			operation, exists := path[method]
			if !exists {
				continue
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(operation, &fields); err != nil {
				t.Fatal(err)
			}
			if raw, overridden := fields["security"]; overridden {
				var security []map[string][]string
				if err := json.Unmarshal(raw, &security); err != nil {
					t.Fatal(err)
				}
				assertAuthAlternatives(security)
			}
		}
	}
	for _, route := range []struct{ path, method string }{
		{"/conversational-ai/v1/projects/{appid}/sessions", "post"},
		{"/conversational-ai/v1/projects/{appid}/sessions", "get"},
		{"/conversational-ai/v1/projects/{appid}/sessions/{agent_session_id}", "patch"},
		{"/conversational-ai/v1/projects/{appid}/sessions/ephemeral", "post"},
		{"/conversational-ai/v1/projects/{appid}/sessions/{agent_session_id}:stop", "post"},
		{"/conversational-ai/v1/projects/{appid}/sessions/{agent_session_id}:speak", "post"},
		{"/conversational-ai/v1/projects/{appid}/sessions/{agent_session_id}:inject", "post"},
		{"/conversational-ai/v1/projects/{appid}/sessions/{agent_session_id}:interrupt", "post"},
		{"/conversational-ai/v1/projects/{appid}/sessions/{agent_session_id}/history", "get"},
		{"/conversational-ai/v1/projects/{appid}/campaigns", "post"},
		{"/conversational-ai/v1/projects/{appid}/secrets", "post"},
	} {
		if _, ok := doc.Paths[route.path][route.method]; !ok {
			t.Errorf("snapshot missing %s %s", route.method, route.path)
		}
	}
	operations := 0
	for _, path := range doc.Paths {
		for _, method := range []string{"get", "post", "put", "patch", "delete"} {
			if _, ok := path[method]; ok {
				operations++
			}
		}
	}
	if operations != 36 {
		t.Fatalf("snapshot declares %d operations, want the 36 GA operations", operations)
	}
	// Verify Clause GA session lifecycle & action contracts.
	var listSessionsOp struct {
		Parameters []map[string]any `json:"parameters"`
	}
	if err := json.Unmarshal(doc.Paths["/conversational-ai/v1/projects/{appid}/sessions"]["get"], &listSessionsOp); err != nil {
		t.Fatal(err)
	}
	for _, param := range listSessionsOp.Parameters {
		if param["name"] == "order" {
			t.Fatal("GET /sessions must not declare order parameter")
		}
	}
	for _, startPath := range []string{"/conversational-ai/v1/projects/{appid}/sessions", "/conversational-ai/v1/projects/{appid}/sessions/ephemeral"} {
		var op struct {
			Responses map[string]any `json:"responses"`
		}
		if err := json.Unmarshal(doc.Paths[startPath]["post"], &op); err != nil {
			t.Fatal(err)
		}
		if _, ok := op.Responses["201"]; !ok {
			t.Fatalf("%s POST must declare 201 response", startPath)
		}
	}
	var createSecretOp struct {
		Parameters []map[string]any `json:"parameters"`
	}
	if err := json.Unmarshal(doc.Paths["/conversational-ai/v1/projects/{appid}/secrets"]["post"], &createSecretOp); err != nil {
		t.Fatal(err)
	}
	hasSecretIdempotency := false
	for _, param := range createSecretOp.Parameters {
		if param["in"] == "header" && param["name"] == "Idempotency-Key" {
			hasSecretIdempotency = true
		}
	}
	if !hasSecretIdempotency {
		t.Fatal("POST /secrets must declare optional Idempotency-Key header")
	}
	for _, schemaName := range []string{"SpeakActionRequest", "InjectActionRequest", "SessionActionReceipt", "SessionMllmParams", "RealtimePipeline", "RealtimeServerVad", "RealtimeAgoraVad", "TransferRule"} {
		if _, ok := doc.Components.Schemas[schemaName]; !ok {
			t.Fatalf("snapshot missing schema %s", schemaName)
		}
	}
	rtProps := doc.Components.Schemas["RealtimePipeline"]["properties"].(map[string]any)
	if _, ok := rtProps["turn_detection"]; !ok {
		t.Fatal("RealtimePipeline must declare turn_detection")
	}
	if _, ok := rtProps["silence_config"]; !ok {
		t.Fatal("RealtimePipeline must declare silence_config")
	}
	mllmProps := doc.Components.Schemas["Mllm"]["properties"].(map[string]any)
	if _, nested := mllmProps["turn_detection"]; nested {
		t.Fatal("Mllm must not nest turn_detection")
	}
	if _, hasEnum := mllmProps["vendor"].(map[string]any)["enum"]; hasEnum {
		t.Fatal("Mllm.vendor must be an extensible string without a closed enum")
	}
	if _, ok := mllmProps["headers"]; !ok {
		t.Fatal("Mllm must declare headers")
	}
	if _, ok := mllmProps["max_history"]; !ok {
		t.Fatal("Mllm must declare max_history")
	}
	inboundProps := doc.Components.Schemas["InboundInput"]["properties"].(map[string]any)
	if _, ok := inboundProps["agent_id"]; !ok {
		t.Fatal("InboundInput must use agent_id")
	}
	callPolicyProps := doc.Components.Schemas["CampaignCallPolicy"]["properties"].(map[string]any)
	for _, field := range []string{"max_call_duration_ms", "transfer_enabled", "transfer"} {
		if _, ok := callPolicyProps[field]; !ok {
			t.Fatalf("CampaignCallPolicy missing %s", field)
		}
	}
	credential := doc.Components.Schemas["AgentRequest_PublicByokCredential"]["properties"].(map[string]any)
	if _, ok := credential["fields"]; !ok {
		t.Fatal("snapshot credential envelope lacks fields")
	}
	campaign := doc.Components.Schemas["CampaignCreate"]["properties"].(map[string]any)
	if _, ok := campaign["data_policy"]; !ok {
		t.Fatal("snapshot campaign create lacks data_policy")
	}
	contacts := campaign["contacts"].(map[string]any)
	if contacts["maxItems"] != float64(50000) {
		t.Fatalf("contact limit drift: %#v", contacts["maxItems"])
	}
	endCall := doc.Components.Schemas["CampaignEndCallPolicy"]["properties"].(map[string]any)
	if _, ok := endCall["on_voicemail"]; !ok {
		t.Fatal("campaign end-call policy lacks on_voicemail")
	}
	if _, ok := doc.Components.Schemas["SessionAnalysis"]; !ok {
		t.Fatal("session analysis schema missing")
	}
	var historyOp struct {
		Parameters []map[string]any `json:"parameters"`
		Responses  map[string]struct {
			Headers map[string]any `json:"headers"`
		} `json:"responses"`
	}
	if err := json.Unmarshal(doc.Paths["/conversational-ai/v1/projects/{appid}/sessions/{agent_session_id}/history"]["get"], &historyOp); err != nil {
		t.Fatal(err)
	}
	for _, param := range historyOp.Parameters {
		if param["in"] == "query" {
			t.Fatalf("GET /sessions/{id}/history must not declare query parameter %v", param["name"])
		}
	}
	if _, ok := historyOp.Responses["200"].Headers["Cache-Control"]; !ok {
		t.Fatal("GET /sessions/{id}/history 200 must declare Cache-Control")
	}
	for _, code := range []string{"403", "404", "409"} {
		if _, ok := historyOp.Responses[code]; !ok {
			t.Fatalf("GET /sessions/{id}/history must declare %s", code)
		}
	}
	history := doc.Components.Schemas["SessionHistory"]
	if history == nil {
		t.Fatal("SessionHistory schema missing")
	}
	historyProps := history["properties"].(map[string]any)
	for _, field := range []string{"agent_session_id", "status", "start_ts", "items"} {
		if _, ok := historyProps[field]; !ok {
			t.Fatalf("SessionHistory missing %s", field)
		}
	}
	if ref := historyProps["status"].(map[string]any)["$ref"]; ref != "#/components/schemas/SessionStatus" {
		t.Fatalf("SessionHistory.status must use the full SessionStatus enum, got %v", ref)
	}
	message := doc.Components.Schemas["HistoryMessage"]
	if message == nil {
		t.Fatal("HistoryMessage schema missing")
	}
	messageProps := message["properties"].(map[string]any)
	for _, field := range []string{"role", "content", "turn_id", "speech_started_ms", "speech_ended_ms", "audio_processing_delay_ms"} {
		if _, ok := messageProps[field]; !ok {
			t.Fatalf("HistoryMessage missing %s", field)
		}
	}
}

// Semantic and VAD start-of-speech share the interrupt and prefix-padding
// controls. Keep both request and response schemas aligned with the snapshot.
func TestStartOfSpeechSchemasExposeInterruptAndPrefixPadding(t *testing.T) {
	data, err := os.ReadFile("../openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]struct {
					AnyOf []struct {
						Type    string   `json:"type"`
						Minimum *float64 `json:"minimum"`
						Maximum *float64 `json:"maximum"`
					} `json:"anyOf"`
					Default any `json:"default"`
				} `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		field            string
		min, max, defval float64
	}{
		{"interrupt_duration_ms", 120, 1200, 160},
		{"prefix_padding_ms", 0, 5000, 800},
	}
	for _, name := range []string{"SemanticTurnStart", "AgentRequest_SemanticTurnStart", "VadTurnStart", "AgentRequest_VadTurnStart"} {
		schema, ok := doc.Components.Schemas[name]
		if !ok {
			t.Fatalf("snapshot missing %s", name)
		}
		for _, w := range want {
			prop, ok := schema.Properties[w.field]
			if !ok {
				t.Errorf("%s lacks %s", name, w.field)
				continue
			}
			if prop.Default != w.defval {
				t.Errorf("%s.%s default = %v, want %v", name, w.field, prop.Default, w.defval)
			}
			if len(prop.AnyOf) != 2 || prop.AnyOf[0].Type != "integer" || prop.AnyOf[1].Type != "null" {
				t.Errorf("%s.%s must be a nullable integer", name, w.field)
				continue
			}
			if r := prop.AnyOf[0]; r.Minimum == nil || r.Maximum == nil || *r.Minimum != w.min || *r.Maximum != w.max {
				t.Errorf("%s.%s range drift: %v-%v", name, w.field, r.Minimum, r.Maximum)
			}
		}
	}
}
