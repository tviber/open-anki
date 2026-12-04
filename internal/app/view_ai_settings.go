package app

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"openanki/internal/ai"
	"openanki/internal/llm"
)

// aiSettings is the AI section of the settings: the providers, the models that
// tasks go to, and the learner's standing preference. It is deliberately
// optional: everything here can be left alone.
func (a *App) aiSettings(c *ui.Context, t *ui.Theme) {
	if a.ai == nil {
		return
	}
	providers := a.ai.cfg.Providers

	a.group(c, t, "AI 模型", "可选：未配置时复习、制卡与统计完全不受影响", func() {
		a.settingRow(c, t, len(providers) > 0, "状态",
			"API Key 与请求都由本机发出，卡片内容只在这台机器上。", func() {
				if a.aiReady() {
					ui.Text(c, "已启用").FontSize(11).Bold().TextColor(t.Success)
				} else {
					ui.Text(c, "未启用").FontSize(11).TextColor(t.TextMuted)
				}
			})
		for i := range providers {
			i := i
			a.providerRow(c, t, i)
		}
		if a.compact {
			a.aiProviderAddCompact(c, t, len(providers) > 0)
			return
		}
		ui.Row(c).Padding(12, 14).Gap(10).AlignItems(ui.Center).Children(func() {
			add := ui.Button(c, "").Label("添加服务商").FontSize(11.5)
			add.Children(func() {
				icon(c, iconPlus).Size(13, 13).TextColor(t.Text)
				ui.Text(c, "添加服务商").FontSize(11.5).TextColor(t.Text)
			})
			if add.Clicked() {
				a.openProviderDialog(llm.Specs[0].Name, -1)
			}
			ui.Spacer(c)
			switch {
			case a.ai.keys.InFile():
				ui.Text(c, "密钥保存在本机文件（系统钥匙串不可用）").
					FontSize(9.5).TextColor(t.TextMuted)
			case len(providers) > 0:
				ui.Text(c, "密钥保存在系统钥匙串，不在数据库里").
					FontSize(9.5).TextColor(t.TextMuted)
			}
		})
	})

	if len(providers) > 0 {
		a.aiModelSettings(c, t)
	}
}

// aiProviderAddCompact is the add action on a phone: an icon, a full-width
// touch target, and the key-storage hint on its own line.
func (a *App) aiProviderAddCompact(c *ui.Context, t *ui.Theme, configured bool) {
	ui.Column(c).FillWidth().Padding(12, 14).Gap(8).Children(func() {
		add := ui.Button(c, "").Label("添加服务商").
			Height(mobileTouch).FillWidth().Radius(mobileRadius)
		add.Children(func() {
			icon(c, iconPlus).Size(16, 16).TextColor(t.Text)
			ui.Text(c, "添加服务商").FontSize(12).TextColor(t.Text)
		})
		if add.Clicked() {
			a.openProviderDialog(llm.Specs[0].Name, -1)
		}
		switch {
		case a.ai.keys.InFile():
			ui.Text(c, "钥匙保存在本机文件，系统钥匙串不可用").
				FontSize(10).TextColor(t.TextMuted).MaxLines(2)
		case configured:
			ui.Text(c, "钥匙保存在系统钥匙串，不写入数据库").
				FontSize(10).TextColor(t.TextMuted).MaxLines(2)
		}
	})
}

