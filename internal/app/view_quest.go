package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"openanki/internal/game"
)

var (
	iconGardenFlower = svgIcon(`<circle cx="8" cy="4.3" r="1.8"/><circle cx="11.3" cy="6.5" r="1.8"/><circle cx="10" cy="10.2" r="1.8"/><circle cx="6" cy="10.2" r="1.8"/><circle cx="4.7" cy="6.5" r="1.8"/><circle cx="8" cy="7.6" r="1.2" fill="currentColor" stroke="none"/><path d="M8 8.8v4.7"/><path d="M8 11.4c-1.3-.1-2.2-.9-2.6-2.1"/>`)
	iconGardenSeed   = svgIcon(`<path d="M8 2.8c2.9 3 3.5 5.6 2 7.5-1.1 1.3-3 1.3-4.1 0-1.4-1.9-.8-4.5 2.1-7.5Z"/><path d="M8 5.3v7.2"/><path d="M8 8.5C6.2 8.5 5 7.3 5 5.5c1.8 0 3 1.2 3 3Z"/><path d="M8 10.2c1.8 0 3-1.2 3-3-1.8 0-3 1.2-3 3Z"/>`)
)

// questView is the playful side of the app: a compact RPG dashboard that
// turns the review loop into levels, daily challenges, and a collectible
// streak. It stays deliberately close to the real study state: every number
// here comes from a card that was actually answered.
func (a *App) questView(c *ui.Context, t *ui.Theme) {
	if a.compact {
		a.questViewCompact(c, t)
		return
	}
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Padding(20, 26, 12, 26).Gap(6).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Cadence Quest").FontSize(21).Bold()
				ui.Spacer(c)
				if a.game != nil {
					lv := a.game.Level()
					ui.Textf(c, "Lv.%d %s", lv.Level, questLevelTitle(lv.Level)).FontSize(11).Bold().
						TextColor(t.Accent).Padding(3, 9).Radius(999).
						Background(t.Accent.Alpha(0.11))
					if n := a.game.ClaimableCount(); n > 0 {
						questChip(c, t, iconSparkle, n, "待领取", t.Warning)
					}
				}
				if ui.PrimaryButton(c, "去复习").FontSize(11.5).Height(30).Padding(0, 15).Clicked() {
					a.setRoute(RouteStudy)
				}
			})
			ui.Text(c, "每次复习都推进等级，也在花园里留下一章；升级自动发奖，今日 XP 开宝箱。").
				FontSize(11.5).TextColor(t.TextMuted)
		})

		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(0, 26, 28, 26).Gap(16).MaxWidth(980).Children(func() {
				a.questHero(c, t)
				a.questBloomTrack(c, t)
				a.questStory(c, t)
				a.questGrowthRoute(c, t)
				a.questMomentum(c, t)
				a.questWeekly(c, t)
				a.questDaily(c, t)
				a.questAchievements(c, t)
				a.questProgressionShop(c, t)
			})
		})
	})
}

// questViewCompact keeps the dashboard to one vertical reading path. The
// level badge and primary action share the first row; everything below scrolls
// as a single column.
func (a *App) questViewCompact(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Padding(mobileGutter, mobileGutter, 10, mobileGutter).
			Gap(8).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Cadence Quest").FontSize(20).Bold()
				ui.Spacer(c)
				if a.game != nil {
					lv := a.game.Level()
					ui.Textf(c, "Lv.%d %s", lv.Level, questLevelTitle(lv.Level)).
						FontSize(11).Bold().TextColor(t.Accent).Padding(3, 9).
						Radius(999).Background(t.Accent.Alpha(0.11)).NoWrap()
				}
			})
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				if a.game != nil {
					if n := a.game.ClaimableCount(); n > 0 {
						questChip(c, t, iconSparkle, n, "待领取", t.Warning)
					}
				}
				ui.Spacer(c)
				if ui.PrimaryButton(c, "去复习").FontSize(12).Height(mobileTouch).
					Padding(0, 16).Clicked() {
					a.setRoute(RouteStudy)
				}
			})
			ui.Text(c, "每次复习都推进等级，也在花园里留下一章。升级自动发放奖励，今日 XP 开宝箱。").
				FontSize(11.5).TextColor(t.TextMuted).MaxLines(3)
		})

		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(0, mobileGutter, 24, mobileGutter).
				Gap(mobileSectionGap).Children(func() {
				a.questHero(c, t)
				a.questBloomTrack(c, t)
				a.questStory(c, t)
				a.questGrowthRoute(c, t)
				a.questMomentum(c, t)
				a.questWeekly(c, t)
				a.questDaily(c, t)
				a.questAchievements(c, t)
				a.questProgressionShop(c, t)
			})
		})
	})
}

