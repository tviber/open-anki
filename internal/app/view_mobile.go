package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"

	"openanki/internal/store"
)

// compactFrame is the phone shell: one full-width screen over a bottom bar.
// The screen owns its heading and primary action; the shell adds no second
// title or decorative chrome.
func (a *App) compactFrame(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Fill().Background(t.Background).Children(func() {
		ui.Column(c).Grow(1).Basis(0).FillWidth().Children(func() {
			a.content(c, t)
		})
		a.mobileBar(c, t)
	})
}

type mobileTab struct {
	label string
	icon  *ui.SVG
}

var mobileTabs = []mobileTab{
	{"学习", iconBook},
	{"浏览", iconLayers},
	{"生成", iconSparkle},
	{"统计", iconChart},
	{"设置", iconGear},
}

// mobileBar keeps the five daily destinations within one thumb's reach. It
// draws the same icon set as the rest of the app, never text glyphs.
func (a *App) mobileBar(c *ui.Context, t *ui.Theme) {
	_, _, bottom, _ := c.SafeArea()
	bar := ui.Row(c).FillWidth().Background(t.Surface).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Shrink(0).
		Padding(0, 0, bottom, 0).Margin(0, 0, -bottom, 0).
		Role(ui.RoleTabList)
	if bottom > mobileKeyboardInset {
		bar.Hidden(true)
		return
	}
	selected := mobileTabIndex(a.route)
	bar.Children(func() {
		for i, tab := range mobileTabs {
			i, tab := i, tab
			active := i == selected
			color := t.TextMuted
			if active {
				color = t.Accent
			}
			item := ui.Column(c).Key(i).Grow(1).Basis(0).Height(mobileTabHeight).
				AlignItems(ui.Center).Justify(ui.Center).Gap(2).
				Cursor(ui.CursorPointer).Role(ui.RoleTab).Label(tab.label).Checked(active)
			item.Children(func() {
				icon(c, tab.icon).Size(18, 18).TextColor(color)
				ui.Text(c, tab.label).FontSize(10).TextColor(color).NoWrap().MaxLines(1)
			})
			if item.Clicked() {
				switch {
				case a.route == RouteQuest && i == 0:
					a.setRoute(RouteStudy)
				case a.route == RouteBrowse && a.browse.Detail && i == 1:
					a.browse.Detail = false
					a.confirmDelete = ""
				case !active:
					a.setRoute(mobileTabRoute(i))
				}
			}
		}
	})
}

// deckSheetView is the phone's deck switcher. It lists the whole tree flat:
// one tap studies a deck, while the tree in the desktop sidebar stays folded
// for browsing many decks at once.
func (a *App) deckSheetView(c *ui.Context, t *ui.Theme) {
	mobile.Sheet(c, &a.deckOpen, mobile.SheetOptions{
		Detents: []float32{0.52, 0.92},
		Label:   "选择牌组",
	}, func() {
		ui.Row(c).Height(48).Padding(0, mobileGutter).Gap(8).
			AlignItems(ui.Center).Children(func() {
			ui.Text(c, "牌组").FontSize(17).Bold()
			ui.Spacer(c)
			close := ui.ButtonBase(c).Label("关闭").Size(mobileTouch, mobileTouch).Radius(8)
			close.Children(func() { icon(c, iconClose).Size(16, 16).TextColor(t.TextMuted) })
			if close.Clicked() {
				a.deckOpen = false
			}
		})
		ui.Box(c).Height(1).FillWidth().Background(t.Border)
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(6, 8, 20, 8).Children(func() {
				if len(a.decks) == 0 {
					ui.Column(c).Padding(20, mobileGutter).Gap(4).Children(func() {
						ui.Text(c, "还没有牌组").FontSize(14).Bold()
						ui.Text(c, "先在浏览页新建一张卡片。").FontSize(12).TextColor(t.TextMuted)
					})
					return
				}
				var walk func(path string, depth int)
				walk = func(path string, depth int) {
					for _, d := range a.children(path) {
						a.deckSheetRow(c, t, d, depth)
						walk(d.Path, depth+1)
					}
				}
				for _, d := range a.roots() {
					a.deckSheetRow(c, t, d, 0)
					walk(d.Path, 1)
				}
			})
		})
	})
}

func (a *App) deckSheetRow(c *ui.Context, t *ui.Theme, d *store.Deck, depth int) {
	selected := a.deckPath == d.Path
	ready := a.counts[d.Path].Ready()
	row := ui.Row(c).Height(48).Radius(9).Padding(0, 12).Gap(10).
		MarginStart(float32(depth) * 16).AlignItems(ui.Center).Cursor(ui.CursorPointer)
	if selected {
		row.Background(t.Accent.Alpha(0.10))
	} else if row.Hovered() {
		row.Background(t.Text.Alpha(0.05))
	}
	row.Children(func() {
		icon(c, iconFolder).Size(16, 16).TextColor(t.TextMuted)
		ui.Text(c, d.Name).FontSize(14).TextColor(t.Text).NoWrap().MaxLines(1)
		ui.Spacer(c)
		if ready > 0 {
			ui.Textf(c, "%d", ready).FontSize(11).TextColor(t.TextMuted)
		}
		if selected {
			icon(c, iconCheck).Size(15, 15).TextColor(t.Accent)
		}
	})
	if row.Clicked() {
		a.deckOpen = false
		a.openDeck(d.Path)
	}
}