// providerRow is one configured service, with what it needs and where to test
// or change it.
func (a *App) providerRow(c *ui.Context, t *ui.Theme, index int) {
	p := a.ai.cfg.Providers[index]
	if a.compact {
		a.providerRowCompact(c, t, p, index)
		if index < len(a.ai.cfg.Providers)-1 {
			ui.Box(c).Height(1).FillWidth().Background(t.Border)
		}
		return
	}
	ui.Row(c).Padding(13, 16).Gap(14).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				ui.Text(c, p.Label).FontSize(12.5).TextColor(t.Text)
				ui.Text(c, kindLabel(p.Kind)).FontSize(9).TextColor(t.TextMuted).
					Padding(1, 5).Radius(4).Border(1, t.Border)
				if !p.KeyOptional() && p.KeyHint == "" {
					ui.Text(c, "缺少 Key").FontSize(9).TextColor(t.Danger)
				}
			})
			ui.Text(c, p.BaseURL).FontSize(10).TextColor(t.TextMuted).
				NoWrap().MaxLines(1).MaxWidth(520)
			models := "文本：" + orNone(p.TextModel)
			if p.Sees() {
				models += "　视觉：" + p.VisionModel
			} else {
				models += "　视觉：未配置"
			}
			ui.Text(c, models).FontSize(10).TextColor(t.TextMuted).NoWrap().MaxLines(1)
			if msg := a.ai.models[p.ID]; msg != "" {
				ui.Text(c, msg).FontSize(9.5).TextColor(t.TextMuted).MaxLines(2)
			}
		})
		if ui.Button(c, "测试").FontSize(10.5).Height(24).Padding(0, 9).Clicked() {
			a.testProvider(p.ID)
		}
		if ui.Button(c, "编辑").FontSize(10.5).Height(24).Padding(0, 9).Clicked() {
			a.openProviderDialog(specNameFor(p), index)
		}
		if ui.Button(c, "删除").FontSize(10.5).Height(24).Padding(0, 9).Clicked() {
			a.ai.keys.Delete(p.ID)
			a.ai.cfg.Remove(p.ID)
			delete(a.ai.models, p.ID)
			a.saveAIConfig()
			a.message = "已删除 " + p.Label
		}
	})
	if index < len(a.ai.cfg.Providers)-1 {
		ui.Box(c).Height(1).FillWidth().Background(t.Border)
	}
}

// providerRowCompact stacks the endpoint and model facts before the actions,
// so a long URL cannot push the buttons past the phone's edge.
func (a *App) providerRowCompact(c *ui.Context, t *ui.Theme, p ai.Provider, index int) {
	ui.Column(c).FillWidth().Padding(14, 16).Gap(12).Children(func() {
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			ui.Row(c).FillWidth().Gap(7).AlignItems(ui.Center).Wrap().Children(func() {
				ui.Text(c, p.Label).FontSize(12.5).TextColor(t.Text)
				ui.Text(c, kindLabel(p.Kind)).FontSize(9).TextColor(t.TextMuted).
					Padding(1, 5).Radius(4).Border(1, t.Border)
				if !p.KeyOptional() && p.KeyHint == "" {
					ui.Text(c, "缺少 Key").FontSize(9).TextColor(t.Danger)
				}
			})
			ui.Text(c, p.BaseURL).FontSize(10).TextColor(t.TextMuted).MaxLines(2)
			models := "文本：" + orNone(p.TextModel)
			if p.Sees() {
				models += "　视觉：" + p.VisionModel
			} else {
				models += "　视觉：未配置"
			}
			ui.Text(c, models).FontSize(10).TextColor(t.TextMuted).MaxLines(2)
			if msg := a.ai.models[p.ID]; msg != "" {
				ui.Text(c, msg).FontSize(9.5).TextColor(t.TextMuted).MaxLines(3)
			}
		})
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			if ui.Button(c, "测试").FontSize(11).Height(mobileTouch).
				Grow(1).Clicked() {
				a.testProvider(p.ID)
			}
			if ui.Button(c, "编辑").FontSize(11).Height(mobileTouch).
				Grow(1).Clicked() {
				a.openProviderDialog(specNameFor(p), index)
			}
			if ui.Button(c, "删除").FontSize(11).Height(mobileTouch).
				Grow(1).Clicked() {
				a.ai.keys.Delete(p.ID)
				a.ai.cfg.Remove(p.ID)
				delete(a.ai.models, p.ID)
				a.saveAIConfig()
				a.message = "已删除 " + p.Label
			}
		})
	})
}

func kindLabel(k llm.Kind) string {
	switch k {
	case llm.Anthropic:
		return "Anthropic 协议"
	case llm.Gemini:
		return "Gemini 协议"
	}
	return "OpenAI 兼容"
}

func orNone(s string) string {
	if strings.TrimSpace(s) == "" {
		return "未配置"
	}
	return s
}

