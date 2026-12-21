package vendors

import (
	"encoding/json"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v3"
)

var gradiumTestSpeakers = []GradiumSpeaker{
	{Name: "Harper", VoiceID: "voice-harper"},
	{Name: "Nolan", VoiceID: "voice-nolan"},
}

func TestGradiumSpeakersSerializeInOrder(t *testing.T) {
	got := NewGradiumTTS(GradiumTTSOptions{
		APIKey:   "gradium-key",
		Speakers: []GradiumSpeaker{gradiumTestSpeakers[1], gradiumTestSpeakers[0]},
	}).ToConfig()
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"params":{"api_key":"gradium-key","speakers":[` +
		`{"name":"Nolan","voice_id":"voice-nolan"},{"name":"Harper","voice_id":"voice-harper"}]},"vendor":"gradium"}`
	if string(raw) != want {
		t.Fatalf("config JSON = %s, want %s", raw, want)
	}
}

func TestGradiumSpeakersWinOverAdditionalParams(t *testing.T) {
	got := NewGradiumTTS(GradiumTTSOptions{
		APIKey:   "gradium-key",
		Speakers: gradiumTestSpeakers[:1],
		AdditionalParams: map[string]interface{}{
			"speakers":      []interface{}{map[string]interface{}{"name": "Other", "voice_id": "other"}},
			"output_format": "pcm",
		},
	}).ToConfig()
	raw, err := json.Marshal(got["params"])
	if err != nil {
		t.Fatal(err)
	}
	want := `{"api_key":"gradium-key","output_format":"pcm","speakers":[{"name":"Harper","voice_id":"voice-harper"}]}`
	if string(raw) != want {
		t.Fatalf("params JSON = %s, want %s", raw, want)
	}

	rawSpeakers := []interface{}{map[string]interface{}{"name": "Raw", "voice_id": "raw"}}
	passthrough := NewGradiumTTS(GradiumTTSOptions{
		APIKey:           "gradium-key",
		AdditionalParams: map[string]interface{}{"speakers": rawSpeakers},
	}).ToConfig()["params"].(map[string]interface{})
	if raw, _ := json.Marshal(passthrough["speakers"]); string(raw) != `[{"name":"Raw","voice_id":"raw"}]` {
		t.Fatalf("additional speakers = %s", raw)
	}
}

func TestGradiumSpeakersCopiedAtConstruction(t *testing.T) {
	speakers := []GradiumSpeaker{{Name: "Harper", VoiceID: "voice-harper"}}
	tts := NewGradiumTTS(GradiumTTSOptions{APIKey: "gradium-key", Speakers: speakers})
	speakers[0].Name = "{bad}"
	got := tts.ToConfig()["params"].(map[string]interface{})["speakers"].([]map[string]interface{})
	if got[0]["name"] != "Harper" {
		t.Fatalf("speakers changed after construction: %v", got)
	}
}

func TestGradiumSpeakersValidation(t *testing.T) {
	tests := []struct {
		name string
		opts GradiumTTSOptions
		want string
	}{
		{"empty", GradiumTTSOptions{Speakers: []GradiumSpeaker{}}, "GradiumTTS Speakers must be non-empty"},
		{"with VoiceID", GradiumTTSOptions{VoiceID: "voice", Speakers: gradiumTestSpeakers}, "GradiumTTS accepts VoiceID or Speakers, not both"},
		{"blank name", GradiumTTSOptions{Speakers: []GradiumSpeaker{gradiumTestSpeakers[0], {Name: "  ", VoiceID: "v"}}}, "GradiumTTS Speakers[1] requires Name"},
		{"blank voice", GradiumTTSOptions{Speakers: []GradiumSpeaker{{Name: "Harper", VoiceID: " "}}}, "GradiumTTS Speakers[0] requires VoiceID"},
		{"duplicate", GradiumTTSOptions{Speakers: []GradiumSpeaker{gradiumTestSpeakers[0], {Name: "Harper", VoiceID: "other"}}}, `GradiumTTS speaker name "Harper" is duplicated`},
		{"open brace", GradiumTTSOptions{Speakers: []GradiumSpeaker{{Name: "{Harper", VoiceID: "v"}}}, `GradiumTTS speaker name "{Harper" must not contain { or }`},
		{"close brace", GradiumTTSOptions{Speakers: []GradiumSpeaker{{Name: "Nol}an", VoiceID: "v"}}}, `GradiumTTS speaker name "Nol}an" must not contain { or }`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.opts.APIKey = "gradium-key"
			assertPanic(t, tt.want, func() { NewGradiumTTS(tt.opts) })
		})
	}
}

func TestGradiumSpeakerNamesAreCaseSensitive(t *testing.T) {
	NewGradiumTTS(GradiumTTSOptions{APIKey: "gradium-key", Speakers: []GradiumSpeaker{
		{Name: "Harper", VoiceID: "a"}, {Name: "harper", VoiceID: "b"},
	}})
}

func TestGradiumSpeakersSurviveGeneratedUnion(t *testing.T) {
	raw, err := json.Marshal(NewGradiumTTS(GradiumTTSOptions{APIKey: "gradium-key", Speakers: gradiumTestSpeakers}).ToConfig())
	if err != nil {
		t.Fatal(err)
	}
	var generated Agora.Tts
	if err := json.Unmarshal(raw, &generated); err != nil {
		t.Fatal(err)
	}
	if generated.Gradium == nil {
		t.Fatalf("generated Gradium vendor is nil: %#v", generated)
	}
	roundTrip, err := json.Marshal(&generated)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]interface{}
	if err := json.Unmarshal(roundTrip, &decoded); err != nil {
		t.Fatal(err)
	}
	speakers, _ := decoded["params"].(map[string]interface{})["speakers"].([]interface{})
	if len(speakers) != 2 {
		t.Fatalf("speakers lost in generated union: %s", roundTrip)
	}
}
