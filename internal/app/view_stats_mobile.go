package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// statsCompact keeps one vertical reading order: the day's numbers, the
// six-month rhythm, then the two time-based charts.
func (a *App) statsCompact(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Padding(mobileGutter, mobileGutter, 10, mobileGutter).Gap(3).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "统计").FontSize(20).Bold()
				ui.Spacer(c)
				if ui.Button(c, "刷新").FontSize(11.5).Height(mobileTouch).
					Padding(0, 10).Clicked() {
					a.loadStats()
				}
			})
			ui.Text(c, "今天、六个月的节奏和接下来的负担。").FontSize(12).
				TextColor(t.TextMuted)
		})
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(0, mobileGutter, 24, mobileGutter).
				Gap(mobileSectionGap).Children(func() {
				a.statTilesCompact(c, t)
				a.ratingMixCard(c, t)
				a.heatmapCard(c, t)
				a.forecastCard(c, t)
				a.curveCard(c, t)
				a.deckBreakdown(c, t)
			})
		})
	})
}

type statTileData struct {
	label, value, sub string
	color             ui.Color
}

func (a *App) statTilesCompact(c *ui.Context, t *ui.Theme) {
	today := a.stats.Today
	goal := a.pref.DailyGoal
	accuracy, accuracyColor := percent(today.Accuracy), t.Success
	if today.Reviews == 0 {
		accuracy, accuracyColor = "—", t.TextMuted
	}
	tiles := []statTileData{
		{"今日复习", fmt.Sprintf("%d", today.Reviews), fmt.Sprintf("目标 %d 张", goal), t.Text},
		{"正确率", accuracy, "今天的回答", accuracyColor},
		{"连续天数", fmt.Sprintf("%d", today.Streak), "保持每天复习", t.Warning},
		{"待复习", fmt.Sprintf("%d", a.totalReady()), "现在可以开始", t.Accent},
	}
	for i := 0; i < len(tiles); i += 2 {
		i := i
		ui.Row(c).Gap(10).AlignItems(ui.Stretch).Children(func() {
			a.statTileCompact(c, t, tiles[i])
			if i+1 < len(tiles) {
				a.statTileCompact(c, t, tiles[i+1])
			} else {
				ui.Box(c).Grow(1).Basis(0)
			}
		})
	}
}

func (a *App) statTileCompact(c *ui.Context, t *ui.Theme, tile statTileData) {
	ui.Column(c).Grow(1).Basis(0).Padding(12, 13).Radius(mobileRadius).
		Gap(2).Background(t.Background).Border(1, t.Border).Children(func() {
		ui.Text(c, tile.label).FontSize(10.5).TextColor(t.TextMuted)
		ui.Text(c, tile.value).FontSize(22).Bold().TextColor(tile.color)
		ui.Text(c, tile.sub).FontSize(10).TextColor(t.TextMuted)
	})
}

// cardCompact keeps the same information block but gives the heading its own
// line. A subtitle beside a title is the first thing to collide at 320px.
func (a *App) cardCompact(c *ui.Context, t *ui.Theme, title, sub string, fn func()) {
	ui.Column(c).Padding(14).Radius(mobileRadius).Background(t.Background).
		Border(1, t.Border).Gap(12).Children(func() {
		ui.Column(c).Gap(1).Children(func() {
			ui.Text(c, title).FontSize(13).Bold()
			if sub != "" {
				ui.Text(c, sub).FontSize(10.5).TextColor(t.TextMuted)
			}
		})
		fn()
	})
}
