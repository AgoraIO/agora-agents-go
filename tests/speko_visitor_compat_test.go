package main_test

import (
	"errors"
	"strings"
	"testing"

	Agora "github.com/AgoraIO/agora-agents-go/v2"
)

type spekoAsrVisitor struct {
	Agora.AsrVisitor
	visit func(*Agora.SpekoAsr) error
}

func (v spekoAsrVisitor) VisitSpeko(asr *Agora.SpekoAsr) error { return v.visit(asr) }

func TestAsrAcceptSpekoVisitor(t *testing.T) {
	t.Parallel()

	payload := &Agora.SpekoAsr{}
	asr := &Agora.Asr{Speko: payload}
	wantErr := errors.New("visitor error")
	visitor := spekoAsrVisitor{visit: func(got *Agora.SpekoAsr) error {
		if got != payload {
			t.Fatal("Accept() passed a different Speko ASR configuration")
		}
		return wantErr
	}}
	if err := asr.Accept(visitor); !errors.Is(err, wantErr) {
		t.Fatalf("Accept() = %v, want %v", err, wantErr)
	}
	if err := asr.Accept(qwenOnlyAsrVisitor{}); err == nil || !strings.Contains(err.Error(), "does not support speko ASR") {
		t.Fatalf("Accept() with a Qwen-only visitor = %v", err)
	}
}

type spekoTtsVisitor struct {
	Agora.TtsVisitor
	visit func(*Agora.SpekoTts) error
}

func (v spekoTtsVisitor) VisitSpeko(tts *Agora.SpekoTts) error { return v.visit(tts) }

type sonioxOnlyTtsVisitor struct{ Agora.TtsVisitor }

func (sonioxOnlyTtsVisitor) VisitSoniox(*Agora.SonioxTts) error { return nil }

func TestTtsAcceptSpekoVisitor(t *testing.T) {
	t.Parallel()

	payload := &Agora.SpekoTts{}
	tts := &Agora.Tts{Speko: payload}
	wantErr := errors.New("visitor error")
	visitor := spekoTtsVisitor{visit: func(got *Agora.SpekoTts) error {
		if got != payload {
			t.Fatal("Accept() passed a different Speko TTS configuration")
		}
		return wantErr
	}}
	if err := tts.Accept(visitor); !errors.Is(err, wantErr) {
		t.Fatalf("Accept() = %v, want %v", err, wantErr)
	}
	if err := tts.Accept(sonioxOnlyTtsVisitor{}); err == nil || !strings.Contains(err.Error(), "does not support speko TTS") {
		t.Fatalf("Accept() with a Soniox-only visitor = %v", err)
	}
}

func TestTtsAcceptSonioxVisitor(t *testing.T) {
	t.Parallel()

	tts := &Agora.Tts{Soniox: &Agora.SonioxTts{}}
	if err := tts.Accept(sonioxOnlyTtsVisitor{}); err != nil {
		t.Fatalf("Accept() with a Soniox-only visitor = %v", err)
	}
}
