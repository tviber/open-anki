package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"openanki/internal/render"
	"openanki/internal/store"
)

// Browse is the state of the card browser.
type Browse struct {
	Query    string
	Results  []store.NoteRow
	Selected int
	Detail   bool
	card     store.Card
	Loading  bool
	Total    int
	list     ui.ListState
	handle   ui.Handle
}

func (a *App) browserView(c *ui.Context, t *ui.Theme) {
	if a.compact {
		a.mobileBrowserView(c, t)
		return
	}
	ui.Column(c).Fill().Children(func() {
		a.browserHeader(c, t)
		ui.Box(c).Height(1).FillWidth().Background(t.Border)
		ui.Row(c).Grow(1).AlignItems(ui.Stretch).Children(func() {
			a.browserList(c, t)
			ui.Box(c).Width(1).FillHeight().Background(t.Border)
			a.browserPreview(c, t)
		})
	})
}

func (a *App) browserHeader(c *ui.Context, t *ui.Theme) {
	if a.compact {
		a.mobileBrowserHeader(c, t)
		return
	}
	ui.Row(c).Padding(18, 24, 14, 24).Gap(10).AlignItems(ui.Center).Children(func() {
		field := ui.SearchField(c, &a.browse.Query).Placeholder("搜索卡片、标签、牌组…").
			Grow(1).MaxWidth(560).Bind(&a.browse.handle)
		if a.searchFocus {
			field.Focus()
			a.searchFocus = false
		} else {
			ui.Spacer(c).Grow(1)
		}
		if field.Changed() {
			a.search()
		}
		if ui.PrimaryButton(c, "新建卡片").FontSize(12).Height(30).Clicked() {
			a.openEditorNew(a.deckPath)
		}
	})
}

func (a *App) browserList(c *ui.Context, t *ui.Theme) {
	list := &a.browse.list
	list.Selected = &a.browse.Selected
	list.Key = func(i int) any { return a.browse.Results[i].ID }
	list.Label = func(i int) string { return a.browse.Results[i].Title() }

	col := ui.Column(c).FillHeight()
	if a.compact {
		col.FillWidth()
	} else {
		col.Width(430)
	}
	col.Children(func() {
		el := ui.List(c, list, len(a.browse.Results)).Rows(func(row ui.ListRow) {
			a.browserRow(row, t)
		})
		if el.Changed() {
			a.selectNote(a.browse.Selected)
			if a.compact {
				a.browse.Detail = true
			}
		}
		if el.Submitted() {
			a.openEditorNote(a.browse.Results[a.browse.Selected].ID)
		}
	})
}

func (a *App) browserRow(row ui.ListRow, t *ui.Theme) {
	i := row.Index
	if i < 0 || i >= len(a.browse.Results) {
		return
	}
	n := a.browse.Results[i]
	c := row.Context

	// The list paints its own choice, so the row's text follows it.
	chosen := row.Selected()
	titleColor := t.Text
	metaColor := t.TextMuted
	if chosen {
		titleColor = t.AccentText
		metaColor = t.AccentText.Alpha(0.78)
	}
	deckPath := strings.ReplaceAll(n.DeckPath, "::", " › ")

	if a.compact {
		a.mobileBrowserRow(row, t, n, deckPath, titleColor, metaColor)
		return
	}

	padY, padX := float32(9), float32(14)
	titleSize, metaSize := float32(12.5), float32(10.5)
	ui.Column(c).Padding(padY, padX, padY, padX).Gap(3).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			title := n.Title()
			if title == "" {
				title = "（无标题）"
			}
			ui.Text(c, title).FontSize(titleSize).NoWrap().MaxLines(1).TextColor(titleColor)
			ui.Spacer(c)
			if n.New > 0 {
				label := fmt.Sprintf("%d 新", n.New)
				if chosen {
					ui.Text(c, label).FontSize(9.5).TextColor(metaColor)
				} else {
					a.pill(c, t, label, t.Accent)
				}
			}
			if n.Due > 0 {
				label := fmt.Sprintf("%d 到期", n.Due)
				if chosen {
					ui.Text(c, label).FontSize(9.5).TextColor(metaColor)
				} else {
					a.pill(c, t, label, t.Warning)
				}
			}
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, deckPath).FontSize(metaSize).TextColor(metaColor).NoWrap().MaxLines(1)
			if len(n.Tags) > 0 {
				ui.Text(c, "·").FontSize(metaSize).TextColor(metaColor)
				ui.Text(c, strings.Join(n.Tags, " ")).FontSize(metaSize).TextColor(metaColor).
					NoWrap().MaxLines(1)
			}
			ui.Spacer(c)
			if n.Model == render.Cloze {
				ui.Text(c, "挖空").FontSize(metaSize - 1).TextColor(metaColor)
			}
		})
	})
}

