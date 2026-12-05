package app

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"

	"openanki/internal/store"
)

// Stats is everything the statistics screen draws, computed off the main
// thread and kept until the next refresh.
type Stats struct {
	Today    store.Today
	Totals   store.Totals
	Heat     []store.DayCount
	Forecast []store.DayCount
	Curve    []store.RetentionPoint
	Loaded   bool
}

// computeStats gathers the numbers in one background pass.
func (a *App) computeStats() Stats {
	now := time.Now()
	var s Stats
	s.Today, _ = a.db.StudyToday(a.ctx, now)
	s.Totals, _ = a.db.Totals(a.ctx)
	s.Heat, _ = a.db.Heatmap(a.ctx, 182, now)
	s.Forecast, _ = a.db.Forecast(a.ctx, 30, now)
	s.Curve, _ = a.db.MemoryCurve(a.ctx)
	s.Loaded = true
	return s
}

// loadStats recomputes the statistics on a goroutine.
func (a *App) loadStats() {
	win := a.Win
	if win == nil {
		a.stats = a.computeStats()
		return
	}
	go func() {
		s := a.computeStats()
		win.Update(func() { a.stats = s })
	}()
}

func (a *App) statsView(c *ui.Context, t *ui.Theme) {
	if a.compact {
		a.statsCompact(c, t)
		return
	}
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Padding(20, 26, 12, 26).Gap(6).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "统计").FontSize(20).Bold()
				ui.Spacer(c)
				if ui.Button(c, "刷新").FontSize(11.5).Clicked() {
					a.loadStats()
				}
			})
			ui.Text(c, "复习的节奏、记忆的走向，以及接下来要面对的量。").
				FontSize(11.5).TextColor(t.TextMuted)
		})

		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(0, 26, 28, 26).Gap(14).Children(func() {
				a.statTiles(c, t)
				a.ratingMixCard(c, t)
				a.heatmapCard(c, t)
				ui.Row(c).Gap(14).AlignItems(ui.Stretch).Children(func() {
					a.forecastCard(c, t)
					a.curveCard(c, t)
				})
				a.deckBreakdown(c, t)
			})
		})
	})
}

type ratingShare struct {
	Count   int
	Percent float64
}

var ratingLabels = [4]string{"Again", "Hard", "Good", "Easy"}

func ratingMix(today store.Today) [4]ratingShare {
	counts := [4]int{today.Again, today.Hard, today.Good, today.Easy}
	var out [4]ratingShare
	for i, count := range counts {
		out[i].Count = count
		if today.Reviews > 0 {
			out[i].Percent = float64(count) / float64(today.Reviews)
		}
	}
	return out
}

func ratingMixColor(t *ui.Theme, i int) ui.Color {
	switch i {
	case 0:
		return t.Danger
	case 1:
		return t.Warning
	case 2:
		return t.Accent
	default:
		return t.Success
	}
}

func (a *App) ratingMixCard(c *ui.Context, t *ui.Theme) {
	today := a.stats.Today
	shares := ratingMix(today)
	a.card(c, t, "评分分布", "今天的评分构成与每张耗时", func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Stretch).Children(func() {
			for i, share := range shares {
				color := ratingMixColor(t, i)
				ui.Column(c).Grow(1).Basis(0).Gap(2).Children(func() {
					ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
						ui.Box(c).Size(7, 7).Radius(4).Background(color)
						ui.Text(c, ratingLabels[i]).FontSize(10.5).TextColor(t.TextMuted).
							NoWrap().MaxLines(1)
					})
					ui.Textf(c, "%.0f%%", share.Percent*100).FontSize(17).Bold().
						TextColor(color).NoWrap()
					ui.Textf(c, "%d 张", share.Count).FontSize(9.5).TextColor(t.TextMuted).
						NoWrap()
				})
			}
		})

		ui.Row(c).FillWidth().Height(9).Radius(5).
			Background(t.Text.Alpha(0.06)).Children(func() {
			for i, share := range shares {
				if share.Percent <= 0 {
					continue
				}
				ui.Box(c).Height(9).WidthPercent(float32(share.Percent * 100)).
					Background(ratingMixColor(t, i))
			}
		})

		average := "平均 — 秒/张"
		if today.Reviews > 0 {
			average = fmt.Sprintf("平均 %.1f 秒/张", today.AvgTimeMs/1000)
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, average).FontSize(10.5).TextColor(t.TextMuted)
			ui.Spacer(c)
			ui.Textf(c, "%d 次评分", today.Reviews).FontSize(10).TextColor(t.TextMuted)
		})
		ui.Text(c, "Again 是重要的记忆信号，不代表退步；它提示这些卡片值得下一轮优先加固。").
			FontSize(10).TextColor(t.TextMuted).MaxLines(2)
	})
}

