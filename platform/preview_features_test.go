package platform

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/AgoraIO/agora-agents-go/v3/option"
)

const sessionReply = `{"agent_session_id":"s1","status":"running","create_ts":1}`

func byok(stage map[string]any) map[string]any {
	stage["credential"] = map[string]any{"mode": "byok", "fields": map[string]any{"api_key": "k"}}
	return stage
}

func realtime(stage map[string]any) *Pipeline { return &Pipeline{Mode: "realtime", MLLM: byok(stage)} }

// cascaded fills in the required stages that a case leaves out.
func cascaded(p Pipeline) *Pipeline {
	p.Mode = "cascaded"
	if p.LLM == nil {
		p.LLM = managedStage("openai")
	}
	if p.TTS == nil {
		p.TTS = managedStage("minimax")
	}
	return &p
}

func ephemeral(p *Pipeline) SessionStartEphemeralRequest {
	return SessionStartEphemeralRequest{Agent: EphemeralAgent{Pipeline: p}, Transport: SessionTransport{Type: "rtc", Channel: "room", UID: "1002", SubscribeUIDs: []string{"1001"}}}
}

func TestEphemeralStartSendsPreviewFeatures(t *testing.T) {
	const fish = "wss://api.fish.audio/v1/realtime"
	speakers := map[string]any{"speakers": []any{map[string]any{"name": "A", "voice_id": "v1"}}}
	for _, tt := range []struct {
		name     string
		pipeline *Pipeline
		want     string
	}{
		{"gemini asr model", cascaded(Pipeline{ASR: byok(map[string]any{"vendor": "gemini", "model": "gemini-transcribe-1"})}), "gemini"},
		{"gemini asr params", cascaded(Pipeline{ASR: byok(map[string]any{"vendor": "gemini", "params": map[string]any{"model": "gemini-transcribe-live-1"}})}), "gemini"},
		{"gemini asr production", cascaded(Pipeline{ASR: byok(map[string]any{"vendor": "gemini", "model": "gemini-3.5-transcribe-live"})}), ""},
		{"gemini 4 live", realtime(map[string]any{"vendor": "gemini", "model": "gemini-4-live"}), "gemini"},
		{"gemini translate", realtime(map[string]any{"vendor": "gemini", "params": map[string]any{"model": "gemini-4-live-translate"}}), "gemini"},
		{"gemini live 1", realtime(map[string]any{"vendor": "gemini", "model": "models/gemini-live-1"}), "gemini"},
		{"gemini live production", realtime(map[string]any{"vendor": "gemini", "model": "models/gemini-3.8-live"}), ""},
		{"gemini model prefix", realtime(map[string]any{"vendor": "gemini", "model": "gemini-4-live-2"}), ""},
		{"vertex", realtime(map[string]any{"vendor": "vertexai", "model": "gemini-4-live"}), ""},
		{"gemini duplex", realtime(map[string]any{"vendor": "gemini_duplex", "model": "anything"}), "gemini"},
		{"fish", realtime(map[string]any{"vendor": "openai", "url": fish, "model": "realtime-1-mini"}), "fish-audio"},
		{"fish url slash", realtime(map[string]any{"vendor": "openai", "url": fish + "/", "model": "realtime-1-mini"}), ""},
		{"fish other model", realtime(map[string]any{"vendor": "openai", "url": fish, "model": "realtime-2"}), ""},
		{"fish model elsewhere", realtime(map[string]any{"vendor": "openai", "model": "realtime-1-mini"}), ""},
		{"openai", realtime(map[string]any{"vendor": "openai", "model": "gpt-realtime"}), ""},
		{"rime prism", realtime(map[string]any{"vendor": "rime"}), "avatar-actions"},
		{"soniox", realtime(map[string]any{"vendor": "soniox", "model": "omnio-v9"}), "avatar-actions"},
		{"vendor case", realtime(map[string]any{"vendor": "Rime"}), ""},
		{"unknown", realtime(map[string]any{"vendor": "acme"}), ""},
		{"rime tts", cascaded(Pipeline{TTS: byok(map[string]any{"vendor": "rime", "params": speakers})}), ""},
		{"gradium speakers", cascaded(Pipeline{TTS: byok(map[string]any{"vendor": "gradium", "params": speakers})}), "avatar-actions"},
		{"gradium typed speakers", cascaded(Pipeline{TTS: byok(map[string]any{"vendor": "gradium", "params": map[string]any{"speakers": []map[string]string{{"voice_id": "v1"}}}})}), "avatar-actions"},
		{"gradium empty", cascaded(Pipeline{TTS: byok(map[string]any{"vendor": "gradium", "params": map[string]any{"speakers": []any{}}})}), ""},
		{"gradium one voice", cascaded(Pipeline{TTS: byok(map[string]any{"vendor": "gradium", "params": map[string]any{"voice_id": "v1"}})}), ""},
		{"two features", cascaded(Pipeline{TTS: byok(map[string]any{"vendor": "gradium", "params": speakers}), ASR: byok(map[string]any{"vendor": "gemini", "model": "gemini-transcribe-1"})}), "gemini,avatar-actions"},
		{"no pipeline", nil, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got *http.Request
			client := NewClient("app", option.WithToken("t"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
				got = r
				return reply(201, sessionReply, nil), nil
			})))
			if _, err := client.Sessions.StartEphemeral(context.Background(), ephemeral(tt.pipeline)); err != nil {
				t.Fatal(err)
			}
			if values := got.Header.Values("agora-feature"); strings.Join(values, "|") != tt.want {
				t.Fatalf("agora-feature = %q; want %q", values, tt.want)
			}
			if got.URL.String() != "https://agents.api.agora.io/v1/projects/app/sessions/ephemeral" || got.Header.Get("Authorization") != `agora token="t"` {
				t.Fatalf("request = %s %v", got.URL, got.Header)
			}
			if body, _ := io.ReadAll(got.Body); strings.Contains(string(body), "agora-feature") {
				t.Fatalf("body = %s", body)
			}
		})
	}
}

