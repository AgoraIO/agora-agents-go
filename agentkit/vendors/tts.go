package vendors

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
)

type ElevenLabsTTSOptions struct {
	Key                      string
	ModelID                  string
	VoiceID                  string
	BaseURL                  string
	SampleRate               *SampleRate
	OptimizeStreamingLatency *int
	Stability                *float64
	SimilarityBoost          *float64
	Style                    *float64
	UseSpeakerBoost          *bool
	SkipPatterns             []int
}

type ElevenLabsTTS struct {
	options ElevenLabsTTSOptions
}

func NewElevenLabsTTS(opts ElevenLabsTTSOptions) *ElevenLabsTTS {
	if opts.Key == "" {
		panic("ElevenLabsTTS requires Key")
	}
	if opts.ModelID == "" {
		panic("ElevenLabsTTS requires ModelID")
	}
	if opts.VoiceID == "" {
		panic("ElevenLabsTTS requires VoiceID")
	}
	if opts.BaseURL == "" {
		panic("ElevenLabsTTS requires BaseURL")
	}
	return &ElevenLabsTTS{options: opts}
}

func (e *ElevenLabsTTS) GetSampleRate() *SampleRate {
	return e.options.SampleRate
}

func (e *ElevenLabsTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{
		"key":      e.options.Key,
		"base_url": e.options.BaseURL,
		"model_id": e.options.ModelID,
		"voice_id": e.options.VoiceID,
	}
	if e.options.SampleRate != nil {
		params["sample_rate"] = int(*e.options.SampleRate)
	}
	if e.options.OptimizeStreamingLatency != nil {
		params["optimize_streaming_latency"] = *e.options.OptimizeStreamingLatency
	}
	if e.options.Stability != nil {
		params["stability"] = *e.options.Stability
	}
	if e.options.SimilarityBoost != nil {
		params["similarity_boost"] = *e.options.SimilarityBoost
	}
	if e.options.Style != nil {
		params["style"] = *e.options.Style
	}
	if e.options.UseSpeakerBoost != nil {
		params["use_speaker_boost"] = *e.options.UseSpeakerBoost
	}

	config := map[string]interface{}{
		"vendor": "elevenlabs",
		"params": params,
	}
	if e.options.SkipPatterns != nil {
		config["skip_patterns"] = e.options.SkipPatterns
	}
	return config
}

type MicrosoftTTSOptions struct {
	Key          string
	Region       string
	VoiceName    string
	SampleRate   *SampleRate
	Speed        *float64
	Volume       *float64
	SkipPatterns []int
}

type MicrosoftTTS struct {
	options MicrosoftTTSOptions
}

func NewMicrosoftTTS(opts MicrosoftTTSOptions) *MicrosoftTTS {
	if opts.Key == "" {
		panic("MicrosoftTTS requires Key")
	}
	if opts.Region == "" {
		panic("MicrosoftTTS requires Region")
	}
	if opts.VoiceName == "" {
		panic("MicrosoftTTS requires VoiceName")
	}
	return &MicrosoftTTS{options: opts}
}

func (m *MicrosoftTTS) GetSampleRate() *SampleRate {
	return m.options.SampleRate
}

func (m *MicrosoftTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{
		"key":        m.options.Key,
		"region":     m.options.Region,
		"voice_name": m.options.VoiceName,
	}
	if m.options.SampleRate != nil {
		params["sample_rate"] = int(*m.options.SampleRate)
	}
	if m.options.Speed != nil {
		params["speed"] = *m.options.Speed
	}
	if m.options.Volume != nil {
		params["volume"] = *m.options.Volume
	}

	config := map[string]interface{}{
		"vendor": "microsoft",
		"params": params,
	}
	if m.options.SkipPatterns != nil {
		config["skip_patterns"] = m.options.SkipPatterns
	}
	return config
}

type OpenAITTSOptions struct {
	APIKey       string
	Voice        string
	Model        string
	BaseURL      string
	Instructions string
	Speed        *float64
	SkipPatterns []int
}

type OpenAITTS struct {
	options OpenAITTSOptions
}

func NewOpenAITTS(opts OpenAITTSOptions) *OpenAITTS {
	if opts.Voice == "" {
		panic("OpenAITTS requires Voice")
	}
	if opts.APIKey == "" {
		model := strings.ToLower(strings.TrimSpace(opts.Model))
		if model != "" && model != "tts-1" {
			panic("OpenAITTS requires APIKey unless using the Agora-managed tts-1 model")
		}
		if opts.BaseURL != "" {
			panic("OpenAITTS BaseURL is only valid when APIKey is set")
		}
	} else {
		if opts.BaseURL == "" {
			panic("OpenAITTS requires BaseURL")
		}
		if opts.Model == "" {
			panic("OpenAITTS requires Model")
		}
	}
	return &OpenAITTS{options: opts}
}

func (o *OpenAITTS) GetSampleRate() *SampleRate {
	sr := SampleRate24kHz
	return &sr
}

func (o *OpenAITTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{
		"voice": o.options.Voice,
	}
	if o.options.APIKey != "" {
		params["api_key"] = o.options.APIKey
		params["base_url"] = o.options.BaseURL
		params["model"] = o.options.Model
	} else if o.options.Model != "" {
		params["model"] = o.options.Model
	}
	if o.options.Instructions != "" {
		params["instructions"] = o.options.Instructions
	}
	if o.options.Speed != nil {
		params["speed"] = *o.options.Speed
	}

	config := map[string]interface{}{
		"vendor": "openai",
		"params": params,
	}
	if o.options.SkipPatterns != nil {
		config["skip_patterns"] = o.options.SkipPatterns
	}
	return config
}