func (a *App) statTiles(c *ui.Context, t *ui.Theme) {
	if a.compact {
		a.statTilesCompact(c, t)
		return
	}
	today := a.stats.Today
	goal := a.pref.DailyGoal
	accuracy, accuracyColor := percent(today.Accuracy), t.Success
	if today.Reviews == 0 {
		accuracy, accuracyColor = "暂无", t.TextMuted
	}
	tiles := []struct {
		label, value, sub string
		color             ui.Color
	}{
		{"今日复习", fmt.Sprintf("%d", today.Reviews), fmt.Sprintf("目标 %d 张", goal), t.Text},
		{"正确率", accuracy, "今天的回答", accuracyColor},
		{"连续天数", fmt.Sprintf("%d", today.Streak), "天连续复习", t.Warning},
		{"待复习", fmt.Sprintf("%d", a.totalReady()), "现在可以做", t.Accent},
	}
	ui.Row(c).Gap(12).AlignItems(ui.Stretch).Children(func() {
		for _, tile := range tiles {
			ui.Column(c).Grow(1).Padding(14, 16).Radius(11).Gap(3).
				Background(t.Background).Border(1, t.Border).Children(func() {
				ui.Text(c, tile.label).FontSize(10.5).TextColor(t.TextMuted)
				ui.Text(c, tile.value).FontSize(24).Bold().TextColor(tile.color)
				ui.Text(c, tile.sub).FontSize(10.5).TextColor(t.TextMuted)
			})
		}
	})
}

func percent(v float64) string {
	if math.IsNaN(v) || v == 0 {
		return "—"
	}
	return fmt.Sprintf("%.0f%%", v*100)
}

func (a *App) card(c *ui.Context, t *ui.Theme, title, sub string, fn func()) {
	if a.compact {
		a.cardCompact(c, t, title, sub, fn)
		return
	}
	ui.Column(c).Padding(16, 18).Radius(11).Background(t.Background).
		Border(1, t.Border).Gap(12).Children(func() {
		ui.Row(c).AlignItems(ui.Baseline).Gap(8).Children(func() {
			ui.Text(c, title).FontSize(12.5).Bold()
			ui.Text(c, sub).FontSize(10.5).TextColor(t.TextMuted)
		})
		fn()
	})
}

// heatmapCard draws six months of reviews as a grid of days.
func (a *App) heatmapCard(c *ui.Context, t *ui.Theme) {
	a.card(c, t, "复习热力图", "过去半年，每一格是一天", func() {
		days := a.stats.Heat
		if len(days) == 0 {
			ui.Text(c, "还没有记录。").FontSize(11).TextColor(t.TextMuted)
			return
		}
		max := 1
		for _, d := range days {
			if d.Count > max {
				max = d.Count
			}
		}
		cell, gap := float32(11), float32(3)
		if a.compact {
			cell, gap = 8, 2
		}
		// Columns are weeks: the first day is a Monday.
		weeks := (len(days) + 6) / 7
		ui.Row(c).Gap(gap).AlignItems(ui.Start).Children(func() {
			for w := 0; w < weeks; w++ {
				ui.Column(c).Gap(gap).Children(func() {
					for d := 0; d < 7; d++ {
						i := w*7 + d
						if i >= len(days) {
							ui.Box(c).Size(cell, cell)
							continue
						}
						day := days[i]
						box := ui.Box(c).Size(cell, cell).Radius(2.5).
							Background(heatColor(t, day.Count, max))
						if day.Count > 0 {
							box.Tooltip(fmt.Sprintf("%s · %d 张", day.Day.Format("1月2日"), day.Count))
						}
					}
				})
			}
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "少").FontSize(9.5).TextColor(t.TextMuted)
			for _, n := range []int{0, 1, max / 3, max * 2 / 3, max} {
				ui.Box(c).Size(9, 9).Radius(2).Background(heatColor(t, n, max))
			}
			ui.Text(c, "多").FontSize(9.5).TextColor(t.TextMuted)
		})
	})
}