// specNameFor finds the catalogue entry a provider came from, for the dialog:
// by name first, then by endpoint, so that an entry added before a model was
// renamed still opens on the right line.
func specNameFor(p ai.Provider) string {
	for _, s := range llm.Specs {
		if s.Name == p.Label && s.Kind == p.Kind {
			return s.Name
		}
	}
	for _, s := range llm.Specs {
		if s.Kind == p.Kind && s.BaseURL != "" && strings.HasPrefix(p.BaseURL, s.BaseURL) {
			return s.Name
		}
	}
	return llm.SpecForKind(p.Kind).Name
}

// aiModelSettings picks the models for each kind of work and keeps the study
// preference.
func (a *App) aiModelSettings(c *ui.Context, t *ui.Theme) {
	a.group(c, t, "任务模型", "不同工作可以走不同的模型", func() {
		a.taskRow(c, t, false, "文本任务", "讲解、追问、变式，以及从文字拆卡。", false)
		a.taskRow(c, t, true, "视觉任务", "读截图、拍照与图表。没有可用模型时，读图入口隐藏。", true)
	})

	a.group(c, t, "学习偏好", "每张卡片的讲解都会带上它，软件不写死任何学科", func() {
		ui.Column(c).Padding(13, 16).Gap(6).Children(func() {
			ui.Text(c, "全局").FontSize(12).TextColor(t.Text)
			ui.Text(c, "例如：用通俗、零跳步的方式讲解；侧重考试高频考点；先给直觉再给定义。").
				FontSize(10).TextColor(t.TextMuted).MaxLines(2)
			ui.TextArea(c, &a.ai.cfg.Study).Height(62).FontSize(11.5).FillWidth()
			if a.compact {
				if ui.Button(c, "保存偏好").FontSize(12).Height(mobileTouch).
					FillWidth().Clicked() {
					a.saveAIConfig()
					a.message = "学习偏好已保存"
				}
			} else {
				ui.Row(c).Children(func() {
					ui.Spacer(c)
					if ui.Button(c, "保存偏好").FontSize(10.5).Height(24).Clicked() {
						a.saveAIConfig()
						a.message = "学习偏好已保存"
					}
				})
			}
		})
		ui.Box(c).Height(1).FillWidth().Background(t.Border)
		ui.Column(c).Padding(13, 16).Gap(6).Children(func() {
			deck := a.deckPath
			if deck == "" {
				ui.Text(c, "牌组级提示").FontSize(12).TextColor(t.Text)
				ui.Text(c, "先在侧栏选一个牌组，就能为它单独加一句要求。").
					FontSize(10).TextColor(t.TextMuted)
				return
			}
			ui.Text(c, "当前牌组："+deck).FontSize(12).TextColor(t.Text).MaxLines(2)
			ui.Text(c, "只对这个牌组生效，例如「这是语言考试，讲解时给出例句」。").
				FontSize(10).TextColor(t.TextMuted).MaxLines(2)
			note := a.ai.cfg.Decks[deck]
			ui.TextArea(c, &note).Height(52).FontSize(11.5).FillWidth()
			if a.compact {
				if ui.Button(c, "保存到本牌组").FontSize(12).Height(mobileTouch).
					FillWidth().Clicked() {
					if a.ai.cfg.Decks == nil {
						a.ai.cfg.Decks = map[string]string{}
					}
					if strings.TrimSpace(note) == "" {
						delete(a.ai.cfg.Decks, deck)
					} else {
						a.ai.cfg.Decks[deck] = note
					}
					a.saveAIConfig()
					a.message = "已保存本牌组的提示"
				}
			} else {
				ui.Row(c).Children(func() {
					ui.Spacer(c)
					if ui.Button(c, "保存到本牌组").FontSize(10.5).Height(24).Clicked() {
						if a.ai.cfg.Decks == nil {
							a.ai.cfg.Decks = map[string]string{}
						}
						if strings.TrimSpace(note) == "" {
							delete(a.ai.cfg.Decks, deck)
						} else {
							a.ai.cfg.Decks[deck] = note
						}
						a.saveAIConfig()
						a.message = "已保存本牌组的提示"
					}
				})
			}
		})
	})
}

