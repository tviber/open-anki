package app

import (
	"github.com/egoist/mygo/ui"
)

// stepper is a small number control: a minus, the value, a plus.
func (a *App) stepper(c *ui.Context, t *ui.Theme, value, lo, hi, step int) (int, bool) {
	changed := false
	ui.Row(c).Height(26).Radius(7).Border(1, t.Border).AlignItems(ui.Center).
		Background(t.Background).Children(func() {
		minus := ui.Box(c).Size(24, 24).Center().Radius(6).Cursor(ui.CursorPointer)
		if minus.Hovered() {
			minus.Background(t.Text.Alpha(0.06))
		}
		minus.Children(func() {
			icon(c, iconMinus).Size(12, 12).TextColor(t.TextMuted)
		})
		if minus.Clicked() && value-step >= lo {
			value -= step
			changed = true
		}

		ui.Textf(c, "%d", value).FontSize(11.5).TextColor(t.Text).
			Width(44).TextAlign(ui.Center)

		plus := ui.Box(c).Size(24, 24).Center().Radius(6).Cursor(ui.CursorPointer)
		if plus.Hovered() {
			plus.Background(t.Text.Alpha(0.06))
		}
		plus.Children(func() {
			icon(c, iconPlus).Size(12, 12).TextColor(t.TextMuted)
		})
		if plus.Clicked() && value+step <= hi {
			value += step
			changed = true
		}
	})
	return value, changed
}
