package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"openanki/internal/ai"
	"openanki/internal/llm"
)

// generateView turns material into cards: text or a picture on the left, the
// drafts on the right, nothing saved until the user says so.
func (a *App) generateView(c *ui.Context, t *ui.Theme) {
	if a.ai == nil {
		return
	}
	g := &a.ai.gen
	if a.compact {
		a.generateCompact(c, t, g)
		return
	}
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Padding(18, 24, 10, 24).Gap(3).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "从材料生成卡片").FontSize(19).Bold()
				ui.Spacer(c)
				if a.aiReady() {
					ui.Text(c, a.ai.svc.Status()).FontSize(10).TextColor(t.TextMuted).MaxLines(1)
				} else {
					ui.Text(c, "未配置模型").FontSize(10).TextColor(t.Danger)
				}
			})
			ui.Text(c, "粘贴笔记片段，或拖入一张截图：模型先给草稿，你确认后才进入牌组。").
				FontSize(11).TextColor(t.TextMuted)
		})
		ui.Row(c).Grow(1).AlignItems(ui.Stretch).Children(func() {
			a.genSource(c, t)
			ui.Box(c).Width(1).FillHeight().Background(t.Border)
			a.genDraftPanel(c, t, g)
		})
	})
}

func (a *App) genSource(c *ui.Context, t *ui.Theme) {
	g := &a.ai.gen
	panel := ui.Box(c).Width(420).FillHeight().Children(func() {
		ui.Column(c).Padding(16, 18).Gap(11).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "材料").FontSize(10.5).Bold().TextColor(t.TextMuted)
				ui.Spacer(c)
				ui.Textf(c, "%d 字", len([]rune(g.Source))).FontSize(9.5).TextColor(t.TextMuted)
			})
			ui.TextArea(c, &g.Source).Height(190).FontSize(11.5).
				Placeholder("把笔记、课本段落、代码或错题描述粘贴到这里…")
			ui.Text(c, "也可以直接拖入图片，或用系统截图后粘贴。").
				FontSize(9.5).TextColor(t.TextMuted)

			if g.ImageEl != nil {
				ui.Row(c).Padding(8, 9).Gap(10).AlignItems(ui.Center).Radius(9).
					Border(1, t.Border).Children(func() {
					ui.Image(c, g.ImageEl).Width(52).Height(52).Radius(6)
					ui.Column(c).Gap(1).Grow(1).Children(func() {
						ui.Text(c, g.ImageName).FontSize(10.5).TextColor(t.Text).
							NoWrap().MaxLines(1)
						ui.Textf(c, "%s · %s", g.ImageMIME, humanSize(len(g.Image))).
							FontSize(9.5).TextColor(t.TextMuted)
					})
					if ui.Button(c, "移除").FontSize(9.5).Height(22).Padding(0, 7).Clicked() {
						g.Image, g.ImageEl, g.ImageName, g.ImageMIME = nil, nil, "", ""
					}
				})
			} else {
				ui.Row(c).Gap(7).Children(func() {
					if ui.Button(c, "粘贴图片").FontSize(10.5).Height(26).Clicked() {
						a.genPasteImage()
					}
					if ui.Button(c, "选择图片").FontSize(10.5).Height(26).Clicked() {
						a.genChooseImage()
					}
					ui.Spacer(c)
					if !a.aiVisionReady() {
						ui.Text(c, "需要视觉模型").FontSize(9.5).TextColor(t.TextMuted)
					}
				})
			}

			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "牌组").FontSize(10.5).TextColor(t.TextMuted).Width(30)
				paths := make([]string, 0, len(a.decks))
				for _, d := range a.decks {
					paths = append(paths, d.Path)
				}
				if len(paths) > 0 {
					if g.DeckPath == "" {
						g.DeckPath = paths[0]
					}
					ui.Select(c, &g.DeckPath, paths).Grow(1)
				} else {
					ui.Text(c, "还没有牌组").FontSize(10.5).TextColor(t.TextMuted)
				}
			})
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "张数").FontSize(10.5).TextColor(t.TextMuted).Width(30)
				if v, changed := a.stepper(c, t, g.Count, 1, 20, 1); changed {
					g.Count = v
				}
				ui.Spacer(c)
			})
			ui.TextInput(c, &g.Instruction).FontSize(11).
				Placeholder("额外要求（可选）：只考定义；给编程题；用英文出题…")

			if g.Busy {
				ui.Row(c).Gap(9).AlignItems(ui.Center).Children(func() {
					ui.Spinner(c).Size(13, 13)
					ui.Text(c, "正在拆卡…").FontSize(11).TextColor(t.TextMuted)
					ui.Spacer(c)
					if ui.Button(c, "取消").FontSize(10.5).Height(26).Clicked() {
						a.genCancel()
					}
				})
			} else {
				ui.PrimaryButton(c, "拆成卡片").Height(38).FontSize(12.5).
					OnClick(a.genGenerate)
			}
			if g.Err != "" {
				ui.Text(c, g.Err).FontSize(10).TextColor(t.Danger).MaxLines(3)
			}
			if g.Note != "" {
				ui.Text(c, g.Note).FontSize(10).TextColor(t.TextMuted).MaxLines(2)
			}
			if !a.aiReady() {
				ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
					icon(c, iconSparkle).FontSize(9.5).TextColor(t.TextMuted)
					ui.Text(c, "先到设置里添加一个服务商，复习不受影响。").
						FontSize(9.5).TextColor(t.TextMuted)
					link := ui.Text(c, "去设置").FontSize(9.5).TextColor(t.Accent).
						Cursor(ui.CursorPointer)
					if link.Clicked() {
						a.setRoute(RouteSettings)
					}
				})
			}
		})
	})
	// Files dragged onto the source panel become the picture, the same way a
	// pasted screenshot does.
	if files := panel.DroppedFiles(); len(files) > 0 {
		a.genAttachFile(files[0])
	}
}

