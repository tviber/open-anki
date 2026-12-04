package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"openanki/internal/fsrs"
	"openanki/internal/sched"
	"openanki/internal/store"
)

// reviewView is the screen the app is built around: one card at a time, four
// ways to answer it, and nothing else competing for attention.
func (a *App) reviewView(c *ui.Context, t *ui.Theme) {
	deck := a.deckByPath(a.deckPath)

	ui.Column(c).Fill().Children(func() {
		a.reviewHeader(c, t, deck)
		ui.Column(c).Grow(1).FillWidth().AlignItems(ui.Center).
			Padding(16, 26, 18, 26).Gap(10).Children(func() {
			a.reviewBody(c, t)
			a.reviewAIBar(c, t)
			a.reviewFooter(c, t)
		})
	})
}

func (a *App) reviewHeader(c *ui.Context, t *ui.Theme, deck *store.Deck) {
	title := "今天"
	crumb := "全部卡片"
	if deck != nil {
		title = deck.Name
		// A root deck's path is its own name: repeating it above the title
		// reads like a mistake.
		if segs := deck.Segments(); len(segs) > 1 {
			crumb = strings.Join(segs, "  ›  ")
		} else {
			crumb = ""
		}
	}

	ui.Column(c).Padding(16, 26, 10, 26).Gap(2).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Height(24).Children(func() {
			ui.Text(c, crumb).FontSize(11).TextColor(t.TextMuted).NoWrap().MaxLines(1)
			ui.Spacer(c)
			if card, ok := a.sess.current(); ok {
				if ui.Button(c, "编辑").FontSize(11).Height(24).Padding(0, 10).Clicked() {
					a.openEditorNote(card.Note)
				}
			}
			a.reviewMenu(c, t)
		})
		ui.Row(c).AlignItems(ui.Center).Gap(10).Height(30).Children(func() {
			ui.Text(c, title).FontSize(19).Bold().TextColor(t.Text).NoWrap().MaxLines(1)
			ui.Spacer(c)
			a.reviewCounts(c, t)
		})
	})

	// The round's progress is the divider under the header: a line that fills
	// as the round goes on.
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

func (a *App) reviewCounts(c *ui.Context, t *ui.Theme) {
	if len(a.sess.Cards) == 0 {
		return
	}
	ui.Textf(c, "%d / %d", a.sess.Index, len(a.sess.Cards)).FontSize(11).TextColor(t.TextMuted)
	if a.sess.Again > 0 {
		ui.Textf(c, "%d 需重来", a.sess.Again).FontSize(11).TextColor(t.Danger)
	}
}

func (a *App) reviewMenu(c *ui.Context, t *ui.Theme) {
	ui.MenuButton(c, "⋯", func(m *ui.Menu) {
		if m.Item("回到今日").Chosen() {
			a.openDeck(a.deckPath)
		}
		if m.Item("重新开始这一轮").Chosen() {
			a.sess.Index = 0
			a.sess.Revealed = false
			a.sess.Undo = nil
			a.sess.Answered = 0
			a.sess.Again = 0
			a.pushCard(false)
		}
		m.Separator()
		if m.Item("把本牌组推后一天").Chosen() {
			a.postpone()
		}
		if m.Item("在浏览器中打开").Chosen() {
			a.browse.Query = "deck:" + a.deckPath
			a.setRoute(RouteBrowse)
			a.search()
		}
	}).FontSize(12)
}

func (a *App) reviewBody(c *ui.Context, t *ui.Theme) {
	ui.Box(c).Grow(1).FillWidth().MaxWidth(900).Children(func() {
		if a.cardView != nil {
			ui.WebView(c, a.cardView).Fill().Radius(12).Border(1, t.Border)
			return
		}
		// Without a window, as in a snapshot test, the area shows as a frame
		// so that the layout around it can be judged.
		ui.Box(c).Fill().Radius(12).Border(1, t.Border).Center().Children(func() {
			ui.Text(c, "卡片").FontSize(11).TextColor(t.TextMuted)
		})
	})
}