const genericTTSURLValidationMessage = "GenericTTS currently supports only HTTP and HTTPS URLs"

type GenericTTSOptions struct {
	URL              string
	Headers          map[string]string
	APIKey           string
	Model            string
	Voice            string
	Speed            *float64
	SampleRate       *SampleRate
	ResponseFormat   string
	Instruction      string
	AdditionalParams map[string]interface{}
	SkipPatterns     []int
}

type GenericTTS struct {
	options GenericTTSOptions
	vendor  string
}

func NewGenericTTS(opts GenericTTSOptions) *GenericTTS {
	if opts.URL == "" {
		panic("GenericTTS requires URL")
	}
	return &GenericTTS{
		options: opts,
		vendor:  genericTTSVendorForURL(opts.URL),
	}
}

func (g *GenericTTS) GetSampleRate() *SampleRate {
	return g.options.SampleRate
}

func (g *GenericTTS) ToConfig() map[string]interface{} {
	params := make(map[string]interface{}, len(g.options.AdditionalParams)+1)
	for key, value := range g.options.AdditionalParams {
		params[key] = value
	}
	if g.options.Model != "" {
		params["model"] = g.options.Model
	}
	if g.options.Voice != "" {
		params["voice"] = g.options.Voice
	}
	if g.options.APIKey != "" {
		params["api_key"] = g.options.APIKey
	}
	if g.options.Speed != nil {
		params["speed"] = *g.options.Speed
	}
	if g.options.SampleRate != nil {
		params["sample_rate"] = int(*g.options.SampleRate)
	}
	if g.options.ResponseFormat != "" {
		params["response_format"] = g.options.ResponseFormat
	}
	if g.options.Instruction != "" {
		params["instruction"] = g.options.Instruction
	}

	config := map[string]interface{}{
		"vendor": g.vendor,
		"url":    g.options.URL,
		"params": params,
	}
	if len(g.options.Headers) > 0 {
		config["headers"] = g.options.Headers
	}
	if g.options.SkipPatterns != nil {
		config["skip_patterns"] = g.options.SkipPatterns
	}
	return config
}

func genericTTSVendorForURL(rawURL string) string {
	parsedURL, err := url.ParseRequestURI(rawURL)
	if err != nil || parsedURL.Host == "" {
		panic(genericTTSURLValidationMessage)
	}

	switch strings.ToLower(parsedURL.Scheme) {
	case "http", "https":
		return "generic_http"
	default:
		panic(genericTTSURLValidationMessage)
	}
}

type XaiTTSOptions struct {
	APIKey       string
	VoiceID      string
	Language     string
	SampleRate   *SampleRate
	SkipPatterns []int
}

type XaiTTS struct {
	options XaiTTSOptions
}

func NewXaiTTS(opts XaiTTSOptions) *XaiTTS {
	if opts.APIKey == "" {
		panic("XaiTTS requires APIKey")
	}
	if opts.Language == "" {
		panic("XaiTTS requires Language")
	}
	return &XaiTTS{options: opts}
}

func (x *XaiTTS) GetSampleRate() *SampleRate {
	return x.options.SampleRate
}

func (x *XaiTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{
		"api_key":  x.options.APIKey,
		"language": x.options.Language,
	}
	if x.options.VoiceID != "" {
		params["voice_id"] = x.options.VoiceID
	}
	if x.options.SampleRate != nil {
		params["sample_rate"] = int(*x.options.SampleRate)
	}

	config := map[string]interface{}{
		"vendor": "xai",
		"params": params,
	}
	if x.options.SkipPatterns != nil {
		config["skip_patterns"] = x.options.SkipPatterns
	}
	return config
}

type CartesiaTTSOptions struct {
	// CredentialMode defaults to BYOK when omitted; managed mode makes APIKey optional.
	CredentialMode CredentialMode
	APIKey         string
	VoiceID        string
	ModelID        string
	BaseURL        string
	Language       string
	SampleRate     *SampleRate
	SkipPatterns   []int
}

type CartesiaTTS struct {
	options CartesiaTTSOptions
}

func NewCartesiaTTS(opts CartesiaTTSOptions) *CartesiaTTS {
	switch opts.CredentialMode {
	case credentialModeManaged:
	case "", credentialModeBYOK:
		if opts.APIKey == "" {
			panic("CartesiaTTS requires APIKey")
		}
	default:
		panic("CartesiaTTS CredentialMode must be one of: managed, byok")
	}
	if opts.VoiceID == "" {
		panic("CartesiaTTS requires VoiceID")
	}
	if opts.ModelID == "" {
		panic("CartesiaTTS requires ModelID")
	}
	return &CartesiaTTS{options: opts}
}

func (c *CartesiaTTS) GetSampleRate() *SampleRate {
	return c.options.SampleRate
}

