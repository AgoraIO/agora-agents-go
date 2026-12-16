package vendors

import (
	"maps"
	"strconv"
	"strings"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
)

// ElevenLabsSTTOptions configures ElevenLabs ASR for global deployments.
type ElevenLabsSTTOptions struct {
	APIKey           string
	AdditionalParams map[string]any
}

// ElevenLabsSTT is the global ElevenLabs ASR provider.
type ElevenLabsSTT struct {
	options ElevenLabsSTTOptions
}

var _ STT = (*ElevenLabsSTT)(nil)

// NewElevenLabsSTT creates an ElevenLabs ASR configuration.
// It panics if APIKey is empty. Set recognition language on the agent's turn detection configuration.
func NewElevenLabsSTT(opts ElevenLabsSTTOptions) *ElevenLabsSTT {
	if opts.APIKey == "" {
		panic("ElevenLabsSTT requires APIKey")
	}
	return &ElevenLabsSTT{options: opts}
}

// ToConfig returns the ElevenLabs ASR configuration expected by the API.
func (e *ElevenLabsSTT) ToConfig() map[string]any {
	params := map[string]any{}
	for key, value := range e.options.AdditionalParams {
		params[key] = value
	}
	params["api_key"] = e.options.APIKey
	return map[string]any{"vendor": "elevenlabs", "params": params}
}

// FishAudioSTTOptions configures Fish Audio ASR for global deployments.
type FishAudioSTTOptions struct {
	APIKey           string
	AdditionalParams map[string]any
}

// FishAudioSTT is the global Fish Audio ASR provider.
type FishAudioSTT struct {
	options FishAudioSTTOptions
}

var _ STT = (*FishAudioSTT)(nil)

// NewFishAudioSTT creates a Fish Audio ASR configuration.
// It panics if APIKey is empty. Set recognition language on the agent's turn detection configuration.
func NewFishAudioSTT(opts FishAudioSTTOptions) *FishAudioSTT {
	if opts.APIKey == "" {
		panic("FishAudioSTT requires APIKey")
	}
	return &FishAudioSTT{options: opts}
}

// ToConfig returns the Fish Audio ASR configuration expected by the API.
func (f *FishAudioSTT) ToConfig() map[string]any {
	params := map[string]any{}
	for key, value := range f.options.AdditionalParams {
		params[key] = value
	}
	params["api_key"] = f.options.APIKey
	return map[string]any{"vendor": "fishaudio", "params": params}
}

// SpekoSTTOptions configures Speko speech recognition for global deployments.
type SpekoSTTOptions struct {
	APIKey           string
	AdditionalParams map[string]any
}

// SpekoSTT is the global Speko speech recognition provider.
type SpekoSTT struct {
	options SpekoSTTOptions
}

var _ STT = (*SpekoSTT)(nil)

// NewSpekoSTT creates a Speko STT configuration and panics if APIKey is empty.
// Set the recognition language on the agent's turn detection configuration.
func NewSpekoSTT(opts SpekoSTTOptions) *SpekoSTT {
	if opts.APIKey == "" {
		panic("SpekoSTT requires APIKey")
	}
	return &SpekoSTT{options: opts}
}

// ToConfig returns the Speko ASR configuration expected by the API.
func (s *SpekoSTT) ToConfig() map[string]any {
	params := make(map[string]any, len(s.options.AdditionalParams)+1)
	maps.Copy(params, s.options.AdditionalParams)
	params["api_key"] = s.options.APIKey
	return map[string]any{"vendor": "speko", "params": params}
}

type SpeechmaticsSTTOptions struct {
	Key string
	// Deprecated: Use Key instead. APIKey is normalized to the REST API's key field.
	APIKey           string
	Language         string
	Model            string
	URI              string
	AdditionalParams map[string]interface{}
}

type SpeechmaticsSTT struct {
	options SpeechmaticsSTTOptions
}

func NewSpeechmaticsSTT(opts SpeechmaticsSTTOptions) *SpeechmaticsSTT {
	if opts.Key == "" {
		opts.Key = opts.APIKey
	}
	if opts.Key == "" {
		panic("SpeechmaticsSTT requires Key")
	}
	if opts.Language == "" {
		panic("SpeechmaticsSTT requires Language")
	}
	return &SpeechmaticsSTT{options: opts}
}

