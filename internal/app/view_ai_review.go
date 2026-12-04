package app

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"openanki/internal/ai"
)

// reviewAIBar is the row of AI actions under the card. It only appears when a
// model is set up: without one, studying is exactly what it was.
func (a *App) reviewAIBar(c *ui.Context, t *ui.Theme) {
	if a.ai == nil {
		return
	}
	card, ok := a.sess.current()
	if !ok {
		return
	}
	// The assistant belongs to the back of the card: asking it on the front
	// would hand over the answer before the recall.
	if !a.sess.Revealed {
		return
	}
	if !a.aiReady() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Height(22).FillWidth().MaxWidth(900).Children(func() {
			icon(c, iconSparkle).FontSize(9.5).TextColor(t.TextMuted)
			ui.Text(c, "模型未配置：AI 讲解、拆解与变式暂不可用，复习照常").
				FontSize(10).TextColor(t.TextMuted)
			ui.Spacer(c)
			link := ui.Text(c, "去设置").FontSize(10).TextColor(t.Accent).
				Cursor(ui.CursorPointer)
			if link.Clicked() {
				a.setRoute(RouteSettings)
			}
		})
		return
	}

	p := a.ai.panel
	leech := card.Card.Lapses >= 2 || a.fails(card.ID) >= 2
	ui.Column(c).Gap(7).FillWidth().MaxWidth(900).Children(func() {
		ui.Row(c).Gap(7).AlignItems(ui.Center).FillWidth().Children(func() {
			if p.Busy {
				ui.Spinner(c).Size(13, 13)
				label := p.Label
				if label == "" {
					label = "正在生成"
				}
				ui.Text(c, label+"…").FontSize(10.5).TextColor(t.TextMuted)
				a.aiChip(c, t, "停止", false, func() {
					a.aiStop()
					a.ai.panel.Busy = false
					a.pushAI()
				})
			} else {
				a.aiChip(c, t, "讲透这个知识点", true, a.aiExplain)
				if leech {
					a.aiChip(c, t, "拆解前置基础", false, a.aiBreakDown)
				} else {
					a.aiChip(c, t, "拆解前置", false, a.aiBreakDown)
				}
				a.aiChip(c, t, "换个角度考我", false, a.aiVariant)
			}
			ui.Spacer(c)
			if leech {
				ui.Textf(c, "这张卡已反复遗忘").FontSize(9.5).TextColor(t.Warning)
			}
			if p.Text != "" || p.Err != "" {
				a.aiChip(c, t, "收起", false, func() {
					a.aiStop()
					a.ai.panel = aiPanel{CardID: card.ID}
					a.pushAI()
				})
			}
		})

		if p.Text != "" && !p.Busy && p.Kind != "variant" {
			ui.Row(c).Gap(7).AlignItems(ui.Center).FillWidth().Children(func() {
				field := ui.TextInput(c, &a.ai.panel.Question).
					Placeholder("追问：这一步为什么成立？").
					FontSize(11.5).Height(28).Grow(1)
				if field.Submitted() {
					a.aiFollow()
				}
				if ui.Button(c, "发送").FontSize(10.5).Height(26).Padding(0, 10).Clicked() {
					a.aiFollow()
				}
			})
		}
	})
}

// aiChip is a small, quiet action: the AI row should not compete with the
// four rating buttons under it.
func (a *App) aiChip(c *ui.Context, t *ui.Theme, label string, accent bool, fn func()) {
	row := ui.Row(c).Height(25).Radius(7).Padding(0, 9).Gap(5).AlignItems(ui.Center).
		Border(1, t.Border).Background(t.Background).Cursor(ui.CursorPointer)
	if row.Hovered() {
		row.Background(t.Accent.Alpha(0.07)).Border(1, t.Accent.Alpha(0.32))
	}
	row.Children(func() {
		color := t.TextMuted
		if accent {
			color = t.Accent
		}
		icon(c, iconSparkle).FontSize(9.5).TextColor(color)
		text := ui.Text(c, label).FontSize(10.5)
		if accent {
			text.TextColor(t.Text)
		} else {
			text.TextColor(t.TextMuted)
		}
	})
	if row.Clicked() {
		fn()
	}
}

// aiSheetView is the confirmation list a breakdown opens: the draft cards wait
// here until the user accepts them.
func (a *App) aiSheetView(c *ui.Context, t *ui.Theme) {
	if a.ai == nil || !a.ai.sheet.Open {
		return
	}
	s := &a.ai.sheet
	ui.Modal(c, &s.Open, func() {
		ui.Column(c).Width(640).Padding(20, 22).Gap(12).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, s.Title).FontSize(15).Bold()
				ui.Spacer(c)
				ui.Text(c, "Esc 关闭").FontSize(10).TextColor(t.TextMuted)
			})
			ui.Text(c, s.Note).FontSize(11).TextColor(t.TextMuted).MaxLines(2)

			switch {
			case s.Busy:
				ui.Row(c).Gap(9).AlignItems(ui.Center).Padding(18, 0).Children(func() {
					ui.Spinner(c).Size(14, 14)
					ui.Text(c, "正在推断这张卡片缺了哪一步…").FontSize(11.5).TextColor(t.TextMuted)
				})
			case s.Err != "":
				ui.Text(c, s.Err).FontSize(11).TextColor(t.Danger).MaxLines(3)
			}

			if len(s.Drafts) > 0 {
				ui.Column(c).Gap(7).Children(func() {
					for i := range s.Drafts {
						i := i
						a.draftRow(c, t, s.Drafts[i], &s.Keep[i], draftRowOpts{
							why: s.Why,
							onEdit: func() {
								a.openDraftEditor("sheet", i, s.Drafts[i])
							},
						})
					}
				})
			}

			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if len(s.Drafts) > 0 {
					if ui.Button(c, "全选").FontSize(10.5).Height(26).Clicked() {
						all := true
						for _, k := range s.Keep {
							if !k {
								all = false
							}
						}
						for i := range s.Keep {
							s.Keep[i] = !all
						}
					}
				}
				ui.Spacer(c)
				if ui.Button(c, "取消").FontSize(11.5).Clicked() {
					s.Open = false
				}
				if len(s.Drafts) > 0 {
					if ui.PrimaryButton(c, "加入牌组").FontSize(11.5).Width(96).Clicked() {
						a.addDrafts()
					}
				}
			})
		})
	})
}

