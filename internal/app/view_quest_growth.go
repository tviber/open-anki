package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"openanki/internal/game"
)

// questGrowthRoute turns the level number into a visible route: the current
// perch, the next three auto-granted rewards, and the exact XP distance.
func (a *App) questGrowthRoute(c *ui.Context, t *ui.Theme) {
	if a.game == nil {
		return
	}
	level := a.game.Level()
	upcoming := a.game.UpcomingLevelRewards(3)
	a.questSection(c, t, "成长路线", "每次升级都会自动到账；不是称号数字，而是下一份真实收益。", func() {
		if a.compact {
			ui.Column(c).FillWidth().Gap(10).Children(func() {
				a.questCurrentLevelCard(c, t, level)
				for i, reward := range upcoming {
					accent := t.Accent
					if i == 0 {
						accent = t.Warning
					}
					a.questLevelRewardCard(c, t, reward, accent)
				}
			})
			return
		}
		container := ui.Row(c).Gap(10).AlignItems(ui.Stretch)
		container.Children(func() {
			a.questCurrentLevelCard(c, t, level)
			for i, reward := range upcoming {
				accent := t.Accent
				if i == 0 {
					accent = t.Warning
				}
				a.questLevelRewardCard(c, t, reward, accent)
			}
		})
	})
}

func (a *App) questCurrentLevelCard(c *ui.Context, t *ui.Theme, level game.LevelInfo) {
	card := ui.Column(c).Padding(13, 13).Radius(11).Gap(7).
		Background(t.Accent.Alpha(0.075)).Border(1, t.Accent.Alpha(0.28))
	if a.compact {
		card.FillWidth()
	} else {
		card.Width(190)
	}
	card.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "当前等级").FontSize(9.5).Bold().TextColor(t.TextMuted)
			ui.Spacer(c)
			ui.Text(c, level.Badge).FontSize(9).TextColor(t.Accent)
		})
		ui.Row(c).AlignItems(ui.Baseline).Gap(7).Children(func() {
			ui.Textf(c, "Lv.%d", level.Level).FontSize(24).Bold().TextColor(t.Accent)
			ui.Text(c, level.Title).FontSize(12).Bold()
		})
		ui.Box(c).Height(6).FillWidth().Radius(3).Background(t.Text.Alpha(0.07)).Children(func() {
			if level.Percent > 0 {
				ui.Box(c).Height(6).WidthPercent(level.Percent).Radius(3).Background(t.Warning)
			}
		})
		ui.Textf(c, "再 %d XP 升到 Lv.%d", level.XPToNext, level.Level+1).
			FontSize(10.5).Bold().TextColor(t.Text)
		ui.Textf(c, "本级进度 %d / %d XP", level.Current, level.Needed).
			FontSize(9.5).TextColor(t.TextMuted)
		if !a.compact {
			ui.Spacer(c)
		}
		ui.Text(c, "升级奖励自动发放，重载不会重复领取。").
			FontSize(9).TextColor(t.TextMuted).MaxLines(3)
	})
}

func (a *App) questLevelRewardCard(c *ui.Context, t *ui.Theme, reward game.LevelReward, accent ui.Color) {
	card := ui.Column(c).Padding(12, 12).Radius(11).Gap(6).
		Background(t.Background).Border(1, accent.Alpha(0.26))
	if a.compact {
		card.FillWidth()
	} else {
		card.Grow(1)
	}
	card.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Textf(c, "Lv.%d", reward.Level).FontSize(15).Bold().TextColor(accent)
			ui.Spacer(c)
			ui.Textf(c, "还差 %d XP", reward.XPToUnlock).FontSize(9).TextColor(t.TextMuted)
		})
		ui.Text(c, reward.Name).FontSize(11.5).Bold().MaxLines(2)
		ui.Text(c, reward.Desc).FontSize(9.5).TextColor(t.TextMuted).MaxLines(3)
		ui.Spacer(c)
		ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
			questRewardChips(c, t, reward.Coins, reward.Shields, reward.Freezes, accent)
			if reward.Claimed {
				ui.Spacer(c)
				ui.Text(c, "已发放").FontSize(9).Bold().TextColor(t.Success)
			}
		})
	})
}

