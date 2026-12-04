package app

import (
	"embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/mascot.png assets/mascot-sheet.png assets/mascot-fever.png
var questArtFS embed.FS

var (
	questArtOnce   sync.Once
	questMascotPNG *ui.Bitmap
	questSpritePNG *ui.Bitmap
	questFeverPNG  *ui.Bitmap
)

func loadQuestArt() {
	load := func(name string) *ui.Bitmap {
		data, err := questArtFS.ReadFile(name)
		if err != nil {
			return nil
		}
		bmp, err := ui.DecodeBitmap(data)
		if err != nil {
			return nil
		}
		return bmp
	}
	questMascotPNG = load("assets/mascot.png")
	questSpritePNG = load("assets/mascot-sheet.png")
	questFeverPNG = load("assets/mascot-fever.png")
}

// questMascot draws Koto, the study fox. The four-cell atlas is animated only
// on the Quest screen; the sidebar keeps a still frame so the navigation rail
// does not ask the compositor for a new frame forever.
func (a *App) questMascot(c *ui.Context, size float32, fever, animate bool) {
	questArtOnce.Do(loadQuestArt)

	if animate && questSpritePNG != nil {
		// A 4x1 atlas of 512px cells: rest, bounce, peak, settle.
		period := int64(150)
		if fever {
			period = 105
		}
		frame := int((c.Now().UnixMilli() / period) % 4)
		c.AnimationFrame()
		ui.Box(c).Size(size, size).Draw(func(p *ui.Painter, r ui.Rect) {
			p.ImageRegion(questSpritePNG,
				ui.Rect{X: float32(frame * 512), Y: 0, W: 512, H: 512},
				r, ui.ImageOptions{})
		})
		return
	}

	if fever && questFeverPNG != nil {
		ui.Image(c, questFeverPNG).Size(size, size).Fit(ui.Contain)
		return
	}
	if questMascotPNG != nil {
		ui.Image(c, questMascotPNG).Size(size, size).Fit(ui.Contain)
		return
	}

	t := c.Theme()
	bg := t.Accent.Alpha(0.12)
	fg := t.Accent
	if fever {
		bg = t.Warning.Alpha(0.17)
		fg = t.Warning
	}
	ui.Box(c).Size(size, size).Radius(size * 0.28).Center().Background(bg).
		Children(func() {
			icon(c, iconTrophy).FontSize(size * 0.42).TextColor(fg)
		})
}
