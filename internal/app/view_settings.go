package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *App) settingsView(c *ui.Context, t *ui.Theme) {
	if a.compact {
		a.settingsCompact(c, t)
		return
	}
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Padding(20, 26, 12, 26).Gap(6).Children(func() {
			ui.Text(c, "设置").FontSize(20).Bold()
			ui.Text(c, "调度、AI 模型、播放与外观的偏好，保存后立刻生效。").
				FontSize(11.5).TextColor(t.TextMuted)
		})
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(0, 26, 28, 26).Gap(18).MaxWidth(920).Children(func() {
				a.learningSettings(c, t)
				a.aiSettings(c, t)
				a.audioSettings(c, t)
				a.appearanceSettings(c, t)
				a.dataSettings(c, t)
				a.aboutCard(c, t)
			})
		})
	})
}

func (a *App) group(c *ui.Context, t *ui.Theme, title, sub string, fn func()) {
	if a.compact {
		a.groupCompact(c, t, title, sub, fn)
		return
	}
	ui.Column(c).Gap(8).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Baseline).Children(func() {
			ui.Text(c, title).FontSize(11).Bold().TextColor(t.TextMuted)
			ui.Text(c, sub).FontSize(10.5).TextColor(t.TextMuted)
		})
		ui.Column(c).Radius(11).Background(t.Background).Border(1, t.Border).Children(fn)
	})
}

func (a *App) settingRow(c *ui.Context, t *ui.Theme, last bool, label, desc string, control func()) {
	if a.compact {
		a.settingRowCompact(c, t, last, label, desc, control)
		return
	}
	ui.Row(c).Padding(13, 16).Gap(16).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, label).FontSize(12.5).TextColor(t.Text)
			if desc != "" {
				ui.Text(c, desc).FontSize(10.5).TextColor(t.TextMuted)
			}
		})
		control()
	})
	if !last {
		ui.Box(c).Height(1).FillWidth().Background(t.Border)
	}
}

func (a *App) learningSettings(c *ui.Context, t *ui.Theme) {
	a.group(c, t, "学习", "FSRS 的目标与每日节奏", func() {
		retention := a.pref.Retention
		a.settingRow(c, t, false, "目标记忆保持率",
			"越高，间隔越短、复习越多。0.90 是常用起点。", func() {
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Textf(c, "%.0f%%", retention*100).FontSize(11.5).TextColor(t.TextMuted).Width(38).
						TextAlign(ui.End)
					slider := ui.Slider(c, &retention, 0.70, 0.97).
						Width(settingsSliderWidth(a.compact)).Label("目标记忆保持率")
					if slider.Changed() {
						a.pref.Retention = retention
						a.savePrefs()
					}
				})
			})

		a.settingRow(c, t, false, "每天新卡上限",
			"一次复习里最多引入多少张没见过的卡片。", func() {
				if v, changed := a.stepper(c, t, a.pref.NewPerDay, 0, 200, 5); changed {
					a.pref.NewPerDay = v
					a.savePrefs()
					a.reloadSession()
				}
			})

		a.settingRow(c, t, true, "每日目标",
			"侧栏进度条按这个数字计算。", func() {
				if v, changed := a.stepper(c, t, a.pref.DailyGoal, 10, 500, 10); changed {
					a.pref.DailyGoal = v
					a.savePrefs()
				}
			})
	})
}

