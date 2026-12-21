package agentkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	Agora "github.com/AgoraIO/agora-agents-go/v3"
	agentcore "github.com/AgoraIO/agora-agents-go/v3/agentkit/core"
	"github.com/AgoraIO/agora-agents-go/v3/core"
	"github.com/AgoraIO/agora-agents-go/v3/platform"
)

var (
	// ErrUnsupportedField reports AgentKit configuration that has no v3
	// equivalent. It also matches platform.ErrValidation and *platform.ValidationError.
	ErrUnsupportedField error = &platform.ValidationError{Message: "agentkit: fields cannot be mapped to v3"}
	// ErrPreconditionFailed is joined with the underlying
	// *platform.PreconditionFailedError when a saved-agent or number write sees a
	// stale ETag, so platform.ErrPreconditionFailed and *platform.APIError also match.
	ErrPreconditionFailed = errors.New("agentkit: precondition failed; fetch a fresh ETag")
	// ErrNumberNotFound reports a number that cannot be resolved in this
	// project before any write is sent. It also matches platform.ErrValidation.
	ErrNumberNotFound error = &platform.ValidationError{Message: "agentkit: number not found in this project"}
	// ErrSecretRefNotSupported also matches platform.ErrValidation.
	ErrSecretRefNotSupported = agentcore.ErrSecretRefNotSupported
)

var variableNameRE = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
var secretPartRE = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)

// SecretRef returns a reference accepted by v3 provider credentials.
// Invalid components panic because the returned string has no error channel.
func SecretRef(set, key string) string {
	if !secretPartRE.MatchString(set) || !secretPartRE.MatchString(key) {
		panic("agentkit: invalid secret reference component")
	}
	return "$secrets." + set + "." + key
}

type VariableDefinition = platform.VariableDefinition

// Project resource aliases let AgentKit users provision secrets and numbers
// without importing the versioned low-level package.
type SecretCreate = platform.SecretCreate
type SecretSet = platform.SecretSet
type SecretUpdate = platform.SecretUpdate
type SecretReplace = platform.SecretReplace
type SecretKeyWrite = platform.SecretKeyWrite
type SecretKeyOptions = platform.SecretKeyOptions
type SecretKey = platform.SecretKey
type NumberCreate = platform.NumberCreate
type Number = platform.Number
type SipTrunk = platform.SipTrunk
type SipAuth = platform.SipAuth
type Inbound = platform.Inbound
type InboundCallPolicy = platform.InboundCallPolicy
type InboundEndCallPolicy = platform.InboundEndCallPolicy

func WithVariable(name string, def VariableDefinition) AgentOption {
	if err := validateVariable(name, def); err != nil {
		panic(err)
	}
	// Capture caller-owned slices now, then copy again for each application.
	// Reusing an option must not alias builders or mutate this closure.
	def.Options = append([]any(nil), def.Options...)
	return func(a *agentcore.BaseAgent) {
		if a.Variables == nil {
			a.Variables = map[string]VariableDefinition{}
		}
		value := def
		value.Options = append([]any(nil), def.Options...)
		a.Variables[name] = value
	}
}

func (a *Agent) WithVariable(name string, def VariableDefinition) *Agent {
	if err := validateVariable(name, def); err != nil {
		panic(err)
	}
	clone := a.base.Clone()
	if clone.Variables == nil {
		clone.Variables = map[string]VariableDefinition{}
	}
	def.Options = append([]any(nil), def.Options...)
	clone.Variables[name] = def
	return &Agent{base: clone}
}
func validateVariable(name string, def VariableDefinition) error {
	if !variableNameRE.MatchString(name) {
		return invalidV3f("agentkit: invalid variable name %q", name)
	}
	switch def.Type {
	case "str", "int", "float", "bool", "date", "datetime":
	default:
		return invalidV3f("agentkit: invalid variable type for %s", name)
	}
	if def.Extract && strings.TrimSpace(def.Description) == "" {
		return invalidV3f("agentkit: extracted variable %s requires description", name)
	}
	if utf8.RuneCountInString(def.Description) > 2000 {
		return invalidV3f("agentkit: variable %s description exceeds 2000 characters", name)
	}
	if def.Options != nil {
		if len(def.Options) < 1 || len(def.Options) > 100 {
			return invalidV3f("agentkit: variable %s options must contain 1-100 scalars", name)
		}
		seen := make(map[string]bool, len(def.Options))
		for _, v := range def.Options {
			var kind string
			switch v.(type) {
			case string:
				kind = "string:"
			case bool:
				kind = "bool:"
			case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
				kind = "number:"
			default:
				return invalidV3f("agentkit: variable %s option is not a scalar", name)
			}
			encoded, err := json.Marshal(v)
			if err != nil {
				return invalidV3Cause(fmt.Sprintf("agentkit: variable %s option is not a JSON scalar", name), err)
			}
			value := string(encoded)
			if kind == "number:" {
				// Compare the numbers actually sent as JSON, including integral
				// floats and signed zero, without rounding large integer values.
				number, ok := new(big.Rat).SetString(value)
				if !ok {
					return invalidV3f("agentkit: variable %s option is not a JSON number", name)
				}
				value = number.RatString()
			}
			key := kind + value
			if seen[key] {
				return invalidV3f("agentkit: variable %s options must be unique", name)
			}
			seen[key] = true
		}
	}
	return nil
}

// SaveOptions identifies the stored configuration to create or update.
// Leave AgentID empty to create a new saved agent.
type SaveOptions struct {
	Name    string
	AgentID string
}

// SavedAgent represents a stored agent. Raw exposes the low-level client.
type SavedAgent struct {
	snapshot platform.Agent
	ID       string
	ETag     string
	Name     string
	Raw      *platform.AgentsClient
	client   *AgoraClient
}

func newSavedAgent(c *AgoraClient, r *platform.Response[platform.Agent]) *SavedAgent {
	return &SavedAgent{
		ID: r.Body.AgentID, ETag: r.ETag, Name: r.Body.AgentName,
		Raw: c.Agents, client: c, snapshot: r.Body,
	}
}

