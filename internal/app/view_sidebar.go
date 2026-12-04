package app

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"openanki/internal/store"
)

const sidebarWidth = 252

// sidebar draws the deck tree and the way to the other screens.
func (a *App) sidebar(c *ui.Context, t *ui.Theme) {
	bg := t.Background.MixOklab(t.Text, 0.026)
	if t.Dark {
		bg = t.Background.MixOklab(ui.RGB(255, 255, 255), 0.032)
	}

	ui.Column(c).Width(sidebarWidth).FillHeight().Background(bg).
		BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {

		ui.Row(c).Padding(18, 16, 12, 16).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(24, 24).Radius(7).Background(t.Accent).Center().Children(func() {
				ui.Text(c, "C").FontSize(13).Bold().TextColor(t.AccentText)
			})
			ui.Column(c).Gap(0).Children(func() {
				ui.Text(c, "Cadence").FontSize(13.5).Bold()
				ui.Text(c, "闪卡 · 间隔重复").FontSize(10).TextColor(t.TextMuted)
			})
		})

		a.todayCard(c, t)
		a.questHudCard(c, t)

		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(6, 10, 12, 10).Gap(1).Children(func() {
				a.deckSection(c, t)
				a.toolSection(c, t)
				a.tagSection(c, t)
			})
		})

		a.sidebarFooter(c, t)
	})
}

// todayCard is the day's progress, the first thing the sidebar says.
func (a *App) todayCard(c *ui.Context, t *ui.Theme) {
	today := a.stats.Today
	goal := a.pref.DailyGoal
	if goal < 1 {
		goal = 60
	}
	progress := float64(today.Reviews) / float64(goal)
	if progress > 1 {
		progress = 1
	}
	ready := a.totalReady()

	ui.Column(c).Margin(12, 12, 6, 12).Padding(11, 12).Radius(10).
		Background(t.Background).Border(1, t.Border).Gap(7).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "今日").FontSize(10).Bold().TextColor(t.TextMuted)
			ui.Spacer(c)
			if today.Streak > 1 {
				ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
					icon(c, iconFlame).FontSize(10).TextColor(t.Warning)
					ui.Textf(c, "%d", today.Streak).FontSize(10).TextColor(t.Warning)
				})
			}
		})
		ui.Row(c).AlignItems(ui.Baseline).Gap(4).Children(func() {
			ui.Textf(c, "%d", today.Reviews).FontSize(20).Bold().TextColor(t.Text)
			ui.Textf(c, "/ %d 张", goal).FontSize(10.5).TextColor(t.TextMuted)
			ui.Spacer(c)
			if ready > 0 {
				ui.Textf(c, "待复习 %d", ready).FontSize(10).TextColor(t.Accent)
			} else {
				ui.Text(c, "已清空").FontSize(10).TextColor(t.TextMuted)
			}
		})
		ui.Box(c).Height(3).FillWidth().Radius(2).Background(t.Text.Alpha(0.07)).Children(func() {
			if progress > 0 {
				ui.Box(c).Height(3).WidthPercent(float32(progress * 100)).Radius(2).Background(t.Accent)
			}
		})
	})
}

func (a *App) deckSection(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Height(24).Padding(4, 6, 3, 6).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "牌组").FontSize(10).Bold().TextColor(t.TextMuted)
		ui.Spacer(c)
		add := ui.ButtonBase(c).Label("新建").Size(24, 24).Radius(6)
		add.Children(func() { icon(c, iconPlus).Size(13, 13).TextColor(t.TextMuted) })
		add.PopoverMenuButton(func(m *ui.Menu) {
			if m.Item("新建卡片…").Chosen() {
				a.openEditorNew(a.deckPath)
			}
			if m.Item("新建牌组…").Chosen() {
				a.openDeckDialog("", a.deckPath)
			}
		})
	})
	for _, d := range a.roots() {
		a.deckNode(c, t, d, 0)
	}
}

func (a *App) roots() []*store.Deck {
	byPath := map[string]*store.Deck{}
	for _, d := range a.decks {
		byPath[d.Path] = d
	}
	var out []*store.Deck
	for _, d := range a.decks {
		if _, ok := byPath[d.Parent]; d.Parent == "" || !ok {
			out = append(out, d)
		}
	}
	return out
}