func (c *CartesiaTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{
		"model_id": c.options.ModelID,
		"voice":    map[string]interface{}{"mode": "id", "id": c.options.VoiceID},
	}
	if c.options.APIKey != "" {
		params["api_key"] = c.options.APIKey
	}
	if c.options.BaseURL != "" {
		params["base_url"] = c.options.BaseURL
	}
	if c.options.SampleRate != nil {
		params["output_format"] = map[string]interface{}{"container": "raw", "sample_rate": int(*c.options.SampleRate)}
	}
	if c.options.Language != "" {
		params["language"] = c.options.Language
	}

	config := map[string]interface{}{
		"vendor": "cartesia",
		"params": params,
	}
	if c.options.CredentialMode != "" {
		config["credential_mode"] = string(c.options.CredentialMode)
	}
	if c.options.SkipPatterns != nil {
		config["skip_patterns"] = c.options.SkipPatterns
	}
	return config
}

type GoogleTTSOptions struct {
	Key          string
	VoiceName    string
	LanguageCode string
	SampleRate   *SampleRate
	SkipPatterns []int
}

type GoogleTTS struct {
	options GoogleTTSOptions
}

func NewGoogleTTS(opts GoogleTTSOptions) *GoogleTTS {
	if opts.Key == "" {
		panic("GoogleTTS requires Key")
	}
	if opts.VoiceName == "" {
		panic("GoogleTTS requires VoiceName")
	}
	return &GoogleTTS{options: opts}
}

func (g *GoogleTTS) GetSampleRate() *SampleRate {
	return g.options.SampleRate
}

func (g *GoogleTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{
		"credentials":          g.options.Key,
		"VoiceSelectionParams": map[string]interface{}{"name": g.options.VoiceName},
	}
	if g.options.LanguageCode != "" {
		params["VoiceSelectionParams"].(map[string]interface{})["language_code"] = g.options.LanguageCode
	}
	if g.options.SampleRate != nil {
		params["AudioConfig"] = map[string]interface{}{"sample_rate_hertz": int(*g.options.SampleRate)}
	}

	config := map[string]interface{}{
		"vendor": "google",
		"params": params,
	}
	if g.options.SkipPatterns != nil {
		config["skip_patterns"] = g.options.SkipPatterns
	}
	return config
}

type AmazonTTSOptions struct {
	AccessKey    string
	SecretKey    string
	Region       string
	VoiceID      string
	Engine       string
	SkipPatterns []int
}

type AmazonTTS struct {
	options AmazonTTSOptions
}

func NewAmazonTTS(opts AmazonTTSOptions) *AmazonTTS {
	if opts.AccessKey == "" {
		panic("AmazonTTS requires AccessKey")
	}
	if opts.SecretKey == "" {
		panic("AmazonTTS requires SecretKey")
	}
	if opts.Region == "" {
		panic("AmazonTTS requires Region")
	}
	if opts.VoiceID == "" {
		panic("AmazonTTS requires VoiceID")
	}
	if opts.Engine == "" {
		panic("AmazonTTS requires Engine")
	}
	return &AmazonTTS{options: opts}
}

func (a *AmazonTTS) GetSampleRate() *SampleRate {
	return nil
}

func (a *AmazonTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{
		"aws_access_key_id":     a.options.AccessKey,
		"aws_secret_access_key": a.options.SecretKey,
		"region_name":           a.options.Region,
		"voice":                 a.options.VoiceID,
	}
	if a.options.Engine != "" {
		params["engine"] = a.options.Engine
	}

	config := map[string]interface{}{
		"vendor": "amazon",
		"params": params,
	}
	if a.options.SkipPatterns != nil {
		config["skip_patterns"] = a.options.SkipPatterns
	}
	return config
}

type DeepgramTTSOptions struct {
	APIKey           string
	Model            string
	BaseURL          string
	SampleRate       *SampleRate
	AdditionalParams map[string]interface{}
	SkipPatterns     []int
}

type DeepgramTTS struct {
	options DeepgramTTSOptions
}

func NewDeepgramTTS(opts DeepgramTTSOptions) *DeepgramTTS {
	if opts.APIKey == "" {
		panic("DeepgramTTS requires APIKey")
	}
	if opts.Model == "" {
		panic("DeepgramTTS requires Model")
	}
	return &DeepgramTTS{options: opts}
}

func (d *DeepgramTTS) GetSampleRate() *SampleRate {
	return d.options.SampleRate
}

func (d *DeepgramTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for key, value := range d.options.AdditionalParams {
		params[key] = value
	}
	params["api_key"] = d.options.APIKey
	params["model"] = d.options.Model
	if d.options.BaseURL != "" {
		params["base_url"] = d.options.BaseURL
	}
	if d.options.SampleRate != nil {
		params["sample_rate"] = int(*d.options.SampleRate)
	}
	config := map[string]interface{}{
		"vendor": "deepgram",
		"params": params,
	}
	if d.options.SkipPatterns != nil {
		config["skip_patterns"] = d.options.SkipPatterns
	}
	return config
}

type RimeTTSOptions struct {
	CredentialMode CredentialMode
	Key            string
	Speaker        string
	ModelID        string
	BaseURL        string
	SkipPatterns   []int
}

type RimeTTS struct {
	options RimeTTSOptions
}

