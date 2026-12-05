package app

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"openanki/internal/game"
)

const (
	gardenPlots      = game.FeverWateringThreshold
	bloomPopDuration = 620 * time.Millisecond
	rewardBurstLife  = 1600 * time.Millisecond
)

// reviewBloomStrip is the small five-plot garden above the rating controls.
// It is deliberately a view of the existing watering count, not another
// score: a new bloom means a distinct card was completed in this round.
func (a *App) reviewBloomStrip(c *ui.Context, t *ui.Theme) {
	if a.game == nil || len(a.sess.Cards) == 0 {
		return
	}
	watering := a.sess.Watering
	bloomed := clampInt(watering, 0, gardenPlots)
	fever := wateringFever(watering)

	height := float32(28)
	if a.compact {
		height = 26
	}
	gap := float32(7)
	if a.compact {
		gap = 4
	}
	row := ui.Row(c).Height(height).FillWidth().Gap(gap).AlignItems(ui.Center)
	row.Children(func() {
		ui.Text(c, "花园").FontSize(10).TextColor(t.TextMuted).NoWrap()
		for i := 0; i < gardenPlots; i++ {
			a.gardenPlot(c, t, i, bloomed, watering, fever)
		}
		if a.compact {
			ui.Textf(c, "%d/%d", clampInt(watering, 0, gardenPlots), gardenPlots).
				FontSize(9.5).TextColor(t.TextMuted).NoWrap()
		} else {
			ui.Textf(c, "浇灌 %d", watering).FontSize(9.5).TextColor(t.TextMuted).NoWrap()
		}
		ui.Spacer(c)
		if fever {
			label := "FEVER ×2"
			if a.compact {
				label = "FEVER"
			}
			ui.Text(c, label).FontSize(9.5).Bold().TextColor(t.Warning).NoWrap()
		} else if watering > 0 && !a.compact {
			ui.Textf(c, "再 %d 张", gardenPlots-watering).FontSize(9.5).
				TextColor(t.TextMuted).NoWrap()
		}
		a.rewardBurstBox(c, t)
	})
}

// gardenPlot draws one seed or flower. The newest plot grows from the soil
// over bloomPopDuration. The progress is read in Draw, from the frame clock,
// so it keeps moving across paint-only frames instead of being frozen at
// view-build time. Older plots ask for no frames once the pop is over.
func (a *App) gardenPlot(c *ui.Context, t *ui.Theme, index, bloomed, watering int, fever bool) {
	size := float32(21)
	if a.compact {
		size = 17
	}

	ui.Box(c).Size(size, size).Draw(func(p *ui.Painter, r ui.Rect) {
		now := p.Now()
		pop := float32(1)
		if index < bloomed {
			if index == bloomed-1 && a.bloomAnimating(now) {
				pop = bloomPopProgress(now, a.sess.BloomAt)
			}
		} else {
			pop = 0
		}
		overflow := watering > gardenPlots && index == gardenPlots-1 && a.bloomAnimating(now)
		if overflow {
			pop = 0.92 + 0.08*bloomPopProgress(now, a.sess.BloomAt)
		}
		if a.bloomAnimating(now) {
			p.AnimationFrameRate(30)
		}
		drawGardenPlot(p, r, pop, fever, t)
	})
}