func (a *App) children(path string) []*store.Deck {
	var out []*store.Deck
	for _, d := range a.decks {
		if d.Parent == path {
			out = append(out, d)
		}
	}
	return out
}

func (a *App) isCollapsed(path string) bool {
	for _, p := range strings.Split(a.collapsedRaw, "\x00") {
		if p == path {
			return true
		}
	}
	return false
}

func (a *App) toggleCollapsed(path string) {
	folded := map[string]bool{}
	for _, p := range strings.Split(a.collapsedRaw, "\x00") {
		if p != "" {
			folded[p] = true
		}
	}
	if folded[path] {
		delete(folded, path)
	} else {
		folded[path] = true
	}
	kept := make([]string, 0, len(folded))
	for p := range folded {
		kept = append(kept, p)
	}
	sort.Strings(kept)
	a.collapsedRaw = strings.Join(kept, "\x00")
}

func (a *App) deckNode(c *ui.Context, t *ui.Theme, d *store.Deck, depth int) {
	counts := a.counts[d.Path]
	selected := a.route == RouteStudy && a.deckPath == d.Path
	kids := a.children(d.Path)

	var chevron ui.Element
	row := ui.Row(c.Key("deck-"+d.ID)).Height(27).Radius(7).Padding(0, 5).Gap(3).
		AlignItems(ui.Center).MarginStart(float32(depth) * 12).Cursor(ui.CursorPointer)
	if selected {
		row.Background(t.Accent.Alpha(0.12))
	} else if row.Hovered() {
		row.Background(t.Text.Alpha(0.05))
	}
	row.Children(func() {
		if len(kids) > 0 {
			chevron = ui.Box(c).Size(14, 14).Center().Children(func() {
				mark := icon(c, iconChevron).FontSize(9).TextColor(t.TextMuted)
				if !a.isCollapsed(d.Path) {
					mark.Rotate(90)
				}
			})
		} else {
			ui.Box(c).Size(14, 14)
		}
		text := ui.Text(c, d.Name).FontSize(12.5).NoWrap().MaxLines(1)
		if selected {
			text.TextColor(t.Accent).Bold()
		} else {
			text.TextColor(t.Text)
		}
		ui.Spacer(c)
		if counts.Ready() > 0 {
			badge := ui.Textf(c, "%d", counts.Ready()).FontSize(9.5).
				TextColor(countBadgeColor(t, selected)).Padding(0, 5).Radius(999)
			if !selected && counts.New == counts.Ready() {
				badge.Background(t.Accent.Alpha(0.10))
			}
		}
	})

	row.ContextMenu(func(m *ui.Menu) {
		if m.Item("开始复习").Chosen() {
			a.openDeck(d.Path)
		}
		if m.Item("新建子牌组…").Chosen() {
			a.openDeckDialog("", d.Path)
		}
		if m.Item("重命名…").Chosen() {
			a.openDeckDialog(d.ID, d.Path)
		}
		m.Separator()
		if m.Item("删除牌组").Chosen() {
			a.confirmDeleteDeck = d.ID
		}
	})

	if row.Clicked() {
		if len(kids) > 0 {
			a.toggleCollapsed(d.Path)
		} else {
			a.openDeck(d.Path)
		}
	} else if chevron.Valid() && chevron.Clicked() {
		a.toggleCollapsed(d.Path)
	}

	if !a.isCollapsed(d.Path) {
		for _, k := range kids {
			a.deckNode(c, t, k, depth+1)
		}
	}
}

func countBadgeColor(t *ui.Theme, selected bool) ui.Color {
	if selected {
		return t.Accent
	}
	return t.TextMuted
}

func (a *App) toolSection(c *ui.Context, t *ui.Theme) {
	ui.Box(c).Height(12)
	ui.Text(c, "工具").FontSize(10).Bold().TextColor(t.TextMuted).Padding(4, 6, 3, 6)
	a.toolItem(c, t, RouteQuest, "Quest", "Q")
	a.toolItem(c, t, RouteBrowse, "浏览", "⌘F")
	a.toolItem(c, t, RouteGenerate, "从材料生成", "")
	a.toolItem(c, t, RouteStats, "统计", "")
	a.toolItem(c, t, RouteSettings, "设置", "")
}

