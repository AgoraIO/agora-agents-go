package vendors

import (
	"strings"

	"github.com/AgoraIO/agora-agents-go/v3/internal/preview"
)

// Gemini 3.8 MLLM model names.
//
// The models/ prefix is part of the requested model ID.
const (
	GeminiLiveModel38Live                 = "models/gemini-3.8-live"
	GeminiLiveModel38LiveExtendedThinking = "models/gemini-3.8-live-extended-thinking"
)

// The low-latency Gemini voice model is the default.
const GeminiLiveDefaultModel = GeminiLiveModel38Live

// Gemini Live early access models, for ephemeral RTC sessions.
const (
	// GeminiLiveModel4Live accepts ThinkingLevel.
	GeminiLiveModel4Live = "gemini-4-live"
	// GeminiLiveModel4LiveTranslate translates speech into TranslateTo.
	GeminiLiveModel4LiveTranslate = "gemini-4-live-translate"
	// GeminiLiveModelLive1 is Gemini Live 1. It accepts ThinkingLevel.
	GeminiLiveModelLive1 = "models/gemini-live-1"
)

// geminiLiveModels lists the models that use the 3.8 request shape, and whether
// each accepts ThinkingLevel. Other models use the older shape.
var geminiLiveModels = map[string]bool{
	GeminiLiveModel38Live:                 false,
	GeminiLiveModel38LiveExtendedThinking: true,
	GeminiLiveModel4Live:                  true,
	GeminiLiveModel4LiveTranslate:         false,
	GeminiLiveModelLive1:                  true,
}

// IsGeminiLivePreviewModel reports whether model is an early access Gemini Live
// model.
func IsGeminiLivePreviewModel(model string) bool {
	return preview.IsModel("mllm", "gemini", strings.TrimSpace(model))
}

// IsGeminiLiveDuplexModel reports whether a model ID, with or without the
// models/ prefix, must use NewGeminiLiveDuplex instead of NewGeminiLive.
func IsGeminiLiveDuplexModel(model string) bool {
	return strings.TrimPrefix(strings.TrimSpace(model), "models/") == strings.TrimPrefix(GeminiLiveDuplexModelLiveDuplex1, "models/")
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

// buildGemini38Config assembles the request shape shared by geminiLiveModels.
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
	if geminiLiveModels[model] {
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
	if o.FailureMessage != "" {
		config["failure_message"] = o.FailureMessage
	}
	if o.MaxHistory != nil {
		config["max_history"] = *o.MaxHistory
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
