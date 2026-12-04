package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteQuestSFX(t *testing.T) {
	dir := t.TempDir()
	writeQuestSFX(dir)
	for _, name := range []string{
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