// Data returns a detached copy of the last Save, GetSavedAgent or Update response.
// Editing the copy cannot change the handle or the server. No request is sent.
func (d *SavedAgent) Data() platform.Agent {
	data := d.snapshot
	if data.Instructions != nil {
		instructions := *data.Instructions
		data.Instructions = &instructions
	}
	data.Messages = slices.Clone(data.Messages)
	data.Pipeline = slices.Clone(data.Pipeline)
	data.Greeting = slices.Clone(data.Greeting)
	data.FillerWords = slices.Clone(data.FillerWords)
	data.Variables = maps.Clone(data.Variables)
	for name, def := range data.Variables {
		if def.Options != nil {
			def.Options = agentcore.CloneValue(def.Options).([]any)
			data.Variables[name] = def
		}
	}
	return data
}

// Save creates a stored configuration, or updates the saved agent identified
// by opts.AgentID. It does not start a running session.
func (a *Agent) Save(ctx context.Context, opts SaveOptions) (*SavedAgent, error) {
	return a.save(ctx, opts.Name, opts.AgentID)
}

func (a *Agent) save(ctx context.Context, name, id string) (*SavedAgent, error) {
	if a == nil || a.base == nil {
		return nil, invalidV3("agentkit: agent is required")
	}
	c, ok := a.base.Client.(*AgoraClient)
	if !ok || c == nil {
		return nil, misconfiguredV3("agentkit: save requires AgoraClient")
	}
	named := name != ""
	if !named {
		name = fmt.Sprintf("agent-%d", time.Now().Unix())
	}
	body, err := a.toV3(name)
	if err != nil {
		return nil, err
	}
	if err := rejectPreviewProviders(body.Pipeline); err != nil {
		return nil, err
	}
	if err := validateSavedCredentials(body.Pipeline); err != nil {
		return nil, err
	}
	if id == "" {
		r, err := c.Agents.Create(ctx, body)
		if err != nil {
			return nil, err
		}
		return newSavedAgent(c, r), nil
	}
	current, err := c.Agents.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(current.ETag) == "" {
		return nil, platform.ContractViolation(current, errors.New("agent response has no ETag"))
	}
	if !named {
		// Saving by ID without a name keeps the stored name instead of a generated one.
		body.AgentName = current.Body.AgentName
	}
	patch, err := savePatch(current.Body, body)
	if err != nil {
		return nil, err
	}
	r, err := c.Agents.Update(ctx, id, current.ETag, patch)
	if err != nil {
		return nil, translatePrecondition(err)
	}
	return newSavedAgent(c, r), nil
}

func validateSavedCredentials(pipeline *platform.Pipeline) error {
	if pipeline == nil {
		return nil
	}
	for _, module := range []map[string]any{pipeline.ASR, pipeline.MLLM, pipeline.LLM, pipeline.TTS, pipeline.Avatar} {
		credential, _ := module["credential"].(map[string]any)
		fields, _ := credential["fields"].(map[string]string)
		for name, value := range fields {
			if !strings.HasPrefix(value, "$secrets.") || !validSecretReference(value) {
				return invalidV3f("agentkit: saved-agent credential %s must use SecretRef(set, key); direct credentials are allowed only in ephemeral session configs", name)
			}
		}
	}
	return nil
}

func validSecretReference(value string) bool {
	parts := strings.Split(value, ".")
	return len(parts) == 3 && parts[0] == "$secrets" && secretPartRE.MatchString(parts[1]) && secretPartRE.MatchString(parts[2])
}

// GetSavedAgent loads a stored configuration by ID.
func GetSavedAgent(ctx context.Context, c *AgoraClient, id string) (*SavedAgent, error) {
	if c == nil {
		return nil, misconfiguredV3("agentkit: client is required")
	}
	r, err := c.Agents.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return newSavedAgent(c, r), nil
}

// Update saves config over this stored agent and returns a handle with the new
// ETag. Both handles must belong to the same AgoraClient instance.
func (d *SavedAgent) Update(ctx context.Context, config *Agent) (*SavedAgent, error) {
	if d == nil || d.client == nil || d.ID == "" {
		return nil, invalidV3("agentkit: saved agent with ID and client is required")
	}
	if config == nil || config.base == nil {
		return nil, invalidV3("agentkit: agent config is required")
	}
	c, ok := config.base.Client.(*AgoraClient)
	if !ok || c != d.client {
		return nil, invalidV3("agentkit: saved agent update requires the same AgoraClient instance")
	}
	return config.Save(ctx, SaveOptions{Name: d.Name, AgentID: d.ID})
}

// CreateSession builds a v3 session that starts this saved agent.
func (d *SavedAgent) CreateSession(opts CreateSessionOptions) *AgentSession {
	if d == nil || d.client == nil || d.ID == "" {
		return &AgentSession{
			backend:  sessionBackendV3Saved,
			status:   StatusIdle,
			handlers: make(map[string][]EventHandler),
			initErr:  invalidV3("agentkit: saved agent with ID and client is required"),
		}
	}
	session := newV3AgentSession(NewAgent(d.client), d.client, opts, d.ID)
	return session
}

func (d *SavedAgent) Delete(ctx context.Context) error {
	_, err := d.Raw.Delete(ctx, d.ID)
	return err
}

func translatePrecondition(err error) error {
	var apiErr *core.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusPreconditionFailed {
		return errors.Join(ErrPreconditionFailed, err)
	}
	return err
}

