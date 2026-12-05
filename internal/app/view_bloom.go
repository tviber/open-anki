package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"openanki/internal/game"
)

// questBloomTrack is the daily pacing layer: four visible stages that reward
// showing up across the day. It never looks at a rating, so it cannot turn
// Again into a punishment or encourage hiding difficult cards.
func (a *App) questBloomTrack(c *ui.Context, t *ui.Theme) {
	if a.game == nil {
		return
	}
	stages := a.game.BloomTrackAt(time.Now())
	reviewed := a.game.Profile.DailyReviewed
	next := -1
	for i := range stages {
		if !stages[i].Reached {
			next = i
			break
		}
	}

	a.questSection(c, t, "今日花期", "按今天完成的卡片数开花，与评分无关；每天重新开始。", func() {
		ui.Column(c).Gap(9).Children(func() {
			ui.Row(c).Gap(6).Children(func() {
				for _, stage := range stages {
					bloomStage(c, t, stage, a.compact)
				}
			})
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Box(c).Grow(1).Height(5).Radius(3).
					Background(t.Text.Alpha(0.07)).Children(func() {
					target := stages[len(stages)-1].Cards
					if next >= 0 {
						target = stages[next].Cards
					}
					pct := float32(100)
					if target > 0 {
						pct = float32(reviewed) / float32(target) * 100
					}
					if pct < 0 {
						pct = 0
					}
					if pct > 100 {
						pct = 100
					}
					if pct > 0 {
						ui.Box(c).Height(5).WidthPercent(pct).Radius(3).
							Background(t.Warning)
					}
				})
				label := "今日花期已全开"
				if next >= 0 {
					label = fmt.Sprintf("再 %d 张 · %s",
						stages[next].Cards-reviewed, stages[next].Name)
				}
				ui.Text(c, label).FontSize(10).Bold().TextColor(t.Warning).NoWrap()
			})
		})
	})
}

func bloomStage(c *ui.Context, t *ui.Theme, stage game.BloomMilestone, compact bool) {
	color := t.TextMuted
	if stage.Granted {
		color = t.Warning
	} else if stage.Reached {
		color = t.Accent
	}
	bg := t.Text.Alpha(0.032)
	if stage.Granted {
		bg = t.Warning.Alpha(0.10)
	}
	card := ui.Column(c).Grow(1).Padding(8, 7).Radius(8).Gap(3).
		Background(bg).Border(1, color.Alpha(0.20))
	if compact {
		card.Padding(7, 5)
	}
	card.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
			ui.Text(c, "✿").FontSize(13).TextColor(color)
			ui.Textf(c, "%d", stage.Cards).FontSize(9).TextColor(t.TextMuted)
		})
		ui.Text(c, stage.Name).FontSize(10.5).Bold().TextColor(t.Text)
		ui.Textf(c, "+%d ✦", stage.Coins).FontSize(9).TextColor(color).NoWrap()
		if stage.Freezes > 0 {
			ui.Textf(c, "+%d 冻结", stage.Freezes).FontSize(8.5).TextColor(color).NoWrap()
		}
	})
}
