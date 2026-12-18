package vendors

import (
	"reflect"
	"strings"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
)

func TestGroqSerializesAsOpenAICompatible(t *testing.T) {
	config := NewGroq(GroqOptions{
		APIKey:  "groq-key",
		Model:   "llama-3.3-70b-versatile",
		BaseURL: "https://api.groq.com/openai/v1/chat/completions",
	}).ToConfig()

	if config["url"] != "https://api.groq.com/openai/v1/chat/completions" {
		t.Fatalf("unexpected url: %v", config["url"])
	}
	if config["style"] != "openai" {
		t.Fatalf("unexpected style: %v", config["style"])
	}
}

func TestCustomLLMMarksRequestAsCustom(t *testing.T) {
	config := NewCustomLLM(CustomLLMOptions{
		APIKey:  "key",
		Model:   "model",
		BaseURL: "https://llm.example.com/chat",
	}).ToConfig()

	if config["vendor"] != "custom" {
		t.Fatalf("unexpected vendor: %v", config["vendor"])
	}
	if config["style"] != "openai" {
		t.Fatalf("unexpected style: %v", config["style"])
	}

	noModel := NewCustomLLM(CustomLLMOptions{
		APIKey:  "key",
		BaseURL: "https://llm.example.com/chat",
	}).ToConfig()
	if noModel["vendor"] != "custom" || noModel["style"] != "openai" {
		t.Fatalf("unexpected custom llm without model: %#v", noModel)
	}
	if _, hasModel := noModel["params"].(map[string]interface{})["model"]; hasModel {
		t.Fatalf("optional model should be omitted when unset: %#v", noModel["params"])
	}
}

func TestXaiLLMSerializesAsOpenAICompatibleWithXaiVendor(t *testing.T) {
	config := NewXaiLLM(XaiLLMOptions{
		APIKey:  "xai-key",
		Model:   "grok-4",
		BaseURL: "https://api.x.ai/v1/chat/completions",
	}).ToConfig()

	if config["vendor"] != "xai" {
		t.Fatalf("unexpected vendor: %v", config["vendor"])
	}
	if config["style"] != "openai" {
		t.Fatalf("unexpected style: %v", config["style"])
	}
}

func TestAnthropicSerializesRequiredClaudeFields(t *testing.T) {
	maxTokens := 1024
	config := NewAnthropic(AnthropicOptions{
		APIKey:    "anthropic-key",
		Model:     "claude-3-5-sonnet-20241022",
		URL:       "https://api.anthropic.com/v1/messages",
		Headers:   map[string]string{"anthropic-version": "2023-06-01"},
		MaxTokens: &maxTokens,
	}).ToConfig()

	params := config["params"].(map[string]interface{})
	headers := config["headers"].(map[string]string)
	if config["url"] != "https://api.anthropic.com/v1/messages" || config["style"] != "anthropic" {
		t.Fatalf("unexpected config: %#v", config)
	}
	if headers["anthropic-version"] != "2023-06-01" {
		t.Fatalf("unexpected headers: %#v", headers)
	}
	if params["model"] != "claude-3-5-sonnet-20241022" || params["max_tokens"] != 1024 {
		t.Fatalf("unexpected params: %#v", params)
	}
}

func TestAzureOpenAIIncludesRequiredModelParam(t *testing.T) {
	config := NewAzureOpenAI(AzureOpenAIOptions{
		APIKey:         "azure-key",
		Endpoint:       "https://example.openai.azure.com",
		DeploymentName: "deployment",
		Model:          "gpt-4o",
	}).ToConfig()

	params := config["params"].(map[string]interface{})
	if config["vendor"] != "azure" || config["style"] != "openai" {
		t.Fatalf("unexpected config: %#v", config)
	}
	if params["model"] != "gpt-4o" {
		t.Fatalf("unexpected params: %#v", params)
	}
}