func (a *App) toolItem(c *ui.Context, t *ui.Theme, r Route, label, hint string) {
	selected := a.route == r
	row := ui.Row(c).Height(27).Radius(7).Padding(0, 6).Gap(8).AlignItems(ui.Center).
		Cursor(ui.CursorPointer)
	if selected {
		row.Background(t.Accent.Alpha(0.12))
	} else if row.Hovered() {
		row.Background(t.Text.Alpha(0.05))
	}
	row.Children(func() {
		mark := icon(c, iconFor(r)).FontSize(12)
		if selected {
			mark.TextColor(t.Accent)
		} else {
			mark.TextColor(t.TextMuted)
		}
		txt := ui.Text(c, label).FontSize(12.5)
		if selected {
			txt.TextColor(t.Accent).Bold()
		} else {
			txt.TextColor(t.Text)
		}
		ui.Spacer(c)
		if hint != "" {
			ui.Text(c, hint).FontSize(9.5).TextColor(t.TextMuted)
		}
	})
	if row.Clicked() {
		a.setRoute(r)
	}
}

func (a *App) tagSection(c *ui.Context, t *ui.Theme) {
	if len(a.tags) == 0 {
		return
	}
	ui.Box(c).Height(12)
	ui.Text(c, "标签").FontSize(10).Bold().TextColor(t.TextMuted).Padding(4, 6, 3, 6)
	names := make([]string, 0, len(a.tags))
	for name := range a.tags {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		if a.tags[names[i]] != a.tags[names[j]] {
			return a.tags[names[i]] > a.tags[names[j]]
		}
		return names[i] < names[j]
	})
	if len(names) > 8 {
		names = names[:8]
	}
	for _, name := range names {
		row := ui.Row(c).Height(25).Radius(7).Padding(0, 6).Gap(6).AlignItems(ui.Center).
			Cursor(ui.CursorPointer)
		if row.Hovered() {
			row.Background(t.Text.Alpha(0.05))
		}
		row.Children(func() {
			icon(c, iconHash).FontSize(9).TextColor(t.TextMuted)
			ui.Text(c, name).FontSize(12).TextColor(t.Text).NoWrap().MaxLines(1)
			ui.Spacer(c)
			ui.Textf(c, "%d", a.tags[name]).FontSize(9.5).TextColor(t.TextMuted)
		})
		if row.Clicked() {
			a.browse.Query = "tag:" + name
			a.setRoute(RouteBrowse)
			a.search()
		}
	}
}

func (a *App) sidebarFooter(c *ui.Context, t *ui.Theme) {
	ui.Row(c).Padding(10, 12, 10, 12).Gap(8).AlignItems(ui.Center).
		BorderWidth(1, 0, 0, 0).BorderColor(t.Border).Children(func() {
		footer := ui.Row(c).Height(26).Radius(7).Padding(0, 8).Gap(6).Grow(1).
			AlignItems(ui.Center).Cursor(ui.CursorPointer)
		if footer.Hovered() {
			footer.Background(t.Text.Alpha(0.05))
		}
		footer.Children(func() {
			icon(c, iconSearch).FontSize(11).TextColor(t.TextMuted)
			ui.Text(c, "搜索全部卡片").FontSize(11.5).TextColor(t.TextMuted)
			ui.Spacer(c)
			ui.Text(c, "⌘K").FontSize(9.5).TextColor(t.TextMuted)
		})
		if footer.Clicked() {
			a.setRoute(RouteBrowse)
			a.searchFocus = true
		}
	})
}

func iconFor(r Route) *ui.SVG {
	switch r {
	case RouteQuest:
		return iconTrophy
	case RouteBrowse:
		return iconLayers
	case RouteGenerate:
		return iconSparkle
	case RouteStats:
		return iconChart
	case RouteSettings:
		return iconGear
	}
	return nil
}
