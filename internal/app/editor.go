package app

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"openanki/internal/render"
	"openanki/internal/store"
)

// Editor is the note dialog: one place to write a card, whichever way it is
// asked for.
type Editor struct {
	Open     bool
	ID       string
	DeckPath string
	Model    render.Model
	Front    string
	Back     string
	Text     string
	Extra    string
	Tags     string
	Err      string
	Deleting bool
}

func (a *App) openEditorNew(deckPath string) {
	a.edit = Editor{
		Open:     true,
		DeckPath: deckPath,
		Model:    render.Basic,
	}
	if a.edit.DeckPath == "" && len(a.decks) > 0 {
		a.edit.DeckPath = a.decks[0].Path
	}
}

func (a *App) openEditorNote(id string) {
	n, err := a.db.NoteByID(a.ctx, id)
	if err != nil {
		a.message = err.Error()
		return
	}
	a.edit = Editor{
		Open:     true,
		ID:       n.ID,
		DeckPath: n.DeckPath,
		Model:    n.Model,
		Front:    n.Front,
		Back:     n.Back,
		Text:     n.Text,
		Extra:    n.Extra,
		Tags:     strings.Join(n.Tags, " "),
	}
}

// editCurrent opens the editor for the card on screen.
func (a *App) editCurrent() {
	if a.route == RouteBrowse && len(a.browse.Results) > 0 {
		a.openEditorNote(a.browse.Results[a.browse.Selected].ID)
		return
	}
	if card, ok := a.sess.current(); ok {
		a.openEditorNote(card.Note)
	}
}

func (a *App) editorDialog(c *ui.Context, t *ui.Theme) {
	open := a.edit.Open
	title := "新建卡片"
	if a.edit.ID != "" {
		title = "编辑卡片"
	}
	ui.Modal(c, &open, func() {
		if a.compact {
			ui.Column(c).Width(a.dialogContentWidth(c, t, 620)).
				Height(a.dialogContentHeight(c, t)).Gap(12).Children(func() {
				a.dialogTitleRow(c, t, title, &open)
				if a.edit.Err != "" {
					ui.Text(c, a.edit.Err).FontSize(11).TextColor(t.Danger).MaxLines(2)
				}

				a.dialogScrollBody(c, 12, func() {
					ui.Column(c).Gap(5).Children(func() {
						ui.Text(c, "牌组").FontSize(11).TextColor(t.TextMuted)
						paths := make([]string, 0, len(a.decks))
						for _, d := range a.decks {
							paths = append(paths, d.Path)
						}
						ui.Select(c, &a.edit.DeckPath, paths).
							FillWidth().Height(mobileTouch)
					})

					ui.Column(c).Gap(5).Children(func() {
						ui.Text(c, "类型").FontSize(11).TextColor(t.TextMuted)
						model := 0
						if a.edit.Model == render.Cloze {
							model = 1
						}
						if ui.Segmented(c, &model, "问答题", "填空题").
							FillWidth().Height(mobileSegmentedHeight).Label("卡片类型").Changed() {
							if model == 1 {
								a.edit.Model = render.Cloze
							} else {
								a.edit.Model = render.Basic
							}
						}
					})

					if a.edit.Model == render.Cloze {
						a.editorField(c, t, "文本", "{{c1::答案}} 表示填空，{{c1::答案::提示}} 带提示", &a.edit.Text, 150)
						a.editorField(c, t, "补充", "可选，显示在答案后的 Markdown 内容", &a.edit.Extra, 70)
					} else {
						a.editorField(c, t, "正面", "支持 Markdown、$公式$ 和 [sound:文件.wav]", &a.edit.Front, 110)
						a.editorField(c, t, "背面", "答案，同样支持 Markdown", &a.edit.Back, 110)
					}

					ui.Column(c).Gap(5).Children(func() {
						ui.Text(c, "标签").FontSize(11).TextColor(t.TextMuted)
						ui.TextInput(c, &a.edit.Tags).
							Placeholder("用空格分隔，例如 go 算法").FillWidth().Height(mobileTouch)
					})
				})

				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					if a.edit.ID != "" {
						if ui.Button(c, "删除").FontSize(12).Height(mobileTouch).Clicked() {
							a.deleteNote(a.edit.ID)
							a.edit.Open = false
							return
						}
					}
					ui.Spacer(c)
					if ui.Button(c, "取消").FontSize(12).Height(mobileTouch).Clicked() {
						a.edit.Open = false
					}
					if ui.PrimaryButton(c, "保存").FontSize(12).Height(mobileTouch).Width(88).Clicked() {
						a.saveEditor()
					}
				})
			})
			return
		}

		ui.Column(c).Width(620).Padding(20, 22).Gap(14).Children(func() {
			a.dialogTitleRow(c, t, title, &open)

			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "牌组").FontSize(11).TextColor(t.TextMuted).Width(34)
				paths := make([]string, 0, len(a.decks))
				for _, d := range a.decks {
					paths = append(paths, d.Path)
				}
				ui.Select(c, &a.edit.DeckPath, paths).Grow(1)
			})

			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "类型").FontSize(11).TextColor(t.TextMuted).Width(34)
				model := 0
				if a.edit.Model == render.Cloze {
					model = 1
				}
				if ui.Segmented(c, &model, "基础问答", "挖空").Label("卡片类型").Changed() {
					if model == 1 {
						a.edit.Model = render.Cloze
					} else {
						a.edit.Model = render.Basic
					}
				}
			})

			if a.edit.Model == render.Cloze {
				a.editorField(c, t, "文本", "{{c1::答案}} 是挖空，{{c1::答案::提示}} 带提示", &a.edit.Text, 150)
				a.editorField(c, t, "补充", "可选。翻面后附加在下方，用 Markdown 写。", &a.edit.Extra, 70)
			} else {
				a.editorField(c, t, "正面", "支持 Markdown、$公式$、代码块与 [sound:文件.wav]。", &a.edit.Front, 110)
				a.editorField(c, t, "背面", "答案，同样是 Markdown。", &a.edit.Back, 110)
			}

			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "标签").FontSize(11).TextColor(t.TextMuted).Width(34)
				ui.TextInput(c, &a.edit.Tags).Placeholder("用空格分隔，例如 go 算法").Grow(1)
			})

			if a.edit.Err != "" {
				ui.Text(c, a.edit.Err).FontSize(11).TextColor(t.Danger)
			}

			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if a.edit.ID != "" {
					if ui.Button(c, "删除").FontSize(11.5).Clicked() {
						a.deleteNote(a.edit.ID)
						a.edit.Open = false
						return
					}
				}
				ui.Spacer(c)
				if ui.Button(c, "取消").FontSize(12).Clicked() {
					a.edit.Open = false
				}
				if ui.PrimaryButton(c, "保存").FontSize(12).Width(88).Clicked() {
					a.saveEditor()
				}
			})
		})
	})
	a.edit.Open = open
}