func NewRimeTTS(opts RimeTTSOptions) *RimeTTS {
	switch opts.CredentialMode {
	case credentialModeManaged:
		if opts.BaseURL == "" {
			panic("RimeTTS requires BaseURL in managed credential mode")
		}
		if opts.ModelID == "" {
			panic("RimeTTS requires ModelID in managed credential mode")
		}
	case "", credentialModeBYOK:
		if opts.Key == "" {
			panic("RimeTTS requires Key")
		}
		if opts.Speaker == "" {
			panic("RimeTTS requires Speaker")
		}
		if opts.ModelID == "" {
			panic("RimeTTS requires ModelID")
		}
	default:
		panic("RimeTTS CredentialMode must be one of: managed, byok")
	}
	return &RimeTTS{options: opts}
}

func (r *RimeTTS) GetSampleRate() *SampleRate {
	return nil
}

func (r *RimeTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{
		"modelId": r.options.ModelID,
	}
	if r.options.Key != "" {
		params["api_key"] = r.options.Key
	}
	if r.options.Speaker != "" {
		params["speaker"] = r.options.Speaker
	}
	if r.options.BaseURL != "" {
		params["base_url"] = r.options.BaseURL
	}

	config := map[string]interface{}{
		"vendor": "rime",
		"params": params,
	}
	if r.options.CredentialMode != "" {
		config["credential_mode"] = string(r.options.CredentialMode)
	}
	if r.options.SkipPatterns != nil {
		config["skip_patterns"] = r.options.SkipPatterns
	}
	return config
}

type FishAudioTTSOptions struct {
	// CredentialMode defaults to BYOK when omitted; managed mode makes Key optional.
	CredentialMode CredentialMode
	Key            string
	ReferenceID    string
	Backend        string
	SkipPatterns   []int
}

type FishAudioTTS struct {
	options FishAudioTTSOptions
}

func NewFishAudioTTS(opts FishAudioTTSOptions) *FishAudioTTS {
	switch opts.CredentialMode {
	case credentialModeManaged:
	case "", credentialModeBYOK:
		if opts.Key == "" {
			panic("FishAudioTTS requires Key")
		}
	default:
		panic("FishAudioTTS CredentialMode must be one of: managed, byok")
	}
	if opts.ReferenceID == "" {
		panic("FishAudioTTS requires ReferenceID")
	}
	if opts.Backend == "" {
		panic("FishAudioTTS requires Backend")
	}
	return &FishAudioTTS{options: opts}
}

func (f *FishAudioTTS) GetSampleRate() *SampleRate {
	return nil
}

func (f *FishAudioTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{
		"reference_id": f.options.ReferenceID,
	}
	if f.options.Key != "" {
		params["api_key"] = f.options.Key
	}
	if f.options.Backend != "" {
		params["backend"] = f.options.Backend
	}

	config := map[string]interface{}{
		"vendor": "fishaudio",
		"params": params,
	}
	if f.options.CredentialMode != "" {
		config["credential_mode"] = string(f.options.CredentialMode)
	}
	if f.options.SkipPatterns != nil {
		config["skip_patterns"] = f.options.SkipPatterns
	}
	return config
}

type MiniMaxTTSOptions struct {
	Speed            *float64
	Volume           *float64
	Pitch            *int
	Emotion          string
	SampleRate       *int
	Bitrate          *int
	Format           string
	Channel          *int
	Key              string
	GroupID          string
	Model            string
	VoiceID          string
	URL              string
	AdditionalParams map[string]interface{}
	SkipPatterns     []int
}

type MiniMaxTTS struct {
	options MiniMaxTTSOptions
}

func NewMiniMaxTTS(opts MiniMaxTTSOptions) *MiniMaxTTS {
	if opts.Key == "" {
		model := strings.ToLower(strings.TrimSpace(opts.Model))
		switch model {
		case "speech-2.6-turbo", "speech_2_6_turbo", "speech-2.8-turbo", "speech_2_8_turbo":
		default:
			panic("MiniMaxTTS requires Key unless using a supported Agora-managed model")
		}
	}
	if opts.Key != "" && opts.GroupID == "" {
		panic("MiniMaxTTS requires GroupID")
	}
	if opts.Key != "" && opts.Model == "" {
		panic("MiniMaxTTS requires Model")
	}
	if opts.Key != "" && opts.URL == "" {
		panic("MiniMaxTTS requires URL")
	}
	return &MiniMaxTTS{options: opts}
}

func (m *MiniMaxTTS) GetSampleRate() *SampleRate {
	if m.options.SampleRate == nil {
		return nil
	}
	value := SampleRate(*m.options.SampleRate)
	return &value
}