func (a *App) audioSettings(c *ui.Context, t *ui.Theme) {
	a.group(c, t, "音频", "卡片里的声音由 Go 播放", func() {
		speed := a.pref.AudioSpeed
		a.settingRow(c, t, false, "播放速度",
			"练习听辨时放慢一点，比反复听更有效。", func() {
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Textf(c, "%.2f×", speed).FontSize(11.5).TextColor(t.TextMuted).Width(44).
						TextAlign(ui.End)
					slider := ui.Slider(c, &speed, 0.5, 1.5).
						Width(settingsSliderWidth(a.compact)).Label("播放速度")
					if slider.Changed() {
						a.pref.AudioSpeed = speed
						a.savePrefs()
					}
				})
			})

		preserve := a.pref.PreservePitch
		a.settingRow(c, t, false, "变速时保持音高",
			"关掉之后是磁带式变速：加快就升调。", func() {
				if ui.Switch(c, &preserve).Label("变速时保持音高").Changed() {
					a.pref.PreservePitch = preserve
					a.savePrefs()
				}
			})

		auto := a.pref.AutoPlay
		a.settingRow(c, t, false, "卡片出现时自动播放",
			"正面一出现就放声音，翻面再放一次答案里的声音。", func() {
				if ui.Switch(c, &auto).Label("卡片出现时自动播放").Changed() {
					a.pref.AutoPlay = auto
					a.savePrefs()
				}
			})

		sounds := a.pref.GameSounds
		a.settingRow(c, t, false, "Quest 音效",
			"开花、收获、连击、升级、成就和护盾的轻量合成提示音。", func() {
				if ui.Switch(c, &sounds).Label("Quest 音效").Changed() {
					a.pref.GameSounds = sounds
					a.savePrefsQuiet()
				}
			})

		loop := a.pref.LoopAudio
		a.settingRow(c, t, false, "循环播放",
			"一段声音一直重复，直到换下一张卡：跟唱和影子跟读都用它。复习时按 L 切换。", func() {
				if ui.Switch(c, &loop).Label("循环播放").Changed() {
					a.pref.LoopAudio = loop
					a.savePrefs()
				}
			})

		kana := a.pref.KanaSpeech
		a.settingRow(c, t, false, "假名发音",
			"悬停日文时显示“听发音”，点击后联网合成并缓存；关闭后不再出现。", func() {
				if ui.Switch(c, &kana).Label("假名发音").Changed() {
					a.pref.KanaSpeech = kana
					a.savePrefs()
				}
			})

		a.settingRow(c, t, true, "试听", "播放示例牌组里的一段声音。", func() {
			play := ui.Button(c, "播放").FontSize(11.5)
			if a.compact {
				play.Height(mobileTouch).Padding(0, 14)
			}
			if play.Clicked() {
				if err := a.srv.Player.Play("pitch-c5.wav"); err != nil {
					a.message = err.Error()
				}
			}
		})
	})
}

func (a *App) appearanceSettings(c *ui.Context, t *ui.Theme) {
	a.group(c, t, "外观", "", func() {
		mode := 0
		switch a.pref.ThemeMode {
		case "light":
			mode = 1
		case "dark":
			mode = 2
		}
		a.settingRow(c, t, false, "主题", "跟随系统，或者固定一种明暗。", func() {
			control := ui.Segmented(c, &mode, "跟随系统", "浅色", "深色").Label("主题")
			if a.compact {
				control.Height(mobileSegmentedHeight)
			}
			if control.Changed() {
				a.pref.ThemeMode = []string{"system", "light", "dark"}[mode]
				a.savePrefs()
			}
		})
		hints := a.pref.ShowHints
		a.settingRow(c, t, true, "显示快捷键提示",
			"复习时在下方显示按键提示。", func() {
				if ui.Switch(c, &hints).Label("显示快捷键提示").Changed() {
					a.pref.ShowHints = hints
					a.savePrefs()
				}
			})
	})
}