// questHudCard is the compact sidebar version of the Quest dashboard.
// The mascot stays still here; continuous animation belongs on the full
// Quest screen, not in a navigation rail that is always visible.
func (a *App) questHudCard(c *ui.Context, t *ui.Theme) {
	if a.game == nil {
		return
	}
	lv := a.game.Level()
	p := a.game.Profile
	fever := wateringFever(p.DailyMaxWatering)
	border := t.Border
	bg := t.Background
	if fever {
		border = t.Warning.Alpha(0.45)
		bg = t.Warning.Alpha(0.055)
	}

	hud := ui.Column(c).Margin(0, 12, 6, 12).Padding(10, 12).Radius(10).
		Background(bg).Border(1, border).Gap(6).Cursor(ui.CursorPointer)
	hud.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(7).Children(func() {
			a.questMascot(c, 32, fever, false)
			ui.Column(c).Gap(0).Children(func() {
				ui.Textf(c, "Lv.%d %s", lv.Level, questLevelTitle(lv.Level)).FontSize(11).Bold().TextColor(t.Accent)
				ui.Textf(c, "再 %d XP 升级", lv.XPToNext).FontSize(9).TextColor(t.TextMuted)
			})
			ui.Spacer(c)
			if n := a.game.ClaimableCount(); n > 0 {
				ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
					icon(c, iconSparkle).Size(9, 9).TextColor(t.Warning)
					ui.Textf(c, "%d", n).FontSize(9).Bold().TextColor(t.Warning)
				})
			}
			ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
				icon(c, iconTrophy).Size(10, 10).TextColor(t.Warning)
				ui.Textf(c, "%d", p.Coins).FontSize(10).Bold().TextColor(t.Warning)
			})
		})
		ui.Box(c).Height(3).FillWidth().Radius(2).Background(t.Text.Alpha(0.07)).Children(func() {
			if lv.Percent > 0 {
				ui.Box(c).Height(3).WidthPercent(lv.Percent).Radius(2).Background(t.Warning)
			}
		})
		if next := a.game.UpcomingLevelRewards(1); len(next) > 0 {
			reward := next[0]
			ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
				ui.Text(c, "下一解锁").FontSize(8.5).TextColor(t.TextMuted)
				icon(c, iconArrow).Size(9, 9).TextColor(t.TextMuted)
				ui.Textf(c, "Lv.%d %s", reward.Level, reward.Name).FontSize(9).Bold().
					TextColor(t.Accent).NoWrap().MaxLines(1)
			})
		}
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			if fever {
				ui.Textf(c, "回忆连击 %dx · 花园连浇 %d", p.Combo, p.DailyMaxWatering).
					FontSize(10).Bold().TextColor(t.Warning)
			} else {
				ui.Textf(c, "回忆连击 %dx · 花园连浇 %d", p.Combo, p.DailyMaxWatering).
					FontSize(10).TextColor(t.TextMuted)
			}
			ui.Spacer(c)
			if fever {
				ui.Text(c, "FEVER").FontSize(9.5).Bold().TextColor(t.Warning)
			}
		})
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Textf(c, "护盾 %d · 冻结 %d", p.Shields, p.StreakFreezes).
				FontSize(9.5).TextColor(t.TextMuted)
			ui.Spacer(c)
			if ui.Button(c, "护盾").FontSize(9.5).Height(20).Padding(0, 6).Clicked() {
				if a.game.BuyShield() {
					a.message = "用 30 星币购买了一个回忆连击护盾。"
				} else {
					a.message = "星币不够，完成每日任务再来吧。"
				}
			}
		})
	})
	if hud.Clicked() {
		a.setRoute(RouteQuest)
	}
}