func (m *MiniMaxTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for k, v := range m.options.AdditionalParams {
		params[k] = v
	}
	if m.options.Key != "" {
		params["key"] = m.options.Key
		params["group_id"] = m.options.GroupID
		params["model"] = m.options.Model
		params["url"] = m.options.URL
	}
	voice := map[string]interface{}{}
	if existing, ok := params["voice_setting"].(map[string]interface{}); ok {
		for k, v := range existing {
			voice[k] = v
		}
	}
	if m.options.VoiceID != "" {
		voice["voice_id"] = m.options.VoiceID
	}
	if m.options.Speed != nil {
		voice["speed"] = *m.options.Speed
	}
	if m.options.Volume != nil {
		voice["vol"] = *m.options.Volume
	}
	if m.options.Pitch != nil {
		voice["pitch"] = *m.options.Pitch
	}
	if m.options.Emotion != "" {
		voice["emotion"] = m.options.Emotion
	}
	if len(voice) > 0 {
		params["voice_setting"] = voice
	}
	audio := map[string]interface{}{}
	if existing, ok := params["audio_setting"].(map[string]interface{}); ok {
		for k, v := range existing {
			audio[k] = v
		}
	}
	if m.options.SampleRate != nil {
		audio["sample_rate"] = *m.options.SampleRate
	}
	if m.options.Bitrate != nil {
		audio["bitrate"] = *m.options.Bitrate
	}
	if m.options.Format != "" {
		audio["format"] = m.options.Format
	}
	if m.options.Channel != nil {
		audio["channel"] = *m.options.Channel
	}
	if len(audio) > 0 {
		params["audio_setting"] = audio
	}

	config := map[string]interface{}{
		"vendor": "minimax",
		"params": params,
	}
	if m.options.Key == "" {
		// Preset path: model is not sent in params but stored as a top-level hint so
		// preset inference can identify which managed preset to use. Stripped by
		// stripInferredTTSFields before the POST body is finalized.
		config["_minimax_preset_model"] = m.options.Model
	}
	if m.options.SkipPatterns != nil {
		config["skip_patterns"] = m.options.SkipPatterns
	}
	return config
}

// SarvamTTSLanguage is a target language supported by Sarvam TTS.
type SarvamTTSLanguage = Agora.SarvamTtsParamsTargetLanguageCode

const (
	SarvamTTSLanguageEnIN = Agora.SarvamTtsParamsTargetLanguageCodeEnIn
	SarvamTTSLanguageHiIN = Agora.SarvamTtsParamsTargetLanguageCodeHiIn
	SarvamTTSLanguageBnIN = Agora.SarvamTtsParamsTargetLanguageCodeBnIn
	SarvamTTSLanguageTaIN = Agora.SarvamTtsParamsTargetLanguageCodeTaIn
	SarvamTTSLanguageTeIN = Agora.SarvamTtsParamsTargetLanguageCodeTeIn
	SarvamTTSLanguageKnIN = Agora.SarvamTtsParamsTargetLanguageCodeKnIn
	SarvamTTSLanguageMlIN = Agora.SarvamTtsParamsTargetLanguageCodeMlIn
	SarvamTTSLanguageMrIN = Agora.SarvamTtsParamsTargetLanguageCodeMrIn
	SarvamTTSLanguageGuIN = Agora.SarvamTtsParamsTargetLanguageCodeGuIn
	SarvamTTSLanguagePaIN = Agora.SarvamTtsParamsTargetLanguageCodePaIn
	SarvamTTSLanguageOrIN = Agora.SarvamTtsParamsTargetLanguageCodeOrIn
)

// SarvamTTSOptions configures Sarvam speech synthesis.
type SarvamTTSOptions struct {
	Key                string
	Speaker            string
	TargetLanguageCode SarvamTTSLanguage
	Pitch              *float64
	Pace               *float64
	Loudness           *float64
	// SpeechSampleRate is the output sample rate in Hz; the service defaults to 24000.
	SpeechSampleRate *int
	// Deprecated: Use SpeechSampleRate instead. SpeechSampleRate takes precedence.
	SampleRate *int
	// EnablePreprocessing normalizes English words and numeric entities.
	EnablePreprocessing *bool
	// Model is the Sarvam TTS model; the SDK defaults to bulbul:v3.
	Model string
	// AdditionalParams are flattened into params. Explicit options take precedence.
	AdditionalParams map[string]interface{}
	SkipPatterns     []int
}

type SarvamTTS struct {
	options SarvamTTSOptions
}

// NewSarvamTTS creates a Sarvam configuration and requires a key, speaker, and language.
func NewSarvamTTS(opts SarvamTTSOptions) *SarvamTTS {
	if opts.Key == "" {
		panic("SarvamTTS requires Key")
	}
	if opts.Speaker == "" {
		panic("SarvamTTS requires Speaker")
	}
	if opts.TargetLanguageCode == "" {
		panic("SarvamTTS requires TargetLanguageCode")
	}
	return &SarvamTTS{options: opts}
}

// GetSampleRate returns the configured speech sample rate, falling back to the legacy alias.
// It returns nil when neither sample-rate option is set.
func (s *SarvamTTS) GetSampleRate() *SampleRate {
	sampleRate := s.options.SpeechSampleRate
	if sampleRate == nil {
		sampleRate = s.options.SampleRate
	}
	if sampleRate == nil {
		return nil
	}
	rate := SampleRate(*sampleRate)
	return &rate
}

// ToConfig returns Sarvam parameters with explicit options overriding additional parameters.
func (s *SarvamTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for key, value := range s.options.AdditionalParams {
		params[key] = value
	}
	params["api_subscription_key"] = s.options.Key
	params["speaker"] = s.options.Speaker
	params["target_language_code"] = string(s.options.TargetLanguageCode)
	if s.options.Pitch != nil {
		params["pitch"] = *s.options.Pitch
	}
	if s.options.Pace != nil {
		params["pace"] = *s.options.Pace
	}
	if s.options.Loudness != nil {
		params["loudness"] = *s.options.Loudness
	}
	if sampleRate := s.GetSampleRate(); sampleRate != nil {
		params["speech_sample_rate"] = int(*sampleRate)
	}
	if s.options.EnablePreprocessing != nil {
		params["enable_preprocessing"] = *s.options.EnablePreprocessing
	}
	if s.options.Model != "" {
		params["model"] = s.options.Model
	} else if _, exists := params["model"]; !exists {
		params["model"] = "bulbul:v3"
	}

	config := map[string]interface{}{
		"vendor": "sarvam",
		"params": params,
	}
	if s.options.SkipPatterns != nil {
		config["skip_patterns"] = s.options.SkipPatterns
	}
	return config
}