func (s *SpeechmaticsSTT) ToConfig() map[string]interface{} {
	params := map[string]interface{}{
		"key":      s.options.Key,
		"language": s.options.Language,
	}
	if s.options.Model != "" {
		params["model"] = s.options.Model
	}
	if s.options.URI != "" {
		params["uri"] = s.options.URI
	}
	for k, v := range s.options.AdditionalParams {
		if k == "api_key" {
			continue
		}
		if _, exists := params[k]; !exists {
			params[k] = v
		}
	}

	config := map[string]interface{}{
		"vendor": "speechmatics",
		"params": params,
	}
	return config
}

type DeepgramSTTOptions struct {
	APIKey           string
	Model            string
	Language         string
	Keyterm          string
	SmartFormat      *bool
	Punctuation      *bool
	AdditionalParams map[string]interface{}
}

type DeepgramSTT struct {
	options DeepgramSTTOptions
}

func NewDeepgramSTT(opts DeepgramSTTOptions) *DeepgramSTT {
	if opts.APIKey == "" {
		switch strings.ToLower(strings.TrimSpace(opts.Model)) {
		case "nova-2", "nova-3":
		default:
			panic("DeepgramSTT requires APIKey unless using a supported Agora-managed model")
		}
	}
	return &DeepgramSTT{options: opts}
}

func (d *DeepgramSTT) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for k, v := range d.options.AdditionalParams {
		params[k] = v
	}
	if d.options.APIKey != "" {
		params["api_key"] = d.options.APIKey
	}
	if d.options.Model != "" {
		params["model"] = d.options.Model
	}
	if d.options.Language != "" {
		params["language"] = d.options.Language
	}
	if d.options.SmartFormat != nil {
		params["smart_format"] = *d.options.SmartFormat
	}
	if d.options.Punctuation != nil {
		params["punctuation"] = *d.options.Punctuation
	}
	if d.options.Keyterm != "" {
		params["keyterm"] = d.options.Keyterm
	}

	config := map[string]interface{}{
		"vendor": "deepgram",
		"params": params,
	}
	return config
}

type MicrosoftSTTOptions struct {
	Key              string
	Region           string
	Language         string
	AdditionalParams map[string]interface{}
}

type MicrosoftSTT struct {
	options MicrosoftSTTOptions
}

func NewMicrosoftSTT(opts MicrosoftSTTOptions) *MicrosoftSTT {
	if opts.Key == "" {
		panic("MicrosoftSTT requires Key")
	}
	if opts.Region == "" {
		panic("MicrosoftSTT requires Region")
	}
	if opts.Language == "" {
		panic("MicrosoftSTT requires Language")
	}
	return &MicrosoftSTT{options: opts}
}

func (m *MicrosoftSTT) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for k, v := range m.options.AdditionalParams {
		params[k] = v
	}
	params["key"] = m.options.Key
	params["region"] = m.options.Region
	if m.options.Language != "" {
		params["language"] = m.options.Language
	}

	config := map[string]interface{}{
		"vendor": "microsoft",
		"params": params,
	}
	return config
}

type OpenAISTTOptions struct {
	APIKey                  string
	Model                   string
	Language                string
	Prompt                  string
	InputAudioTranscription map[string]interface{}
	AdditionalParams        map[string]interface{}
}

type OpenAISTT struct {
	options OpenAISTTOptions
}

func NewOpenAISTT(opts OpenAISTTOptions) *OpenAISTT {
	if opts.APIKey == "" {
		panic("OpenAISTT requires APIKey")
	}
	return &OpenAISTT{options: opts}
}

