package app

import "github.com/egoist/mygo/ui"

// Layout tokens shared by the desktop and phone shells. Keeping the phone
// breakpoint and the touch measurements here stops each screen from inventing
// its own.
const (
	compactWidth = 960

	mobileGutter     float32 = 16
	mobileSectionGap float32 = 14
	mobileRadius     float32 = 12
	mobileTouch      float32 = 44
	// A segmented control has its own inset, so its outer frame needs a
	// little more room for every segment to reach the 44-point touch size.
	mobileSegmentedHeight float32 = mobileTouch + 6
	mobileTabHeight       float32 = 52
)

// mobileKeyboardInset tells the system bars from the on-screen keyboard in
// the window's bottom inset. A keyboard takes most of the inset; the home
// indicator takes a few points.
const mobileKeyboardInset float32 = 120

// dialogWidth keeps a dialog inside the phone's gutter while preserving the
// desktop's intended measure.
func (a *App) dialogWidth(c *ui.Context, desktop float32) float32 {
	if !a.compact {
		return desktop
	}
	width, _ := c.Size()
	return width - 2*mobileGutter
}

func mobileTabIndex(r Route) int {
	switch r {
	case RouteBrowse:
		return 1
	case RouteGenerate:
		return 2
	case RouteStats:
		return 3
	case RouteSettings:
		return 4
	}
	// Quest belongs to study; it keeps Study selected so the way back is
	// always one tap away.
	return 0
}

func mobileTabRoute(i int) Route {
	switch i {
	case 1:
		return RouteBrowse
	case 2:
		return RouteGenerate
	case 3:
		return RouteStats
	case 4:
		return RouteSettings
	}
	return RouteStudy
}