func (a *App) questHero(c *ui.Context, t *ui.Theme) {
	if a.game == nil {
		return
	}
	if a.compact {
		a.questHeroCompact(c, t)
		return
	}
	lv := a.game.Level()
	p := a.game.Profile
	fever := wateringFever(p.DailyMaxWatering)

	border := t.Border
	fill := t.Background
	if fever {
		border = t.Warning.Alpha(0.55)
		fill = t.Warning.Alpha(0.075)
	}

	ui.Row(c).Gap(18).AlignItems(ui.Stretch).Padding(18, 20).Radius(14).
		Background(fill).Border(1, border).Children(func() {
		ui.Column(c).Width(172).Center().Gap(2).Children(func() {
			a.questMascot(c, 128, fever, true)
			ui.Text(c, questMood(p, fever)).FontSize(10.5).TextColor(t.TextMuted).
				NoWrap().MaxLines(1)
		})

		ui.Column(c).Grow(1).Gap(10).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Textf(c, "Lv.%d", lv.Level).FontSize(27).Bold().TextColor(t.Accent)
				ui.Column(c).Gap(0).Children(func() {
					ui.Text(c, questLevelTitle(lv.Level)).FontSize(12.5).Bold()
					ui.Textf(c, "%d / %d XP", lv.Current, lv.Needed).FontSize(10.5).TextColor(t.TextMuted)
				})
				ui.Spacer(c)
				questChip(c, t, iconTrophy, profInt(p.Coins), "星币", t.Warning)
				questChip(c, t, iconCheck, profInt(p.Shields), "护盾", t.Accent)
			})

			ui.Box(c).Height(8).FillWidth().Radius(4).Background(t.Text.Alpha(0.07)).Children(func() {
				if lv.Percent > 0 {
					ui.Box(c).Height(8).WidthPercent(lv.Percent).Radius(4).
						Background(t.Warning)
				}
			})

			if upcoming := a.game.UpcomingLevelRewards(1); len(upcoming) > 0 {
				next := upcoming[0]
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Textf(c, "距 Lv.%d 还需 %d XP", next.Level, next.XPToUnlock).
						FontSize(10.5).Bold().TextColor(t.Text)
					icon(c, iconArrow).Size(12, 12).TextColor(t.TextMuted)
					ui.Textf(c, "下一个解锁：%s", next.Name).FontSize(10.5).TextColor(t.Accent)
				})
			}

			ui.Row(c).Gap(8).Children(func() {
				questStat(c, t, "今日复习", fmt.Sprintf("%d", p.DailyReviewed))
				questStat(c, t, "今日正确", fmt.Sprintf("%d", p.DailyCorrect))
				questStat(c, t, "回忆连击", fmt.Sprintf("%d", p.BestCombo))
				questStat(c, t, "花园连浇", fmt.Sprintf("%d", p.BestWatering))
				questStat(c, t, "连续学习", fmt.Sprintf("%d 天", p.StreakDays))
			})

			ui.Row(c).AlignItems(ui.Center).Gap(9).Children(func() {
				ui.Text(c, "回忆连击").FontSize(10.5).TextColor(t.TextMuted)
				a.comboPips(c, t, p.Combo)
				ui.Textf(c, "%dx", p.Combo).FontSize(10.5).TextColor(t.TextMuted)
				ui.Text(c, "·").FontSize(10.5).TextColor(t.TextMuted)
				a.questWateringStatus(c, t, p.DailyMaxWatering, fever)
			})
		})
	})
}

func (a *App) questHeroCompact(c *ui.Context, t *ui.Theme) {
	lv := a.game.Level()
	p := a.game.Profile
	fever := wateringFever(p.DailyMaxWatering)

	border := t.Border
	fill := t.Background
	if fever {
		border = t.Warning.Alpha(0.55)
		fill = t.Warning.Alpha(0.075)
	}

	ui.Column(c).FillWidth().Gap(14).Padding(16, 16).Radius(mobileRadius).
		Background(fill).Border(1, border).Children(func() {
		ui.Column(c).FillWidth().Center().Gap(2).Children(func() {
			a.questMascot(c, 112, fever, true)
			ui.Text(c, questMood(p, fever)).FontSize(10.5).TextColor(t.TextMuted).
				MaxLines(2)
		})

		ui.Column(c).FillWidth().Gap(10).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Textf(c, "Lv.%d", lv.Level).FontSize(27).Bold().TextColor(t.Accent)
				ui.Column(c).Gap(0).Children(func() {
					ui.Text(c, questLevelTitle(lv.Level)).FontSize(12.5).Bold()
					ui.Textf(c, "%d / %d XP", lv.Current, lv.Needed).
						FontSize(10.5).TextColor(t.TextMuted)
				})
			})

			ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
				questChip(c, t, iconTrophy, profInt(p.Coins), "星币", t.Warning)
				questChip(c, t, iconCheck, profInt(p.Shields), "护盾", t.Accent)
			})

			ui.Box(c).Height(8).FillWidth().Radius(4).
				Background(t.Text.Alpha(0.07)).Children(func() {
				if lv.Percent > 0 {
					ui.Box(c).Height(8).WidthPercent(lv.Percent).Radius(4).
						Background(t.Warning)
				}
			})

			if upcoming := a.game.UpcomingLevelRewards(1); len(upcoming) > 0 {
				next := upcoming[0]
				ui.Column(c).Gap(2).Children(func() {
					ui.Textf(c, "距 Lv.%d 还需 %d XP", next.Level, next.XPToUnlock).
						FontSize(10.5).Bold().TextColor(t.Text)
					ui.Textf(c, "下一奖励：%s", next.Name).FontSize(10.5).TextColor(t.Accent)
				})
			}

			ui.Row(c).Gap(8).Children(func() {
				questStat(c, t, "今日复习", fmt.Sprintf("%d", p.DailyReviewed))
				questStat(c, t, "今日正确", fmt.Sprintf("%d", p.DailyCorrect))
			})
			ui.Row(c).Gap(8).Children(func() {
				questStat(c, t, "回忆连击", fmt.Sprintf("%d", p.BestCombo))
				questStat(c, t, "花园连浇", fmt.Sprintf("%d", p.BestWatering))
			})
			ui.Row(c).Gap(8).Children(func() {
				questStat(c, t, "连续学习", fmt.Sprintf("%d 天", p.StreakDays))
			})

			ui.Column(c).Gap(6).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(9).Children(func() {
					ui.Text(c, "回忆连击").FontSize(10.5).TextColor(t.TextMuted)
					a.comboPips(c, t, p.Combo)
					ui.Textf(c, "%dx", p.Combo).FontSize(10.5).TextColor(t.TextMuted)
				})
				a.questWateringStatus(c, t, p.DailyMaxWatering, fever)
			})
		})
	})
}

