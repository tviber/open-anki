// Package sched turns the FSRS memory model into the scheduling a flashcard
// app needs: what a card's next due date is, how long the button under each
// rating will wait, and how to describe that wait to a person.
package sched

import (
	"fmt"
	"hash/fnv"
	"math"
	"time"

	"openanki/internal/fsrs"
)

// State is where a card is in its life.
type State int

const (
	// New cards have never been answered.
	New State = iota
	// Learning cards are being introduced today, on minute-long steps.
	Learning
	// Review cards are scheduled by FSRS, in days.
	Review
	// Relearning cards lapsed and are being re-introduced.
	Relearning
)

func (s State) String() string {
	switch s {
	case New:
		return "new"
	case Learning:
		return "learning"
	case Review:
		return "review"
	case Relearning:
		return "relearning"
	}
	return "unknown"
}

// Card is the scheduling state of one card. It is a value: answering a card
// returns a new Card, which the caller stores.
type Card struct {
	ID            string
	State         State
	Due           time.Time
	Memory        fsrs.Memory
	Reps          int
	Lapses        int
	Step          int
	ScheduledDays int
	LastReview    time.Time
}

// Config is the scheduling policy: how fast the user wants to learn, and how
// the first day of a card is paced.
type Config struct {
	// Retention is the probability of recall the scheduler aims for, 0.9 by
	// default. Higher means more, shorter intervals.
	Retention float64
	// LearnSteps are the delays of a card's first day, in order. A new card
	// starts at the step its rating points to.
	LearnSteps []time.Duration
	// RelearnSteps are the delays of a lapsed card, before it returns to
	// review.
	RelearnSteps []time.Duration
	// MaxInterval caps intervals in days.
	MaxInterval int
	// Fuzz spreads intervals of a similar length, deterministically per card,
	// so that a hundred cards learned on one day do not all come back on
	// another.
	Fuzz bool
	// Params are the FSRS weights in use.
	Params fsrs.Params
}

// DefaultConfig is a policy that feels like a modern spaced repetition app:
// one minute when you forget a new card, ten when it is hard, three days when
// you know it.
func DefaultConfig() Config {
	return Config{
		Retention:    0.9,
		LearnSteps:   []time.Duration{time.Minute, 10 * time.Minute},
		RelearnSteps: []time.Duration{10 * time.Minute},
		MaxInterval:  36500,
		Fuzz:         true,
		Params:       fsrs.DefaultParams,
	}
}

// normalize fills the fields a zero Config would leave unusable.
func (c Config) normalize() Config {
	d := DefaultConfig()
	if c.Retention <= 0 || c.Retention >= 1 {
		c.Retention = d.Retention
	}
	if len(c.LearnSteps) == 0 {
		c.LearnSteps = d.LearnSteps
	}
	if len(c.RelearnSteps) == 0 {
		c.RelearnSteps = d.RelearnSteps
	}
	if c.MaxInterval <= 0 {
		c.MaxInterval = d.MaxInterval
	}
	if c.Params == (fsrs.Params{}) {
		c.Params = d.Params
	}
	return c
}

// Answer applies a rating to a card and returns its next state, including the
// new due date.
func (c Config) Answer(card Card, r fsrs.Rating, now time.Time) Card {
	c = c.normalize()
	if !r.Valid() {
		r = fsrs.Good
	}
	card.Reps++
	switch card.State {
	case New:
		return c.answerNew(card, r, now)
	case Learning:
		return c.answerLearning(card, r, now)
	case Relearning:
		return c.answerRelearning(card, r, now)
	default:
		return c.answerReview(card, r, now)
	}
}

func (c Config) answerNew(card Card, r fsrs.Rating, now time.Time) Card {
	card.Memory = c.Params.Initial(r)
	card.LastReview = now
	switch r {
	case fsrs.Again:
		card.State = Learning
		card.Step = 0
		card.Due = now.Add(c.LearnSteps[0])
	case fsrs.Hard:
		card.State = Learning
		card.Step = min(1, len(c.LearnSteps)-1)
		card.Due = now.Add(c.LearnSteps[card.Step])
	default:
		card.State = Review
		card.ScheduledDays = c.interval(card.Memory, card.ID)
		card.Due = now.AddDate(0, 0, card.ScheduledDays)
	}
	return card
}