// questMomentum is the same-day loop: three XP chests, no fake timer and no
// punishment for leaving the app. Tomorrow simply starts a fresh track.
func (a *App) questMomentum(c *ui.Context, t *ui.Theme) {
	if a.game == nil {
		return
	}
	rewards := a.game.MomentumRewards()
	profile := a.game.Profile
	dailyXP := a.game.Profile.DailyXP
	ready := readyMomentumRewards(rewards)
	title := "今日动力宝箱"
	sub := "今天的真实 XP 解锁三档奖励，明日自然重开，没有虚假倒计时。"
	if ready > 0 {
		sub = fmt.Sprintf("%d 档已可领取：先开宝箱，再继续推进。", ready)
	}

	a.questSection(c, t, title, sub, func() {
		ui.Column(c).Padding(14, 14).Radius(12).Gap(10).
			Background(t.Background).Border(1, t.Border).Children(func() {
			maxXP := rewards[len(rewards)-1].XP
			pct := float32(dailyXP) / float32(maxXP) * 100
			if pct > 100 {
				pct = 100
			}
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Textf(c, "今日 %d XP", dailyXP).FontSize(13).Bold()
				ui.Spacer(c)
				if next := nextMomentumReward(rewards); next != nil {
					ui.Textf(c, "下一档还差 %d XP", maxInt(0, next.XP-dailyXP)).
						FontSize(10).TextColor(t.TextMuted)
				} else {
					ui.Text(c, "三档全部达成").FontSize(10).Bold().TextColor(t.Success)
				}
			})
			ui.Box(c).Height(8).FillWidth().Radius(4).Background(t.Text.Alpha(0.07)).Children(func() {
				if pct > 0 {
					ui.Box(c).Height(8).WidthPercent(pct).Radius(4).Background(t.Warning)
				}
			})
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "今日首答奖励").FontSize(9.5).Bold().TextColor(t.TextMuted)
				ui.Spacer(c)
				if profile.DailyFirstBonus {
					ui.Text(c, "已领取 +10 XP · +5 星币").FontSize(9.5).Bold().TextColor(t.Success)
				} else {
					ui.Text(c, "今天第一张卡额外 +10 XP · +5 星币").FontSize(9.5).TextColor(t.Warning)
				}
			})
			if a.compact {
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					for _, reward := range rewards {
						a.questMomentumReward(c, t, reward, dailyXP)
					}
				})
			} else {
				ui.Row(c).Gap(9).AlignItems(ui.Stretch).Children(func() {
					for _, reward := range rewards {
						a.questMomentumReward(c, t, reward, dailyXP)
					}
				})
			}
		})
	})
}

func (a *App) questMomentumReward(c *ui.Context, t *ui.Theme, reward game.MomentumReward, dailyXP int) {
	accent := t.Accent
	fill := t.Text.Alpha(0.025)
	border := t.Border
	if reward.Claimed {
		accent = t.Success
	} else if reward.Ready {
		accent = t.Warning
		fill = t.Warning.Alpha(0.06)
		border = t.Warning.Alpha(0.30)
	}
	card := ui.Column(c).Padding(10, 11).Radius(9).Gap(5).
		Background(fill).Border(1, border)
	if a.compact {
		card.FillWidth()
	} else {
		card.Grow(1)
	}
	card.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Textf(c, "%d XP", reward.XP).FontSize(10).Bold().TextColor(accent)
			if reward.Ready {
				ui.Spacer(c)
				ui.Text(c, "可领取").FontSize(9).Bold().TextColor(t.Warning)
			}
		})
		ui.Text(c, reward.Name).FontSize(11.5).Bold()
		questRewardChips(c, t, reward.Coins, reward.Shields, reward.Freezes, accent)
		ui.Spacer(c)
		switch {
		case reward.Claimed:
			ui.Text(c, "已领取").FontSize(10).Bold().TextColor(t.Success)
		case reward.Ready:
			claim := ui.PrimaryButton(c, "打开宝箱").FontSize(9.5).
				Height(a.questActionHeight(25)).Padding(0, 9)
			if a.compact {
				claim.FillWidth()
			}
			if claim.Clicked() {
				got, ok := a.game.ClaimMomentum(reward.ID)
				if ok {
					a.message = fmt.Sprintf("打开%s：%s。", got.Name, questRewardText(got.Coins, got.Shields, got.Freezes))
				}
			}
		default:
			ui.Textf(c, "还差 %d XP", maxInt(0, reward.XP-dailyXP)).
				FontSize(9.5).TextColor(t.TextMuted)
		}
	})
}