func (a *App) questStory(c *ui.Context, t *ui.Theme) {
	if a.game == nil {
		return
	}
	story := buildGardenStory(a.game.Profile, a.game.Level().Level)
	sub := fmt.Sprintf("花园已收集 %d / %d 朵花；每一章都来自真实复习。",
		story.UnlockedCount(), len(story.Chapters))
	a.questSection(c, t, "Koto 的花园手记", sub, func() {
		a.gardenChapterCard(c, t, story)
		a.gardenHerbarium(c, t, story)
	})
}

func (a *App) gardenChapterCard(c *ui.Context, t *ui.Theme, story gardenStory) {
	index := story.RecentIndex
	unlocked := index >= 0
	if index < 0 {
		index = story.NextIndex
	}
	if index < 0 {
		index = len(story.Chapters) - 1
	}
	chapter := story.Chapters[index]
	color := gardenFlowerColor(index)
	fill := t.Text.Alpha(0.022)
	border := color.Alpha(0.22)
	if !unlocked {
		color = t.TextMuted
		fill = t.Text.Alpha(0.016)
		border = t.Border
	}

	if a.compact {
		card := ui.Column(c).FillWidth().Gap(10).Padding(14, 14).Radius(mobileRadius).
			Background(fill).Border(1, border)
		card.Children(func() {
			ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
				a.gardenFlowerMedallion(c, chapter, false, color)
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					a.gardenChapterHeading(c, t, chapter, unlocked, color, true)
				})
			})
			a.gardenChapterNarrative(c, t, chapter, unlocked, color)
			if unlocked {
				a.gardenNextChapter(c, t, story)
			}
		})
		return
	}

	card := ui.Row(c).Gap(16).AlignItems(ui.Stretch).Padding(15, 17).Radius(13).
		Background(fill).Border(1, border)
	card.Children(func() {
		ui.Column(c).Width(104).Center().Gap(5).Children(func() {
			a.gardenFlowerMedallion(c, chapter, true, color)
			ui.Textf(c, "第 %d / %d 章", chapter.Number, len(gardenChapterDefs)).
				FontSize(9).Bold().TextColor(color)
			ui.Text(c, chapter.Flower).FontSize(10.5).Bold()
		})
		ui.Column(c).Grow(1).Gap(7).Children(func() {
			a.gardenChapterHeading(c, t, chapter, unlocked, color, false)
			a.gardenChapterNarrative(c, t, chapter, unlocked, color)
			if unlocked {
				a.gardenNextChapter(c, t, story)
			}
		})
	})
}

func (a *App) gardenFlowerMedallion(c *ui.Context, chapter gardenChapter, large bool, color ui.Color) {
	size := float32(62)
	iconSize := float32(31)
	radius := float32(31)
	if !large {
		size, iconSize, radius = 52, 27, 26
	}
	mark := iconGardenFlower
	if !chapter.Unlocked {
		mark = iconGardenSeed
	}
	ui.Box(c).Size(size, size).Radius(radius).Center().
		Background(color.Alpha(0.11)).Border(1, color.Alpha(0.28)).Children(func() {
		icon(c, mark).Size(iconSize, iconSize).TextColor(color)
	})
}

func (a *App) gardenChapterHeading(c *ui.Context, t *ui.Theme, chapter gardenChapter, unlocked bool, color ui.Color, compact bool) {
	eyebrow := fmt.Sprintf("第 %d 章 · 已解锁", chapter.Number)
	if !unlocked {
		eyebrow = "序章 · 种子还在土里"
	} else if !compact {
		eyebrow = "已解锁 · Koto 的花园手记"
	}
	ui.Text(c, eyebrow).FontSize(9).Bold().LetterSpacing(0.35).TextColor(color)
	size := float32(18)
	if compact {
		size = 15
	}
	ui.Textf(c, "%s · %s", chapter.Flower, chapter.Title).FontSize(size).Bold().
		TextColor(t.Text).MaxLines(2)
}

func (a *App) gardenChapterNarrative(c *ui.Context, t *ui.Theme, chapter gardenChapter, unlocked bool, color ui.Color) {
	narration := chapter.Story
	if !unlocked {
		narration = "Koto 在门口放了一枚种子。完成第一次复习，它就会醒来。"
	}
	ui.Text(c, narration).FontSize(11.5).LineHeight(1.55).TextColor(t.Text).MaxLines(3)
	if unlocked {
		ui.Textf(c, "这一章由「%s」解锁。", chapter.Condition).
			FontSize(9.5).TextColor(color.Alpha(0.9))
		return
	}
	ui.Textf(c, "解锁条件：%s · 还差 %d %s", chapter.Condition, chapter.Remaining(), chapter.Unit).
		FontSize(9.5).TextColor(t.TextMuted)
}