func (a *App) genDraftPanel(c *ui.Context, t *ui.Theme, g *genState) {
	ui.Column(c).Grow(1).FillHeight().Children(func() {
		ui.Row(c).Padding(12, 18).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Textf(c, "草稿 %d 张", len(g.Drafts)).FontSize(10.5).Bold().
				TextColor(t.TextMuted)
			ui.Spacer(c)
			if len(g.Drafts) > 0 {
				if ui.Button(c, "全选 / 全不选").FontSize(10).Height(24).Clicked() {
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
				if ui.PrimaryButton(c, "加入牌组").FontSize(10.5).Height(26).Width(92).
					Clicked() {
					a.genSave()
				}
			}
		})
		ui.Box(c).Height(1).FillWidth().Background(t.Border)
		if len(g.Drafts) == 0 {
			ui.Box(c).Grow(1).Center().Children(func() {
				ui.Column(c).Gap(4).AlignItems(ui.Center).Children(func() {
					icon(c, iconSparkle).FontSize(16).TextColor(t.Border)
					ui.Text(c, "还没有草稿").FontSize(12).TextColor(t.TextMuted)
					ui.Text(c, "左边给出材料，点「拆成卡片」。").
						FontSize(10.5).TextColor(t.TextMuted)
				})
			})
			return
		}
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(12, 18, 20, 18).Gap(7).MaxWidth(760).Children(func() {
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
		})
	})
}

// genCancel stops a generation in flight.
func (a *App) genCancel() {
	if a.ai.gen.cancel != nil {
		a.ai.gen.cancel()
		a.ai.gen.cancel = nil
	}
	a.ai.gen.Busy = false
}