func (a *Agent) toV3(name string) (platform.AgentCreate, error) {
	b := a.base
	unsupported := []string{}
	if b.PipelineID != "" {
		unsupported = append(unsupported, "pipelineId")
	}
	if b.Sal != nil {
		unsupported = append(unsupported, "sal")
	}
	for name, def := range b.Variables {
		if err := validateVariable(name, def); err != nil {
			unsupported = append(unsupported, fmt.Sprintf("variables.%s (%v)", name, err))
		}
	}
	pipe := &platform.Pipeline{Mode: "cascaded"}
	if b.MLLM != nil {
		if b.STT != nil || b.TTS != nil || b.LLM != nil || b.TurnDetection != nil {
			return platform.AgentCreate{}, fmt.Errorf("%w: realtime MLLM cannot include cascaded stages or cascaded turn detection", ErrUnsupportedField)
		}
		pipe.Mode = "realtime"
		var bad []string
		pipe.MLLM, bad = convertModule("mllm", b.MLLM)
		unsupported = append(unsupported, bad...)
		if b.RealtimeTurnDetection != nil && b.MLLM["turn_detection"] != nil && !hasDefaultTurnDetection(b.MLLM) {
			unsupported = append(unsupported, "pipeline.turn_detection (set either WithRealtimeTurnDetection or vendor TurnDetection, not both)")
		} else if b.RealtimeTurnDetection != nil {
			td, tdBad := convertRealtimeTurnDetection(b.RealtimeTurnDetection)
			pipe.TurnDetection = td
			unsupported = append(unsupported, tdBad...)
			if b.MLLM["vendor"] == "gemini_duplex" && td["type"] != "server_vad" {
				unsupported = append(unsupported, "pipeline.turn_detection (Gemini Live Duplex supports only server_vad)")
			}
		} else if rawTD, ok := b.MLLM["turn_detection"]; ok && rawTD != nil {
			td, tdBad := convertLegacyMllmTurnDetection(rawTD)
			pipe.TurnDetection = td
			unsupported = append(unsupported, tdBad...)
		}
	} else if b.RealtimeTurnDetection != nil {
		return platform.AgentCreate{}, fmt.Errorf("%w: realtime turn detection requires an MLLM vendor", ErrUnsupportedField)
	}
	var modules []struct {
		name   string
		config map[string]interface{}
		target *map[string]any
	}
	if b.STT != nil {
		modules = append(modules, struct {
			name   string
			config map[string]interface{}
			target *map[string]any
		}{"asr", b.STT, &pipe.ASR})
	}
	if b.LLM != nil {
		modules = append(modules, struct {
			name   string
			config map[string]interface{}
			target *map[string]any
		}{"llm", b.LLM, &pipe.LLM})
	}
	if b.TTS != nil {
		modules = append(modules, struct {
			name   string
			config map[string]interface{}
			target *map[string]any
		}{"tts", b.TTS, &pipe.TTS})
	}
	if b.Avatar != nil {
		modules = append(modules, struct {
			name   string
			config map[string]interface{}
			target *map[string]any
		}{"avatar", b.Avatar, &pipe.Avatar})
	}
	for _, m := range modules {
		converted, bad := convertModule(m.name, m.config)
		*m.target = converted
		unsupported = append(unsupported, bad...)
	}
	turn := b.TurnDetection
	if turn != nil && turn.Language != nil {
		if pipe.ASR == nil {
			pipe.ASR = map[string]any{"vendor": "ares", "credential": map[string]any{"mode": "managed"}}
		}
		language := string(*turn.Language)
		if language == "" {
			language = "en-US"
		}
		pipe.ASR["language"] = language
		if vendor, _ := pipe.ASR["vendor"].(string); asrNeedsParameterLanguage(vendor) {
			params, _ := pipe.ASR["params"].(map[string]any)
			if params == nil {
				params = map[string]any{}
				pipe.ASR["params"] = params
			}
			if _, exists := params["language"]; !exists {
				params["language"] = language
			}
		}
	}
	if turn != nil {
		td, bad := convertTurnDetection(turn)
		pipe.TurnDetection = td
		unsupported = append(unsupported, bad...)
	}
	if silence := b.Silence; silence != nil {
		if silence.TimeoutMs < 0 || silence.TimeoutMs > 60000 {
			unsupported = append(unsupported, "pipeline.silence_config.timeout_ms")
		}
		if silence.Action != SilenceActionSpeak && silence.Action != SilenceActionThink {
			unsupported = append(unsupported, "pipeline.silence_config.action")
		}
		m, _ := agentcore.StructToMap(silence)
		m["enabled"] = true
		pipe.SilenceConfig = m
	}
	var out platform.AgentCreate
	out.AgentName = name
	if pipe.MLLM != nil || len(modules) > 0 || pipe.ASR != nil || pipe.TurnDetection != nil || pipe.SilenceConfig != nil {
		out.Pipeline = pipe
	}
	out.Variables = b.Variables
	llm := b.LLM
	if llm != nil {
		if x, ok := llm["template_variables"]; ok && x != nil && !emptyValue(x) {
			unsupported = append(unsupported, "llm.template_variables")
		}
	}
	for _, m := range b.Messages {
		if m.Role != "user" && m.Role != "assistant" {
			unsupported = append(unsupported, "messages (use WithInstructions() for system instructions)")
			break
		}
	}
	out.Messages = slices.Clone(b.Messages)
	if b.InstructionsSet || b.Instructions != "" {
		out.Instructions = &b.Instructions
	}
	opts := b.GreetingOptions
	if opts.On != "" && opts.On != EachJoin && opts.On != FirstJoin {
		unsupported = append(unsupported, "greeting.on")
	}
	if opts.DelayMs < 0 || opts.DelayMs > 5000 {
		unsupported = append(unsupported, "greeting.delay_ms")
	}
	if b.Greeting != "" || opts != (GreetingOptions{}) {
		greeting := platform.Greeting{Mode: "text", Text: b.Greeting, On: opts.On}
		if opts.DelayMs != 0 {
			greeting.DelayMs = &opts.DelayMs
		}
		out.Greeting = greeting
	}
	if b.FillerWords != nil {
		fw, bad := convertFillerWords(b.FillerWords)
		out.FillerWords = fw
		unsupported = append(unsupported, bad...)
	}
	if len(unsupported) > 0 {
		sort.Strings(unsupported)
		return platform.AgentCreate{}, fmt.Errorf("%w: %s", ErrUnsupportedField, strings.Join(unsupported, ", "))
	}
	return out, nil
}

