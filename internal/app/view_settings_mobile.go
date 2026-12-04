package app

import (
	"github.com/egoist/mygo/ui"
)

func (a *App) settingsCompact(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Fill().Children(func() {
		ui.Column(c).Padding(mobileGutter, mobileGutter, 10, mobileGutter).
			Gap(3).Children(func() {
			ui.Text(c, "设置").FontSize(20).Bold()
			ui.Text(c, "学习、AI、音频与数据。").FontSize(12).TextColor(t.TextMuted)
		})
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(0, mobileGutter, 24, mobileGutter).
				Gap(16).Children(func() {
				a.learningSettings(c, t)
				a.aiSettings(c, t)
				a.audioSettings(c, t)
				a.appearanceSettings(c, t)
				a.dataSettingsCompact(c, t)
				a.aboutCardCompact(c, t)
			})
		})
	})
}

func (a *App) groupCompact(c *ui.Context, t *ui.Theme, title, sub string, fn func()) {
	ui.Column(c).Gap(8).Children(func() {
		ui.Column(c).Gap(1).Children(func() {
			ui.Text(c, title).FontSize(11).Bold().TextColor(t.TextMuted)
			if sub != "" {
				ui.Text(c, sub).FontSize(10.5).TextColor(t.TextMuted)
			}
		})
		ui.Column(c).Radius(mobileRadius).Background(t.Background).
			Border(1, t.Border).Children(fn)
	})
}

// settingRowCompact gives the control its own line. A 160px slider beside a
// two-line description is the first thing to overflow a phone.
func (a *App) settingRowCompact(c *ui.Context, t *ui.Theme, last bool, label, desc string, control func()) {
	ui.Column(c).Padding(14, 16).Gap(10).Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, label).FontSize(12.5).TextColor(t.Text)
			if desc != "" {
				ui.Text(c, desc).FontSize(10.5).TextColor(t.TextMuted)
			}
		})
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(control)
	})
	if !last {
		ui.Box(c).Height(1).FillWidth().Background(t.Border)
	}
}

func settingsSliderWidth(compact bool) float32 {
	if compact {
		return 210
	}
	return 160
}

func (a *App) dataSettingsCompact(c *ui.Context, t *ui.Theme) {
	a.groupCompact(c, t, "数据", "全部数据都在本机。", func() {
		a.settingRowCompact(c, t, false, "导出 JSON", "整个收藏和复习状态。", func() {
			if ui.Button(c, "导出").FontSize(11.5).Height(mobileTouch).
				Padding(0, 12).Clicked() {
				a.exportJSON()
			}
		})
		a.settingRowCompact(c, t, false, "导入", "JSON、Markdown 或 Anki .apkg。", func() {
			if ui.Button(c, "选择文件").FontSize(11.5).Height(mobileTouch).
				Padding(0, 12).Clicked() {
				a.importFile()
			}
		})
		a.settingRowCompact(c, t, false, "重建示例卡组", "只补回被删除的示例卡组。", func() {
			if ui.Button(c, "重建").FontSize(11.5).Height(mobileTouch).
				Padding(0, 12).Clicked() {
				if err := a.db.Seed(a.ctx, a.srv.Dir); err != nil {
					a.message = err.Error()
					return
				}
				a.refresh(a.ctx)
				a.loadSession()
				a.message = "示例卡组已重建"
			}
		})
		a.settingRowCompact(c, t, true, "恢复学习资源", "日语、声乐技巧和资源卡组。", func() {
			if ui.Button(c, "恢复").FontSize(11.5).Height(mobileTouch).
				Padding(0, 12).Clicked() {
				if err := a.db.RestoreLibrary(a.ctx, a.srv.Dir); err != nil {
					a.message = err.Error()
					return
				}
				a.refresh(a.ctx)
				a.loadSession()
				a.message = "学习资源已恢复"
			}
		})
	})
}

func (a *App) aboutCardCompact(c *ui.Context, t *ui.Theme) {
	ui.Column(c).Gap(8).Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(30, 30).Radius(9).Background(t.Accent).Center().Children(func() {
				ui.Text(c, "C").FontSize(15).Bold().TextColor(t.AccentText)
			})
			ui.Column(c).Gap(1).Children(func() {
				ui.Text(c, "Cadence 1.0").FontSize(12).Bold()
				ui.Text(c, "Go 核心 · FSRS · MyGo + WebView").FontSize(10.5).
					TextColor(t.TextMuted)
			})
		})
		if a.message != "" {
			ui.Text(c, a.message).FontSize(10.5).TextColor(t.TextMuted).MaxLines(3)
		}
	})
}
