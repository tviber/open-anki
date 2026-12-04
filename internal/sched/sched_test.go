package sched

import (
	"testing"
	"time"

	"openanki/internal/fsrs"
)

func newCard() Card { return Card{ID: "c1"} }

func TestNewCardRatings(t *testing.T) {
	c := DefaultConfig()
	now := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)

	again := c.Answer(newCard(), fsrs.Again, now)
	if again.State != Learning || again.Due.Sub(now) != time.Minute {
		t.Errorf("Again on a new card = state %v due in %v, want learning in 1m", again.State, again.Due.Sub(now))
	}
	if again.Memory.Stability <= 0 || again.Memory.Difficulty <= 0 {
		t.Errorf("Again left no memory state: %+v", again.Memory)
	}

	hard := c.Answer(newCard(), fsrs.Hard, now)
	if hard.State != Learning || hard.Due.Sub(now) != 10*time.Minute {
		t.Errorf("Hard = state %v due in %v, want learning in 10m", hard.State, hard.Due.Sub(now))
	}

	good := c.Answer(newCard(), fsrs.Good, now)
	if good.State != Review || good.ScheduledDays < 2 {
		t.Errorf("Good = state %v after %d days, want a review card in days", good.State, good.ScheduledDays)
	}
	easy := c.Answer(newCard(), fsrs.Easy, now)
	if easy.ScheduledDays <= good.ScheduledDays {
		t.Errorf("Easy interval %d, want more than Good %d", easy.ScheduledDays, good.ScheduledDays)
	}
	if got := easy.Due.Sub(now); got < 48*time.Hour {
		t.Errorf("Easy due in %v", got)
	}
}

func TestLearningGraduatesOnGood(t *testing.T) {
	c := DefaultConfig()
	now := time.Now()
	card := c.Answer(newCard(), fsrs.Again, now)
	if card.Step != 0 {
		t.Fatalf("step = %d", card.Step)
	}
	// The first Good moves to the second step, still within the day.
	card = c.Answer(card, fsrs.Good, now.Add(time.Minute))
	if card.State != Learning || card.Step != 1 {
		t.Fatalf("after Good: state %v step %d, want learning step 1", card.State, card.Step)
	}
	// The next Good graduates it.
	card = c.Answer(card, fsrs.Good, now.Add(11*time.Minute))
	if card.State != Review || card.ScheduledDays < 1 {
		t.Fatalf("after second Good: state %v after %d days, want review", card.State, card.ScheduledDays)
	}
	if card.Reps != 3 {
		t.Errorf("reps = %d, want 3", card.Reps)
	}
}

func TestReviewLapseAndRecovery(t *testing.T) {
	c := DefaultConfig()
	now := time.Now()
	card := c.Answer(newCard(), fsrs.Easy, now)
	before := card.Memory.Stability

	later := now.AddDate(0, 0, card.ScheduledDays+3)
	card = c.Answer(card, fsrs.Again, later)
	if card.State != Relearning {
		t.Fatalf("state = %v, want relearning", card.State)
	}
	if card.Lapses != 1 {
		t.Errorf("lapses = %d, want 1", card.Lapses)
	}
	if card.Memory.Stability >= before {
		t.Errorf("stability after lapse = %v, want less than %v", card.Memory.Stability, before)
	}
	if card.Due.Sub(later) != 10*time.Minute {
		t.Errorf("relearn due in %v, want 10m", card.Due.Sub(later))
	}

	// Good in relearning returns the card to review with a short interval.
	card = c.Answer(card, fsrs.Good, later.Add(10*time.Minute))
	if card.State != Review {
		t.Fatalf("state = %v, want review", card.State)
	}
	if card.ScheduledDays < 1 || card.ScheduledDays > 30 {
		t.Errorf("relearned interval = %d days, want a short one", card.ScheduledDays)
	}
}

func TestPreviewIsMonotonic(t *testing.T) {
	c := DefaultConfig()
	now := time.Now()
	card := c.Answer(newCard(), fsrs.Good, now)
	card.State = Review
	card.Due = now
	card.LastReview = now.AddDate(0, 0, -5)

	p := c.Preview(card, now)
	for i := 1; i < len(p); i++ {
		if p[i] < p[i-1] {
			t.Errorf("preview %v is not increasing", p)
			break
		}
	}
	if p[0] <= 0 {
		t.Errorf("Again preview = %v, want a positive wait", p[0])
	}
}

func TestRetentionChangesIntervals(t *testing.T) {
	now := time.Now()
	card := newCard()
	steady := DefaultConfig()
	steady.Retention = 0.9
	strict := DefaultConfig()
	strict.Retention = 0.97
	a := steady.Answer(card, fsrs.Good, now).ScheduledDays
	b := strict.Answer(card, fsrs.Good, now).ScheduledDays
	if b >= a {
		t.Errorf("97%% retention gave %d days, want fewer than %d at 90%%", b, a)
	}
}

func TestFuzzStaysClose(t *testing.T) {
	now := time.Now()
	base := DefaultConfig()
	base.Fuzz = false
	fuzzy := DefaultConfig()
	fuzzy.Fuzz = true
	card := Card{ID: "fuzz", State: Review, Due: now, LastReview: now.AddDate(0, 0, -30),
		Memory: fsrs.Memory{Stability: 300, Difficulty: 4}}
	want := base.Answer(card, fsrs.Good, now).ScheduledDays
	for _, id := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		card.ID = id
		got := fuzzy.Answer(card, fsrs.Good, now).ScheduledDays
		diff := got - want
		if diff < -want/20-1 || diff > want/20+1 {
			t.Errorf("fuzz for %s moved the interval from %d to %d", id, want, got)
		}
	}
	// The same card always gets the same fuzz.
	card.ID = "stable"
	x := fuzzy.Answer(card, fsrs.Good, now).ScheduledDays
	y := fuzzy.Answer(card, fsrs.Good, now).ScheduledDays
	if x != y {
		t.Errorf("fuzz is not deterministic: %d then %d", x, y)
	}
}

func TestFormatInterval(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{0, "现在"},
		{30 * time.Second, "<1分"},
		{time.Minute, "1分"},
		{10 * time.Minute, "10分"},
		{3 * time.Hour, "3时"},
		{24 * time.Hour, "1天"},
		{3 * 24 * time.Hour, "3天"},
		{30 * 24 * time.Hour, "30天"},
		{45 * 24 * time.Hour, "1.5月"},
		{400 * 24 * time.Hour, "1.1年"},
	}
	for _, c := range cases {
		if got := FormatInterval(c.in); got != c.want {
			t.Errorf("FormatInterval(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestDue(t *testing.T) {
	now := time.Now()
	if Due(Card{Due: now.Add(time.Minute)}, now) {
		t.Error("a card due later is not due")
	}
	if !Due(Card{Due: now.Add(-time.Second)}, now) {
		t.Error("a card due before now is due")
	}
}
