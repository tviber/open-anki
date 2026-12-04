package app

import (
	"github.com/egoist/mygo/ui"
)

// generateCompact is the phone's single scrolling workspace. Source, the
// generate action and the resulting drafts stay in one column so the page
// never nests a list inside another scroll.
func (a *App) generateCompact(c *ui.Context, t *ui.Theme, g *genState) {
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Padding(mobileGutter, mobileGutter, 10, mobileGutter).Gap(3).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "从材料生成卡片").FontSize(20).Bold()
				ui.Spacer(c)
				if a.aiReady() {
					ui.Text(c, a.ai.svc.Status()).FontSize(10).TextColor(t.TextMuted).
						MaxLines(1)
				} else {
					ui.Text(c, "模型未配置").FontSize(10).TextColor(t.Danger)
				}
			})
			ui.Text(c, "粘贴素材，生成草稿，确认后保存。").FontSize(12).TextColor(t.TextMuted)
		})

		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(0, mobileGutter, 24, mobileGutter).Gap(mobileSectionGap).Children(func() {
				a.genSourceCompact(c, t, g)
				a.genDraftsCompact(c, t, g)
			})
		})
	})
}

func (a *App) genSourceCompact(c *ui.Context, t *ui.Theme, g *genState) {
	ui.Column(c).FillWidth().Padding(14).Radius(mobileRadius).
		Background(t.Background).Border(1, t.Border).Gap(12).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "素材").FontSize(11).Bold().TextColor(t.TextMuted)
			ui.Spacer(c)
			ui.Textf(c, "%d 字", len([]rune(g.Source))).FontSize(10).
				TextColor(t.TextMuted)
		})
		ui.TextArea(c, &g.Source).Height(150).FontSize(13).
			Placeholder("笔记、课文、题目或需要拆成卡片的内容")
		ui.Text(c, "也可以选一张图片。").FontSize(11).TextColor(t.TextMuted)

		if g.ImageEl != nil {
			ui.Row(c).Padding(10).Gap(10).AlignItems(ui.Center).
				Radius(9).Border(1, t.Border).Children(func() {
				ui.Image(c, g.ImageEl).Width(56).Height(56).Radius(7)
				ui.Column(c).Gap(2).Grow(1).Children(func() {
					ui.Text(c, g.ImageName).FontSize(11).TextColor(t.Text).
						NoWrap().MaxLines(1)
					ui.Textf(c, "%s · %s", g.ImageMIME, humanSize(len(g.Image))).
						FontSize(10).TextColor(t.TextMuted)
				})
				remove := ui.ButtonBase(c).Label("移除图片").Height(mobileTouch).
					Padding(0, 10).Radius(8)
				remove.Children(func() {
					ui.Text(c, "移除").FontSize(11).TextColor(t.TextMuted)
				})
				if remove.Clicked() {
					g.Image, g.ImageEl, g.ImageName, g.ImageMIME = nil, nil, "", ""
				}
			})
		} else {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if ui.Button(c, "选择图片").FontSize(12).Height(mobileTouch).
					Padding(0, 14).Clicked() {
					a.genChooseImage()
				}
				if !a.aiVisionReady() {
					ui.Text(c, "需要视觉模型").FontSize(10).TextColor(t.TextMuted)
				}
			})
		}

		ui.Column(c).Gap(6).Children(func() {
			ui.Text(c, "牌组").FontSize(11).TextColor(t.TextMuted)
			paths := make([]string, 0, len(a.decks))
			for _, d := range a.decks {
				paths = append(paths, d.Path)
			}
			if len(paths) > 0 {
				if g.DeckPath == "" {
					g.DeckPath = paths[0]
				}
				ui.Select(c, &g.DeckPath, paths).Height(mobileTouch)
			} else {
				ui.Text(c, "还没有牌组").FontSize(12).TextColor(t.TextMuted)
			}
		})

		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "数量").FontSize(11).TextColor(t.TextMuted)
			if v, changed := a.genCompactStepper(c, t, g.Count, 1, 20, 1); changed {
				g.Count = v
			}
			ui.Spacer(c)
		})
		ui.TextInput(c, &g.Instruction).Height(mobileTouch).FontSize(12).
			Placeholder("额外要求，可不填")

		if g.Busy {
			ui.Row(c).Gap(9).AlignItems(ui.Center).Children(func() {
				ui.Spinner(c).Size(14, 14)
				ui.Text(c, "正在拆卡").FontSize(12).TextColor(t.TextMuted)
				ui.Spacer(c)
				if ui.Button(c, "取消").FontSize(12).Height(mobileTouch).
					Padding(0, 14).Clicked() {
					a.genCancel()
				}
			})
		} else {
			ui.PrimaryButton(c, "生成卡片").Height(48).FontSize(13).
				OnClick(a.genGenerate)
		}
		if g.Err != "" {
			ui.Text(c, g.Err).FontSize(11).TextColor(t.Danger).MaxLines(4)
		}
		if g.Note != "" {
			ui.Text(c, g.Note).FontSize(11).TextColor(t.TextMuted).MaxLines(3)
		}
		if !a.aiReady() {
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				icon(c, iconSparkle).Size(14, 14).TextColor(t.TextMuted)
				ui.Text(c, "先配置一个模型。学习功能不受影响。").FontSize(11).
					TextColor(t.TextMuted)
				ui.Spacer(c)
				link := ui.Text(c, "去设置").FontSize(11).TextColor(t.Accent).
					Cursor(ui.CursorPointer)
				if link.Clicked() {
					a.setRoute(RouteSettings)
				}
			})
		}
	})
}