func emptyValue(x any) bool {
	switch v := x.(type) {
	case map[string]any:
		return len(v) == 0
	case []any:
		return len(v) == 0
	}
	return false
}

func convertFillerWords(f *FillerWordsConfig) (map[string]any, []string) {
	out := map[string]any{"enabled": f.Enabled == nil || *f.Enabled}
	var bad []string
	if f.Trigger != nil {
		trigger := *f.Trigger
		if trigger.Mode == "" {
			trigger.Mode = FillerWordsTriggerModeFixedTime
		}
		if trigger.Mode != FillerWordsTriggerModeFixedTime {
			bad = append(bad, "fillerWords.trigger.mode")
		}
		if trigger.ResponseWaitMs < 100 || trigger.ResponseWaitMs > 10000 {
			bad = append(bad, "fillerWords.trigger.response_wait_ms")
		}
		out["trigger"] = trigger
	}
	if f.Content != nil {
		content := *f.Content
		switch content.Mode {
		case FillerWordsContentModeStatic:
			if content.SelectionRule == "" {
				content.SelectionRule = FillerWordsSelectionRuleShuffle
			}
			if content.SelectionRule != FillerWordsSelectionRuleShuffle && content.SelectionRule != FillerWordsSelectionRuleRoundRobin {
				bad = append(bad, "fillerWords.content.selection_rule")
			}
			if len(content.Phrases) < 1 || len(content.Phrases) > 100 || slices.Contains(content.Phrases, "") {
				bad = append(bad, "fillerWords.content.phrases")
			}
			if content.Instructions != "" || content.FallbackStrategy != "" {
				bad = append(bad, "fillerWords.content")
			}
		case FillerWordsContentModeGenerated:
			if strings.TrimSpace(content.Instructions) == "" {
				bad = append(bad, "fillerWords.content.instructions")
			}
			if content.FallbackStrategy != "" && content.FallbackStrategy != FillerWordsFallbackStrategyStatic {
				bad = append(bad, "fillerWords.content.fallback_strategy")
			}
			if content.Phrases != nil || content.SelectionRule != "" {
				bad = append(bad, "fillerWords.content")
			}
		default:
			bad = append(bad, "fillerWords.content.mode")
		}
		out["content"] = content
	}
	return out, bad
}

func convertMcpServers(raw any) ([]map[string]any, bool) {
	mapTyped := func(s *Agora.McpServer) (map[string]any, bool) {
		if s == nil {
			return nil, true
		}
		entry := map[string]any{
			"name":     s.Name,
			"endpoint": s.Endpoint,
		}
		if s.Transport != nil && strings.TrimSpace(*s.Transport) != "" {
			entry["transport"] = *s.Transport
		} else {
			entry["transport"] = "streamable_http"
		}
		if len(s.Headers) > 0 {
			headers := make(map[string]string, len(s.Headers))
			maps.Copy(headers, s.Headers)
			entry["headers"] = headers
		}
		// Distinguish nil (omit -> allow all tools) from non-nil empty []string{} (serialize [] -> allow no tools).
		if s.AllowedTools != nil {
			tools := make([]string, len(s.AllowedTools))
			copy(tools, s.AllowedTools)
			entry["allowed_tools"] = tools
		}
		if s.TimeoutMs != nil {
			entry["timeout_ms"] = *s.TimeoutMs
		}
		return entry, false
	}
	mapGeneric := func(m map[string]any) (map[string]any, bool) {
		if m == nil {
			return nil, true
		}
		cloned, _ := agentcore.CloneValue(m).(map[string]any)
		if cloned == nil {
			return nil, true
		}
		transport, _ := cloned["transport"].(string)
		if strings.TrimSpace(transport) == "" {
			cloned["transport"] = "streamable_http"
		}
		return cloned, false
	}

	switch servers := raw.(type) {
	case []*Agora.McpServer:
		out := make([]map[string]any, 0, len(servers))
		for _, s := range servers {
			entry, bad := mapTyped(s)
			if bad {
				return nil, true
			}
			out = append(out, entry)
		}
		return out, false
	case []Agora.McpServer:
		out := make([]map[string]any, 0, len(servers))
		for i := range servers {
			entry, bad := mapTyped(&servers[i])
			if bad {
				return nil, true
			}
			out = append(out, entry)
		}
		return out, false
	case []map[string]any:
		out := make([]map[string]any, 0, len(servers))
		for _, m := range servers {
			entry, bad := mapGeneric(m)
			if bad {
				return nil, true
			}
			out = append(out, entry)
		}
		return out, false
	case []any:
		out := make([]map[string]any, 0, len(servers))
		for _, item := range servers {
			switch s := item.(type) {
			case *Agora.McpServer:
				entry, bad := mapTyped(s)
				if bad {
					return nil, true
				}
				out = append(out, entry)
			case Agora.McpServer:
				entry, bad := mapTyped(&s)
				if bad {
					return nil, true
				}
				out = append(out, entry)
			case map[string]any:
				entry, bad := mapGeneric(s)
				if bad {
					return nil, true
				}
				out = append(out, entry)
			default:
				return nil, true
			}
		}
		return out, false
	default:
		data, err := json.Marshal(raw)
		if err != nil {
			return nil, true
		}
		var decoded []map[string]any
		if err := json.Unmarshal(data, &decoded); err != nil {
			return nil, true
		}
		out := make([]map[string]any, 0, len(decoded))
		for _, m := range decoded {
			entry, bad := mapGeneric(m)
			if bad {
				return nil, true
			}
			out = append(out, entry)
		}
		return out, false
	}
}