func (o *OpenAISTT) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for k, v := range o.options.AdditionalParams {
		params[k] = v
	}
	params["api_key"] = o.options.APIKey
	transcription := map[string]interface{}{"model": "gpt-4o-mini-transcribe"}
	for k, v := range o.options.InputAudioTranscription {
		transcription[k] = v
	}
	if o.options.Model != "" {
		transcription["model"] = o.options.Model
	}
	if o.options.Prompt != "" {
		transcription["prompt"] = o.options.Prompt
	}
	if o.options.Language != "" {
		transcription["language"] = o.options.Language
	}
	if v, _ := transcription["model"].(string); v == "" {
		panic("OpenAISTT: input_audio_transcription.model is required")
	}
	if v, _ := transcription["prompt"].(string); v == "" {
		panic("OpenAISTT: input_audio_transcription.prompt is required")
	}
	if v, _ := transcription["language"].(string); v == "" {
		panic("OpenAISTT: input_audio_transcription.language is required")
	}
	params["input_audio_transcription"] = transcription

	config := map[string]interface{}{
		"vendor": "openai",
		"params": params,
	}
	return config
}

type GoogleSTTOptions struct {
	ProjectID            string
	Location             string
	ADCCredentialsString string
	Language             string
	Model                string
	AdditionalParams     map[string]interface{}
}

type GoogleSTT struct {
	options GoogleSTTOptions
}

func NewGoogleSTT(opts GoogleSTTOptions) *GoogleSTT {
	if opts.ProjectID == "" {
		panic("GoogleSTT requires ProjectID")
	}
	if opts.Location == "" {
		panic("GoogleSTT requires Location")
	}
	if opts.ADCCredentialsString == "" {
		panic("GoogleSTT requires ADCCredentialsString")
	}
	if opts.Language == "" {
		panic("GoogleSTT requires Language")
	}
	return &GoogleSTT{options: opts}
}

func (g *GoogleSTT) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for k, v := range g.options.AdditionalParams {
		params[k] = v
	}
	params["project_id"] = g.options.ProjectID
	params["location"] = g.options.Location
	params["adc_credentials_string"] = g.options.ADCCredentialsString
	if g.options.Language != "" {
		params["language"] = g.options.Language
	}
	if g.options.Model != "" {
		params["model"] = g.options.Model
	}

	config := map[string]interface{}{
		"vendor": "google",
		"params": params,
	}
	return config
}

// GeminiSTTModel35Live is the default Gemini transcription model.
//
// The name is retained for compatibility with the Gemini ASR preview API.
const GeminiSTTModel35Live = "gemini-3.5-transcribe-live"

// GeminiSTTModelTranscribeLive1 is a Gemini ASR preview model that routes to the preview endpoint.
const GeminiSTTModelTranscribeLive1 = "gemini-transcribe-live-1"

// GeminiSTTModelTranscribe1 is a Gemini ASR preview model that routes to the preview endpoint.
const GeminiSTTModelTranscribe1 = "gemini-transcribe-1"

// geminiASRPreviewModels lists the Gemini ASR model IDs that use the preview endpoint.
var geminiASRPreviewModels = map[string]struct{}{
	GeminiSTTModelTranscribeLive1: {},
	GeminiSTTModelTranscribe1:     {},
}

// IsGeminiASRPreviewModel reports whether the model requires the preview endpoint.
func IsGeminiASRPreviewModel(model string) bool {
	_, allowed := geminiASRPreviewModels[model]
	return allowed
}

// GeminiTranscriptionMode controls how Gemini formats ASR transcripts.
type GeminiTranscriptionMode = Agora.GeminiAsrParamsMode

const (
	// GeminiTranscriptionModeSmart removes disfluencies and applies formatting.
	GeminiTranscriptionModeSmart = Agora.GeminiAsrParamsModeSmart
	// GeminiTranscriptionModeVerbatim preserves literal speech.
	GeminiTranscriptionModeVerbatim = Agora.GeminiAsrParamsModeVerbatim
)