// questWeekly keeps a loss-averse but recoverable longer loop: weekly XP
// tiers, paid freezes, and visible streak milestones.
func (a *App) questWeekly(c *ui.Context, t *ui.Theme) {
	if a.game == nil {
		return
	}
	p := a.game.Profile
	rewards := a.game.WeeklyRewards()
	target := rewards[len(rewards)-1].Target
	ready := readyWeeklyRewards(rewards)
	sub := "周一重开；断档时优先消耗冻结，重新养成也有明确里程碑。"
	if ready > 0 {
		sub = fmt.Sprintf("%d 份周目标奖励待领取。", ready)
	}

	a.questSection(c, t, "周目标与连胜保险", sub, func() {
		ui.Column(c).Padding(14, 14).Radius(12).Gap(10).
			Background(t.Background).Border(1, t.Border).Children(func() {
			pct := float32(p.WeeklyXP) / float32(target) * 100
			if pct > 100 {
				pct = 100
			}
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Textf(c, "本周 %d XP", p.WeeklyXP).FontSize(13).Bold()
				ui.Spacer(c)
				ui.Textf(c, "周目标 %d XP", target).FontSize(10).TextColor(t.TextMuted)
			})
			ui.Box(c).Height(7).FillWidth().Radius(4).Background(t.Text.Alpha(0.07)).Children(func() {
				if pct > 0 {
					ui.Box(c).Height(7).WidthPercent(pct).Radius(4).Background(t.Accent)
				}
			})
			if a.compact {
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					for _, reward := range rewards {
						a.questWeeklyReward(c, t, reward)
					}
				})
			} else {
				ui.Row(c).Gap(8).AlignItems(ui.Stretch).Children(func() {
					for _, reward := range rewards {
						a.questWeeklyReward(c, t, reward)
					}
				})
			}
			ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(8, 9).Radius(8).
				Background(t.Accent.Alpha(0.045)).Children(func() {
				questChip(c, t, iconFlame, p.StreakDays, "连续天数", t.Warning)
				questChip(c, t, iconClock, p.StreakFreezes, "连胜冻结", t.Accent)
				ui.Spacer(c)
				if next := nextStreakMilestone(a.game.StreakMilestones()); next != "" {
					ui.Text(c, next).FontSize(9.5).TextColor(t.TextMuted)
				}
			})
			ui.Text(c, "每错过 1 天消耗 1 枚冻结，足够覆盖整段断档时才会生效；不足则从第 1 天重新开始，之后仍可再冲里程碑。").
				FontSize(9.5).TextColor(t.TextMuted).MaxLines(3)
		})
	})
}

func (a *App) questWeeklyReward(c *ui.Context, t *ui.Theme, reward game.WeeklyReward) {
	accent := t.Accent
	if reward.Claimed {
		accent = t.Success
	} else if reward.Ready {
		accent = t.Warning
	}
	card := ui.Column(c).Padding(10, 10).Radius(9).Gap(5).
		Background(accent.Alpha(0.035)).Border(1, accent.Alpha(0.18))
	if a.compact {
		card.FillWidth()
	} else {
		card.Grow(1)
	}
	card.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Textf(c, "%d XP", reward.Target).FontSize(10).Bold().TextColor(accent)
			ui.Spacer(c)
			switch {
			case reward.Claimed:
				ui.Text(c, "已领取").FontSize(9).Bold().TextColor(t.Success)
			case reward.Ready:
				ui.Text(c, "可领取").FontSize(9).Bold().TextColor(t.Warning)
			default:
				ui.Textf(c, "还差 %d", maxInt(0, reward.Target-reward.Progress)).
					FontSize(9).TextColor(t.TextMuted)
			}
		})
		ui.Text(c, reward.Name).FontSize(10.5).Bold()
		questRewardChips(c, t, reward.Coins, reward.Shields, reward.Freezes, accent)
		if reward.Ready {
			claim := ui.PrimaryButton(c, "领取").FontSize(9.5).
				Height(a.questActionHeight(24)).Padding(0, 9)
			if a.compact {
				claim.FillWidth()
			}
			if claim.Clicked() {
				got, ok := a.game.ClaimWeekly(reward.ID)
				if ok {
					a.message = fmt.Sprintf("周目标完成：%s，获得%s。", got.Name, questRewardText(got.Coins, got.Shields, got.Freezes))
				}
			}
		}
	})
}

// questProgressionShop keeps the old shield vendor and adds the new
// recoverable streak protection in the same visual language.
func (a *App) questProgressionShop(c *ui.Context, t *ui.Theme) {
	if a.game == nil {
		return
	}
	p := a.game.Profile
	a.questSection(c, t, "成长补给站", "星币只购买容错和加速，不会影响 FSRS 排程。", func() {
		container := ui.Row(c).Gap(10).AlignItems(ui.Stretch)
		if a.compact {
			container = ui.Column(c).FillWidth().Gap(10)
		}
		container.Children(func() {
			a.questSupplyCard(
				c, t, iconCheck, "连击护盾",
				"答错时自动抵消一次断连，保留当前连击与 FEVER。",
				fmt.Sprintf("持有 %d 枚", profInt(p.Shields)), game.ShieldPrice, p.Coins,
				func() {
					if a.game.BuyShield() {
						a.message = "购买成功：连击护盾会在下一次答错时自动生效。"
					} else {
						a.message = "星币不够，完成每日或周目标再来吧。"
					}
				},
			)
			a.questSupplyCard(
				c, t, iconClock, "连胜冻结",
				"错过一天时自动消耗，保住连续学习天数；每缺 1 天消耗 1 枚。",
				fmt.Sprintf("持有 %d 枚", profInt(p.StreakFreezes)), game.StreakFreezePrice, p.Coins,
				func() {
					if a.game.BuyStreakFreeze() {
						a.message = "购买成功：下次断档会自动使用连胜冻结。"
					} else {
						a.message = "星币不够，先打开今日动力宝箱吧。"
					}
				},
			)
		})
	})
}

