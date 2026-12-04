// Package fsrs implements the FSRS-5 memory model: the two variables that
// describe how well a card is remembered, and the equations that move them
// after each review.
//
// The model is pure arithmetic on floats and has no notion of cards, decks or
// storage, which keeps it easy to test and to reuse from the scheduler.
package fsrs

import "math"

// Rating is how well the user recalled a card, from failing to easy.
type Rating int

const (
	Again Rating = 1 // forgot it
	Hard  Rating = 2 // recalled with serious difficulty
	Good  Rating = 3 // recalled correctly
	Easy  Rating = 4 // recalled instantly
)

// Valid reports whether r is one of the four ratings.
func (r Rating) Valid() bool { return r >= Again && r <= Easy }

func (r Rating) String() string {
	switch r {
	case Again:
		return "again"
	case Hard:
		return "hard"
	case Good:
		return "good"
	case Easy:
		return "easy"
	}
	return "unknown"
}

// Memory is the model's estimate of what the user remembers: how long the
// trace lasts, and how hard the item is.
type Memory struct {
	// Stability is the number of days after which recall probability falls to
	// 90%.
	Stability float64
	// Difficulty runs from 1 (easy) to 10 (hard) and grows as the user forgets.
	Difficulty float64
}

// Constants of the forgetting curve. With them, R(S, S) is exactly 0.9, so a
// card is due when its stability has elapsed.
const (
	decay  = -0.5
	factor = 19.0 / 81.0

	// MinStability keeps a freshly forgotten card's stability positive, so
	// that the equations stay finite.
	MinStability = 0.01
	// MaxStability bounds stability at a century of days; beyond it the
	// difference is meaningless and the numbers grow unwieldy.
	MaxStability = 36500.0
)

// Params are the 19 weights of FSRS-5, learned from review logs. The zero
// value is not usable; start from DefaultParams.
type Params [19]float64

// DefaultParams are the published FSRS-5 defaults, a good starting point for a
// collection with no review history yet.
var DefaultParams = Params{
	0.40255, 1.18385, 3.173, 15.69105,
	7.1949, 0.5345, 1.4604, 0.0046,
	1.54575, 0.1192, 1.01925, 1.9395,
	0.11, 0.29605, 2.2698, 0.2315,
	2.9898, 0.51655, 0.6621,
}

// Initial returns the memory state of a card seen for the first time, answered
// with r.
func (p Params) Initial(r Rating) Memory {
	g := float64(r)
	s := p[int(r)-1]
	d := p[4] - math.Exp(p[5]*(g-1)) + 1
	return Memory{Stability: clamp(s, MinStability, MaxStability), Difficulty: clamp(d, 1, 10)}
}

// Retrievability is the probability that the user recalls the card now, t days
// after the review that left it with stability s. It is 0.9 at t = s and falls
// as a power law afterwards.
func (p Params) Retrievability(t, s float64) float64 {
	if s <= 0 || math.IsNaN(t) || t <= 0 {
		return 1
	}
	return math.Pow(1+factor*t/s, decay)
}

// Next returns the memory state after answering r, t days after the card was
// last reviewed in the state m.
func (p Params) Next(m Memory, r Rating, t float64) Memory {
	ret := p.Retrievability(t, m.Stability)
	var s float64
	if r == Again {
		s = p.forgetStability(m, ret)
	} else {
		s = p.recallStability(m, ret, r)
	}
	return Memory{
		Stability:  clamp(s, MinStability, MaxStability),
		Difficulty: p.nextDifficulty(m.Difficulty, r),
	}
}

// ShortTerm returns the memory state after a same-day review, where the
// forgetting curve has no time to act and stability moves by a small learned
// factor instead.
func (p Params) ShortTerm(m Memory, r Rating) Memory {
	s := m.Stability * math.Exp(p[17]*(float64(r)-3+p[18]))
	return Memory{
		Stability:  clamp(s, MinStability, MaxStability),
		Difficulty: p.nextDifficulty(m.Difficulty, r),
	}
}

// recallStability is the stability after a successful review: it grows more
// the lower the retrievability was, and less for harder cards.
func (p Params) recallStability(m Memory, ret float64, r Rating) float64 {
	hard, easy := 1.0, 1.0
	if r == Hard {
		hard = p[15]
	}
	if r == Easy {
		easy = p[16]
	}
	growth := math.Exp(p[8]) *
		(11 - m.Difficulty) *
		math.Pow(m.Stability, -p[9]) *
		(math.Exp(p[10]*(1-ret)) - 1) *
		hard * easy
	return m.Stability * (1 + growth)
}

// forgetStability is the stability after a lapse. A card never gains stability
// by being forgotten, however small its previous stability was.
func (p Params) forgetStability(m Memory, ret float64) float64 {
	s := p[11] *
		math.Pow(m.Difficulty, -p[12]) *
		(math.Pow(m.Stability+1, p[13]) - 1) *
		math.Exp(p[14]*(1-ret))
	return math.Min(s, m.Stability)
}

// nextDifficulty moves difficulty by the rating and pulls it back toward the
// difficulty of a card answered Easy, so that it does not drift forever.
func (p Params) nextDifficulty(d float64, r Rating) float64 {
	next := d - p[6]*(float64(r)-3)
	next = p[7]*p.Initial(Easy).Difficulty + (1-p[7])*next
	return clamp(next, 1, 10)
}

// Interval is the whole number of days after which recall probability reaches
// retention again, the interval a card scheduled now would get.
func (p Params) Interval(m Memory, retention float64) int {
	if retention <= 0 || retention >= 1 || math.IsNaN(retention) {
		retention = 0.9
	}
	days := m.Stability / factor * (math.Pow(retention, 1/decay) - 1)
	if math.IsNaN(days) || days < 1 {
		return 1
	}
	return int(math.Round(days))
}

// IntervalAt is Interval without the rounding, for forecasts that want
// fractions of a day.
func (p Params) IntervalAt(m Memory, retention float64) float64 {
	if retention <= 0 || retention >= 1 || math.IsNaN(retention) {
		retention = 0.9
	}
	return m.Stability / factor * (math.Pow(retention, 1/decay) - 1)
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) {
		return lo
	}
	return math.Min(math.Max(v, lo), hi)
}