func (a *App) genDraftsCompact(c *ui.Context, t *ui.Theme, g *genState) {
	if len(g.Drafts) == 0 {
		return
	}
	ui.Column(c).FillWidth().Padding(14).Radius(mobileRadius).
		Background(t.Background).Border(1, t.Border).Gap(10).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Textf(c, "草稿 %d 张", len(g.Drafts)).FontSize(12).Bold().
				TextColor(t.TextMuted)
			ui.Spacer(c)
			if ui.Button(c, "全选 / 全不选").FontSize(11).Height(mobileTouch).
				Padding(0, 10).Clicked() {
				all := true
				for _, k := range g.Keep {
					if !k {
						all = false
					}
				}
				for i := range g.Keep {
					g.Keep[i] = !all
				}
			}
		})
		ui.PrimaryButton(c, "保存选中卡片").Height(46).FontSize(13).
			OnClick(a.genSave)
		for i := range g.Drafts {
			i := i
			a.draftRow(c, t, g.Drafts[i], &g.Keep[i], draftRowOpts{
				onEdit: func() { a.openDraftEditor("gen", i, g.Drafts[i]) },
				onDelete: func() {
					g.Drafts = append(g.Drafts[:i], g.Drafts[i+1:]...)
					g.Keep = append(g.Keep[:i], g.Keep[i+1:]...)
				},
			})
		}
	})
}

// genCompactStepper uses finger-sized buttons for the card count. The desktop
// stepper is intentionally smaller, but 26px is too small for a thumb.
func (a *App) genCompactStepper(c *ui.Context, t *ui.Theme, value, lo, hi, step int) (int, bool) {
	changed := false
	ui.Row(c).Height(mobileTouch).Radius(9).Border(1, t.Border).
		Background(t.Background).AlignItems(ui.Center).Children(func() {
		minus := ui.ButtonBase(c).Label("减少").Size(mobileTouch, mobileTouch).Radius(8)
		minus.Children(func() {
			icon(c, iconMinusLine).Size(14, 14).TextColor(t.TextMuted)
		})
		if minus.Clicked() && value-step >= lo {
			value -= step
			changed = true
		}
		ui.Textf(c, "%d", value).FontSize(12).TextColor(t.Text).
			Width(42).TextAlign(ui.Center)
		plus := ui.ButtonBase(c).Label("增加").Size(mobileTouch, mobileTouch).Radius(8)
		plus.Children(func() {
			icon(c, iconPlus).Size(14, 14).TextColor(t.TextMuted)
		})
		if plus.Clicked() && value+step <= hi {
			value += step
			changed = true
		}
	})
	return value, changed
}

var iconMinusLine = svgIcon(`<path d="M3 8h10"/>`)