func (a *App) gardenNextChapter(c *ui.Context, t *ui.Theme, story gardenStory) {
	if story.NextIndex < 0 {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			icon(c, iconGardenFlower).Size(14, 14).TextColor(t.Success)
			ui.Text(c, "六章全部盛放").FontSize(10.5).Bold().TextColor(t.Success)
			ui.Text(c, "花园记得你走过的每一步。").FontSize(9.5).TextColor(t.TextMuted)
		})
		return
	}
	next := story.Chapters[story.NextIndex]
	pct := next.Percent() * 100
	ui.Column(c).Gap(4).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
			ui.Text(c, "下一章").FontSize(9).Bold().TextColor(t.Warning)
			ui.Textf(c, "%s · %s", next.Flower, next.Title).FontSize(10).Bold().TextColor(t.Text)
			if !a.compact {
				ui.Spacer(c)
			}
			ui.Textf(c, "还差 %d %s", next.Remaining(), next.Unit).
				FontSize(9).TextColor(t.TextMuted)
		})
		ui.Box(c).Height(5).FillWidth().Radius(3).Background(t.Text.Alpha(0.07)).Children(func() {
			if pct > 0 {
				ui.Box(c).Height(5).WidthPercent(pct).Radius(3).
					Background(gardenFlowerColor(story.NextIndex))
			}
		})
		ui.Textf(c, "解锁条件：%s", next.Condition).FontSize(9).TextColor(t.TextMuted)
	})
}

func (a *App) gardenHerbarium(c *ui.Context, t *ui.Theme, story gardenStory) {
	ui.Column(c).Gap(7).Children(func() {
		ui.Row(c).AlignItems(ui.Baseline).Gap(7).Children(func() {
			ui.Text(c, "花园图鉴").FontSize(9.5).Bold().TextColor(t.TextMuted)
			ui.Textf(c, "%d / %d", story.UnlockedCount(), len(story.Chapters)).
				FontSize(9).TextColor(t.TextMuted)
			if !a.compact {
				ui.Spacer(c)
				ui.Text(c, "花朵会记得你完成过的真实复习").FontSize(9).TextColor(t.TextMuted)
			}
		})
		if a.compact {
			for start := 0; start < len(story.Chapters); start += 3 {
				ui.Row(c).FillWidth().Gap(8).Children(func() {
					for i := start; i < start+3 && i < len(story.Chapters); i++ {
						a.gardenStamp(c, t, story, i)
					}
				})
			}
			return
		}
		ui.Row(c).Gap(8).Children(func() {
			for i := range story.Chapters {
				a.gardenStamp(c, t, story, i)
			}
		})
	})
}

func (a *App) gardenStamp(c *ui.Context, t *ui.Theme, story gardenStory, index int) {
	chapter := story.Chapters[index]
	color := gardenFlowerColor(index)
	if !chapter.Unlocked {
		color = t.TextMuted.Alpha(0.72)
	}
	background := color.Alpha(0.055)
	border := color.Alpha(0.18)
	if !chapter.Unlocked {
		background = t.Text.Alpha(0.018)
		border = t.Border
	}
	if index == story.NextIndex {
		background = t.Warning.Alpha(0.05)
		border = t.Warning.Alpha(0.36)
	}
	if index == story.RecentIndex && chapter.Unlocked {
		border = color.Alpha(0.48)
	}
	nameColor := t.Text
	if !chapter.Unlocked {
		nameColor = t.TextMuted
	}
	mark := iconGardenFlower
	if !chapter.Unlocked {
		mark = iconGardenSeed
	}
	tip := fmt.Sprintf("第 %d 章 · %s\n%s", chapter.Number, chapter.Title, chapter.Condition)
	if !chapter.Unlocked {
		tip += fmt.Sprintf("\n还差 %d %s", chapter.Remaining(), chapter.Unit)
	}
	ui.Column(c).Grow(1).Basis(0).Padding(8, 8).Radius(10).Gap(3).
		Background(background).Border(1, border).Tooltip(tip).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(26, 26).Radius(8).Center().Background(color.Alpha(0.12)).
				Children(func() {
					icon(c, mark).Size(16, 16).TextColor(color)
				})
			ui.Spacer(c)
			ui.Textf(c, "%d", chapter.Number).FontSize(8).Bold().TextColor(color)
		})
		ui.Text(c, chapter.Flower).FontSize(9.5).Bold().TextColor(nameColor).MaxLines(1)
		ui.Text(c, chapter.Title).FontSize(8).TextColor(t.TextMuted).MaxLines(1)
	})
}

func gardenFlowerColor(index int) ui.Color {
	palette := [...]ui.Color{
		ui.Hex("#73C7A5"),
		ui.Hex("#F08A68"),
		ui.Hex("#E3B84D"),
		ui.Hex("#7EA4E8"),
		ui.Hex("#B18BE0"),
		ui.Hex("#6786A8"),
	}
	if index < 0 {
		index = 0
	}
	return palette[index%len(palette)]
}