type MurfTTSOptions struct {
	Key          string
	VoiceID      string
	BaseURL      string
	Locale       string
	Rate         *float64
	Pitch        *float64
	Model        string
	SampleRate   *int
	SkipPatterns []int
}

type MurfTTS struct {
	options MurfTTSOptions
}

func NewMurfTTS(opts MurfTTSOptions) *MurfTTS {
	if opts.Key == "" {
		panic("MurfTTS requires Key")
	}
	return &MurfTTS{options: opts}
}

func (m *MurfTTS) GetSampleRate() *SampleRate {
	return nil
}

func (m *MurfTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{"api_key": m.options.Key}
	if m.options.BaseURL != "" {
		params["base_url"] = m.options.BaseURL
	}
	if m.options.VoiceID != "" {
		params["voiceId"] = m.options.VoiceID
	}
	if m.options.Locale != "" {
		params["locale"] = m.options.Locale
	}
	if m.options.Rate != nil {
		params["rate"] = *m.options.Rate
	}
	if m.options.Pitch != nil {
		params["pitch"] = *m.options.Pitch
	}
	if m.options.Model != "" {
		params["model"] = m.options.Model
	}
	if m.options.SampleRate != nil {
		params["sample_rate"] = *m.options.SampleRate
	}

	config := map[string]interface{}{
		"vendor": "murf",
		"params": params,
	}
	if m.options.SkipPatterns != nil {
		config["skip_patterns"] = m.options.SkipPatterns
	}
	return config
}

// GradiumSpeaker is one voice in a Gradium two-voice configuration.
//
// The LLM selects the voice by writing the speaker name in braces before that
// speaker's words, for example "{Harper} Hi! {Nolan} Hello."
type GradiumSpeaker struct {
	// Name is the speaker name the LLM writes in braces. It must be unique
	// and must not contain "{" or "}".
	Name string `json:"name"`
	// VoiceID is the Gradium voice identifier for this speaker.
	VoiceID string `json:"voice_id"`
}

// GradiumTTSOptions configures the Gradium text-to-speech provider.
type GradiumTTSOptions struct {
	APIKey    string
	URL       string
	ModelName string
	// VoiceID selects a single voice. It cannot be combined with Speakers.
	VoiceID string
	// Speakers enables two-voice output and is sent in order as
	// params.speakers. Each reply starts with the first speaker; a {Name} tag
	// in the LLM output switches voice until the next tag. Confirm multi-speaker
	// access on the configured gateway. A non-nil empty slice panics.
	Speakers         []GradiumSpeaker
	SampleRate       *SampleRate
	AdditionalParams map[string]interface{}
	SkipPatterns     []int
}

// GradiumTTS is a Gradium text-to-speech provider configuration.
type GradiumTTS struct {
	options GradiumTTSOptions
}

// NewGradiumTTS creates a Gradium text-to-speech provider configuration.
//
// It panics when APIKey is empty or Speakers is invalid: Speakers, when set,
// must be non-empty, each Name and VoiceID must be non-blank, names must be
// unique (case-sensitive) and must not contain "{" or "}", and VoiceID must
// not also be set.
func NewGradiumTTS(opts GradiumTTSOptions) *GradiumTTS {
	if opts.APIKey == "" {
		panic("GradiumTTS requires APIKey")
	}
	if opts.Speakers != nil {
		validateGradiumSpeakers(opts)
		opts.Speakers = slices.Clone(opts.Speakers)
	}
	return &GradiumTTS{options: opts}
}

func validateGradiumSpeakers(opts GradiumTTSOptions) {
	if len(opts.Speakers) == 0 {
		panic("GradiumTTS Speakers must be non-empty")
	}
	if opts.VoiceID != "" {
		panic("GradiumTTS accepts VoiceID or Speakers, not both")
	}
	names := make(map[string]struct{}, len(opts.Speakers))
	for i, speaker := range opts.Speakers {
		if strings.TrimSpace(speaker.Name) == "" {
			panic(fmt.Sprintf("GradiumTTS Speakers[%d] requires Name", i))
		}
		if strings.TrimSpace(speaker.VoiceID) == "" {
			panic(fmt.Sprintf("GradiumTTS Speakers[%d] requires VoiceID", i))
		}
		if strings.ContainsAny(speaker.Name, "{}") {
			panic(fmt.Sprintf("GradiumTTS speaker name %q must not contain { or }", speaker.Name))
		}
		if _, exists := names[speaker.Name]; exists {
			panic(fmt.Sprintf("GradiumTTS speaker name %q is duplicated", speaker.Name))
		}
		names[speaker.Name] = struct{}{}
	}
}

// GetSampleRate returns the configured Gradium output sample rate.
func (g *GradiumTTS) GetSampleRate() *SampleRate {
	return g.options.SampleRate
}