func (a *App) questSupplyCard(c *ui.Context, t *ui.Theme, mark *ui.SVG, title, desc, owned string, price, balance int, buy func()) {
	if a.compact {
		ui.Column(c).FillWidth().Gap(10).Padding(13, 14).Radius(11).
			Background(t.Background).Border(1, t.Border).Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(38, 38).Radius(11).Center().Background(t.Accent.Alpha(0.12)).
					Children(func() {
						icon(c, mark).Size(18, 18).TextColor(t.Accent)
					})
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Text(c, title).FontSize(12.5).Bold()
					ui.Text(c, owned).FontSize(9.5).TextColor(t.TextMuted)
				})
				ui.Textf(c, "%d", profInt(balance)).FontSize(10).TextColor(t.TextMuted)
			})
			ui.Text(c, desc).FontSize(10).TextColor(t.TextMuted).MaxLines(3)
			if ui.PrimaryButton(c, fmt.Sprintf("%d 星币", price)).
				FontSize(11).Height(mobileTouch).FillWidth().Clicked() {
				buy()
			}
		})
		return
	}
	ui.Row(c).Grow(1).Gap(12).AlignItems(ui.Center).Padding(13, 14).Radius(11).
		Background(t.Background).Border(1, t.Border).Children(func() {
		ui.Box(c).Size(38, 38).Radius(11).Center().Background(t.Accent.Alpha(0.12)).
			Children(func() {
				icon(c, mark).Size(18, 18).TextColor(t.Accent)
			})
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(12).Bold()
			ui.Text(c, desc).FontSize(9.5).TextColor(t.TextMuted).MaxLines(3)
			ui.Text(c, owned).FontSize(9.5).TextColor(t.TextMuted)
		})
		ui.Column(c).AlignItems(ui.End).Gap(4).Children(func() {
			if ui.PrimaryButton(c, fmt.Sprintf("%d 星币", price)).
				FontSize(10).Height(28).Padding(0, 11).Clicked() {
				buy()
			}
			ui.Textf(c, "余额 %d", profInt(balance)).FontSize(9).TextColor(t.TextMuted)
		})
	})
}

func questRewardChips(c *ui.Context, t *ui.Theme, coins, shields, freezes int, accent ui.Color) {
	ui.Row(c).Gap(4).AlignItems(ui.Center).Wrap().Children(func() {
		if coins > 0 {
			ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
				icon(c, iconTrophy).Size(10, 10).TextColor(t.Warning)
				ui.Textf(c, "%d", coins).FontSize(9.5).Bold().TextColor(t.Warning)
			})
		}
		if shields > 0 {
			ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
				icon(c, iconCheck).Size(10, 10).TextColor(accent)
				ui.Textf(c, "%d", shields).FontSize(9.5).Bold().TextColor(accent)
			})
		}
		if freezes > 0 {
			ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
				icon(c, iconClock).Size(10, 10).TextColor(t.Accent)
				ui.Textf(c, "%d", freezes).FontSize(9.5).Bold().TextColor(t.Accent)
			})
		}
	})
}

func questRewardText(coins, shields, freezes int) string {
	var parts []string
	if coins > 0 {
		parts = append(parts, fmt.Sprintf("%d 星币", coins))
	}
	if shields > 0 {
		parts = append(parts, fmt.Sprintf("%d 枚护盾", shields))
	}
	if freezes > 0 {
		parts = append(parts, fmt.Sprintf("%d 枚冻结", freezes))
	}
	if len(parts) == 0 {
		return "奖励"
	}
	return strings.Join(parts, "、")
}

func readyMomentumRewards(rewards []game.MomentumReward) int {
	count := 0
	for _, reward := range rewards {
		if reward.Ready {
			count++
		}
	}
	return count
}

func readyWeeklyRewards(rewards []game.WeeklyReward) int {
	count := 0
	for _, reward := range rewards {
		if reward.Ready {
			count++
		}
	}
	return count
}

func nextMomentumReward(rewards []game.MomentumReward) *game.MomentumReward {
	for i := range rewards {
		if !rewards[i].Claimed {
			return &rewards[i]
		}
	}
	return nil
}

func nextStreakMilestone(milestones []game.StreakMilestone) string {
	for _, milestone := range milestones {
		if !milestone.Claimed {
			return fmt.Sprintf("下一里程碑 %d 天：自动 +%d 星币", milestone.Days, milestone.Coins)
		}
	}
	return "连续里程碑已全部达成"
}