func (a *App) editorField(c *ui.Context, t *ui.Theme, label, hint string, value *string, height float32) {
	if a.compact {
		ui.Column(c).Gap(5).Children(func() {
			ui.Text(c, label).FontSize(11).TextColor(t.TextMuted)
			ui.Text(c, hint).FontSize(10).TextColor(t.TextMuted).MaxLines(2)
			ui.TextArea(c, value).Height(height).FontSize(12.5).FillWidth()
		})
		return
	}
	ui.Column(c).Gap(5).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, label).FontSize(11).TextColor(t.TextMuted)
			ui.Spacer(c)
			ui.Text(c, hint).FontSize(10).TextColor(t.TextMuted).MaxLines(1).NoWrap()
		})
		ui.TextArea(c, value).Height(height).FontSize(12.5)
	})
}

func (a *App) saveEditor() {
	deck := a.deckByPath(a.edit.DeckPath)
	if deck == nil {
		a.edit.Err = "请选择一张牌组"
		return
	}
	model := a.edit.Model
	if model == render.Cloze {
		if !strings.Contains(a.edit.Text, "{{c") {
			a.edit.Err = "挖空卡至少需要一个 {{c1::…}}"
			return
		}
	} else if strings.TrimSpace(a.edit.Front) == "" {
		a.edit.Err = "正面不能为空"
		return
	}

	note := store.Note{
		ID:    a.edit.ID,
		Deck:  deck.ID,
		Model: model,
		Front: a.edit.Front,
		Back:  a.edit.Back,
		Text:  a.edit.Text,
		Extra: a.edit.Extra,
		Tags:  strings.Fields(strings.ReplaceAll(a.edit.Tags, ",", " ")),
	}
	if err := a.db.SaveNote(a.ctx, &note); err != nil {
		a.edit.Err = err.Error()
		return
	}
	a.edit.Open = false
	a.edit.Err = ""
	a.refresh(a.ctx)

	// Keep the session where it is: the edited card keeps its schedule, so
	// only its content needs to be replaced.
	if a.route == RouteStudy {
		cards, err := a.db.CardsOfNote(a.ctx, note.ID)
		if err == nil {
			for _, fresh := range cards {
				for i := range a.sess.Cards {
					if a.sess.Cards[i].ID == fresh.ID {
						a.sess.Cards[i] = fresh
					}
				}
			}
		}
		a.pushCard(false)
	} else {
		if a.browse.Query == "" {
			a.search()
		}
		a.selectNote(a.browse.Selected)
	}
}