func drawGardenPlot(p *ui.Painter, r ui.Rect, pop float32, fever bool, t *ui.Theme) {
	size := r.W
	if r.H < size {
		size = r.H
	}
	cx := r.X + r.W/2
	baseY := r.Y + r.H - size*0.10
	soil := t.TextMuted.Alpha(0.24)

	p.Fill(ui.Rect{X: cx - size*0.17, Y: baseY - size*0.04, W: size * 0.34, H: size * 0.08}, soil, size*0.04)
	if pop <= 0.01 {
		// A seed peeking out of the soil, not an empty slot.
		p.Fill(ui.Rect{X: cx - size*0.08, Y: baseY - size*0.13, W: size * 0.16, H: size * 0.12},
			t.Accent.Alpha(0.35), size*0.08)
		return
	}

	if fever {
		glow := t.Warning.Alpha(0.10 + 0.06*pop)
		p.Fill(ui.Rect{X: cx - size*0.44, Y: r.Y - size*0.06, W: size * 0.88, H: size * 0.88}, glow, size*0.44)
	}

	stemTop := baseY - size*0.48*pop
	p.Line(cx, baseY, cx, stemTop, 1.4, t.Success.Alpha(0.55))
	// Two tiny leaves give the flower a readable silhouette at 17-19 px.
	p.Fill(ui.Rect{X: cx + 0.5, Y: stemTop + size*0.19, W: size * 0.18, H: size * 0.09},
		t.Success.Alpha(0.42), size*0.045)
	p.Fill(ui.Rect{X: cx - size*0.18, Y: stemTop + size*0.27, W: size * 0.16, H: size * 0.08},
		t.Success.Alpha(0.34), size*0.04)

	petalColor := t.Accent.Alpha(0.88)
	centerColor := t.Warning
	if fever {
		petalColor = t.Warning.Alpha(0.92)
		centerColor = t.Text
	}
	ring := size * 0.16 * pop
	petalR := size * 0.105 * pop
	flowerY := stemTop - size*0.04
	for i := 0; i < 5; i++ {
		angle := float64(i)*2*math.Pi/5 - math.Pi/2
		px := cx + float32(math.Cos(angle))*ring
		py := flowerY + float32(math.Sin(angle))*ring
		p.Fill(ui.Rect{X: px - petalR, Y: py - petalR, W: petalR * 2, H: petalR * 2}, petalColor, petalR)
	}
	p.Fill(ui.Rect{X: cx - petalR*0.52, Y: flowerY - petalR*0.52, W: petalR * 1.04, H: petalR * 1.04},
		centerColor, petalR*0.52)
}

func (a *App) bloomAnimating(now time.Time) bool {
	if a.sess.BloomAt.IsZero() {
		return false
	}
	return now.Sub(a.sess.BloomAt) < bloomPopDuration
}

// rewardBurstBox is a fixed-width, paint-only burst. Reserving its width
// keeps the flowers from shifting when it appears, and drawing it from the
// frame clock lets it fade without rebuilding the whole review view.
func (a *App) rewardBurstBox(c *ui.Context, t *ui.Theme) {
	width := float32(118)
	if a.compact {
		width = 52
	}
	ui.Box(c).Width(width).Height(18).Draw(func(p *ui.Painter, r ui.Rect) {
		text, alpha := a.rewardBurstAt(p.Now())
		if text == "" || alpha <= 0 {
			return
		}
		p.AnimationFrameRate(30)
		p.Fill(r, t.Warning.Alpha(0.10*alpha), 9)
		p.Text(r.X+6, r.Y+r.H*0.64, text, 9.5, t.Warning.Alpha(alpha))
	})
}

func (a *App) rewardBurstAt(now time.Time) (string, float32) {
	if a.sess.LastRewardAt.IsZero() || a.sess.LastReward.Repeat {
		return "", 0
	}
	elapsed := now.Sub(a.sess.LastRewardAt)
	if elapsed < 0 || elapsed >= rewardBurstLife {
		return "", 0
	}
	alpha := float32(1)
	const fadeStart = 1150 * time.Millisecond
	if elapsed > fadeStart {
		alpha = 1 - float32(elapsed-fadeStart)/float32(rewardBurstLife-fadeStart)
	}
	if alpha < 0 {
		alpha = 0
	}
	if a.compact {
		return fmt.Sprintf("+%d XP", a.sess.LastReward.XPGain), alpha
	}
	return fmt.Sprintf("+%d XP · +%d 星币", a.sess.LastReward.XPGain, a.sess.LastReward.CoinGain), alpha
}

func bloomPopProgress(now, at time.Time) float32 {
	if at.IsZero() {
		return 1
	}
	elapsed := now.Sub(at)
	if elapsed <= 0 {
		return 0
	}
	if elapsed >= bloomPopDuration {
		return 1
	}
	x := float64(elapsed) / float64(bloomPopDuration)
	// Ease-out-back: a small overshoot reads as a flower opening rather than
	// a progress bar filling.
	c1 := 1.70158
	c3 := c1 + 1
	y := 1 + c3*math.Pow(x-1, 3) + c1*math.Pow(x-1, 2)
	if y > 1.12 {
		y = 1.12
	}
	return float32(y)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