func convertModule(name string, input map[string]interface{}) (map[string]any, []string) {
	bedrockStyle := name == "llm" && input["style"] == "bedrock"
	allowed := map[string]bool{"vendor": true, "params": true, "url": true}
	for _, key := range map[string][]string{"mllm": {"model", "headers", "max_history", "input_modalities", "output_modalities", "tools", "mcp_servers"}, "asr": {"language", "model"}, "llm": {"style", "model", "input_modalities", "output_modalities", "max_history", "failure_message", "mcp_servers", "tools", "headers"}, "tts": {"headers", "skip_patterns"}}[name] {
		allowed[key] = true
	}
	consumed := map[string]bool{"credential_mode": true, "api_key": true, "template_variables": true, "turn_detection": true, "enable": true, "_minimax_preset_model": true, "keywords": name == "asr"}
	out := map[string]any{}
	bad := []string{}
	for k, v := range input {
		if bedrockStyle && (k == "region" || k == "access_key" || k == "secret_key") {
			continue
		}
		if allowed[k] {
			out[k] = agentcore.CloneValue(v)
		} else if !consumed[k] && v != nil {
			bad = append(bad, name+"."+k)
		}
	}
	if tools, ok := out["tools"]; ok {
		data, err := json.Marshal(tools)
		var normalized []map[string]any
		if err != nil || json.Unmarshal(data, &normalized) != nil {
			bad = append(bad, name+".tools")
		}
		for _, tool := range normalized {
			if tool == nil {
				bad = append(bad, name+".tools")
				continue
			}
			fn, _ := tool["function"].(map[string]any)
			for k, v := range fn {
				tool[k] = v
			}
			delete(tool, "function")
			if tool["execution"] == nil {
				tool["execution"] = map[string]any{"mode": "sync"}
			}
			if tool["description"] == nil || tool["description"] == "" {
				bad = append(bad, name+".tools.description")
			}
		}
		out["tools"] = normalized
	}
	if mcpServers, ok := out["mcp_servers"]; ok && mcpServers != nil {
		normalized, mcpErr := convertMcpServers(mcpServers)
		if mcpErr {
			bad = append(bad, name+".mcp_servers")
		} else {
			out["mcp_servers"] = normalized
		}
	}
	params, _ := out["params"].(map[string]interface{})
	if params == nil {
		params = map[string]interface{}{}
	}
	vendor, _ := input["vendor"].(string)
	if bedrockStyle {
		if vendor == "" {
			vendor = "amazon"
		}
		out["vendor"] = vendor
		if region, ok := input["region"]; ok {
			params["region"] = agentcore.CloneValue(region)
		}
	}
	if name == "asr" {
		if keywords, ok := input["keywords"]; ok {
			params["keywords"] = agentcore.CloneValue(keywords)
		}
		if _, exists := out["language"]; !exists {
			if language, ok := params["language"]; ok {
				out["language"] = language
			} else if vendor == "ares" {
				out["language"] = "en-US"
			}
		}
		if asrNeedsParameterLanguage(vendor) {
			if _, exists := params["language"]; !exists {
				if language, ok := out["language"]; ok {
					params["language"] = language
				}
			}
		} else {
			delete(params, "language")
		}
		for _, alias := range []string{"ws_url", "uri"} {
			if endpoint, ok := params[alias]; ok {
				if _, exists := out["url"]; !exists {
					out["url"] = endpoint
				}
				delete(params, alias)
			}
		}
	}
	var urlCredential string
	if name == "llm" && (input["style"] == "gemini" || vendor == "gemini") {
		if endpoint, ok := out["url"].(string); ok {
			parsed, err := url.Parse(endpoint)
			if err != nil {
				bad = append(bad, "llm.url")
			} else {
				query := parsed.Query()
				urlCredential = query.Get("key")
				query.Del("key")
				parsed.RawQuery = query.Encode()
				out["url"] = parsed.String()
			}
		}
	}
	if name == "avatar" && vendor == "heygen" {
		vendor = "liveavatar"
		out["vendor"] = vendor
	}
	fields := map[string]string{}
	if name == "asr" && vendor == "rtzr" {
		for _, k := range []string{"client_id", "client_secret"} {
			if v, ok := params[k].(string); ok && v != "" {
				fields[k] = v
			} else {
				bad = append(bad, "asr.credential."+k)
			}
			delete(params, k)
		}
	}
	if key, _ := input["api_key"].(string); key == "" && urlCredential != "" {
		fields["api_key"] = urlCredential
	}
	if bedrockStyle {
		for _, field := range []string{"access_key", "secret_key"} {
			if value, ok := input[field].(string); ok && value != "" {
				fields[field] = value
			}
		}
	}
	if key, _ := input["api_key"].(string); key != "" {
		fields[credentialFieldName(name, vendor, "api_key")] = key
	}
	for _, k := range []string{"api_key", "key", "api_subscription_key", "app_key", "spatius_api_key"} {
		if s, ok := params[k].(string); ok && s != "" {
			fieldName := credentialFieldName(name, vendor, k)
			if prior := fields[fieldName]; prior != "" && prior != s {
				bad = append(bad, name+".params."+k+" (ambiguous credential)")
			} else {
				fields[fieldName] = s
			}
			delete(params, k)
		}
	}
	if name == "tts" && vendor == "tencent" {
		if value, ok := params["secret_id"].(string); ok && value != "" {
			fields["secret_id"] = value
			delete(params, "secret_id")
		}
	}
	for _, k := range []string{"access_key_id", "secret_access_key", "aws_access_key_id", "aws_secret_access_key", "access_key", "secret_key", "adc_credentials_string", "credentials"} {
		if value, ok := params[k].(string); ok && value != "" {
			fieldName := credentialFieldName(name, vendor, k)
			fields[fieldName] = value
			delete(params, k)
		}
	}
	for _, k := range []string{"credentials", "access_key_id", "secret_access_key", "aws_access_key_id", "aws_secret_access_key", "access_key", "secret_key", "adc_credentials_string"} {
		if v, ok := params[k]; ok && v != nil && v != "" {
			bad = append(bad, name+".params."+k)
		}
	}
	for _, k := range []string{"url", "base_url"} {
		if _, ok := out["url"]; !ok {
			if v, ok := params[k]; ok {
				out["url"] = v
			}
		}
		delete(params, k)
	}
	if name == "mllm" {
		if vendor == "gemini" || vendor == "vertexai" || out["url"] == "" {
			delete(out, "url")
		}
		if vendor == "azure" && out["url"] == nil {
			bad = append(bad, "mllm.url")
		}
		switch vendor {
		case "openai", "azure", "gemini", "vertexai", "openai_gpt_live", "xai":
			if len(fields) != 1 || (fields["api_key"] == "" && (vendor != "vertexai" || fields["adc_credentials_string"] == "")) {
				bad = append(bad, "mllm.credential")
			}
		default:
			if len(fields) == 0 {
				bad = append(bad, "mllm.credential")
			}
		}
		if rawMaxHistory, ok := out["max_history"]; ok && rawMaxHistory != nil {
			switch n := rawMaxHistory.(type) {
			case int:
				if n < 1 || n > 1024 {
					bad = append(bad, "mllm.max_history")
				}
			case float64:
				if float64(int(n)) != n || n < 1 || n > 1024 {
					bad = append(bad, "mllm.max_history")
				}
			default:
				bad = append(bad, "mllm.max_history")
			}
		}
		if rawHeaders, ok := out["headers"]; ok && rawHeaders != nil {
			if headers, ok := rawHeaders.(map[string]string); ok {
				for hk, hv := range headers {
					if strings.Contains(hv, "$secrets.") {
						bad = append(bad, "mllm.headers."+hk)
					}
				}
			}
		}
	}
	if name == "mllm" || name == "llm" || name == "asr" {
		if _, ok := out["model"]; !ok {
			if v, ok := params["model"]; ok {
				out["model"] = v
			}
		}
		delete(params, "model")
	}
	if name == "tts" {
		if v, ok := input["_minimax_preset_model"]; ok {
			params["model"] = v
		}
	}
	if name == "tts" && vendor == "minimax" {
		voice, _ := params["voice_setting"].(map[string]any)
		if voice == nil {
			voice = map[string]any{}
		}
		if _, ok := voice["speed"]; !ok {
			voice["speed"] = 1.0
		}
		params["voice_setting"] = voice
	}
	if name == "avatar" {
		vendor, _ := out["vendor"].(string)
		switch vendor {
		case "akool", "liveavatar", "anam", "sensetime", "spatius", "generic":
		default:
			bad = append(bad, name+".vendor")
		}
		if v, ok := input["enable"]; ok {
			out["enabled"] = v
		} else {
			out["enabled"] = true
		}
	} else if v, ok := input["enable"].(bool); ok && !v {
		bad = append(bad, name+".enable")
	}
	if name == "tts" {
		if v, ok := out["skip_patterns"]; ok && !emptyValue(v) {
			bad = append(bad, name+".skip_patterns")
		}
	}
	if len(params) > 0 {
		out["params"] = params
	} else {
		delete(out, "params")
	}
	credential := map[string]any{"mode": "managed"}
	if len(fields) > 0 {
		credential = map[string]any{"mode": "byok", "fields": fields}
	} else {
		delete(out, "url")
	}
	if mode, ok := input["credential_mode"]; ok && mode != credential["mode"] {
		bad = append(bad, name+".credential_mode")
	}
	out["credential"] = credential
	return out, bad
}