// genGenerate asks the model for drafts.
func (a *App) genGenerate() {
	g := &a.ai.gen
	if g.Busy || a.ai == nil {
		return
	}
	if !a.aiReady() {
		g.Err = "还没有配置模型：到设置里的 AI 模型添加一个。"
		return
	}
	if strings.TrimSpace(g.Source) == "" && len(g.Image) == 0 {
		g.Err = "先给一点材料：一段文字，或者一张图片。"
		return
	}
	if len(g.Image) > 0 && !a.aiVisionReady() {
		g.Err = "读图需要一个视觉模型，或者把图片里的文字先粘贴成文本。"
		return
	}
	deck := g.DeckPath
	if deck == "" {
		deck = a.deckPath
	}
	src := ai.Source{Text: g.Source, Instruction: g.Instruction, Count: g.Count}
	if len(g.Image) > 0 {
		src.Images = []llm.Image{{MIME: g.ImageMIME, Data: g.Image}}
	}

	ctx, cancel := context.WithCancel(a.ctx)
	g.cancel = cancel
	g.Busy = true
	g.Err = ""
	g.Note = ""
	g.Drafts = nil
	g.Keep = nil
	win := a.Win

	go func() {
		drafts, err := a.ai.svc.Generate(ctx, src, a.aiPromptFor(deck))
		cancel()
		if win == nil {
			return
		}
		win.Update(func() {
			g.Busy = false
			g.cancel = nil
			if err != nil {
				if ctx.Err() == nil {
					g.Err = err.Error()
				}
				return
			}
			g.Drafts = drafts
			g.Keep = make([]bool, len(drafts))
			for i := range g.Keep {
				g.Keep[i] = true
			}
			g.Note = fmt.Sprintf("生成 %d 张，检查措辞后再加入牌组。", len(drafts))
		})
	}()
}

// genSave writes the checked drafts into the deck.
func (a *App) genSave() {
	g := &a.ai.gen
	deck := a.deckByPath(g.DeckPath)
	if deck == nil {
		if len(a.decks) == 0 {
			g.Err = "还没有牌组，先建一个。"
			return
		}
		g.Err = "请选择牌组"
		return
	}
	n := 0
	for i, d := range g.Drafts {
		if i < len(g.Keep) && !g.Keep[i] {
			continue
		}
		if err := a.saveDraft(d, deck.ID); err != nil {
			g.Err = "保存失败：" + err.Error()
			return
		}
		n++
	}
	if n == 0 {
		g.Err = "至少选一张卡片"
		return
	}
	g.Drafts = nil
	g.Keep = nil
	g.Err = ""
	g.Note = fmt.Sprintf("已加入 %d 张卡片到 %s。", n, deck.Path)
	a.refresh(a.ctx)
	a.message = g.Note
}

// ---------------------------------------------------------------------------
// Attaching a picture

func (a *App) genPasteImage() {
	if a.ai == nil {
		return
	}
	data, err := mygo.Clipboard.ReadFormat(transfer.PNG)
	if err != nil || len(data) == 0 {
		a.ai.gen.Err = "剪贴板里没有图片：先截个图，或从文件选择。"
		return
	}
	a.genSetImage(data, "剪贴板截图", "image/png")
}

func (a *App) genChooseImage() {
	if a.ai == nil {
		return
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.Win,
		Title:  "选择一张图片",
		Filters: []mygo.FileFilter{
			{Name: "图片", Extensions: []string{"png", "jpg", "jpeg", "webp"}},
		},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	a.genAttachFile(paths[0])
}

func (a *App) genAttachFile(path string) {
	if a.ai == nil || strings.TrimSpace(path) == "" {
		return
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".webp":
	default:
		a.ai.gen.Err = "只支持 png、jpg、webp 图片"
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		a.ai.gen.Err = "读取图片失败：" + err.Error()
		return
	}
	a.genSetImage(data, filepath.Base(path), mimeOf(path))
}

func (a *App) genSetImage(data []byte, name, mime string) {
	g := &a.ai.gen
	el, err := ui.DecodeImage(data)
	if err != nil {
		g.Err = "这张图片无法读取：" + err.Error()
		return
	}
	g.Image, g.ImageName, g.ImageMIME, g.ImageEl = data, name, mime, el
	g.Err = ""
}

func mimeOf(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	}
	return "image/png"
}

func humanSize(n int) string {
	switch {
	case n > 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n > 1<<10:
		return fmt.Sprintf("%d KB", n/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}