// taskRow is one drop-down of models for a kind of work.
func (a *App) taskRow(c *ui.Context, t *ui.Theme, last bool, label, desc string, vision bool) {
	choices := a.ai.cfg.Choices(vision)
	current := ai.Task{}
	if vision {
		current = a.ai.cfg.Vision
	} else {
		current = a.ai.cfg.Text
	}
	a.settingRow(c, t, last, label, desc, func() {
		if len(choices) == 0 {
			ui.Text(c, "没有可用模型").FontSize(10.5).TextColor(t.TextMuted)
			return
		}
		labels := make([]string, len(choices))
		for i, ch := range choices {
			labels[i] = ch.Label
		}
		picked := labels[0]
		if idx := a.ai.cfg.ChoiceIndex(current, vision); idx >= 0 {
			picked = labels[idx]
		}
		sel := ui.Select(c, &picked, labels)
		if a.compact {
			sel.FillWidth().Height(mobileTouch)
		} else {
			sel.Width(230)
		}
		if sel.Changed() {
			for i, l := range labels {
				if l != picked {
					continue
				}
				task := ai.Task{Provider: choices[i].Provider, Model: choices[i].Model}
				if vision {
					a.ai.cfg.Vision = task
				} else {
					a.ai.cfg.Text = task
				}
				a.saveAIConfig()
				break
			}
		}
	})
}

// testProvider runs a connectivity check off the main thread.
func (a *App) testProvider(id string) {
	if _, ok := a.ai.cfg.Provider(id); !ok {
		return
	}
	a.ai.models[id] = "测试中…"
	win := a.Win
	go func() {
		msg, err := a.ai.svc.Test(a.ctx, id)
		if win == nil {
			return
		}
		win.Update(func() {
			if err != nil {
				a.ai.models[id] = "失败：" + err.Error()
				return
			}
			a.ai.models[id] = msg
		})
	}()
}

// ---------------------------------------------------------------------------
// The provider form

func (a *App) openProviderDialog(specName string, index int) {
	spec := llm.SpecByName(specName)
	d := aiDialog{
		Open:        true,
		Spec:        spec.Name,
		Kind:        string(spec.Kind),
		Label:       spec.Name,
		BaseURL:     spec.BaseURL,
		TextModel:   spec.TextModel,
		VisionModel: spec.VisionModel,
	}
	if index >= 0 && index < len(a.ai.cfg.Providers) {
		p := a.ai.cfg.Providers[index]
		d.ID = p.ID
		d.Kind = string(p.Kind)
		d.Label = p.Label
		d.BaseURL = p.BaseURL
		d.TextModel = p.TextModel
		d.VisionModel = p.VisionModel
		d.KeyHint = p.KeyHint
		d.Spec = specNameFor(p)
	}
	a.ai.dlg = d
}

func (a *App) providerDialog(c *ui.Context, t *ui.Theme) {
	if a.ai == nil || !a.ai.dlg.Open {
		return
	}
	d := &a.ai.dlg
	ui.Modal(c, &d.Open, func() {
		if a.compact {
			title := "添加服务商"
			if d.ID != "" {
				title = "编辑服务商"
			}
			a.providerDialogCompact(c, t, d, title)
			return
		}
		ui.Column(c).Width(600).Padding(20, 22).Gap(12).Children(func() {
			title := "添加服务商"
			if d.ID != "" {
				title = "编辑服务商"
			}
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, title).FontSize(15).Bold()
				ui.Spacer(c)
				ui.Text(c, "Esc 关闭").FontSize(10).TextColor(t.TextMuted)
			})

			names := make([]string, len(llm.Specs))
			for i, s := range llm.Specs {
				names[i] = s.Name
			}
			a.dialogField(c, t, "服务商", func() {
				picked := d.Spec
				if ui.Select(c, &picked, names).Grow(1).Changed() {
					a.applySpec(&picked)
				}
			})
			a.dialogField(c, t, "名称", func() {
				ui.TextInput(c, &d.Label).Grow(1).Placeholder("显示在列表里的名字")
			})
			a.dialogField(c, t, "Base URL", func() {
				ui.TextInput(c, &d.BaseURL).Grow(1).
					Placeholder(llm.SpecForKind(llm.Kind(d.Kind)).BaseURL)
			})
			a.dialogField(c, t, "API Key", func() {
				hint := "粘贴服务商的 Key，保存在系统钥匙串"
				if d.KeyHint != "" {
					hint = "已保存 " + d.KeyHint + "，留空则不修改"
				}
				ui.TextInput(c, &d.Key).Grow(1).Password().Placeholder(hint)
			})
			a.dialogField(c, t, "文本模型", func() {
				ui.TextInput(c, &d.TextModel).Grow(1).Placeholder("例如 gpt-6.1-sol")
			})
			a.dialogField(c, t, "视觉模型", func() {
				ui.TextInput(c, &d.VisionModel).Grow(1).Placeholder("留空则不支持读图")
			})

			if note := llm.SpecByName(d.Spec).Note; note != "" {
				ui.Text(c, note).FontSize(10).TextColor(t.TextMuted).MaxLines(2)
			}
			if d.Err != "" {
				ui.Text(c, d.Err).FontSize(10.5).TextColor(t.Danger).MaxLines(3)
			}

			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if d.Testing {
					ui.Spinner(c).Size(13, 13)
					ui.Text(c, "正在连接…").FontSize(10.5).TextColor(t.TextMuted)
				} else {
					if ui.Button(c, "测试连接").FontSize(10.5).Height(26).Clicked() {
						a.testDialogProvider()
					}
					if d.TestMsg != "" {
						ui.Text(c, d.TestMsg).FontSize(9.5).TextColor(t.TextMuted).
							MaxWidth(240).MaxLines(2)
					}
				}
				ui.Spacer(c)
				if ui.Button(c, "取消").FontSize(11.5).Clicked() {
					d.Open = false
				}
				if ui.PrimaryButton(c, "保存").FontSize(11.5).Width(84).Clicked() {
					a.saveProvider()
				}
			})
		})
	})
}

