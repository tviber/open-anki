package app

import (
	"github.com/egoist/mygo/ui"

	"openanki/internal/fsrs"
)

// mobileIconButton gives a single SVG icon the same square touch target
// everywhere on a phone. The label is for assistive technology; the button
// itself stays visually quiet until it is hovered or pressed.
func mobileIconButton(c *ui.Context, t *ui.Theme, label string) ui.Element {
	button := ui.ButtonBase(c).Label(label).Size(mobileTouch, mobileTouch).
		Radius(9).Shrink(0).Role(ui.RoleButton)
	if button.Hovered() {
		button.Background(t.Text.Alpha(0.06))
	}
	return button
}

// reviewHeaderCompact is the phone's study heading: the deck itself is the
// switcher, while edit and the overflow menu stay in one thumb's reach.
func (a *App) reviewHeaderCompact(c *ui.Context, t *ui.Theme, title string) {
	ui.Column(c).Padding(8, mobileGutter, 6, mobileGutter).Gap(2).Children(func() {
		ui.Row(c).Height(mobileTouch).Gap(4).AlignItems(ui.Center).Children(func() {
			deck := ui.ButtonBase(c).Label("切换牌组").Height(mobileTouch).Grow(1).Shrink(1).
				Radius(9).Padding(0, 8).Gap(7)
			if deck.Hovered() {
				deck.Background(t.Text.Alpha(0.05))
			}
			deck.Children(func() {
				icon(c, iconBook).Size(16, 16).TextColor(t.TextMuted)
				ui.Box(c).Grow(1).Basis(0).MinWidth(0).Clip().Children(func() {
					ui.Text(c, title).FillWidth().FontSize(18).Bold().TextColor(t.Text).SingleLine()
				})
				icon(c, iconChevron).Size(12, 12).TextColor(t.TextMuted).Rotate(90)
			})
			if deck.Clicked() {
				a.deckOpen = true
			}

			if card, ok := a.sess.current(); ok {
				edit := mobileIconButton(c, t, "编辑卡片")
				edit.Children(func() {
					icon(c, iconPencil).Size(18, 18).TextColor(t.TextMuted)
				})
				if edit.Clicked() {
					a.openEditorNote(card.Note)
				}
			}
			a.reviewMenu(c, t)
		})

		ui.Row(c).Height(22).Gap(8).AlignItems(ui.Center).Children(func() {
			a.reviewCountsCompact(c, t)
		})
	})

	fraction := 0.0
	if total := len(a.sess.Cards); total > 0 {
		fraction = float64(a.sess.Index) / float64(total)
	}
	ui.Box(c).Height(2).FillWidth().Background(t.Border).Children(func() {
		if fraction > 0 {
			ui.Box(c).Height(2).WidthPercent(float32(fraction * 100)).Background(t.Accent)
		}
	})
}

// reviewCountsCompact is the small line under the deck switcher. It keeps the
// round, level and combo visible without letting any one of them crowd the
// title.
func (a *App) reviewCountsCompact(c *ui.Context, t *ui.Theme) {
	if len(a.sess.Cards) == 0 {
		return
	}
	ui.Textf(c, "%d / %d", a.sess.Index, len(a.sess.Cards)).FontSize(10.5).
		TextColor(t.TextMuted).NoWrap()
	if a.game != nil {
		ui.Textf(c, "Lv.%d", a.game.Level().Level).FontSize(10.5).Bold().
			TextColor(t.Accent).NoWrap()
		if n := a.game.ClaimableCount(); n > 0 {
			ui.Textf(c, "领%d", n).FontSize(9.5).Bold().TextColor(t.Warning).NoWrap()
		}
		wateringColor := t.Accent
		if wateringFever(a.sess.Watering) {
			wateringColor = t.Warning
		}
		ui.Textf(c, "浇灌 %d", a.sess.Watering).FontSize(10.5).Bold().
			TextColor(wateringColor).NoWrap()
		ui.Textf(c, "回忆 %d", a.game.Profile.Combo).FontSize(10.5).
			TextColor(t.Accent).NoWrap()
		if wateringFever(a.sess.Watering) {
			ui.Text(c, "FEVER").FontSize(10.5).Bold().TextColor(t.Warning).NoWrap()
		}
	}
	if a.sess.Again > 0 {
		ui.Textf(c, "%d 次重来", a.sess.Again).FontSize(10.5).TextColor(t.Danger).NoWrap()
	}
}