func heatColor(t *ui.Theme, count, max int) ui.Color {
	if count <= 0 {
		return t.Text.Alpha(0.06)
	}
	level := float64(count) / float64(max)
	switch {
	case level > 0.75:
		return t.Accent
	case level > 0.45:
		return t.Accent.Alpha(0.72)
	case level > 0.2:
		return t.Accent.Alpha(0.46)
	default:
		return t.Accent.Alpha(0.24)
	}
}

func (a *App) forecastCard(c *ui.Context, t *ui.Theme) {
	a.card(c, t, "接下来 30 天", "每天的到期量", func() {
		data := a.stats.Forecast
		if len(data) == 0 {
			ui.Text(c, "没有排期。").FontSize(11).TextColor(t.TextMuted)
			return
		}
		values := make([]float64, len(data))
		labels := make([]string, len(data))
		peak := 1.0
		for i, d := range data {
			values[i] = float64(d.Count)
			labels[i] = d.Day.Format("1/2")
			if values[i] > peak {
				peak = values[i]
			}
		}
		x := chart.NewBand(labels...).Padding(0.28, 0.12)
		y := chart.NewLinear(0, peak).Nice(3)
		ticks := y.Ticks(3)

		// One label a week keeps the axis readable; the bands still show every
		// day.
		var bottom []chart.Tick
		for i := 0; i < len(data); i += 7 {
			label := data[i].Day.Format("1/2")
			if i == 0 {
				label = "今天"
			}
			bottom = append(bottom, chart.Tick{At: x.At(i), Value: float64(i), Label: label})
		}
		label := func(side chart.Side, tick chart.Tick) {
			ui.Text(c, tick.Label).NoWrap().FontSize(9.5).TextColor(t.TextMuted)
		}
		chart.Plot(c, chart.Axes{Left: ticks, Bottom: bottom, Label: label}, func(area ui.Element) {
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				for _, tick := range ticks {
					yy := chart.Y(r, tick.At)
					p.Line(r.X, yy, r.X+r.W, yy, 1, t.Border.Alpha(0.6))
				}
			})
			for i, v := range values {
				if v <= 0 {
					continue
				}
				chart.Rect(c, x.Band(i), y.Span(0, v)).Radius(2).
					Background(t.Accent.Alpha(0.85)).
					Tooltip(fmt.Sprintf("%s · %.0f 张", labels[i], v))
			}
		}).Label("未来三十天的到期卡片").Height(150).Gap(6)
	})
}