// GeminiSTTOptions configures [GeminiSTT].
type GeminiSTTOptions struct {
	// APIKey is the Google API key.
	APIKey string
	// Model is the transcription model. It defaults to GeminiSTTModel35Live.
	Model string
	// Language is the recognition language used by the global Gemini ASR API.
	Language string
	// LanguageHints are the languages the model should transcribe, sent as
	// params.language_hints for the Gemini ASR extension.
	// A nil slice is omitted; an empty non-nil slice is sent explicitly.
	LanguageHints []string
	// LanguageCodes are the languages the model should transcribe, sent as
	// params.language_hints for the Gemini ASR extension.
	// A nil slice is omitted; an empty non-nil slice is sent explicitly.
	//
	// Deprecated: Use LanguageHints instead.
	LanguageCodes []string
	// CustomVocabulary biases recognition toward supplied words and phrases.
	CustomVocabulary []string
	// SampleRate is the audio sample rate in Hz. It defaults to 16000.
	SampleRate int
	// WordTimestamp enables word-level timestamps. It is omitted when nil and
	// cannot be true when CustomVocabulary is set or Mode is SMART.
	WordTimestamp *bool
	// Mode controls transcript cleanup and formatting. It is omitted when empty,
	// leaving the service default of VERBATIM. SMART cannot be combined
	// with WordTimestamp or Diarization.
	Mode GeminiTranscriptionMode
	// Diarization enables speaker labels. It is omitted when nil, treated as false
	// during validation, and cannot be true when Mode is SMART.
	Diarization *bool
	// AdditionalParams are additional vendor-specific parameters. Explicit
	// option fields take precedence over values with the same wire key.
	AdditionalParams map[string]interface{}
}

// GeminiSTT configures Gemini speech recognition.
type GeminiSTT struct {
	options GeminiSTTOptions
}

// NewGeminiSTT creates a Gemini ASR configuration.
func NewGeminiSTT(opts GeminiSTTOptions) *GeminiSTT {
	if opts.APIKey == "" {
		panic("GeminiSTT requires APIKey")
	}
	validateGeminiSTTOptions(opts)
	return &GeminiSTT{options: opts}
}

// ToConfig returns the Gemini configuration expected by the API.
func (g *GeminiSTT) ToConfig() map[string]interface{} {
	model := g.options.Model
	if model == "" {
		model = GeminiSTTModel35Live
	}
	sampleRate := g.options.SampleRate
	if sampleRate == 0 {
		sampleRate = 16000
	}

	params := map[string]interface{}{}
	for key, value := range g.options.AdditionalParams {
		params[key] = value
	}
	params["api_key"] = g.options.APIKey
	params["model"] = model
	params["sample_rate"] = sampleRate
	if g.options.Language != "" {
		params["language"] = g.options.Language
	}
	if g.options.LanguageHints != nil {
		params["language_hints"] = g.options.LanguageHints
	} else if g.options.LanguageCodes != nil {
		params["language_hints"] = g.options.LanguageCodes
	}
	if g.options.CustomVocabulary != nil {
		params["custom_vocabulary"] = g.options.CustomVocabulary
	}
	if g.options.WordTimestamp != nil {
		params["word_timestamp"] = *g.options.WordTimestamp
	}
	if g.options.Mode != "" {
		params["mode"] = g.options.Mode
	}
	if g.options.Diarization != nil {
		params["diarization"] = *g.options.Diarization
	}
	return map[string]interface{}{
		"vendor": "gemini",
		"params": params,
	}
}

func validateGeminiSTTOptions(options GeminiSTTOptions) {
	wordTimestamp := options.WordTimestamp != nil && *options.WordTimestamp
	if len(options.CustomVocabulary) > 0 && wordTimestamp {
		panic("CustomVocabulary cannot be used with WordTimestamp=true")
	}

	mode := options.Mode
	if mode == "" {
		mode = GeminiTranscriptionModeVerbatim
	}
	if _, err := Agora.NewGeminiAsrParamsModeFromString(string(mode)); err != nil {
		panic("GeminiSTT Mode must be SMART or VERBATIM")
	}
	if mode != GeminiTranscriptionModeSmart {
		return
	}
	if wordTimestamp {
		panic("GeminiSTT Mode=SMART cannot be used with WordTimestamp=true")
	}
	if options.Diarization != nil && *options.Diarization {
		panic("GeminiSTT Mode=SMART cannot be used with Diarization=true")
	}
}

type AmazonSTTOptions struct {
	AccessKey        string
	SecretKey        string
	Region           string
	Language         string
	AdditionalParams map[string]interface{}
}

type AmazonSTT struct {
	options AmazonSTTOptions
}