func credentialFieldName(module, vendor, field string) string {
	// Legacy providers use key while Platform uses provider-specific field names.
	if field == "key" {
		field = "api_key"
	}
	switch module {
	case "asr":
		switch vendor {
		case "microsoft", "speechmatics":
			if field == "api_key" {
				return "key"
			}
		case "google":
			if field == "api_key" {
				return "adc_credentials_string"
			}
		}
	case "tts":
		switch vendor {
		case "elevenlabs", "microsoft", "minimax", "minimax_duplex":
			if field == "api_key" {
				return "key"
			}
		case "google":
			if field == "api_key" {
				return "credentials"
			}
		case "sarvam":
			if field == "api_key" {
				return "api_subscription_key"
			}
		case "amazon":
			if field == "access_key_id" {
				return "aws_access_key_id"
			}
			if field == "secret_access_key" {
				return "aws_secret_access_key"
			}
		}
	}
	return field
}

func convertRealtimeTurnDetection(td *RealtimeTurnDetection) (map[string]any, []string) {
	if td == nil {
		return nil, nil
	}
	out, err := agentcore.StructToMap(td)
	if err != nil {
		return nil, []string{"pipeline.turn_detection"}
	}
	return normalizeAndValidateRealtimeTurnDetection(out)
}

// hasDefaultTurnDetection reports whether an MLLM config carries only the plain
// server_vad that Rime Prism and Gemini Live Duplex add, which
// WithRealtimeTurnDetection can replace.
func hasDefaultTurnDetection(mllm map[string]interface{}) bool {
	if mllm["vendor"] != "rime" && mllm["vendor"] != "gemini_duplex" {
		return false
	}
	turn, err := agentcore.StructToMap(mllm["turn_detection"])
	return err == nil && len(turn) == 1 && turn["mode"] == "server_vad"
}

func convertLegacyMllmTurnDetection(raw any) (map[string]any, []string) {
	turn, err := agentcore.StructToMap(raw)
	if err != nil || turn == nil {
		return nil, []string{"pipeline.turn_detection"}
	}
	if mode, ok := turn["mode"].(string); ok && mode != "" {
		settings, _ := turn[mode+"_config"].(map[string]any)
		if settings == nil {
			settings = map[string]any{}
		}
		settings["type"] = mode
		turn = settings
	}
	return normalizeAndValidateRealtimeTurnDetection(turn)
}

func normalizeRealtimeSensitivity(value string) (string, bool) {
	switch value {
	case "high", "START_SENSITIVITY_HIGH", "END_SENSITIVITY_HIGH":
		return "high", true
	case "low", "START_SENSITIVITY_LOW", "END_SENSITIVITY_LOW":
		return "low", true
	default:
		return "", false
	}
}

