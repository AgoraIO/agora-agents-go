package vendors

import "strings"

// Gemini 3.8 MLLM model names.
//
// The models/ prefix is part of the requested model ID.
const (
	GeminiLiveModel38Live                 = "models/gemini-3.8-live"
	GeminiLiveModel38LiveExtendedThinking = "models/gemini-3.8-live-extended-thinking"
)

// The low-latency Gemini voice model is the default.
const GeminiLiveDefaultModel = GeminiLiveModel38Live

// Gemini Live preview models. They are served only by the preview endpoint.
// GeminiLiveModel4Live accepts GeminiLiveOptions.ThinkingLevel.
// GeminiLiveModel4LiveTranslate is Live Translate: set
// GeminiLiveOptions.TranslateTo to use it.
// GeminiLiveModelLive1 is the Gemini Live 1 preview voice model; it accepts
// ThinkingLevel. The ID is sent with its models/ prefix.
const (
	GeminiLiveModel4Live          = "gemini-4-live"
	GeminiLiveModel4LiveTranslate = "gemini-4-live-translate"
	GeminiLiveModelLive1          = "models/gemini-live-1"
)

// geminiLiveModel is one row of the Gemini Live model table.
type geminiLiveModel struct {
	// preview routes the session to the preview endpoint with
	// agora-feature: gemini. The request body is the GA body either way.
	preview bool
	// extendedThinking sends GeminiLiveOptions.ThinkingLevel as
	// params.thinking_level. Other models never send thinking_level.
	extendedThinking bool
}

// geminiLiveModels is the single source of truth for Gemini Live model names
// that use the 3.8 wire envelope. ToConfig uses it to pick the 3.8 builder, and
// agentkit preview routing uses it, through IsGeminiLivePreviewModel, to send
// preview models to the preview endpoint. A model missing from the table uses
// the legacy builder and production routing.
var geminiLiveModels = map[string]geminiLiveModel{
	GeminiLiveModel38Live:                 {},
	GeminiLiveModel38LiveExtendedThinking: {extendedThinking: true},
	GeminiLiveModel4Live:                  {preview: true, extendedThinking: true},
	GeminiLiveModel4LiveTranslate:         {preview: true},
	GeminiLiveModelLive1:                  {preview: true, extendedThinking: true},
}

// geminiLiveModelAliases maps an alternative model name to a row of
// geminiLiveModels. An alias builds and routes exactly like its target, and
// params.model is sent as the caller wrote it. When an preview model gets its
// public name, add the public name to geminiLiveModels and move the old name
// here, for example:
//
//	"<old name>": "<public name>", // Deprecated: use the public name.
var geminiLiveModelAliases = map[string]string{}

// lookupGeminiLiveModel resolves a model name, following one alias hop, to its
// row in geminiLiveModels.
func lookupGeminiLiveModel(model string) (geminiLiveModel, bool) {
	model = strings.TrimSpace(model)
	if target, ok := geminiLiveModelAliases[model]; ok {
		model = target
	}
	entry, ok := geminiLiveModels[model]
	return entry, ok
}

// geminiLiveDuplexModels are model IDs served only through the Gemini Live
// Duplex vendor (NewGeminiLiveDuplex). The gemini vendor does not accept them.
var geminiLiveDuplexModels = map[string]bool{
	GeminiLiveDuplexModelLiveDuplex1:                                true,
	strings.TrimPrefix(GeminiLiveDuplexModelLiveDuplex1, "models/"): true,
}

// IsGeminiLiveDuplexModel reports whether a model ID, with or without the
// models/ prefix, must use NewGeminiLiveDuplex instead of NewGeminiLive.
func IsGeminiLiveDuplexModel(model string) bool {
	return geminiLiveDuplexModels[strings.TrimSpace(model)]
}

// IsGeminiLivePreviewModel reports whether a model, or an alias of one, requires
// the preview endpoint. It reads the Gemini Live model table.
func IsGeminiLivePreviewModel(model string) bool {
	entry, ok := lookupGeminiLiveModel(model)
	return ok && entry.preview
}

// Deprecated: Use IsGeminiLivePreviewModel.
func IsGeminiLiveEAPModel(model string) bool {
	return IsGeminiLivePreviewModel(model)
}

// Gemini extended-thinking reasoning budgets.
const (
	GeminiThinkingLevelLow    = "low"
	GeminiThinkingLevelMedium = "medium"
	GeminiThinkingLevelHigh   = "high"
)

// GeminiLiveURL is the Gemini Developer API host for Gemini Live models.
const GeminiLiveURL = "https://generativelanguage.googleapis.com"

// GeminiLivePreviewURL is retained for source compatibility with preview callers.
const GeminiLivePreviewURL = GeminiLiveURL

// buildGemini38Config assembles the 3.8 wire envelope. Every model in
// geminiLiveModels, preview or GA, gets the same envelope and defaults.
func buildGemini38Config(o GeminiLiveOptions) map[string]interface{} {
	model := strings.TrimSpace(o.Model)
	if model == "" {
		model = GeminiLiveDefaultModel
	}
	voice := o.Voice
	if voice == "" {
		voice = "Puck"
	}
	url := o.URL
	if url == "" {
		url = GeminiLiveURL
	}

	params := map[string]interface{}{}
	for k, v := range o.AdditionalParams {
		params[k] = v
	}
	delete(params, "api_key")
	params["model"] = model
	params["voice"] = voice
	if entry, _ := lookupGeminiLiveModel(model); entry.extendedThinking {
		if o.ThinkingLevel != "" {
			params["thinking_level"] = o.ThinkingLevel
		}
	} else {
		delete(params, "thinking_level")
	}
	// Plural array, and omitted when nil. The singular params.language belongs
	// to xAI Grok.
	if o.LanguageCodes != nil {
		params["language_codes"] = o.LanguageCodes
	}

	if o.TranslateTo != "" {
		params["translate_to"] = o.TranslateTo
	}
	if o.EchoTargetLanguage != nil {
		params["echo_target_language"] = *o.EchoTargetLanguage
	}

	if o.Instructions != "" {
		params["instructions"] = o.Instructions
	}
	if o.TranscribeAgent != nil {
		params["transcribe_agent"] = *o.TranscribeAgent
	}
	if o.TranscribeUser != nil {
		params["transcribe_user"] = *o.TranscribeUser
	}
	if o.AffectiveDialog != nil {
		params["affective_dialog"] = *o.AffectiveDialog
	}
	if o.ProactiveAudio != nil {
		params["proactive_audio"] = *o.ProactiveAudio
	}
	if o.HttpOptions != nil {
		params["http_options"] = o.HttpOptions
	}

	config := map[string]interface{}{
		"vendor":  "gemini",
		"api_key": o.APIKey,
		"url":     url,
		"params":  params,
	}
	if o.Messages != nil {
		config["messages"] = o.Messages
	}
	if o.GreetingMessage != "" {
		config["greeting_message"] = o.GreetingMessage
	}
	if o.FailureMessage != "" {
		config["failure_message"] = o.FailureMessage
	}
	if o.InputModalities != nil {
		config["input_modalities"] = o.InputModalities
	}
	if o.OutputModalities != nil {
		config["output_modalities"] = o.OutputModalities
	}
	addMllmTools(config, o.Tools, o.McpServers)
	if o.TurnDetection != nil {
		config["turn_detection"] = o.TurnDetection
	}

	return config
}
