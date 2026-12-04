package app

import "github.com/egoist/mygo/ui"

// dialogContentWidth keeps a dialog inside the Modal's own inset as well as
// the panel padding. The helper stays local until every dialog shares it.
func (a *App) dialogContentWidth(c *ui.Context, t *ui.Theme, desktop float32) float32 {
	if !a.compact {
		return desktop
	}
	width, _ := c.Size()
	return width - 4*t.Space(5)
}

// dialogContentHeight leaves the title, footer and safe areas visible while
// the middle of a long form scrolls.
func (a *App) dialogContentHeight(c *ui.Context, t *ui.Theme) float32 {
	_, height := c.Size()
	top, _, bottom, _ := c.SafeArea()
	return height - 4*t.Space(5) - top - bottom
}

// dialogTitleRow keeps the desktop Escape hint, while phones get a real
// 44-point close target.
func (a *App) dialogTitleRow(c *ui.Context, t *ui.Theme, title string, open *bool) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		size := float32(15)
		if a.compact {
			size = 17
		}
		ui.Text(c, title).FontSize(size).Bold()
		ui.Spacer(c)
		if a.compact {
			close := ui.ButtonBase(c).Label("关闭").Size(mobileTouch, mobileTouch).Radius(8)
			close.Children(func() {
				icon(c, iconClose).Size(16, 16).TextColor(t.TextMuted)
			})
			if close.Clicked() {
				*open = false
			}
			return
		}
		ui.Text(c, "Esc 关闭").FontSize(10).TextColor(t.TextMuted)
	})
}

// dialogScrollBody is the one scroll region in a compact dialog.
func (a *App) dialogScrollBody(c *ui.Context, gap float32, fn func()) {
	ui.Scroll(c).Grow(1).Basis(0).FillWidth().MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().Gap(gap).Children(fn)
	})
}