func (c Config) answerLearning(card Card, r fsrs.Rating, now time.Time) Card {
	card.Memory = c.Params.ShortTerm(card.Memory, r)
	card.LastReview = now
	switch r {
	case fsrs.Again:
		card.Step = 0
		card.Due = now.Add(c.LearnSteps[0])
	case fsrs.Hard:
		step := c.LearnSteps[min(card.Step, len(c.LearnSteps)-1)]
		card.Due = now.Add(step * 3 / 2)
	case fsrs.Good:
		if card.Step+1 < len(c.LearnSteps) {
			card.Step++
			card.Due = now.Add(c.LearnSteps[card.Step])
			return card
		}
		card = c.graduate(card, now)
	case fsrs.Easy:
		card = c.graduate(card, now)
	}
	return card
}

func (c Config) answerReview(card Card, r fsrs.Rating, now time.Time) Card {
	elapsed := daysBetween(card.LastReview, now)
	card.Memory = c.Params.Next(card.Memory, r, elapsed)
	card.LastReview = now
	if r == fsrs.Again {
		card.State = Relearning
		card.Step = 0
		card.Lapses++
		card.Due = now.Add(c.RelearnSteps[0])
		return card
	}
	card.ScheduledDays = c.interval(card.Memory, card.ID)
	card.Due = now.AddDate(0, 0, card.ScheduledDays)
	return card
}

func (c Config) answerRelearning(card Card, r fsrs.Rating, now time.Time) Card {
	elapsed := daysBetween(card.LastReview, now)
	card.LastReview = now
	switch r {
	case fsrs.Again:
		card.Step = 0
		card.Due = now.Add(c.RelearnSteps[0])
		return card
	case fsrs.Hard:
		card.Due = now.Add(c.RelearnSteps[0] * 3 / 2)
		return card
	}
	// Good and Easy put the card back into review. Stability is already the
	// reduced one the lapse left, so the interval is short and grows again.
	card.Memory = c.Params.Next(card.Memory, r, math.Min(elapsed, 1))
	card = c.graduate(card, now)
	if r == fsrs.Easy {
		card.ScheduledDays = c.interval(card.Memory, card.ID)
		card.Due = now.AddDate(0, 0, card.ScheduledDays)
	}
	return card
}

// graduate moves a learning or relearning card into review.
func (c Config) graduate(card Card, now time.Time) Card {
	card.State = Review
	card.Step = 0
	card.ScheduledDays = c.interval(card.Memory, card.ID)
	card.Due = now.AddDate(0, 0, card.ScheduledDays)
	return card
}

// interval is the FSRS interval for the memory state, capped and optionally
// fuzzed.
func (c Config) interval(m fsrs.Memory, salt string) int {
	days := c.Params.Interval(m, c.Retention)
	if days > c.MaxInterval {
		days = c.MaxInterval
	}
	if days < 1 {
		days = 1
	}
	if c.Fuzz && days > 2 {
		span := int(math.Round(float64(days) * 0.05))
		if span > 0 {
			days += int(hash(salt)%uint64(2*span+1)) - span
		}
		if days < 1 {
			days = 1
		}
	}
	return days
}

// Preview returns how long each of the four ratings would wait, for the
// buttons of a review screen. The durations are the real gaps, not the rounded
// labels, so callers can also sort or compare them.
func (c Config) Preview(card Card, now time.Time) [4]time.Duration {
	var out [4]time.Duration
	for i := range out {
		next := c.Answer(card, fsrs.Rating(i+1), now)
		out[i] = next.Due.Sub(now)
		if out[i] < 0 {
			out[i] = 0
		}
	}
	return out
}

// Due reports whether the card is ready to be shown.
func Due(card Card, now time.Time) bool { return !card.Due.After(now) }

// FormatInterval writes a wait the way a review screen shows it: "<1分", "10分",
// "3天", "2.4月", "1.5年".
func FormatInterval(d time.Duration) string {
	switch {
	case d <= 0:
		return "现在"
	case d < time.Minute:
		return "<1分"
	case d < time.Hour:
		return fmt.Sprintf("%d分", int(math.Round(d.Minutes())))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d时", int(math.Round(d.Hours())))
	}
	days := d.Hours() / 24
	switch {
	case days < 31:
		return fmt.Sprintf("%d天", int(math.Round(days)))
	case days < 365:
		return trimZero(fmt.Sprintf("%.1f", days/30.44)) + "月"
	default:
		return trimZero(fmt.Sprintf("%.1f", days/365.25)) + "年"
	}
}

// FormatDays is FormatInterval for an interval already counted in days.
func FormatDays(days int) string {
	return FormatInterval(time.Duration(days) * 24 * time.Hour)
}

func trimZero(s string) string {
	if len(s) > 2 && s[len(s)-2:] == ".0" {
		return s[:len(s)-2]
	}
	return s
}

func daysBetween(from, to time.Time) float64 {
	if from.IsZero() {
		return 0
	}
	d := to.Sub(from).Hours() / 24
	if d < 0 {
		return 0
	}
	return d
}

func hash(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