// draftRowOpts carries what one row does beyond being checked.
type draftRowOpts struct {
	why      bool
	onEdit   func()
	onDelete func()
}

// draftRow draws one proposed card: a checkbox, what it asks, and the buttons
// that fix or drop it.
func (a *App) draftRow(c *ui.Context, t *ui.Theme, d ai.Draft, keep *bool, opts draftRowOpts) {
	ui.Row(c).Padding(10, 12).Gap(10).AlignItems(ui.Start).Radius(9).
		Border(1, t.Border).Background(t.Background).Children(func() {
		ui.Checkbox(c, keep, "")
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				kind := "问答"
				color := t.Accent
				if d.Type == "cloze" {
					kind = "挖空"
					color = t.Success
				}
				ui.Text(c, kind).FontSize(9).TextColor(color).Bold().
					Padding(1, 5).Radius(4).Background(color.Alpha(0.10))
				ui.Text(c, d.Title()).FontSize(11.5).TextColor(t.Text).MaxLines(2)
			})
			if d.Type != "cloze" && d.Back != "" {
				ui.Text(c, d.Back).FontSize(10.5).TextColor(t.TextMuted).MaxLines(2)
			}
			if opts.why && d.Why != "" {
				ui.Text(c, d.Why).FontSize(9.5).TextColor(t.TextMuted).MaxLines(1)
			}
		})
		if opts.onEdit != nil {
			if ui.Button(c, "改").FontSize(10).Height(22).Padding(0, 7).Clicked() {
				opts.onEdit()
			}
		}
		if opts.onDelete != nil {
			if ui.Button(c, "✕").FontSize(10).Height(22).Padding(0, 7).Clicked() {
				opts.onDelete()
			}
		}
	})
}

// openDraftEditor starts the small form that fixes one draft.
func (a *App) openDraftEditor(target string, index int, d ai.Draft) {
	e := draftEdit{Open: true, Index: index, Front: d.Front, Back: d.Back, Text: d.Text}
	if d.Type == "cloze" {
		e.Type = 1
	}
	a.ai.edit = e
	a.ai.editTarget = target
}

// draftEditView is the form.
func (a *App) draftEditView(c *ui.Context, t *ui.Theme) {
	if a.ai == nil || !a.ai.edit.Open {
		return
	}
	e := &a.ai.edit
	ui.Modal(c, &e.Open, func() {
		ui.Column(c).Width(560).Padding(20, 22).Gap(12).Children(func() {
			ui.Text(c, "修改这张卡片").FontSize(15).Bold()
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "类型").FontSize(11).TextColor(t.TextMuted).Width(34)
				ui.Segmented(c, &e.Type, "基础问答", "挖空")
			})
			if e.Type == 1 {
				ui.TextArea(c, &e.Text).Height(130).FontSize(12.5)
				ui.Text(c, "用 {{c1::答案}} 标记挖空，{{c1::答案::提示}} 带提示。").
					FontSize(10).TextColor(t.TextMuted)
			} else {
				ui.Column(c).Gap(5).Children(func() {
					ui.Text(c, "正面").FontSize(11).TextColor(t.TextMuted)
					ui.TextArea(c, &e.Front).Height(80).FontSize(12.5)
				})
				ui.Column(c).Gap(5).Children(func() {
					ui.Text(c, "背面").FontSize(11).TextColor(t.TextMuted)
					ui.TextArea(c, &e.Back).Height(90).FontSize(12.5)
				})
			}
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Spacer(c)
				if ui.Button(c, "取消").FontSize(11.5).Clicked() {
					e.Open = false
				}
				if ui.PrimaryButton(c, "确定").FontSize(11.5).Width(84).Clicked() {
					a.applyDraftEdit()
				}
			})
		})
	})
}

// applyDraftEdit writes the form back into the draft it came from.
func (a *App) applyDraftEdit() {
	e := a.ai.edit
	if e.Type == 1 && !strings.Contains(e.Text, "{{c") {
		a.message = "挖空卡需要一个 {{c1::…}} 标记"
		return
	}
	if e.Type == 0 && strings.TrimSpace(e.Front) == "" {
		a.message = "正面不能为空"
		return
	}
	d := ai.Draft{}
	if e.Type == 1 {
		d.Type = "cloze"
		d.Text = e.Text
	} else {
		d.Type = "basic"
		d.Front = e.Front
		d.Back = e.Back
	}
	var list *[]ai.Draft
	switch a.ai.editTarget {
	case "sheet":
		list = &a.ai.sheet.Drafts
	case "gen":
		list = &a.ai.gen.Drafts
	}
	if list == nil || e.Index < 0 || e.Index >= len(*list) {
		return
	}
	// Keep what the editor does not touch.
	old := (*list)[e.Index]
	d.Why, d.Tags = old.Why, old.Tags
	(*list)[e.Index] = d
	a.ai.edit.Open = false
}