func (a *App) questWateringStatus(c *ui.Context, t *ui.Theme, watering int, fever bool) {
	switch {
	case fever:
		ui.Textf(c, "花园连浇 %d · FEVER", watering).FontSize(10.5).Bold().
			TextColor(t.Warning).NoWrap()
	case watering > 0:
		ui.Textf(c, "花园连浇 %d · 再浇灌 %d 张进入 FEVER",
			watering, maxInt(0, game.FeverWateringThreshold-watering)).
			FontSize(10.5).TextColor(t.TextMuted).NoWrap()
	default:
		ui.Textf(c, "花园连浇 0 · 一轮完成 %d 张进入 FEVER", game.FeverWateringThreshold).
			FontSize(10.5).
			TextColor(t.TextMuted).NoWrap()
	}
}

func questChip(c *ui.Context, t *ui.Theme, mark *ui.SVG, value int, label string, color ui.Color) {
	ui.Row(c).Gap(4).AlignItems(ui.Center).Padding(4, 8).Radius(999).
		Background(color.Alpha(0.10)).Children(func() {
		icon(c, mark).Size(11, 11).TextColor(color)
		ui.Textf(c, "%d", value).FontSize(11).Bold().TextColor(t.Text)
		ui.Text(c, label).FontSize(9.5).TextColor(t.TextMuted)
	})
}

func questStat(c *ui.Context, t *ui.Theme, label, value string) {
	ui.Column(c).Grow(1).Padding(7, 9).Radius(8).Background(t.Text.Alpha(0.032)).Gap(1).
		Children(func() {
			ui.Text(c, value).FontSize(15).Bold().TextColor(t.Text)
			ui.Text(c, label).FontSize(9.5).TextColor(t.TextMuted)
		})
}

func (a *App) questActionHeight(desktop float32) float32 {
	if a.compact {
		return mobileTouch
	}
	return desktop
}

func (a *App) comboPips(c *ui.Context, t *ui.Theme, combo int) {
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		for i := 0; i < 5; i++ {
			color := t.Text.Alpha(0.10)
			if i < combo {
				color = t.Accent
			}
			if combo >= 5 {
				color = t.Warning
			}
			ui.Box(c).Size(14, 7).Radius(4).Background(color)
		}
	})
}

func questMood(p game.Profile, fever bool) string {
	switch {
	case fever:
		return "FEVER！花园在发光"
	case p.StreakDays >= 7:
		return "这已经是习惯啦"
	case p.Combo >= 3:
		return "手感正在升温"
	case p.DailyReviewed == 0:
		return "今天也来一张吧"
	default:
		return "慢慢来，比较快"
	}
}

func (a *App) questOutcomeMessage(out game.AnswerOutcome) string {
	if out.Repeat {
		msg := fmt.Sprintf("本轮这张卡已记录，没有重复 XP · 浇灌 %d · 回忆连击 %dx",
			out.Watering, out.Combo)
		if out.StreakDays > 1 {
			msg += fmt.Sprintf(" · 连续 %d 天", out.StreakDays)
		}
		return msg
	}

	fever := wateringFever(out.Watering)
	msg := ""
	switch {
	case out.LevelUp:
		msg = fmt.Sprintf("升级！Lv.%d %s", out.NewLevel, questLevelTitle(out.NewLevel))
	case len(out.AchievementUnlocked) > 0:
		msg = fmt.Sprintf("成就解锁！%s", achievementTitle(out.AchievementUnlocked[0]))
	case len(out.QuestCompleted) > 0:
		msg = "每日任务完成！去 Quest 领取奖励"
	case out.ShieldUsed:
		msg = fmt.Sprintf("护盾保住了 %dx 回忆连击", out.Combo)
	case fever:
		msg = "FEVER！"
	}

	total := fmt.Sprintf("+%d XP · +%d 星币 · 浇灌 %d · 回忆连击 %dx",
		out.XPGain, out.CoinGain, out.Watering, out.Combo)
	if msg != "" {
		msg += " · " + total
	} else {
		msg = total
	}
	if out.DueRecall && out.DueBonusCoins > 0 {
		msg += fmt.Sprintf(" · 到期回忆奖励 +%d 星币", out.DueBonusCoins)
	}
	if out.Recovery && out.RecoveryBonusCoins > 0 {
		msg += fmt.Sprintf(" · 恢复回忆奖励 +%d 星币", out.RecoveryBonusCoins)
	}
	if out.StreakDays > 1 {
		msg += fmt.Sprintf(" · 连续 %d 天", out.StreakDays)
	}
	if out.FreezeUsed > 0 {
		msg += fmt.Sprintf(" · 连胜冻结消耗 %d 枚", out.FreezeUsed)
	}
	if out.DailyBonusXP > 0 {
		msg += fmt.Sprintf(" · 今日首答 +%d XP", out.DailyBonusXP)
	}
	if len(out.BloomMilestones) > 0 {
		names := make([]string, 0, len(out.BloomMilestones))
		for _, milestone := range out.BloomMilestones {
			names = append(names, milestone.Name)
		}
		msg += fmt.Sprintf(" · 花期 %s +%d 星币", strings.Join(names, "、"), out.BloomGainCoins)
		if out.BloomGainFreezes > 0 {
			msg += fmt.Sprintf(" +%d 冻结", out.BloomGainFreezes)
		}
	}
	if len(out.LevelRewards) > 0 {
		msg += " · 升级奖励 +" + questRewardText(out.LevelRewardCoins, out.LevelRewardShields, out.LevelRewardFreezes)
	}
	if out.XPToNextLevel > 0 {
		msg += fmt.Sprintf(" · 距 Lv.%d 还差 %d XP", out.NextLevel, out.XPToNextLevel)
	}
	if out.LevelUp && out.NextUnlock != "" {
		msg += " · 下一个解锁：" + out.NextUnlock
	}
	return msg
}