// ToConfig returns the Gradium configuration expected by the generated API types.
func (g *GradiumTTS) ToConfig() map[string]interface{} {
	params := make(map[string]interface{}, len(g.options.AdditionalParams)+1)
	for key, value := range g.options.AdditionalParams {
		params[key] = value
	}
	params["api_key"] = g.options.APIKey
	if g.options.URL != "" {
		params["url"] = g.options.URL
	}
	if g.options.ModelName != "" {
		params["model_name"] = g.options.ModelName
	}
	if g.options.VoiceID != "" {
		params["voice_id"] = g.options.VoiceID
	}
	if g.options.Speakers != nil {
		speakers := make([]map[string]interface{}, 0, len(g.options.Speakers))
		for _, speaker := range g.options.Speakers {
			speakers = append(speakers, map[string]interface{}{"name": speaker.Name, "voice_id": speaker.VoiceID})
		}
		params["speakers"] = speakers
	}
	if g.options.SampleRate != nil {
		params["sample_rate"] = int(*g.options.SampleRate)
	}

	config := map[string]interface{}{
		"vendor": "gradium",
		"params": params,
	}
	if g.options.SkipPatterns != nil {
		config["skip_patterns"] = g.options.SkipPatterns
	}
	return config
}

// MistralTTSOptions configures the Mistral text-to-speech provider.
type MistralTTSOptions struct {
	APIKey           string
	Model            string
	Voice            string
	AdditionalParams map[string]interface{}
	SkipPatterns     []int
}

// MistralTTS is a Mistral text-to-speech provider configuration.
type MistralTTS struct {
	options MistralTTSOptions
}

// NewMistralTTS creates a Mistral text-to-speech provider configuration.
func NewMistralTTS(opts MistralTTSOptions) *MistralTTS {
	if opts.APIKey == "" {
		panic("MistralTTS requires APIKey")
	}
	return &MistralTTS{options: opts}
}

// GetSampleRate returns nil because the Mistral API does not expose a sample-rate option.
func (m *MistralTTS) GetSampleRate() *SampleRate {
	return nil
}

// ToConfig returns the Mistral configuration expected by the generated API types.
func (m *MistralTTS) ToConfig() map[string]interface{} {
	params := make(map[string]interface{}, len(m.options.AdditionalParams)+1)
	for key, value := range m.options.AdditionalParams {
		params[key] = value
	}
	params["api_key"] = m.options.APIKey
	if m.options.Model != "" {
		params["model"] = m.options.Model
	}
	if m.options.Voice != "" {
		params["voice"] = m.options.Voice
	}

	config := map[string]interface{}{
		"vendor": "mistral",
		"params": params,
	}
	if m.options.SkipPatterns != nil {
		config["skip_patterns"] = m.options.SkipPatterns
	}
	return config
}

// TypecastTTSOptions configures the Typecast text-to-speech provider.
type TypecastTTSOptions struct {
	APIKey           string
	VoiceID          string
	Model            string
	AdditionalParams map[string]interface{}
	SkipPatterns     []int
}

// TypecastTTS is a global Typecast text-to-speech provider configuration.
type TypecastTTS struct {
	options TypecastTTSOptions
}

// SmallestAITTSOptions configures the Smallest AI streaming text-to-speech provider.
type SmallestAITTSOptions struct {
	APIKey                      string
	URL                         string
	Model                       string
	VoiceID                     string
	SampleRate                  *int
	Speed                       *float64
	Language                    string
	NumberPronunciationLanguage string
	MathNotation                *bool
	PronunciationDicts          []string
	SessionID                   string
	RequestID                   string
	SkipPatterns                []int
	AdditionalParams            map[string]interface{}
}

// SmallestAITTS is a Smallest AI streaming text-to-speech provider.
type SmallestAITTS struct{ options SmallestAITTSOptions }

// NewSmallestAITTS creates a Smallest AI text-to-speech configuration.
func NewSmallestAITTS(opts SmallestAITTSOptions) *SmallestAITTS {
	if opts.APIKey == "" {
		panic("SmallestAITTS requires APIKey")
	}
	return &SmallestAITTS{options: opts}
}

// GetSampleRate returns the configured output sample rate.
func (s *SmallestAITTS) GetSampleRate() *SampleRate {
	if s == nil || s.options.SampleRate == nil {
		return nil
	}
	rate := SampleRate(*s.options.SampleRate)
	return &rate
}

// ToConfig returns the Smallest AI TTS configuration expected by the API.
func (s *SmallestAITTS) ToConfig() map[string]interface{} {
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
	if s.options.URL != "" {
		params["url"] = s.options.URL
	}
	put("model", s.options.Model)
	put("voice_id", s.options.VoiceID)
	if s.options.SampleRate != nil {
		params["sample_rate"] = *s.options.SampleRate
	}
	if s.options.Speed != nil {
		params["speed"] = *s.options.Speed
	}
	put("language", s.options.Language)
	put("number_pronunciation_language", s.options.NumberPronunciationLanguage)
	if s.options.MathNotation != nil {
		params["math_notation"] = *s.options.MathNotation
	}
	if s.options.PronunciationDicts != nil {
		params["pronunciation_dicts"] = s.options.PronunciationDicts
	}
	put("session_id", s.options.SessionID)
	put("request_id", s.options.RequestID)
	config := map[string]interface{}{"vendor": "smallestai", "params": params}
	if s.options.SkipPatterns != nil {
		config["skip_patterns"] = s.options.SkipPatterns
	}
	return config
}

