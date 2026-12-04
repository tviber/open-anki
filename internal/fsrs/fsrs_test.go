package fsrs

import (
	"math"
	"testing"
)

func TestRetrievabilityIsNinetyPercentAtStability(t *testing.T) {
	p := DefaultParams
	for _, s := range []float64{0.5, 1, 10, 365} {
		if r := p.Retrievability(s, s); math.Abs(r-0.9) > 1e-9 {
			t.Errorf("R(%v, %v) = %v, want 0.9", s, s, r)
		}
	}
	if r := p.Retrievability(0, 10); r != 1 {
		t.Errorf("R(0) = %v, want 1", r)
	}
	if p.Retrievability(30, 10) >= p.Retrievability(10, 10) {
		t.Error("retrievability must fall as time passes")
	}
}

func TestIntervalInvertsRetrievability(t *testing.T) {
	p := DefaultParams
	for _, s := range []float64{1, 3.17, 40, 900} {
		m := Memory{Stability: s, Difficulty: 5}
		days := p.Interval(m, 0.9)
		if math.Abs(float64(days)-s) > 1 {
			t.Errorf("interval of S=%v is %d days, want about %v", s, days, s)
		}
	}
	// A higher retention target shortens intervals.
	m := Memory{Stability: 100, Difficulty: 5}
	if p.Interval(m, 0.95) >= p.Interval(m, 0.85) {
		t.Error("want shorter intervals at higher retention")
	}
	if got := p.Interval(Memory{Stability: 0.001}, 0.9); got != 1 {
		t.Errorf("interval floor = %d, want 1", got)
	}
}

func TestInitialStateOrdering(t *testing.T) {
	p := DefaultParams
	prevS, prevD := 0.0, 11.0
	for _, r := range []Rating{Again, Hard, Good, Easy} {
		m := p.Initial(r)
		if m.Stability <= prevS {
			t.Errorf("S0(%v) = %v, want more than %v", r, m.Stability, prevS)
		}
		if m.Difficulty >= prevD {
			t.Errorf("D0(%v) = %v, want less than %v", r, m.Difficulty, prevD)
		}
		if m.Difficulty < 1 || m.Difficulty > 10 {
			t.Errorf("D0(%v) = %v, out of range", r, m.Difficulty)
		}
		prevS, prevD = m.Stability, m.Difficulty
	}
}

func TestRecallGrowsStability(t *testing.T) {
	p := DefaultParams
	m := Memory{Stability: 10, Difficulty: 5}
	// Reviewing exactly when the card is due.
	next := p.Next(m, Good, 10)
	if next.Stability <= m.Stability {
		t.Errorf("S after recall = %v, want more than %v", next.Stability, m.Stability)
	}
	// Recalling a card that was almost forgotten pays off more than recalling
	// one that was still fresh.
	late := p.Next(m, Good, 30)
	if late.Stability <= next.Stability {
		t.Errorf("late recall S = %v, want more than %v", late.Stability, next.Stability)
	}
	// Easy grows more than Good, Good more than Hard.
	hard := p.Next(m, Hard, 10)
	if hard.Stability >= next.Stability {
		t.Errorf("Hard S = %v, want less than Good %v", hard.Stability, next.Stability)
	}
	easy := p.Next(m, Easy, 10)
	if easy.Stability <= next.Stability {
		t.Errorf("Easy S = %v, want more than Good %v", easy.Stability, next.Stability)
	}
}

func TestLapseReducesStability(t *testing.T) {
	p := DefaultParams
	m := Memory{Stability: 20, Difficulty: 5}
	after := p.Next(m, Again, 20)
	if after.Stability >= m.Stability {
		t.Errorf("S after a lapse = %v, want less than %v", after.Stability, m.Stability)
	}
	if after.Difficulty <= m.Difficulty {
		t.Errorf("D after a lapse = %v, want more than %v", after.Difficulty, m.Difficulty)
	}
	if after.Stability < MinStability {
		t.Errorf("S after a lapse = %v, below the floor", after.Stability)
	}
}

func TestDifficultyStaysInRange(t *testing.T) {
	p := DefaultParams
	m := Memory{Stability: 10, Difficulty: 1}
	for i := 0; i < 50; i++ {
		m = p.Next(m, Again, 5)
	}
	if m.Difficulty > 10 || m.Difficulty < 1 {
		t.Errorf("difficulty drifted to %v", m.Difficulty)
	}
	m = Memory{Stability: 10, Difficulty: 9}
	for i := 0; i < 50; i++ {
		m = p.Next(m, Easy, 5)
	}
	if m.Difficulty > 10 || m.Difficulty < 1 {
		t.Errorf("difficulty drifted to %v", m.Difficulty)
	}
}

func TestShortTermMovesGently(t *testing.T) {
	p := DefaultParams
	m := Memory{Stability: 2, Difficulty: 5}
	good := p.ShortTerm(m, Good)
	if good.Stability <= m.Stability*1.1 || good.Stability >= m.Stability*2 {
		t.Errorf("short-term S = %v, want a little more than %v", good.Stability, m.Stability)
	}
	again := p.ShortTerm(m, Again)
	if again.Stability >= m.Stability {
		t.Errorf("short-term S after Again = %v, want less than %v", again.Stability, m.Stability)
	}
}

func TestStabilityNeverLeavesBounds(t *testing.T) {
	p := DefaultParams
	m := Memory{Stability: 1e-6, Difficulty: 10}
	for i := 0; i < 200; i++ {
		m = p.Next(m, Easy, 0.001)
	}
	if m.Stability > MaxStability || m.Stability < MinStability {
		t.Errorf("stability = %v, outside [%v, %v]", m.Stability, MinStability, MaxStability)
	}
	if math.IsNaN(m.Stability) || math.IsInf(m.Stability, 0) {
		t.Errorf("stability = %v", m.Stability)
	}
}