func NewAmazonSTT(opts AmazonSTTOptions) *AmazonSTT {
	if opts.AccessKey == "" {
		panic("AmazonSTT requires AccessKey")
	}
	if opts.SecretKey == "" {
		panic("AmazonSTT requires SecretKey")
	}
	if opts.Region == "" {
		panic("AmazonSTT requires Region")
	}
	if opts.Language == "" {
		panic("AmazonSTT requires Language")
	}
	return &AmazonSTT{options: opts}
}

func (a *AmazonSTT) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for k, v := range a.options.AdditionalParams {
		params[k] = v
	}
	params["access_key_id"] = a.options.AccessKey
	params["secret_access_key"] = a.options.SecretKey
	params["region"] = a.options.Region
	if a.options.Language != "" {
		params["language_code"] = a.options.Language
	}

	config := map[string]interface{}{
		"vendor": "amazon",
		"params": params,
	}
	return config
}

type AssemblyAISTTOptions struct {
	APIKey           string
	Language         string
	WsURL            string
	AdditionalParams map[string]interface{}
}

type AssemblyAISTT struct {
	options AssemblyAISTTOptions
}

func NewAssemblyAISTT(opts AssemblyAISTTOptions) *AssemblyAISTT {
	if opts.APIKey == "" {
		panic("AssemblyAISTT requires APIKey")
	}
	if opts.Language == "" {
		panic("AssemblyAISTT requires Language")
	}
	return &AssemblyAISTT{options: opts}
}

func (a *AssemblyAISTT) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for k, v := range a.options.AdditionalParams {
		params[k] = v
	}
	params["api_key"] = a.options.APIKey
	if a.options.Language != "" {
		params["language"] = a.options.Language
	}
	if a.options.WsURL != "" {
		params["ws_url"] = a.options.WsURL
	}

	config := map[string]interface{}{
		"vendor": "assemblyai",
		"params": params,
	}
	return config
}

// AresSTTOptions configures the Agora-managed global Ares ASR provider.
type AresSTTOptions struct {
	Keywords         []string
	AdditionalParams map[string]interface{}
}

// AresSTT is the Agora-managed global ASR provider.
type AresSTT struct {
	options AresSTTOptions
}

// NewAresSTT creates an Ares ASR configuration. Options are optional so callers
// can select Ares without configuring keyword hints.
func NewAresSTT(options ...AresSTTOptions) *AresSTT {
	if len(options) > 1 {
		panic("NewAresSTT accepts at most one options value")
	}
	var opts AresSTTOptions
	if len(options) == 1 {
		opts = options[0]
	}
	if _, exists := opts.AdditionalParams["keywords"]; exists {
		panic("NewAresSTT AdditionalParams must not contain keywords; use the Keywords field")
	}
	return &AresSTT{options: opts}
}

// ToConfig returns the Ares configuration expected by the API.
func (a *AresSTT) ToConfig() map[string]interface{} {
	params := make(map[string]interface{}, len(a.options.AdditionalParams))
	for key, value := range a.options.AdditionalParams {
		params[key] = value
	}

	config := map[string]interface{}{"vendor": "ares"}
	if a.options.Keywords != nil {
		config["keywords"] = a.options.Keywords
	}
	if len(params) > 0 {
		config["params"] = params
	}
	return config
}

type SarvamSTTOptions struct {
	APIKey           string
	Language         string
	Model            string
	AdditionalParams map[string]interface{}
}

type SarvamSTT struct {
	options SarvamSTTOptions
}

func NewSarvamSTT(opts SarvamSTTOptions) *SarvamSTT {
	if opts.APIKey == "" {
		panic("SarvamSTT requires APIKey")
	}
	if opts.Language == "" {
		panic("SarvamSTT requires Language")
	}
	return &SarvamSTT{options: opts}
}

func (s *SarvamSTT) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for k, v := range s.options.AdditionalParams {
		params[k] = v
	}
	params["api_key"] = s.options.APIKey
	params["language"] = s.options.Language
	if s.options.Model != "" {
		params["model"] = s.options.Model
	}

	config := map[string]interface{}{
		"vendor": "sarvam",
		"params": params,
	}
	return config
}

