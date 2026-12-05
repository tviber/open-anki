package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"openanki/internal/tts"
)

type offlineSynth struct {
	identity string
	calls    int
}

func (o *offlineSynth) CacheIdentity() string { return o.identity }

func (o *offlineSynth) Synthesize(context.Context, string) ([]byte, error) {
	o.calls++
	return nil, errors.New("network disabled in test")
}

// The phone build has no reliable path to Edge, so every reading in the
// shipped decks must already be in internal/tts/seed.
func TestShippedReadingsAreGenerated(t *testing.T) {
	texts, err := shippedReadings("", 10000)
	if err != nil {
		t.Fatal(err)
	}
	if len(texts) == 0 {
		t.Fatal("no shipped readings found")
	}

	chain := tts.NewFallback(tts.NewEdge(), tts.NewBaidu(), tts.NewGoogle())
	synth := &offlineSynth{identity: chain.CacheIdentity()}
	service := tts.New(t.TempDir(), synth)
	var missing []string
	for _, text := range texts {
		if _, _, err := service.Audio(context.Background(), text); err != nil {
			if len(missing) < 8 {
				missing = append(missing, text)
			}
		}
	}
	if synth.calls != 0 || len(missing) != 0 {
		t.Fatalf("%d readings are not in internal/tts/seed (run go run ./tools/ttsgen); first: %s",
			synth.calls, strings.Join(missing, " / "))
	}
}

func TestSpeakAttributes(t *testing.T) {
	got := speakAttributes(`<p><span data-speak="かんじ">漢字</span>` +
		`<ruby data-speak="たべる"><rb>食</rb><rt>た</rt></ruby></p>`)
	if len(got) != 2 || got[0] != "かんじ" || got[1] != "たべる" {
		t.Fatalf("speak attributes = %v", got)
	}
	if extra := speakAttributes(`<span data-speak=" "> </span>`); len(extra) != 0 {
		t.Fatalf("blank attribute should be ignored: %v", extra)
	}
	if len(speakAttributes("plain text")) != 0 {
		t.Fatal("plain text should not produce attributes")
	}
}
