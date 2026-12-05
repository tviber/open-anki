package app

import (
	"os"
	"path/filepath"
	"testing"

	"openanki/internal/game"
)

func TestWriteQuestSFX(t *testing.T) {
	dir := t.TempDir()
	writeQuestSFX(dir)
	for _, name := range []string{
		"quest-bloom.wav",
		"quest-harvest.wav",
		"quest-combo.wav",
		"quest-fever.wav",
		"quest-levelup.wav",
		"quest-achievement.wav",
		"quest-quest.wav",
		"quest-shield.wav",
	} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(data) <= 44 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
			t.Fatalf("%s is not a WAV file: %d bytes", name, len(data))
		}
	}
}

func TestQuestSFXName(t *testing.T) {
	tests := []struct {
		name string
		out  game.AnswerOutcome
		want string
	}{
		{"repeat", game.AnswerOutcome{Repeat: true, Watering: 1}, ""},
		{"first seed", game.AnswerOutcome{Watering: 1}, "quest-bloom.wav"},
		{"fever", game.AnswerOutcome{Watering: 5, Fever: true}, "quest-harvest.wav"},
		{"level", game.AnswerOutcome{LevelUp: true, Watering: 5}, "quest-levelup.wav"},
		{"quest", game.AnswerOutcome{QuestCompleted: []string{"daily_review"}}, "quest-quest.wav"},
		{"combo", game.AnswerOutcome{Combo: 10}, "quest-combo.wav"},
	}
	for _, tt := range tests {
		if got := questSFXName(tt.out); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}
