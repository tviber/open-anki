package app

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"

	"openanki/internal/game"
)

const questSFXRate = 44100

// writeQuestSFX synthesizes the small reward cues the app plays over a
// review. They are plain WAV files in the user's data directory, generated
// locally and deliberately quiet so they never compete with a card recording.
func writeQuestSFX(dir string) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	files := map[string][]byte{
		"quest-bloom.wav":       questDrop(),
		"quest-harvest.wav":     questNotes([]float64{392.00, 523.25, 659.25, 783.99, 1046.50}, 0.075, 0.012, 0.26),
		"quest-combo.wav":       questNotes([]float64{523.25, 659.25, 783.99}, 0.055, 0.010, 0.26),
		"quest-fever.wav":       questNotes([]float64{523.25, 659.25, 783.99, 1046.50}, 0.070, 0.012, 0.30),
		"quest-levelup.wav":     questNotes([]float64{523.25, 659.25, 783.99, 1046.50, 1318.51}, 0.095, 0.016, 0.30),
		"quest-achievement.wav": questNotes([]float64{783.99, 987.77, 1174.66, 1567.98}, 0.085, 0.018, 0.28),
		"quest-quest.wav":       questNotes([]float64{659.25, 880.00, 1174.66}, 0.090, 0.020, 0.27),
		"quest-shield.wav":      questNotes([]float64{196.00, 261.63, 1046.50}, 0.080, 0.015, 0.27),
	}
	for name, data := range files {
		path := filepath.Join(dir, name)
		if info, err := os.Stat(path); err == nil && info.Size() > 44 {
			continue
		}
		_ = os.WriteFile(path, data, 0o644)
	}
}

// questDrop is a tiny downward water-drop glissando, synthesized with the
// same local pipeline as the chimes. It is intentionally shorter and softer
// than the reward chords so it can sit under a card's own audio.
func questDrop() []byte {
	const (
		dur = 0.17
		f0  = 880.0
		f1  = 430.0
	)
	n := int(dur * questSFXRate)
	samples := make([]int16, n)
	for i := 0; i < n; i++ {
		t := float64(i) / questSFXRate
		x := float64(i) / float64(n)
		k := (f1 - f0) / dur
		phase := 2 * math.Pi * (f0*t + 0.5*k*t*t)
		env := math.Min(1, x/0.025) * math.Pow(1-x, 3.2)
		v := math.Sin(phase) + 0.12*math.Sin(2*phase)
		samples[i] = int16(clampSample(v*env*0.24) * 32767)
	}
	return encodeQuestWAV(samples)
}

func questNotes(freqs []float64, noteDur, gap, gain float64) []byte {
	per := int(noteDur * questSFXRate)
	gapN := int(gap * questSFXRate)
	samples := make([]int16, len(freqs)*(per+gapN))
	for n, freq := range freqs {
		offset := n * (per + gapN)
		for i := 0; i < per; i++ {
			t := float64(i) / questSFXRate
			x := float64(i) / float64(per)
			env := math.Min(1, x/0.08) * math.Pow(1-x, 2.2)
			// A few harmonics make the cue feel like a tiny game chime
			// rather than a test tone.
			v := math.Sin(2*math.Pi*freq*t) +
				0.28*math.Sin(2*math.Pi*freq*2*t) +
				0.10*math.Sin(2*math.Pi*freq*3*t)
			v /= 1.38
			samples[offset+i] = int16(clampSample(v*env*gain) * 32767)
		}
	}
	return encodeQuestWAV(samples)
}

func encodeQuestWAV(samples []int16) []byte {
	const channels = 1
	const bits = 16
	dataLen := len(samples) * 2
	buf := make([]byte, 44+dataLen)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataLen))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1)
	binary.LittleEndian.PutUint16(buf[22:24], channels)
	binary.LittleEndian.PutUint32(buf[24:28], questSFXRate)
	binary.LittleEndian.PutUint32(buf[28:32], questSFXRate*channels*bits/8)
	binary.LittleEndian.PutUint16(buf[32:34], channels*bits/8)
	binary.LittleEndian.PutUint16(buf[34:36], bits)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataLen))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(buf[44+i*2:], uint16(s))
	}
	return buf
}

func clampSample(v float64) float64 {
	if v > 1 {
		return 1
	}
	if v < -1 {
		return -1
	}
	return v
}

// playQuestSFX only fires on moments worth noticing: the first seed of a
// round, every fifth distinct watering, a recall-combo milestone, a level,
// an achievement, a completed quest, or a shield save.
// Answering ordinary cards stays silent so a language deck's audio is heard.
func (a *App) playQuestSFX(out game.AnswerOutcome) {
	if a.sfx == nil || !a.pref.GameSounds {
		return
	}
	if name := questSFXName(out); name != "" {
		_ = a.sfx.Play(name)
	}
}

func questSFXName(out game.AnswerOutcome) string {
	name := ""
	switch {
	case out.LevelUp:
		name = "quest-levelup.wav"
	case len(out.AchievementUnlocked) > 0:
		name = "quest-achievement.wav"
	case len(out.QuestCompleted) > 0:
		name = "quest-quest.wav"
	case out.ShieldUsed:
		name = "quest-shield.wav"
	case out.Repeat:
		name = ""
	case out.Watering > 0 && out.Watering%5 == 0:
		name = "quest-harvest.wav"
	case out.Watering == 1:
		name = "quest-bloom.wav"
	case out.Combo > 0 && out.Combo%5 == 0:
		name = "quest-combo.wav"
	}
	return name
}