func (a *App) dataSettings(c *ui.Context, t *ui.Theme) {
	if a.compact {
		a.dataSettingsCompact(c, t)
		return
	}
	a.group(c, t, "数据", "全部内容都在本机", func() {
		a.settingRow(c, t, false, "导出 JSON", "整份收藏，含调度状态，可再导入。", func() {
			if ui.Button(c, "导出").FontSize(11.5).Clicked() {
				a.exportJSON()
			}
		})
		a.settingRow(c, t, false, "导出 Markdown", "每个牌组一个文件，便于阅读和分享。", func() {
			if ui.Button(c, "导出").FontSize(11.5).Clicked() {
				a.exportMarkdown()
			}
		})
		a.settingRow(c, t, false, "导入", "支持本应用的 JSON、Markdown 与 Anki 的 .apkg。", func() {
			if ui.Button(c, "选择文件").FontSize(11.5).Clicked() {
				a.importFile()
			}
		})
		a.settingRow(c, t, false, "重建演示牌组",
			"只在演示牌组被删掉之后才需要。", func() {
				if ui.Button(c, "重新生成").FontSize(11.5).Clicked() {
					if err := a.db.Seed(a.ctx, a.srv.Dir); err != nil {
						a.message = err.Error()
						return
					}
					a.refresh(a.ctx)
					a.loadSession()
					a.message = "演示牌组已就绪"
				}
			})

		a.settingRow(c, t, true, "补回学习资源",
			"日语入门、唱歌技巧和资源导航是随应用附带的牌组；删掉之后可以在这里补回来。", func() {
				if ui.Button(c, "补回").FontSize(11.5).Clicked() {
					if err := a.db.RestoreLibrary(a.ctx, a.srv.Dir); err != nil {
						a.message = err.Error()
						return
					}
					a.refresh(a.ctx)
					a.loadSession()
					a.message = "学习资源已就绪"
				}
			})
	})
}

func (a *App) aboutCard(c *ui.Context, t *ui.Theme) {
	if a.compact {
		a.aboutCardCompact(c, t)
		return
	}
	ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(30, 30).Radius(9).Background(t.Accent).Center().Children(func() {
			ui.Text(c, "C").FontSize(15).Bold().TextColor(t.AccentText)
		})
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, "Cadence 1.0").FontSize(12).Bold()
			ui.Text(c, "纯 Go · 无 cgo · FSRS · MyGo 原生 UI + 嵌入式 WebView").
				FontSize(10.5).TextColor(t.TextMuted)
		})
		ui.Spacer(c)
		if a.message != "" {
			ui.Text(c, a.message).FontSize(10.5).TextColor(t.TextMuted).
				MaxWidth(320).MaxLines(2).TextAlign(ui.End)
		}
	})
}

// exportJSON writes the whole collection to a file the user picks.
func (a *App) exportJSON() {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.Win,
		Title:       "导出为 JSON",
		DefaultPath: fmt.Sprintf("cadence-%s.json", time.Now().Format("2006-01-02")),
		Filters:     []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
	})
	if err != nil || path == "" {
		return
	}
	if err := a.db.ExportJSON(a.ctx, path); err != nil {
		a.message = "导出失败：" + err.Error()
		return
	}
	a.message = "已导出到 " + path
}

func (a *App) exportMarkdown() {
	dir, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:    a.Win,
		Title:     "选择导出目录",
		Directory: true,
	})
	if err != nil || len(dir) == 0 {
		return
	}
	n, err := a.db.ExportMarkdown(a.ctx, dir[0])
	if err != nil {
		a.message = "导出失败：" + err.Error()
		return
	}
	a.message = fmt.Sprintf("已导出 %d 个牌组到 %s", n, dir[0])
}

func (a *App) importFile() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: a.Win,
		Title:  "导入卡片",
		Filters: []mygo.FileFilter{
			{Name: "卡片", Extensions: []string{"json", "md", "markdown", "apkg"}},
		},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	path := paths[0]
	res, err := a.db.Import(a.ctx, path, a.srv.Dir)
	if err != nil {
		a.message = "导入失败：" + err.Error()
		return
	}
	a.refresh(a.ctx)
	a.browse.Query = ""
	a.search()
	a.loadSession()
	a.message = fmt.Sprintf("已导入 %d 条笔记、%d 张卡片", res.Notes, res.Cards)
}