func normalizeAndValidateRealtimeTurnDetection(m map[string]any) (map[string]any, []string) {
	var bad []string
	tdType, _ := m["type"].(string)
	switch tdType {
	case "server_vad":
		if raw, ok := m["start_of_speech_sensitivity"].(string); ok && raw != "" {
			if normalized, valid := normalizeRealtimeSensitivity(raw); valid {
				m["start_of_speech_sensitivity"] = normalized
			} else {
				bad = append(bad, "pipeline.turn_detection.start_of_speech_sensitivity")
			}
		}
		if raw, ok := m["end_of_speech_sensitivity"].(string); ok && raw != "" {
			if normalized, valid := normalizeRealtimeSensitivity(raw); valid {
				m["end_of_speech_sensitivity"] = normalized
			} else {
				bad = append(bad, "pipeline.turn_detection.end_of_speech_sensitivity")
			}
		}
		if v, ok := m["threshold"].(float64); ok && (v < 0 || v > 1) {
			bad = append(bad, "pipeline.turn_detection.threshold")
		}
		for _, k := range []string{"prefix_padding_ms", "silence_duration_ms", "idle_timeout_ms"} {
			if v, ok := m[k].(float64); ok && v < 0 {
				bad = append(bad, "pipeline.turn_detection."+k)
			}
		}
	case "semantic_vad":
		if raw, ok := m["eagerness"].(string); ok && raw != "" {
			switch raw {
			case "auto", "low", "medium", "high":
			default:
				bad = append(bad, "pipeline.turn_detection.eagerness")
			}
		}
	case "agora_vad":
		if v, ok := m["threshold"].(float64); ok && (v <= 0 || v >= 1) {
			bad = append(bad, "pipeline.turn_detection.threshold")
		}
		for _, k := range []string{"interrupt_duration_ms", "speaking_interrupt_duration_ms", "prefix_padding_ms", "silence_duration_ms"} {
			if v, ok := m[k].(float64); ok && v < 0 {
				bad = append(bad, "pipeline.turn_detection."+k)
			}
		}
	default:
		bad = append(bad, "pipeline.turn_detection.type")
	}
	return m, bad
}

func convertTurnDetection(td *TurnDetectionConfig) (map[string]any, []string) {
	out, err := agentcore.StructToMap(td)
	if err != nil {
		return nil, []string{"turnDetection"}
	}
	delete(out, "language")
	var bad []string
	check := func(path string, value *int, min, max int) {
		if value != nil && (*value < min || *value > max) {
			bad = append(bad, "turnDetection."+path)
		}
	}
	if v := td.SpeechThreshold; v != nil && (*v <= 0 || *v >= 1) {
		bad = append(bad, "turnDetection.speech_threshold")
	}
	if b := td.StartOfSpeech; b != nil {
		switch b.Type {
		case "semantic", "vad":
			check("start_of_speech.interrupt_duration_ms", b.InterruptDurationMs, 120, 1200)
			check("start_of_speech.speaking_interrupt_duration_ms", b.SpeakingInterruptDurationMs, 120, 1200)
			check("start_of_speech.prefix_padding_ms", b.PrefixPaddingMs, 0, 5000)
		case "manual":
			if b.InterruptDurationMs != nil || b.SpeakingInterruptDurationMs != nil || b.PrefixPaddingMs != nil {
				bad = append(bad, "turnDetection.start_of_speech")
			}
		default:
			bad = append(bad, "turnDetection.start_of_speech.type")
		}
	}
	if b := td.EndOfSpeech; b != nil {
		if b.Type != "semantic" && b.Type != "vad" && b.Type != "manual" {
			bad = append(bad, "turnDetection.end_of_speech.type")
		}
		if b.Type != "semantic" && (b.MaxWaitMs != nil || b.PauseStateEnabled != nil) || b.Type == "manual" && b.SilenceDurationMs != nil {
			bad = append(bad, "turnDetection.end_of_speech")
		}
		check("end_of_speech.silence_duration_ms", b.SilenceDurationMs, 120, 2000)
		if b.MaxWaitMs != nil && *b.MaxWaitMs != -1 {
			check("end_of_speech.max_wait_ms", b.MaxWaitMs, 500, 10000)
		}
	}
	if i := td.Interruption; i != nil {
		valid := false
		switch i.Mode {
		case "off":
			valid = len(i.Keywords) == 0 && (i.WhenOff == "" || i.WhenOff == "append" || i.WhenOff == "ignore")
		case "start_of_speech":
			valid = len(i.Keywords) == 0 && i.WhenOff == ""
		case "keywords":
			valid = i.WhenOff == "" && len(i.Keywords) > 0 && len(i.Keywords) <= 128
			for _, word := range i.Keywords {
				if word == "" {
					valid = false
				}
			}
		}
		if !valid {
			bad = append(bad, "turnDetection.interruption")
		}
	}
	return out, bad
}

func savePatch(old platform.Agent, new platform.AgentCreate) (platform.AgentPatch, error) {
	b, err := json.Marshal(new)
	if err != nil {
		return nil, err
	}
	var fresh map[string]any
	if err = json.Unmarshal(b, &fresh); err != nil {
		return nil, err
	}
	if new.Messages != nil && len(new.Messages) == 0 {
		fresh["messages"] = []any{}
	}
	oldMap := map[string]any{}
	for k, v := range map[string]any{"agent_name": old.AgentName, "instructions": old.Instructions, "messages": old.Messages, "greeting": old.Greeting, "variables": old.Variables, "pipeline": old.Pipeline, "filler_words": old.FillerWords} {
		if raw, ok := v.(json.RawMessage); ok {
			if len(raw) > 0 {
				var decoded any
				if json.Unmarshal(raw, &decoded) == nil {
					oldMap[k] = decoded
				}
			}
		} else if v != nil {
			encoded, _ := json.Marshal(v)
			var decoded any
			if json.Unmarshal(encoded, &decoded) == nil {
				oldMap[k] = decoded
			}
		}
	}
	patch := clearMissing(oldMap, fresh, "")
	clearUnsetHeaders(patch)
	return patch, nil
}

