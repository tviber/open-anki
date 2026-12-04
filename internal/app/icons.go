package app

import "github.com/egoist/mygo/ui"

// Icons are drawn as SVG so that they take the color of the text around them
// and stay sharp at any scale. A parse failure would be a bug at build time,
// but the app keeps working without the icon rather than refusing to start.
func svgIcon(body string) *ui.SVG {
	v, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
	if err != nil {
		return nil
	}
	return v
}

var (
	iconChevron = svgIcon(`<path d="M6 3.5 10.5 8 6 12.5"/>`)
	iconLayers  = svgIcon(`<path d="M8 2 2 5l6 3 6-3-6-3Z"/><path d="M2 8l6 3 6-3"/><path d="M2 11l6 3 6-3"/>`)
	iconChart   = svgIcon(`<path d="M2.5 13.5h11"/><path d="M4.5 11V7"/><path d="M8 11V3.5"/><path d="M11.5 11V5.5"/>`)
	iconGear    = svgIcon(`<circle cx="8" cy="8" r="2.2"/><path d="M8 1.8v1.4M8 12.8v1.4M2.2 8h1.4M12.4 8h1.4M3.9 3.9l1 1M11.1 11.1l1 1M12.1 3.9l-1 1M4.9 11.1l-1 1"/>`)
	iconFlame   = svgIcon(`<path d="M8 14c2.5 0 4-1.7 4-3.8 0-2.6-2.4-3.6-2.4-6.2 0-.7.2-1.3.5-1.9C8.6 2.7 7 4.6 7 6.3c0 1 .4 1.7.4 2.3 0 .8-.6 1.3-1.2 1.3-.7 0-1.2-.6-1.2-1.5C4.3 9.3 4 10.1 4 10.9 4 12.6 5.6 14 8 14Z"/>`)
	iconHash    = svgIcon(`<path d="M6 2.5 5 13.5M11 2.5l-1 11M3 6h10M2.5 10h10"/>`)
	iconPlus    = svgIcon(`<path d="M8 3v10M3 8h10"/>`)
	iconMinus   = svgIcon(`<path d="M3 8h10"/>`)
	iconUndo    = svgIcon(`<path d="M3 7h7a3.5 3.5 0 1 1 0 7H6"/><path d="M5.5 4 2.5 7l3 3"/>`)
	iconPlay    = svgIcon(`<path d="M5 3.5v9l7-4.5-7-4.5Z"/>`)
	iconPencil  = svgIcon(`<path d="M11.5 2.5 13.5 4.5 6 12l-2.5.5.5-2.5 7.5-7.5Z"/>`)
	iconTrash   = svgIcon(`<path d="M3 4.5h10M6.5 4.5V3h3v1.5M4.5 4.5l.6 8.2c0 .5.4.8.9.8h4c.5 0 .9-.3.9-.8l.6-8.2"/>`)
	iconFolder  = svgIcon(`<path d="M2 4.5C2 3.7 2.7 3 3.5 3h2.8l1.3 1.6h4.9c.8 0 1.5.7 1.5 1.5v5.4c0 .8-.7 1.5-1.5 1.5h-9C2.7 13 2 12.3 2 11.5v-7Z"/>`)
	iconSparkle = svgIcon(`<path d="M8 2.5 9.3 6 12.8 7.3 9.3 8.6 8 12.1 6.7 8.6 3.2 7.3 6.7 6 8 2.5Z"/>`)
	iconTrophy  = svgIcon(`<path d="M5 2.5h6v3.2a3 3 0 0 1-6 0V2.5Z"/><path d="M5 4H2.8v1.2A2.1 2.1 0 0 0 5 7.3M11 4h2.2v1.2a2.1 2.1 0 0 1-2.2 2.1M8 8.7v2.8M5.5 13.5h5"/>`)
	iconClock   = svgIcon(`<circle cx="8" cy="8" r="5.8"/><path d="M8 4.8V8l2.2 1.4"/>`)
	iconCheck   = svgIcon(`<path d="M3.5 8.5 6.5 11.5 12.5 4.5"/>`)
	iconClose   = svgIcon(`<path d="M4 4l8 8M12 4l-8 8"/>`)
	iconShield  = svgIcon(`<path d="M8 2.2 13 4v3.7c0 3-1.9 5-5 6.1-3.1-1.1-5-3.1-5-6.1V4l5-1.8Z"/>`)
	iconArrow   = svgIcon(`<path d="M3 8h10M9 4l4 4-4 4"/>`)
	iconBook    = svgIcon(`<path d="M2.5 3.5c1.8-.8 3.6-.8 5.5 0v9c-1.9-.8-3.7-.8-5.5 0v-9Z"/><path d="M13.5 3.5c-1.8-.8-3.6-.8-5.5 0v9c1.9-.8 3.7-.8 5.5 0v-9Z"/>`)
	iconMore    = svgIcon(`<circle cx="3.5" cy="8" r=".8" fill="currentColor" stroke="none"/><circle cx="8" cy="8" r=".8" fill="currentColor" stroke="none"/><circle cx="12.5" cy="8" r=".8" fill="currentColor" stroke="none"/>`)
)

// icon draws an icon when it parsed, and nothing when it did not.
func icon(c *ui.Context, s *ui.SVG) ui.Element {
	if s == nil {
		return ui.Box(c)
	}
	return ui.Icon(c, s)
}

var iconSearch = svgIcon(`<circle cx="7" cy="7" r="4.2"/><path d="M10.2 10.2 13.5 13.5"/>`)