func TestVertexAILLMBuildsCorrectURLAndExcludesProjectFromParams(t *testing.T) {
	config := NewVertexAILLM(VertexAILLMOptions{
		GeminiOptions: GeminiOptions{
			APIKey: "vertex-token",
			Model:  "gemini-2.0-flash",
		},
		ProjectID: "project",
		Location:  "us-central1",
	}).ToConfig()

	params := config["params"].(map[string]interface{})
	if config["style"] != "gemini" {
		t.Fatalf("unexpected style: %v", config["style"])
	}
	if config["api_key"] != "vertex-token" {
		t.Fatalf("unexpected api_key: %#v", config["api_key"])
	}
	url, _ := config["url"].(string)
	if !strings.Contains(url, "project") || !strings.Contains(url, "us-central1") {
		t.Fatalf("URL does not contain project routing: %v", url)
	}
	if _, ok := params["project_id"]; ok {
		t.Fatalf("project_id should not be in params, got: %#v", params)
	}
	if _, ok := params["location"]; ok {
		t.Fatalf("location should not be in params, got: %#v", params)
	}
}

func TestVertexAILLMUsesExplicitURLOverride(t *testing.T) {
	config := NewVertexAILLM(VertexAILLMOptions{
		GeminiOptions: GeminiOptions{
			APIKey: "vertex-token",
			Model:  "gemini-2.0-flash",
			URL:    "https://custom.vertex.example.com",
		},
		ProjectID: "project",
		Location:  "us-central1",
	}).ToConfig()

	if config["url"] != "https://custom.vertex.example.com" {
		t.Fatalf("unexpected url: %v", config["url"])
	}
	if config["api_key"] != "vertex-token" {
		t.Fatalf("unexpected api_key: %#v", config["api_key"])
	}
}

func TestGeminiPreservesLegacyURLAndExposesCredentialForPlatform(t *testing.T) {
	config := NewGemini(GeminiOptions{
		APIKey: "google-key",
		Model:  "gemini-2.0-flash",
	}).ToConfig()

	if config["style"] != "gemini" {
		t.Fatalf("unexpected style: %v", config["style"])
	}
	if config["api_key"] != "google-key" {
		t.Fatalf("missing Gemini credential: %#v", config)
	}

	url, _ := config["url"].(string)
	if url != "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.0-flash:streamGenerateContent?alt=sse&key=google-key" {
		t.Fatalf("unexpected url: %v", url)
	}

	params := config["params"].(map[string]interface{})
	if params["model"] != "gemini-2.0-flash" {
		t.Fatalf("unexpected params: %#v", params)
	}
}

func TestAmazonBedrockSerializesAsBedrockStyle(t *testing.T) {
	config := NewAmazonBedrock(AmazonBedrockOptions{
		AccessKey: "aws-access",
		SecretKey: "aws-secret",
		Region:    "us-east-1",
		Model:     "anthropic.claude-3-5-sonnet-20241022-v2:0",
	}).ToConfig()

	if config["style"] != "bedrock" {
		t.Fatalf("unexpected style: %v", config["style"])
	}
	if config["url"] != "https://bedrock-runtime.us-east-1.amazonaws.com/model/anthropic.claude-3-5-sonnet-20241022-v2:0/converse-stream" {
		t.Fatalf("unexpected url: %v", config["url"])
	}
	if config["access_key"] != "aws-access" || config["secret_key"] != "aws-secret" || config["region"] != "us-east-1" {
		t.Fatalf("unexpected config: %#v", config)
	}
}

func TestDifySerializesConversationFields(t *testing.T) {
	config := NewDify(DifyOptions{
		APIKey:         "dify-key",
		URL:            "https://api.dify.ai/v1/chat-messages",
		Model:          "default",
		User:           "user-1",
		ConversationID: "conversation-1",
	}).ToConfig()

	params := config["params"].(map[string]interface{})
	if config["style"] != "dify" {
		t.Fatalf("unexpected style: %v", config["style"])
	}
	if params["model"] != "default" {
		t.Fatalf("unexpected params: %#v", params)
	}
	if params["user"] != "user-1" || params["conversation_id"] != "conversation-1" {
		t.Fatalf("unexpected params: %#v", params)
	}
}

