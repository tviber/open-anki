package store

import (
	"math"
)

// The library decks need sound to sing along with and to train the ear on.
// Synthesizing it keeps the app free of samples someone else owns, and lets a
// warm-up be generated in the key a voice actually needs.
//
// Everything here is 44.1 kHz mono 16-bit PCM, written by encodeWAV.

const synthRate = 44100

// noteFreq is the equal-tempered frequency of a MIDI note, with A4 = 440 Hz.
func noteFreq(midi int) float64 { return 440 * math.Pow(2, float64(midi-69)/12) }

// semitones turns scale degrees into MIDI notes above a root.
func semitones(root int, steps []int) []float64 {
	out := make([]float64, 0, len(steps))
	for _, s := range steps {
		out = append(out, noteFreq(root+s))
	}
	return out
}

// voice is a note that holds: a slow attack and a slow release, and a few
// harmonics, so that it sounds like something to sing with rather than a beep.
func voice(freqs []float64, dur float64) []byte {
	per := int(dur * synthRate)
	total := per * len(freqs)
	samples := make([]int16, total)
	harmonics := []float64{1, 0.32, 0.14, 0.06}
	attack := int(0.04 * synthRate)
	release := int(0.12 * synthRate)
	for n, f := range freqs {
		offset := n * per
		for i := 0; i < per; i++ {
			t := float64(i) / synthRate
			// A short fade in and a longer fade out keep the joins between
			// notes smooth, which is what a legato exercise needs.
			env := 1.0
			switch {
			case i < attack:
				env = float64(i) / float64(attack)
			case i > per-release:
				env = float64(per-i) / float64(release)
			}
			var v float64
			for h, amp := range harmonics {
				v += amp * math.Sin(2*math.Pi*f*float64(h+1)*t)
			}
			v /= 1.52
			samples[offset+i] = int16(clampFloat(v*env, -1, 1) * 0.62 * 32767)
		}
	}
	return encodeWAV(samples, synthRate)
}

// glide is one continuous pitch moving from one frequency to another, for the
// siren exercise: the voice has to follow it without breaking.
func glide(from, to float64, dur float64) []byte {
	count := int(dur * synthRate)
	samples := make([]int16, count)
	phase := 0.0
	for i := 0; i < count; i++ {
		x := float64(i) / float64(count)
		// A sine-shaped sweep climbs and falls like a voice does.
		f := from + (to-from)*(0.5-0.5*math.Cos(math.Pi*x))
		phase += 2 * math.Pi * f / synthRate
		v := (math.Sin(phase) + 0.3*math.Sin(2*phase) + 0.12*math.Sin(3*phase)) / 1.42
		env := 1.0
		edge := int(0.05 * synthRate)
		switch {
		case i < edge:
			env = float64(i) / float64(edge)
		case i > count-edge:
			env = float64(count-i) / float64(edge)
		}
		samples[i] = int16(clampFloat(v*env, -1, 1) * 0.55 * 32767)
	}
	return encodeWAV(samples, synthRate)
}

// ticks is a metronome-like count: n clicks, one per second, with the first of
// each group a little higher. It paces a breathing exercise without a clock.
func ticks(groups []int) []byte {
	const rate = 22050 // a click needs no more
	total := 0
	for _, g := range groups {
		total += g
	}
	per := rate // one second between clicks
	samples := make([]int16, total*per)
	at := 0
	for gi, g := range groups {
		for i := 0; i < g; i++ {
			f := 660.0
			if i == 0 {
				f = 880.0 // the first click of a group marks the start
			}
			if gi%2 == 1 {
				f *= 0.75 // the second group is lower: the other half of the breath
			}
			offset := at * per
			for j := 0; j < per/8; j++ {
				t := float64(j) / rate
				env := math.Exp(-38 * t)
				v := math.Sin(2*math.Pi*f*t) * env
				samples[offset+j] = int16(clampFloat(v, -1, 1) * 0.5 * 32767)
			}
			at++
		}
	}
	return encodeWAV(samples, rate)
}

// scaleNotes is a five-note scale, up and down, in semitones from the root.
var scaleNotes = []int{0, 2, 4, 5, 7, 5, 4, 2, 0}

// arpeggioNotes is a triad with the octave, up and down.
var arpeggioNotes = []int{0, 4, 7, 12, 7, 4, 0}

// libraryMedia is what the shipped decks play. The keys are the notes the
// exercises are written in: a lower voice starts at G3, a higher one at C4.
func libraryMedia() map[string][]byte {
	files := map[string][]byte{
		// Warm-ups: one note per step, slow enough to sing with.
		"warm-scale-c4.wav":    voice(semitones(60, scaleNotes), 0.46),
		"warm-scale-a3.wav":    voice(semitones(57, scaleNotes), 0.46),
		"warm-scale-g3.wav":    voice(semitones(55, scaleNotes), 0.46),
		"warm-arpeggio-c4.wav": voice(semitones(60, arpeggioNotes), 0.5),
		"warm-arpeggio-g3.wav": voice(semitones(55, arpeggioNotes), 0.5),
		// The siren: one continuous pitch from C4 up to G4 and back.
		"warm-siren.wav": glide(noteFreq(60), noteFreq(67), 4.2),
		// Breathing: four counts in, eight counts out.
		"breath-pacer.wav": ticks([]int{4, 8}),
	}
	// Ear training: two notes, the second above the first.
	intervals := map[string]int{
		"int-m2.wav": 1, "int-M2.wav": 2, "int-m3.wav": 3, "int-M3.wav": 4,
		"int-P4.wav": 5, "int-P5.wav": 7, "int-M6.wav": 9, "int-P8.wav": 12,
	}
	for name, step := range intervals {
		files[name] = voice([]float64{noteFreq(60), noteFreq(60 + step)}, 0.62)
	}
	// Single reference pitches, for matching a note by ear.
	for name, midi := range map[string]int{
		"ref-c3.wav": 48, "ref-g3.wav": 55, "ref-c4.wav": 60, "ref-e4.wav": 64, "ref-a4.wav": 69,
	} {
		files[name] = voice([]float64{noteFreq(midi)}, 1.4)
	}
	return files
}

// writeLibraryMedia writes the sounds the library decks refer to. A file that
// already exists is left alone, so an edited sound is not overwritten.
func writeLibraryMedia(dir string) error {
	if dir == "" {
		return nil
	}
	if err := ensureDir(dir); err != nil {
		return err
	}
	for name, data := range libraryMedia() {
		if err := writeIfMissing(dir, name, data); err != nil {
			return err
		}
	}
	return nil
}