// clearUnsetHeaders removes saved provider headers that the new config doesn't
// set. The API never returns headers, so the old snapshot can't show them.
func clearUnsetHeaders(patch map[string]any) {
	pipeline, _ := patch["pipeline"].(map[string]any)
	for _, name := range []string{"llm", "tts", "mllm"} {
		stage, ok := pipeline[name].(map[string]any)
		if !ok {
			continue
		}
		if _, set := stage["headers"]; !set {
			stage["headers"] = nil
		}
	}
}

func clearMissing(old, new map[string]any, path string) map[string]any {
	allowed := map[string]map[string]bool{
		"":         {"agent_name": true, "instructions": true, "messages": true, "greeting": true, "variables": true, "pipeline": true, "filler_words": true},
		"pipeline": {"mllm": true, "mode": true, "asr": true, "llm": true, "tts": true, "avatar": true, "turn_detection": true, "silence_config": true},
	}
	moduleAllowed := map[string]bool{"credential": true, "vendor": true, "model": true, "style": true, "language": true, "enabled": true, "params": true, "url": true, "headers": true, "input_modalities": true, "output_modalities": true, "max_history": true, "failure_message": true, "mcp_servers": true, "tools": true, "skip_patterns": true}
	for k, ov := range old {
		if path == "" && !allowed[""][k] {
			continue
		}
		if path == "" && k == "pipeline" {
			if _, ok := new[k]; !ok {
				// The v3 API rejects pipeline: null on PATCH /agents/{id}; omit to keep unchanged.
				continue
			}
		}
		if path == "pipeline" && !allowed["pipeline"][k] {
			continue
		}
		if path == "pipeline" && k != "avatar" && k != "mode" && k != "turn_detection" && k != "silence_config" && (new["mode"] == "realtime") != (k == "mllm") {
			continue
		}
		isModule := path == "pipeline.mllm" || path == "pipeline.asr" || path == "pipeline.llm" || path == "pipeline.tts" || path == "pipeline.avatar"
		if isModule && !moduleAllowed[k] {
			continue
		}
		if path == "pipeline.tts" && k == "model" {
			// ResolvedTts.model is a read-only response field; TtsPatch rejects top-level model.
			continue
		}
		if isModule && k == "credential" {
			vendor, _ := old["vendor"].(string)
			new[k] = credentialMergePatch(new[k], path[strings.LastIndex(path, ".")+1:], vendor)
			continue // resolved credentials can contain server-owned metadata
		}
		if nv, ok := new[k]; !ok {
			if ov == nil {
				continue // already unset
			}
			if path == "pipeline" && (k == "llm" || k == "tts" || k == "mllm") {
				// The pipeline requires these stages, so an update that omits one keeps the saved stage.
				continue
			}
			new[k] = nil
		} else if nm, ok := nv.(map[string]any); ok {
			if om, ok := ov.(map[string]any); ok {
				if path == "pipeline" && k == "turn_detection" && om["type"] != nm["type"] {
					// Changing the variant replaces the object: the API clears the old variant's fields.
					continue
				}
				new[k] = clearMissing(om, nm, joinPath(path, k))
			}
		}
	}
	return new
}

func credentialMergePatch(value any, module, oldVendor string) any {
	credential, ok := value.(map[string]any)
	if !ok {
		return value
	}
	if credential["mode"] == "managed" {
		// Managed credentials have no fields. The v3 API rejects
		// "fields": null on PATCH; a {"mode":"managed"} credential replaces any
		// previous BYOK credential as a whole.
		delete(credential, "fields")
		return credential
	}
	fields, ok := credential["fields"].(map[string]any)
	if !ok {
		if typed, typedOK := credential["fields"].(map[string]string); typedOK {
			fields = make(map[string]any, len(typed))
			for key, field := range typed {
				fields[key] = field
			}
			credential["fields"] = fields
		}
	}
	if fields != nil {
		// Credential values are write-only in GET responses. Remove stale
		// provider keys before overlaying the caller's current SecretRefs.
		for _, key := range knownCredentialFields(module, oldVendor) {
			if _, exists := fields[key]; !exists {
				fields[key] = nil
			}
		}
	}
	return credential
}

func knownCredentialFields(module, vendor string) []string {
	if module == "mllm" && vendor == "vertexai" {
		return []string{"api_key", "adc_credentials_string"}
	}
	switch module {
	case "asr":
		switch vendor {
		case "rtzr":
			return []string{"client_id", "client_secret"}
		case "amazon":
			return []string{"api_key", "access_key_id", "secret_access_key"}
		case "assemblyai", "deepgram", "gemini", "openai", "sarvam", "smallestai", "xai":
			return []string{"api_key"}
		case "google":
			return []string{"adc_credentials_string"}
		case "microsoft", "speechmatics":
			return []string{"key"}
		}
	case "tts":
		switch vendor {
		case "amazon":
			return []string{"aws_access_key_id", "aws_secret_access_key"}
		case "elevenlabs", "microsoft", "minimax", "minimax_duplex":
			return []string{"key"}
		case "google":
			return []string{"credentials"}
		case "sarvam":
			return []string{"api_subscription_key"}
		case "tencent":
			return []string{"secret_id", "secret_key"}
		default:
			return []string{"api_key"}
		}
	case "llm":
		if vendor == "amazon" {
			return []string{"api_key", "access_key", "secret_key"}
		}
		return []string{"api_key"}
	case "avatar":
		switch vendor {
		case "sensetime":
			return []string{"app_key"}
		case "spatius":
			return []string{"spatius_api_key"}
		default:
			return []string{"api_key"}
		}
	}
	return nil
}
func joinPath(a, b string) string {
	if a == "" {
		return b
	}
	return a + "." + b
}

// These ASR providers require their own language parameter in addition to the pipeline language.
func asrNeedsParameterLanguage(vendor string) bool {
	switch vendor {
	case "assemblyai", "google", "microsoft", "sarvam", "speechmatics":
		return true
	default:
		return false
	}
}