func TestPreviewFeaturesKeepCallerHeader(t *testing.T) {
	var sent []string
	shared := http.Header{"agora-feature": {"custom, gemini"}}
	client := NewClient("app", option.WithHTTPHeader(shared), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		var values []string
		for name, v := range r.Header {
			if strings.EqualFold(name, "agora-feature") {
				values = append(values, v...)
			}
		}
		sent = append(sent, strings.Join(values, "|"))
		return reply(201, sessionReply, nil), nil
	})))
	for _, p := range []*Pipeline{
		realtime(map[string]any{"vendor": "rime"}),
		realtime(map[string]any{"vendor": "gemini_duplex"}),
		realtime(map[string]any{"vendor": "openai"}),
	} {
		if _, err := client.Sessions.StartEphemeral(context.Background(), ephemeral(p)); err != nil {
			t.Fatal(err)
		}
	}
	if got := strings.Join(sent, " / "); got != "avatar-actions,custom,gemini / gemini,custom / custom, gemini" {
		t.Fatalf("headers = %s", got)
	}
	if len(shared) != 1 || shared["agora-feature"][0] != "custom, gemini" {
		t.Fatalf("shared headers changed: %v", shared)
	}
}

func TestPreviewFeaturesStayOnTheStartRequest(t *testing.T) {
	var mu sync.Mutex
	starts := 0
	client := NewClient("app", option.WithToken("t"), option.WithHTTPClient(httpFunc(func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		defer mu.Unlock()
		feature := r.Header.Get("agora-feature")
		if strings.HasSuffix(r.URL.Path, "/sessions/ephemeral") {
			starts++
			body, _ := io.ReadAll(r.Body)
			want := ""
			if strings.Contains(string(body), `"rime"`) {
				want = "avatar-actions"
			}
			if feature != want {
				t.Errorf("agora-feature = %q; want %q", feature, want)
			}
			if starts == 1 {
				return reply(503, `{"reason":"ServiceUnavailable"}`, nil), nil
			}
			return reply(201, sessionReply, nil), nil
		}
		if feature != "" {
			t.Errorf("%s %s sent agora-feature %q", r.Method, r.URL.Path, feature)
		}
		return reply(200, sessionReply, nil), nil
	})))
	ctx := context.Background()
	rime := realtime(map[string]any{"vendor": "rime"})
	// Starts are sent once, so the caller retries.
	if _, err := client.Sessions.StartEphemeral(ctx, ephemeral(rime)); err == nil || starts != 1 {
		t.Fatalf("err = %v, starts = %d", err, starts)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		p := rime
		if i%2 == 0 {
			p = realtime(map[string]any{"vendor": "openai"})
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := client.Sessions.StartEphemeral(ctx, ephemeral(p)); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	_, _ = client.Sessions.Get(ctx, "s1")
	_, _ = client.Sessions.Stop(ctx, "s1")
	_, _ = client.Sessions.Start(ctx, SessionStartRequest{AgentID: "a1", Transport: ephemeral(nil).Transport})
	_, _ = client.Agents.Create(ctx, AgentCreate{AgentName: "raw", Pipeline: &Pipeline{Mode: "realtime", MLLM: map[string]any{"vendor": "rime", "credential": map[string]any{"mode": "byok", "fields": map[string]any{"api_key": "$secrets.prod.rime"}}}}})
}