func questLevelTitle(level int) string {
	return game.LevelTitle(level)
}

func questTitle(q game.Quest) string {
	switch q.ID {
	case "daily_review":
		return "热身回合"
	case "daily_combo":
		return "花园连浇"
	case "daily_correct":
		return "精准回忆"
	}
	return q.Title
}

func questDesc(q game.Quest) string {
	switch q.ID {
	case "daily_review":
		return "今天复习 10 张卡片"
	case "daily_combo":
		return "今天在一轮里完成 5 张卡片"
	case "daily_correct":
		return "今天答对 20 张卡片"
	}
	return q.Desc
}

func achievementTitle(id string) string {
	switch id {
	case "first_steps", "First review":
		return "初次冒险"
	case "combo_10":
		return "回忆连击大师"
	case "century":
		return "百题旅人"
	case "correct_50":
		return "神射手"
	case "streak_7":
		return "七日冒险家"
	case "level_5":
		return "新星崛起"
	}
	return id
}

func achievementDesc(id string) string {
	switch id {
	case "first_steps":
		return "完成第一次复习"
	case "combo_10":
		return "连续成功回忆 10 次"
	case "century":
		return "累计回答 100 张卡片"
	case "correct_50":
		return "累计答对 50 张卡片"
	case "streak_7":
		return "连续学习 7 天"
	case "level_5":
		return "达到 Lv.5"
	}
	return ""
}

func (a *App) questDaily(c *ui.Context, t *ui.Theme) {
	if a.game == nil {
		return
	}
	quests := a.game.Quests()
	a.questSection(c, t, "每日任务", "进度每天午夜刷新。", func() {
		if a.compact {
			ui.Column(c).FillWidth().Gap(10).Children(func() {
				for _, q := range quests {
					a.questCard(c, t, q)
				}
			})
			return
		}
		ui.Row(c).Gap(12).AlignItems(ui.Stretch).Children(func() {
			for _, q := range quests {
				a.questCard(c, t, q)
			}
		})
	})
}

func (a *App) questCard(c *ui.Context, t *ui.Theme, q game.Quest) {
	pct := 0.0
	if q.Target > 0 {
		pct = float64(q.Progress) / float64(q.Target)
		if pct > 1 {
			pct = 1
		}
	}
	accent := t.Accent
	if q.Claimed {
		accent = t.Success
	} else if q.Progress >= q.Target {
		accent = t.Warning
	}
	card := ui.Column(c).Padding(14, 14).Radius(11).Gap(8).
		Background(t.Background).Border(1, t.Border)
	if a.compact {
		card.FillWidth()
	} else {
		card.Grow(1)
	}
	card.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			icon(c, questIcon(q.ID)).Size(17, 17).TextColor(accent)
			ui.Spacer(c)
			ui.Textf(c, "+%d", q.Reward).FontSize(10.5).Bold().TextColor(t.Warning)
			ui.Text(c, " 星币").FontSize(9.5).TextColor(t.TextMuted)
		})
		ui.Text(c, questTitle(q)).FontSize(12.5).Bold()
		ui.Text(c, questDesc(q)).FontSize(10.5).TextColor(t.TextMuted).
			MaxLines(2)
		ui.Box(c).Height(5).FillWidth().Radius(3).Background(t.Text.Alpha(0.07)).Children(func() {
			if pct > 0 {
				ui.Box(c).Height(5).WidthPercent(float32(pct * 100)).Radius(3).Background(accent)
			}
		})
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Textf(c, "%d / %d", minInt(q.Progress, q.Target), q.Target).
				FontSize(10).TextColor(t.TextMuted)
			ui.Spacer(c)
			switch {
			case q.Claimed:
				ui.Text(c, "已领取").FontSize(10.5).Bold().TextColor(t.Success)
			case q.Progress >= q.Target:
				if ui.PrimaryButton(c, "领取").FontSize(10.5).
					Height(a.questActionHeight(26)).Padding(0, 12).Clicked() {
					coins, ok := a.game.ClaimQuest(q.ID)
					if ok {
						a.message = fmt.Sprintf("任务完成，领取了 %d 星币。", coins)
					}
				}
			default:
				ui.Textf(c, "还差 %d", q.Target-q.Progress).FontSize(10.5).TextColor(t.TextMuted)
			}
		})
	})
}