// providerDialogCompact keeps the form's title and its test/save actions in
// place while the fields occupy the one scrolling region between them.
func (a *App) providerDialogCompact(c *ui.Context, t *ui.Theme, d *aiDialog, title string) {
	ui.Column(c).Width(a.dialogContentWidth(c, t, 600)).
		Height(a.dialogContentHeight(c, t)).Gap(12).Children(func() {
		a.dialogTitleRow(c, t, title, &d.Open)

		a.dialogScrollBody(c, 12, func() {
			names := make([]string, len(llm.Specs))
			for i, s := range llm.Specs {
				names[i] = s.Name
			}
			a.dialogField(c, t, "服务商", func() {
				picked := d.Spec
				if ui.Select(c, &picked, names).FillWidth().
					Height(mobileTouch).Changed() {
					a.applySpec(&picked)
				}
			})
			a.dialogField(c, t, "名称", func() {
				ui.TextInput(c, &d.Label).FillWidth().
					Height(mobileTouch).Placeholder("在服务商列表里显示的名称")
			})
			a.dialogField(c, t, "Base URL", func() {
				ui.TextInput(c, &d.BaseURL).FillWidth().Height(mobileTouch).
					Placeholder(llm.SpecForKind(llm.Kind(d.Kind)).BaseURL)
			})
			a.dialogField(c, t, "API Key", func() {
				hint := "粘贴 Key，留空则沿用系统钥匙串"
				if d.KeyHint != "" {
					hint = "已保存 " + d.KeyHint + "，留空则不修改"
				}
				ui.TextInput(c, &d.Key).FillWidth().Height(mobileTouch).
					Password().Placeholder(hint)
			})
			a.dialogField(c, t, "文本模型", func() {
				ui.TextInput(c, &d.TextModel).FillWidth().
					Height(mobileTouch).Placeholder("例如 gpt-6.1-sol")
			})
			a.dialogField(c, t, "视觉模型", func() {
				ui.TextInput(c, &d.VisionModel).FillWidth().
					Height(mobileTouch).Placeholder("留空表示不支持读图")
			})
			if note := llm.SpecByName(d.Spec).Note; note != "" {
				ui.Text(c, note).FontSize(10.5).TextColor(t.TextMuted).MaxLines(3)
			}
		})

		if d.Err != "" {
			ui.Text(c, d.Err).FontSize(11).TextColor(t.Danger).MaxLines(3)
		}

		ui.Column(c).FillWidth().Gap(8).Children(func() {
			if d.Testing {
				ui.Row(c).FillWidth().Height(mobileTouch).Gap(8).
					AlignItems(ui.Center).Children(func() {
					ui.Spinner(c).Size(14, 14)
					ui.Text(c, "正在测试连接").FontSize(11.5).TextColor(t.TextMuted)
				})
			} else {
				if ui.Button(c, "测试连接").FontSize(12).Height(mobileTouch).
					FillWidth().Clicked() {
					a.testDialogProvider()
				}
			}
			if d.TestMsg != "" {
				ui.Text(c, d.TestMsg).FontSize(10.5).TextColor(t.TextMuted).MaxLines(2)
			}
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				if ui.Button(c, "取消").FontSize(12).Height(mobileTouch).
					Grow(1).Clicked() {
					d.Open = false
				}
				if ui.PrimaryButton(c, "保存").FontSize(12).Height(mobileTouch).
					Grow(1).Clicked() {
					a.saveProvider()
				}
			})
		})
	})
}