func (a *App) reviewFooter(c *ui.Context, t *ui.Theme) {
	ui.Column(c).FillWidth().MaxWidth(900).Gap(8).Children(func() {
		if a.sess.done() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.PrimaryButton(c, "再来一轮").Grow(1).Height(44).FontSize(13.5).
					OnClick(func() { a.loadSession() })
			})
			a.hintRow(c, t)
			return
		}
		if len(a.sess.Cards) == 0 {
			a.hintRow(c, t)
			return
		}
		if a.sess.Revealed {
			ui.Row(c).Gap(10).AlignItems(ui.Stretch).Children(func() {
				waits := a.preview()
				a.ratingButton(c, t, "重来", fsrs.Again, waits[0], t.Danger, "1")
				a.ratingButton(c, t, "困难", fsrs.Hard, waits[1], t.Warning, "2")
				a.ratingButton(c, t, "良好", fsrs.Good, waits[2], t.Accent, "3")
				a.ratingButton(c, t, "简单", fsrs.Easy, waits[3], t.Success, "4")
			})
		} else {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				if len(a.sess.Undo) > 0 {
					if ui.Button(c, "撤销").FontSize(12).Height(44).Padding(0, 18).Clicked() {
						a.undo()
					}
				}
				ui.PrimaryButton(c, "显示答案").Grow(1).Height(44).FontSize(13.5).
					OnClick(func() { a.flip() })
			})
		}
		if a.pref.ShowHints {
			a.hintRow(c, t)
		}
	})
}

func (a *App) ratingButton(c *ui.Context, t *ui.Theme, label string, r fsrs.Rating, wait time.Duration, color ui.Color, key string) {
	box := ui.Box(c).Grow(1).Height(54).Radius(10).
		Border(1, color.Alpha(0.26)).Background(color.Alpha(0.07)).
		TabStop(false).Cursor(ui.CursorPointer)
	if box.Hovered() {
		box.Background(color.Alpha(0.14)).Border(1, color.Alpha(0.40))
	}
	box.Children(func() {
		ui.Column(c).Fill().Center().Gap(1).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, label).FontSize(12.5).Bold().TextColor(color)
				ui.Text(c, key).FontSize(9).TextColor(color.Alpha(0.5))
			})
			ui.Text(c, sched.FormatInterval(wait)).FontSize(10.5).TextColor(t.TextMuted)
		})
	})
	if box.Clicked() {
		a.grade(r)
	}
}

func (a *App) hintRow(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
		hint := func(keys, what string) {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				ui.Text(c, keys).FontSize(9.5).TextColor(t.TextMuted).
					Padding(1, 5).Radius(4).Border(1, t.Border)
				ui.Text(c, what).FontSize(10.5).TextColor(t.TextMuted)
			})
		}
		if a.sess.Revealed {
			hint("1–4", "评分")
			hint("U", "撤销")
		} else {
			hint("空格", "显示答案")
		}
		hint("E", "编辑")
		ui.Spacer(c)
		a.messageText(c, t)
	})
}

func (a *App) messageText(c *ui.Context, t *ui.Theme) {
	if a.message == "" {
		return
	}
	ui.Text(c, a.message).FontSize(10.5).TextColor(t.TextMuted).NoWrap().MaxLines(1)
}

// postpone pushes the current deck's due cards to tomorrow.
func (a *App) postpone() {
	path := a.deckPath
	win := a.Win
	q := trimDeck(path)
	go func() {
		n, err := a.db.PostponeDeck(a.ctx, q, time.Now())
		win.Update(func() {
			if err != nil {
				a.message = err.Error()
				return
			}
			a.message = fmt.Sprintf("已把 %d 张卡片推后一天", n)
			a.loadSession()
			a.refreshCounts()
		})
	}()
}

// trimDeck keeps a deck path that can be empty.
func trimDeck(path string) string { return strings.TrimSpace(path) }