func TestLLMVendorsRequireModels(t *testing.T) {
	maxTokens := 1024
	assertPanic(t, "OpenAI requires Model", func() {
		NewOpenAI(OpenAIOptions{
			APIKey:  "openai-key",
			BaseURL: "https://api.openai.com/v1/chat/completions",
		})
	})
	assertPanic(t, "Anthropic requires Model", func() {
		NewAnthropic(AnthropicOptions{
			APIKey:    "anthropic-key",
			URL:       "https://api.anthropic.com/v1/messages",
			Headers:   map[string]string{"anthropic-version": "2023-06-01"},
			MaxTokens: &maxTokens,
		})
	})
	assertPanic(t, "Gemini requires Model", func() {
		NewGemini(GeminiOptions{APIKey: "google-key"})
	})
	assertPanic(t, "Gemini requires APIKey", func() {
		NewGemini(GeminiOptions{Model: "gemini-2.0-flash"})
	})
	assertPanic(t, "Groq requires Model", func() {
		NewGroq(GroqOptions{
			APIKey:  "groq-key",
			BaseURL: "https://api.groq.com/openai/v1/chat/completions",
		})
	})
	assertPanic(t, "VertexAILLM requires Model", func() {
		NewVertexAILLM(VertexAILLMOptions{
			GeminiOptions: GeminiOptions{APIKey: "vertex-token"},
			ProjectID:     "project",
			Location:      "us-central1",
		})
	})
	assertPanic(t, "AmazonBedrock requires Model", func() {
		NewAmazonBedrock(AmazonBedrockOptions{
			AccessKey: "aws-access",
			SecretKey: "aws-secret",
			Region:    "us-east-1",
		})
	})
	assertPanic(t, "XaiLLM requires Model", func() {
		NewXaiLLM(XaiLLMOptions{
			APIKey:  "xai-key",
			BaseURL: "https://api.x.ai/v1/chat/completions",
		})
	})
}

func TestOpenAIManagedModeIsRestrictedToSupportedModels(t *testing.T) {
	config := NewOpenAI(OpenAIOptions{Model: "gpt-5-mini"}).ToConfig()
	params := config["params"].(map[string]interface{})
	if params["model"] != "gpt-5-mini" {
		t.Fatalf("unexpected params: %#v", params)
	}

	for _, model := range []string{"gpt-5.6-luna", "future-managed-model"} {
		config := NewOpenAI(OpenAIOptions{Model: model, Vendor: "openai"}).ToConfig()
		if config["vendor"] != "openai" {
			t.Fatal(config)
		}
	}

}

func TestOpenAIEmitsInlineToolsAlongsideMcpServers(t *testing.T) {
	tool := &Agora.LlmTool{
		Function: &Agora.LlmToolFunction{Name: "lookup"},
		Server: &Agora.LlmToolServer{
			Method: Agora.LlmToolServerMethodGet,
			URL:    "https://example.com/items/{{args.id}}",
		},
	}
	config := NewOpenAI(OpenAIOptions{
		Model:      "gpt-4o-mini",
		Tools:      []*Agora.LlmTool{tool},
		McpServers: []map[string]interface{}{{"url": "https://mcp.example.com"}},
	}).ToConfig()

	if _, ok := config["tools"].([]*Agora.LlmTool); !ok {
		t.Fatalf("tools = %#v, want generated tool definitions", config["tools"])
	}
	servers := config["mcp_servers"].([]map[string]interface{})
	if servers[0]["transport"] != "streamable_http" {
		t.Fatalf("MCP transport was not normalized: %#v", servers)
	}
}

func TestLlmVendorOptionsExposeTools(t *testing.T) {
	want := reflect.TypeOf([]*Agora.LlmTool{})
	optionTypes := []reflect.Type{
		reflect.TypeOf(OpenAIOptions{}),
		reflect.TypeOf(AzureOpenAIOptions{}),
		reflect.TypeOf(AnthropicOptions{}),
		reflect.TypeOf(GeminiOptions{}),
		reflect.TypeOf(AmazonBedrockOptions{}),
		reflect.TypeOf(DifyOptions{}),
	}

	for _, optionType := range optionTypes {
		field, ok := optionType.FieldByName("Tools")
		if !ok {
			t.Fatalf("%s has no Tools option", optionType.Name())
		}
		if field.Type != want {
			t.Fatalf("%s.Tools type = %s, want %s", optionType.Name(), field.Type, want)
		}
	}
}

func assertPanic(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		got := recover()
		if got == nil {
			t.Fatalf("expected panic %q", want)
		}
		if got != want {
			t.Fatalf("expected panic %q, got %q", want, got)
		}
	}()
	fn()
}