func questIcon(id string) *ui.SVG {
	switch id {
	case "daily_review":
		return iconBook
	case "daily_combo":
		return iconFlame
	case "daily_correct":
		return iconCheck
	default:
		return iconSparkle
	}
}

func (a *App) questAchievements(c *ui.Context, t *ui.Theme) {
	if a.game == nil {
		return
	}
	items := a.game.Achievements()
	a.questSection(c, t, "成就", "长期目标，解锁后永久保留。", func() {
		if a.compact {
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				for _, item := range items {
					a.achievementCard(c, t, item)
				}
			})
			return
		}
		for start := 0; start < len(items); start += 3 {
			ui.Row(c).Gap(10).AlignItems(ui.Stretch).Children(func() {
				for i := start; i < start+3 && i < len(items); i++ {
					a.achievementCard(c, t, items[i])
				}
			})
		}
	})
}

func (a *App) achievementCard(c *ui.Context, t *ui.Theme, achi game.Achievement) {
	accent := t.TextMuted
	if achi.Unlocked {
		accent = t.Success
	}
	card := ui.Row(c).Gap(10).Padding(11, 12).Radius(10).
		Background(t.Background).Border(1, t.Border)
	if a.compact {
		card.FillWidth()
	} else {
		card.Grow(1)
	}
	card.Children(func() {
		ui.Box(c).Size(30, 30).Radius(9).Center().Background(accent.Alpha(0.12)).
			Children(func() {
				if achi.Unlocked {
					icon(c, iconCheck).Size(14, 14).TextColor(accent)
				} else {
					icon(c, iconClock).Size(14, 14).TextColor(accent)
				}
			})
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, achievementTitle(achi.ID)).FontSize(11.5).Bold().TextColor(t.Text)
			ui.Text(c, achievementDesc(achi.ID)).FontSize(9.5).TextColor(t.TextMuted).MaxLines(2)
			if !achi.Unlocked {
				ui.Textf(c, "%d / %d", minInt(achi.Progress, achi.Target), achi.Target).
					FontSize(9.5).TextColor(accent)
			}
		})
	})
}

func (a *App) questShop(c *ui.Context, t *ui.Theme) {
	if a.game == nil {
		return
	}
	p := a.game.Profile
	a.questSection(c, t, "旅人商店", "星币来自每日复习和任务，花在这里不会影响排程。", func() {
		ui.Row(c).Gap(16).AlignItems(ui.Center).Padding(14, 15).Radius(11).
			Background(t.Background).Border(1, t.Border).Children(func() {
			ui.Box(c).Size(40, 40).Radius(12).Center().Background(t.Accent.Alpha(0.13)).
				Children(func() {
					icon(c, iconShield).Size(20, 20).TextColor(t.Accent)
				})
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "回忆连击护盾").FontSize(12.5).Bold()
				ui.Text(c, "答错时自动消耗一个，保住当前回忆连击。").
					FontSize(10.5).TextColor(t.TextMuted)
				ui.Textf(c, "持有 %d 个", profInt(p.Shields)).FontSize(10).TextColor(t.TextMuted)
			})
			ui.Column(c).AlignItems(ui.End).Gap(4).Children(func() {
				if ui.PrimaryButton(c, fmt.Sprintf("%d 星币购买", game.ShieldPrice)).
					FontSize(10.5).Height(30).Padding(0, 13).Clicked() {
					if a.game.BuyShield() {
						a.message = "购买成功，护盾会在下一次 Again 时保住回忆连击。"
					} else {
						a.message = "星币不够，完成每日任务再来吧。"
					}
				}
				ui.Textf(c, "余额 %d", profInt(p.Coins)).FontSize(9.5).TextColor(t.TextMuted)
			})
		})
	})
}

func (a *App) questSection(c *ui.Context, t *ui.Theme, title, sub string, fn func()) {
	ui.Column(c).Gap(8).Children(func() {
		if a.compact {
			ui.Column(c).Gap(1).Children(func() {
				ui.Text(c, title).FontSize(11.5).Bold().TextColor(t.TextMuted)
				ui.Text(c, sub).FontSize(10).TextColor(t.TextMuted).MaxLines(2)
			})
			fn()
			return
		}
		ui.Row(c).AlignItems(ui.Baseline).Gap(8).Children(func() {
			ui.Text(c, title).FontSize(11.5).Bold().TextColor(t.TextMuted)
			ui.Text(c, sub).FontSize(10).TextColor(t.TextMuted)
		})
		fn()
	})
}

func profInt(v int) int {
	if v < 0 {
		return 0
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