// NewTypecastTTS creates a Typecast text-to-speech provider configuration.
func NewTypecastTTS(opts TypecastTTSOptions) *TypecastTTS {
	if opts.APIKey == "" {
		panic("TypecastTTS requires APIKey")
	}
	if opts.VoiceID == "" {
		panic("TypecastTTS requires VoiceID")
	}
	if opts.Model == "" {
		panic("TypecastTTS requires Model")
	}
	return &TypecastTTS{options: opts}
}

// GetSampleRate returns nil because Typecast does not expose a sample-rate option.
func (t *TypecastTTS) GetSampleRate() *SampleRate {
	return nil
}

// ToConfig returns the Typecast configuration expected by the generated API types.
func (t *TypecastTTS) ToConfig() map[string]interface{} {
	params := make(map[string]interface{}, len(t.options.AdditionalParams)+3)
	for key, value := range t.options.AdditionalParams {
		params[key] = value
	}
	params["api_key"] = t.options.APIKey
	params["voice_id"] = t.options.VoiceID
	params["model"] = t.options.Model

	config := map[string]interface{}{
		"vendor": "typecast",
		"params": params,
	}
	if t.options.SkipPatterns != nil {
		config["skip_patterns"] = t.options.SkipPatterns
	}
	return config
}

type SonioxTTSOptions struct {
	APIKey            string
	BaseURL           string
	Model             string
	Language          string
	Voice             string
	SampleRate        *SampleRate
	Speed             *float64
	ReduceSilence     *bool
	ReturnTimestamps  *bool
	ClientReferenceID string
	Dump              *bool
	AdditionalParams  map[string]interface{}
	SkipPatterns      []int
}

// SonioxTTS is the Soniox streaming speech synthesis provider. Only APIKey is required.
type SonioxTTS struct {
	options SonioxTTSOptions
}

func NewSonioxTTS(opts SonioxTTSOptions) *SonioxTTS {
	if opts.APIKey == "" {
		panic("SonioxTTS requires APIKey")
	}
	if opts.Speed != nil && !(*opts.Speed >= 0.7 && *opts.Speed <= 1.3) {
		panic("SonioxTTS Speed must be between 0.7 and 1.3")
	}
	return &SonioxTTS{options: opts}
}

func (s *SonioxTTS) GetSampleRate() *SampleRate {
	return s.options.SampleRate
}

func (s *SonioxTTS) ToConfig() map[string]interface{} {
	params := map[string]interface{}{}
	for key, value := range s.options.AdditionalParams {
		params[key] = value
	}
	params["api_key"] = s.options.APIKey
	if s.options.BaseURL != "" {
		params["base_url"] = s.options.BaseURL
	}
	if s.options.Model != "" {
		params["model"] = s.options.Model
	}
	if s.options.Language != "" {
		params["language"] = s.options.Language
	}
	if s.options.Voice != "" {
		params["voice"] = s.options.Voice
	}
	if s.options.SampleRate != nil {
		params["sample_rate"] = int(*s.options.SampleRate)
	}
	if s.options.Speed != nil {
		params["speed"] = *s.options.Speed
	}
	if s.options.ReduceSilence != nil {
		params["reduce_silence"] = *s.options.ReduceSilence
	}
	if s.options.ReturnTimestamps != nil {
		params["return_timestamps"] = *s.options.ReturnTimestamps
	}
	if s.options.ClientReferenceID != "" {
		params["client_reference_id"] = s.options.ClientReferenceID
	}
	if s.options.Dump != nil {
		params["dump"] = *s.options.Dump
	}
	config := map[string]interface{}{"vendor": "soniox", "params": params}
	if s.options.SkipPatterns != nil {
		config["skip_patterns"] = s.options.SkipPatterns
	}
	return config
}

// SpekoTTSOptions configures Speko speech synthesis for global deployments.
type SpekoTTSOptions struct {
	APIKey           string
	SampleRate       SampleRate
	AdditionalParams map[string]any
	SkipPatterns     []int
}

// SpekoTTS is the global Speko speech synthesis provider.
type SpekoTTS struct {
	options SpekoTTSOptions
}

var _ TTS = (*SpekoTTS)(nil)

// NewSpekoTTS creates a Speko TTS configuration.
// It panics if APIKey is empty or SampleRate is not positive.
func NewSpekoTTS(opts SpekoTTSOptions) *SpekoTTS {
	if opts.APIKey == "" {
		panic("SpekoTTS requires APIKey")
	}
	if opts.SampleRate <= 0 {
		panic("SpekoTTS requires a positive SampleRate")
	}
	return &SpekoTTS{options: opts}
}

// GetSampleRate returns the configured output sample rate in Hz.
func (s *SpekoTTS) GetSampleRate() *SampleRate {
	rate := s.options.SampleRate
	return &rate
}

// ToConfig returns the Speko TTS configuration expected by the API.
func (s *SpekoTTS) ToConfig() map[string]any {
	params := make(map[string]any, len(s.options.AdditionalParams)+2)
	maps.Copy(params, s.options.AdditionalParams)
	params["api_key"] = s.options.APIKey
	params["sample_rate"] = int(s.options.SampleRate)
	config := map[string]any{"vendor": "speko", "params": params}
	if s.options.SkipPatterns != nil {
		config["skip_patterns"] = slices.Clone(s.options.SkipPatterns)
	}
	return config
}
