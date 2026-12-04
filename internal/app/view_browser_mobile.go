package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"openanki/internal/store"
)

// mobileBrowserView is a two-level browser: the list is the index, and a
// note opens as its own screen. A phone never shows the desktop split pane.
func (a *App) mobileBrowserView(c *ui.Context, t *ui.Theme) {
	if a.browse.Detail {
		a.mobileBrowserDetail(c, t)
		return
	}
	ui.Column(c).Fill().Children(func() {
		a.mobileBrowserHeader(c, t)
		ui.Box(c).Height(1).FillWidth().Background(t.Border)
		ui.Box(c).Grow(1).FillWidth().Children(func() {
			a.mobileBrowserList(c, t)
		})
	})
}

func (a *App) mobileBrowserHeader(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Padding(10, mobileGutter, 8, mobileGutter).Gap(8).
		AlignItems(ui.Center).Children(func() {
		field := ui.SearchField(c, &a.browse.Query).
			Placeholder("搜索卡片、标签、牌组").Grow(1).Height(mobileTouch).
			Bind(&a.browse.handle)
		if a.searchFocus {
			field.Focus()
			a.searchFocus = false
		}
		if field.Changed() {
			a.browse.Detail = false
			a.search()
		}
		add := ui.PrimaryButton(c, "新建").Height(mobileTouch).FontSize(12).Width(64)
		if add.Clicked() {
			a.openEditorNew(a.deckPath)
		}
	})
}

// mobileBrowserRow is the phone's compact index row. The title and metadata
// get separate lines so that a long prompt cannot push the due counts out of
// the row.
func (a *App) mobileBrowserRow(row ui.ListRow, t *ui.Theme, n store.NoteRow, deckPath string, titleColor, metaColor ui.Color) {
	c := row.Context
	title := n.Title()
	if title == "" {
		title = "（无标题）"
	}
	ui.Column(c).Padding(12, mobileGutter, 12, mobileGutter).Gap(4).Children(func() {
		ui.Box(c).FillWidth().Clip().Children(func() {
			ui.Text(c, title).FillWidth().FontSize(14).SingleLine().TextColor(titleColor)
		})
		ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
			ui.Text(c, deckPath).FontSize(12).TextColor(metaColor).
				Grow(1).Basis(0).MinWidth(0).SingleLine()
			if n.New > 0 {
				ui.Textf(c, "%d 新", n.New).FontSize(10.5).TextColor(metaColor).
					NoWrap().MaxLines(1)
			}
			if n.Due > 0 {
				ui.Textf(c, "%d 到期", n.Due).FontSize(10.5).TextColor(metaColor).
					NoWrap().MaxLines(1)
			}
		})
	})
}

func (a *App) mobileBrowserList(c *ui.Context, t *ui.Theme) {
	// The list is navigation, not a selection: clearing the choice each time
	// the list shows makes a tap on any row, including the first, open it.
	if !a.browse.Detail {
		a.browse.Selected = -1
	}
	a.browserList(c, t)
}

func (a *App) mobileBrowserDetail(c *ui.Context, t *ui.Theme) {
	if a.browse.Selected < 0 || a.browse.Selected >= len(a.browse.Results) {
		a.browse.Detail = false
		ui.Column(c).Fill().Center().Children(func() {
			ui.Text(c, "没有选中的卡片").FontSize(14).TextColor(t.TextMuted)
		})
		return
	}
	n := a.browse.Results[a.browse.Selected]
	title := n.Title()
	if title == "" {
		title = "无标题"
	}

	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Padding(4, mobileGutter, 4, mobileGutter).Gap(4).
			AlignItems(ui.Center).Children(func() {
			back := mobileIconButton(c, t, "返回列表")
			back.Children(func() {
				icon(c, iconArrow).Size(18, 18).TextColor(t.TextMuted).Rotate(180)
			})
			if back.Clicked() {
				a.browse.Detail = false
				a.confirmDelete = ""
			}

			ui.Column(c).Grow(1).Basis(0).Shrink(1).MinWidth(0).Gap(1).Children(func() {
				ui.Box(c).FillWidth().Clip().Children(func() {
					ui.Text(c, title).FillWidth().FontSize(16).Bold().TextColor(t.Text).SingleLine()
				})
				ui.Box(c).FillWidth().Clip().Children(func() {
					ui.Text(c, n.DeckPath).FillWidth().FontSize(11).TextColor(t.TextMuted).SingleLine()
				})
			})

			edit := mobileIconButton(c, t, "编辑卡片")
			edit.Children(func() {
				icon(c, iconPencil).Size(18, 18).TextColor(t.TextMuted)
			})
			if edit.Clicked() {
				a.openEditorNote(n.ID)
			}

			more := mobileIconButton(c, t, "更多操作")
			more.Children(func() {
				icon(c, iconMore).Size(18, 18).TextColor(t.TextMuted)
			})
			more.PopoverMenuButton(func(m *ui.Menu) {
				if m.Item("删除卡片").Chosen() {
					a.confirmDelete = n.ID
				}
			})
		})

		ui.Row(c).Padding(2, mobileGutter, 6, mobileGutter).Gap(8).
			AlignItems(ui.Center).Children(func() {
			side := a.pref.BrowserSide
			if ui.Segmented(c, &side, "问题", "答案").
				Height(mobileSegmentedHeight).Label("卡片面").Changed() {
				a.pref.BrowserSide = side
				a.savePrefsQuiet()
				a.pushCard(false)
			}
			ui.Spacer(c)
			a.pill(c, t, fmt.Sprintf("%d 张卡", n.Cards), t.TextMuted)
		})

		ui.Box(c).Grow(1).FillWidth().Padding(0, mobileGutter, 10, mobileGutter).Children(func() {
			if a.cardView != nil {
				ui.WebView(c, a.cardView).Fill().Radius(mobileRadius).Border(1, t.Border)
				return
			}
			ui.Box(c).Fill().Radius(mobileRadius).Border(1, t.Border).
				Center().Children(func() {
				ui.Text(c, "卡片").FontSize(11).TextColor(t.TextMuted)
			})
		})

		if a.confirmDelete != "" {
			a.mobileDeleteBar(c, t)
		}
	})
}

func (a *App) mobileDeleteBar(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Padding(10, mobileGutter, 10, mobileGutter).Gap(8).
		AlignItems(ui.Center).Background(t.Danger.Alpha(0.08)).Children(func() {
		ui.Text(c, "删除这张卡片？").FontSize(12).TextColor(t.Text).Grow(1)
		if ui.Button(c, "取消").FontSize(12).Height(mobileTouch).Clicked() {
			a.confirmDelete = ""
		}
		if ui.Button(c, "删除").FontSize(12).Height(mobileTouch).Clicked() {
			id := a.confirmDelete
			a.confirmDelete = ""
			a.deleteNote(id)
		}
	})
}