type XaiSTTOptions struct {
	APIKey           string
	BaseURL          string
	Language         string
	SampleRate       *SampleRate
	AdditionalParams map[string]interface{}
}

type XaiSTT struct {
	options XaiSTTOptions
}

// SmallestAISTTOptions configures the Smallest AI streaming speech-to-text provider.
// AdditionalParams are copied into the provider params map and are useful for
// fields introduced by the service before the SDK adds a first-class option.
type SmallestAISTTOptions struct {
	APIKey             string
	URL                string
	Language           string
	SampleRate         *int
	Encoding           string
	WordTimestamps     bool
	SentenceTimestamps bool
	Diarize            bool
	VADEvents          bool
	Endpointing        bool
	EOUTimeoutMs       *int
	Format             bool
	FinalizeOnWords    bool
	MaxWords           string
	Punctuate          bool
	Capitalize         bool
	ITNNormalize       bool
	FullTranscript     bool
	Keywords           string
	RedactPII          bool
	RedactPCI          bool
	AdditionalParams   map[string]interface{}
}

// SmallestAISTT is a Smallest AI streaming speech-to-text provider.
type SmallestAISTT struct{ options SmallestAISTTOptions }

// NewSmallestAISTT creates a Smallest AI speech-to-text configuration.
func NewSmallestAISTT(opts SmallestAISTTOptions) *SmallestAISTT {
	if opts.APIKey == "" {
		panic("SmallestAISTT requires APIKey")
	}
	return &SmallestAISTT{options: opts}
}

// ToConfig returns the Smallest AI ASR configuration expected by the API.
func (s *SmallestAISTT) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for key, value := range s.options.AdditionalParams {
		params[key] = value
	}
	params["api_key"] = s.options.APIKey
	put := func(key, value string) {
		if value != "" {
			params[key] = value
		}
	}
	putBool := func(key string, value bool) { params[key] = strconv.FormatBool(value) }
	if s.options.URL != "" {
		params["url"] = s.options.URL
	}
	if s.options.Language != "" {
		params["language"] = s.options.Language
	}
	if s.options.SampleRate != nil {
		params["sample_rate"] = *s.options.SampleRate
	}
	put("encoding", s.options.Encoding)
	putBool("word_timestamps", s.options.WordTimestamps)
	putBool("sentence_timestamps", s.options.SentenceTimestamps)
	putBool("diarize", s.options.Diarize)
	putBool("vad_events", s.options.VADEvents)
	putBool("endpointing", s.options.Endpointing)
	if s.options.EOUTimeoutMs != nil {
		params["eou_timeout_ms"] = *s.options.EOUTimeoutMs
	}
	putBool("format", s.options.Format)
	putBool("finalize_on_words", s.options.FinalizeOnWords)
	put("max_words", s.options.MaxWords)
	putBool("punctuate", s.options.Punctuate)
	putBool("capitalize", s.options.Capitalize)
	putBool("itn_normalize", s.options.ITNNormalize)
	putBool("full_transcript", s.options.FullTranscript)
	put("keywords", s.options.Keywords)
	putBool("redact_pii", s.options.RedactPII)
	putBool("redact_pci", s.options.RedactPCI)
	config := map[string]interface{}{"vendor": "smallestai", "params": params}
	if s.options.Language != "" {
		config["language"] = s.options.Language
	}
	return config
}

func NewXaiSTT(opts XaiSTTOptions) *XaiSTT {
	if opts.APIKey == "" {
		panic("XaiSTT requires APIKey")
	}
	return &XaiSTT{options: opts}
}

func (x *XaiSTT) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for k, v := range x.options.AdditionalParams {
		params[k] = v
	}
	params["api_key"] = x.options.APIKey
	if x.options.BaseURL != "" {
		params["base_url"] = x.options.BaseURL
	}
	if x.options.Language != "" {
		params["language"] = x.options.Language
	}
	if x.options.SampleRate != nil {
		params["sample_rate"] = int(*x.options.SampleRate)
	}

	return map[string]interface{}{
		"vendor": "xai",
		"params": params,
	}
}