// dialogField is a labelled row of the provider form.
func (a *App) dialogField(c *ui.Context, t *ui.Theme, label string, body func()) {
	if a.compact {
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Text(c, label).FontSize(11.5).TextColor(t.TextMuted)
			body()
		})
		return
	}
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(t.TextMuted).Width(72)
		body()
	})
}

// applySpec fills the form from a catalogue entry when the user picks another
// provider.
func (a *App) applySpec(name *string) {
	d := &a.ai.dlg
	spec := llm.SpecByName(*name)
	if d.Label == "" || d.Label == llm.SpecByName(d.Spec).Name {
		d.Label = spec.Name
	}
	d.Spec = spec.Name
	d.Kind = string(spec.Kind)
	d.BaseURL = spec.BaseURL
	d.TextModel = spec.TextModel
	d.VisionModel = spec.VisionModel
	d.TestMsg = ""
}

// providerFromDialog is the entry the form describes.
func (a *App) providerFromDialog() ai.Provider {
	d := &a.ai.dlg
	spec := llm.SpecByName(d.Spec)
	kind := llm.Kind(d.Kind)
	if kind == "" {
		kind = spec.Kind
	}
	p := ai.Provider{
		ID:          d.ID,
		Kind:        kind,
		Label:       strings.TrimSpace(d.Label),
		BaseURL:     llm.NormalizeBase(kind, d.BaseURL),
		TextModel:   strings.TrimSpace(d.TextModel),
		VisionModel: strings.TrimSpace(d.VisionModel),
	}
	if p.Label == "" {
		p.Label = spec.Name
	}
	return p
}

func (a *App) saveProvider() {
	d := &a.ai.dlg
	spec := llm.SpecByName(d.Spec)
	if strings.TrimSpace(d.BaseURL) == "" && spec.BaseURL == "" {
		d.Err = "请填写 Base URL"
		return
	}
	p := a.providerFromDialog()
	if p.TextModel == "" {
		d.Err = "请填写文本模型 ID"
		return
	}
	if p.ID == "" {
		p.ID = newProviderID()
	}
	hasKey := d.KeyHint != "" || a.ai.keys.Hint(p.ID) != ""
	if strings.TrimSpace(d.Key) == "" && !hasKey && !p.KeyOptional() {
		d.Err = "这个服务商需要 API Key"
		return
	}
	if k := strings.TrimSpace(d.Key); k != "" {
		if err := a.ai.keys.Set(p.ID, k); err != nil {
			d.Err = "保存密钥失败：" + err.Error()
			return
		}
	}
	p.KeyHint = a.ai.keys.Hint(p.ID)
	a.ai.cfg.Add(p)
	a.saveAIConfig()
	a.message = "已保存 " + p.Label
	d.Open = false
	d.Err = ""
}

// testDialogProvider checks the form's values before they are saved.
func (a *App) testDialogProvider() {
	d := &a.ai.dlg
	p := a.providerFromDialog()
	if p.TextModel == "" {
		d.Err = "先填写文本模型 ID"
		return
	}
	if p.ID == "" {
		p.ID = "pending"
	}
	key := strings.TrimSpace(d.Key)
	d.Testing = true
	d.TestMsg = ""
	d.Err = ""
	win := a.Win
	go func() {
		msg, err := a.ai.svc.TestProvider(a.ctx, p, key)
		if win == nil {
			return
		}
		win.Update(func() {
			d.Testing = false
			if err != nil {
				d.TestMsg = "连接失败：" + err.Error()
				return
			}
			d.TestMsg = msg
		})
	}()
}