func (a *App) pill(c *ui.Context, t *ui.Theme, label string, color ui.Color) {
	ui.Text(c, label).FontSize(9.5).TextColor(color).
		Padding(1, 6).Radius(999).Background(color.Alpha(0.10))
}

func (a *App) browserPreview(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		if len(a.browse.Results) == 0 {
			a.emptyState(c, t, "还没有卡片", "用「新建卡片」写下第一张，或者导入一份 JSON / Markdown。")
			return
		}
		n := a.browse.Results[a.browse.Selected]

		ui.Row(c).Padding(14, 22, 12, 22).Gap(8).AlignItems(ui.Center).Children(func() {
			side := a.pref.BrowserSide
			if ui.Segmented(c, &side, "问题", "答案").Label("卡片面").Changed() {
				a.pref.BrowserSide = side
				a.savePrefsQuiet()
				a.pushCard(false)
			}
			ui.Spacer(c)
			a.pill(c, t, fmt.Sprintf("%d 张卡", n.Cards), t.TextMuted)
			if ui.Button(c, "编辑").FontSize(11.5).Clicked() {
				a.openEditorNote(n.ID)
			}
			if ui.Button(c, "删除").FontSize(11.5).Clicked() {
				a.confirmDelete = n.ID
			}
		})

		ui.Box(c).Grow(1).FillWidth().Padding(0, 22, 18, 22).Children(func() {
			if a.cardView != nil {
				ui.WebView(c, a.cardView).Fill()
			}
		})

		if a.confirmDelete != "" {
			a.deleteBar(c, t)
		}
	})
}

func (a *App) deleteBar(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Padding(12, 22, 12, 22).Gap(10).AlignItems(ui.Center).
		Background(t.Danger.Alpha(0.08)).Children(func() {
		ui.Text(c, "删除这张卡片？这一操作不可撤销。").FontSize(11.5).TextColor(t.Text)
		ui.Spacer(c)
		if ui.Button(c, "取消").FontSize(11.5).Clicked() {
			a.confirmDelete = ""
		}
		if ui.Button(c, "删除").FontSize(11.5).Clicked() {
			a.deleteNote(a.confirmDelete)
			a.confirmDelete = ""
		}
	})
}

func (a *App) emptyState(c *ui.Context, t *ui.Theme, title, body string) {
	pad := float32(40)
	if a.compact {
		pad = 24
	}
	ui.Column(c).Fill().Center().Gap(6).Padding(pad).Children(func() {
		ui.Text(c, title).FontSize(15).Bold().TextColor(t.Text)
		ui.Text(c, body).FontSize(12).TextColor(t.TextMuted).TextAlign(ui.Center).MaxWidth(360)
	})
}

// search runs the query in the browser's field.
func (a *App) search() {
	q := store.ParseQuery(a.browse.Query)
	q.Limit = 500
	rows, err := a.db.Notes(a.ctx, q)
	if err != nil {
		a.message = err.Error()
		return
	}
	a.browse.Results = rows
	a.browse.Total = len(rows)
	if a.browse.Selected >= len(rows) {
		a.browse.Selected = len(rows) - 1
	}
	if a.browse.Selected < 0 && len(rows) > 0 {
		a.browse.Selected = 0
	}
	a.selectNote(a.browse.Selected)
}

func (a *App) selectNote(i int) {
	if i < 0 || i >= len(a.browse.Results) {
		return
	}
	row := a.browse.Results[i]
	cards, err := a.db.CardsOfNote(a.ctx, row.ID)
	if err == nil && len(cards) > 0 {
		a.browse.card = cards[0]
	}
	a.pushCard(false)
}

func (a *App) deleteNote(id string) {
	if id == "" {
		return
	}
	if err := a.db.DeleteNote(a.ctx, id); err != nil {
		a.message = err.Error()
		return
	}
	a.refresh(a.ctx)
	a.browse.Detail = false
	a.confirmDelete = ""
	a.search()
	a.pushCard(false)
}