func (a *App) curveCard(c *ui.Context, t *ui.Theme) {
	a.card(c, t, "记忆曲线", "实际召回率随间隔的变化", func() {
		points := a.stats.Curve
		if len(points) < 2 {
			ui.Column(c).Gap(4).Children(func() {
				ui.Text(c, "复习记录还不够画出曲线。").FontSize(11).TextColor(t.TextMuted)
				ui.Text(c, "多复习几天，这里会显示真实的召回率。").
					FontSize(10.5).TextColor(t.TextMuted)
			})
			return
		}
		maxX := 0.0
		for _, p := range points {
			if p.ElapsedDays > maxX {
				maxX = p.ElapsedDays
			}
		}
		xs := make([]float32, len(points))
		ys := make([]float32, len(points))
		for i, p := range points {
			xs[i] = float32(clamp01(p.ElapsedDays / maxX))
			ys[i] = float32(clamp01(p.Recall))
		}
		xScale := chart.NewLinear(0, maxX).Nice(4)
		yScale := chart.NewLinear(0.4, 1).Nice(3)
		theoryX, theoryY, hasTheory := a.expectedCurve(points, maxX)

		label := func(side chart.Side, tick chart.Tick) {
			text := tick.Label
			if side == chart.Left {
				text = fmt.Sprintf("%.0f%%", tick.Value*100)
			} else {
				text = fmt.Sprintf("%.0f天", tick.Value)
			}
			ui.Text(c, text).NoWrap().FontSize(9.5).TextColor(t.TextMuted)
		}
		chart.Plot(c, chart.Axes{Left: yScale.Ticks(3), Bottom: xScale.Ticks(4), Label: label}, func(area ui.Element) {
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				for _, tick := range yScale.Ticks(3) {
					yy := chart.Y(r, tick.At)
					p.Line(r.X, yy, r.X+r.W, yy, 1, t.Border.Alpha(0.6))
				}
				if hasTheory {
					p.StrokePath(chart.Line(r, theoryX, theoryY, chart.CurveMonotone), 1.5, t.TextMuted.Alpha(0.45))
				}
				p.FillPath(chart.Area(r, xs, nil, ys, chart.CurveMonotone), t.Accent.Alpha(0.13))
				p.StrokePath(chart.Line(r, xs, ys, chart.CurveMonotone), 2, t.Accent)
			})
		}).Label("记忆曲线").Height(150).Gap(6)
	})
}

// expectedCurve is the FSRS forgetting curve for the collection's typical
// stability, drawn under the measured line so that the two can be compared.
// The y axis shows 40% to 100%, so the curve is mapped into that band.
func (a *App) expectedCurve(points []store.RetentionPoint, maxX float64) (xs, ys []float32, ok bool) {
	if maxX <= 0 || len(points) == 0 {
		return nil, nil, false
	}
	last := points[len(points)-1]
	if last.Recall <= 0 || last.Recall >= 1 {
		return nil, nil, false
	}
	s := last.ElapsedDays / math.Pow(last.Recall, 1/-0.5)
	if s <= 0 || math.IsNaN(s) {
		return nil, nil, false
	}
	const steps = 40
	for i := 0; i <= steps; i++ {
		t := maxX * float64(i) / steps
		r := math.Pow(1+(19.0/81.0)*t/s, -0.5)
		xs = append(xs, float32(t/maxX))
		ys = append(ys, float32(clamp01((r-0.4)/0.6)))
	}
	return xs, ys, true
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (a *App) deckBreakdown(c *ui.Context, t *ui.Theme) {
	a.card(c, t, "牌组分布", "每张牌组里的卡片数", func() {
		decks := a.decks
		if len(decks) == 0 {
			return
		}
		maxTotal := 1
		for _, d := range decks {
			if c := a.counts[d.Path]; c.Total > maxTotal {
				maxTotal = c.Total
			}
		}
		for _, d := range decks {
			counts := a.counts[d.Path]
			if counts.Total == 0 {
				continue
			}
			labelWidth := float32(220)
			if a.compact {
				labelWidth = 116
			}
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, d.Path).FontSize(11).TextColor(t.Text).
					Width(labelWidth).NoWrap().MaxLines(1)
				ui.Box(c).Grow(1).Height(6).Radius(3).Background(t.Text.Alpha(0.06)).Children(func() {
					ui.Box(c).Height(6).WidthPercent(float32(counts.Total) / float32(maxTotal) * 100).
						Radius(3).Background(t.Accent.Alpha(0.75))
				})
				ui.Textf(c, "%d", counts.Total).FontSize(10.5).TextColor(t.TextMuted).Width(36).
					TextAlign(ui.End)
			})
		}
	})
}