// reviewFooterCompact keeps the card as the focus: one optional undo button,
// one wide reveal action, then four equally tappable answers on the back.
func (a *App) reviewFooterCompact(c *ui.Context, t *ui.Theme) {
	ui.Column(c).FillWidth().Gap(8).Children(func() {
		if !a.sess.done() && len(a.sess.Cards) > 0 {
			a.studyQuestStripCompact(c, t)
		}
		a.reviewBloomStrip(c, t)
		if a.sess.done() {
			ui.PrimaryButton(c, "再来一轮").FillWidth().Height(52).FontSize(13.5).
				OnClick(func() { a.loadSession() })
			a.messageText(c, t)
			return
		}
		if len(a.sess.Cards) == 0 {
			a.messageText(c, t)
			return
		}
		if a.sess.Revealed {
			waits := a.preview()
			ui.Row(c).Gap(8).AlignItems(ui.Stretch).Children(func() {
				a.ratingButton(c, t, "重来", fsrs.Again, waits[0], t.Danger, "1")
				a.ratingButton(c, t, "困难", fsrs.Hard, waits[1], t.Warning, "2")
				a.ratingButton(c, t, "良好", fsrs.Good, waits[2], t.Accent, "3")
				a.ratingButton(c, t, "简单", fsrs.Easy, waits[3], t.Success, "4")
			})
		} else {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if len(a.sess.Undo) > 0 {
					undo := ui.ButtonBase(c).Label("撤销上一张").Size(52, 52).Radius(mobileRadius).
						Border(1, t.Border).Background(t.Background)
					undo.Children(func() {
						icon(c, iconUndo).Size(18, 18).TextColor(t.TextMuted)
					})
					if undo.Clicked() {
						a.undo()
					}
				}
				ui.PrimaryButton(c, "显示答案").Grow(1).Height(52).FontSize(14).
					OnClick(func() { a.flip() })
			})
		}
		a.messageText(c, t)
	})
}

// studyQuestStripCompact keeps the same next-unlock cue as the desktop strip
// without trying to fit the reward's name into a phone's width.
func (a *App) studyQuestStripCompact(c *ui.Context, t *ui.Theme) {
	if a.game == nil {
		return
	}
	lv := a.game.Level()
	row := ui.Row(c).Height(mobileTouch).FillWidth().Gap(7).Padding(0, 10).Radius(8).
		Border(1, t.Accent.Alpha(0.11)).Background(t.Accent.Alpha(0.04)).
		AlignItems(ui.Center).Cursor(ui.CursorPointer)
	if row.Hovered() {
		row.Background(t.Accent.Alpha(0.075)).Border(1, t.Accent.Alpha(0.20))
	}
	row.Children(func() {
		ui.Textf(c, "Lv.%d %s", lv.Level, questLevelTitle(lv.Level)).FontSize(10).Bold().
			TextColor(t.Accent).NoWrap().MaxLines(1)
		ui.Box(c).Grow(1).Height(4).Radius(2).Background(t.Text.Alpha(0.07)).Children(func() {
			if lv.Percent > 0 {
				ui.Box(c).Height(4).WidthPercent(lv.Percent).Radius(2).Background(t.Warning)
			}
		})
		ui.Textf(c, "%d XP", lv.XPToNext).FontSize(9.5).TextColor(t.TextMuted).
			NoWrap().MaxLines(1)
		if n := a.game.ClaimableCount(); n > 0 {
			ui.Textf(c, "%d 待领", n).FontSize(9.5).Bold().TextColor(t.Warning).
				NoWrap().MaxLines(1)
		}
	})
	if row.Clicked() {
		a.setRoute(RouteQuest)
	}
}
