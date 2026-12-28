package qtutils

import (
	"log/slog"

	qt "github.com/mappu/miqt/qt6"
)

// PrimaryScreen returns the primary screen, falling back to the first available
// screen when no primary screen is set. It returns nil if there are no screens.
func PrimaryScreen() *qt.QScreen {
	primary := qt.QGuiApplication_PrimaryScreen()
	if primary != nil {
		return primary
	}
	screens := qt.QGuiApplication_Screens()
	if len(screens) == 0 {
		return nil
	}
	return screens[0]
}

// listScreens returns all screens with the primary screen first.
func listScreens() []*qt.QScreen {
	primary := PrimaryScreen()
	if primary == nil {
		return nil
	}
	screens := []*qt.QScreen{primary}
	for _, screen := range qt.QGuiApplication_Screens() {
		// MiQt creates a new Go wrapper per call, so compare the underlying pointers.
		if screen.UnsafePointer() != primary.UnsafePointer() {
			screens = append(screens, screen)
		}
	}
	return screens
}

// normalizeWinPosition keeps a window at (x, y) if it has enough visible area on
// any screen; otherwise it returns the position centered on the primary screen.
// The size is needed to check the window rectangle, not just its top-left point.
func normalizeWinPosition(size *qt.QSize, x int, y int) [2]int {
	width := size.Width()
	height := size.Height()
	screens := listScreens()
	if len(screens) == 0 {
		slog.Warn("SetWinPosition: no screens found")
		return [2]int{0, 0}
	}
	// Require up to 100px visible, but never more than the window itself:
	// small windows like the desktop widget are narrower than 100px.
	minVisibleX := min(100, width)
	minVisibleY := min(100, height)
	for _, screen := range screens {
		avail := screen.AvailableGeometry()
		left := avail.X()
		top := avail.Y()
		// The window overlaps this screen by at least minVisibleX/minVisibleY.
		if x+width >= left+minVisibleX && x <= left+avail.Width()-minVisibleX &&
			y+height >= top+minVisibleY && y <= top+avail.Height()-minVisibleY {
			return [2]int{x, y}
		}
	}
	// Fallback: center on the primary screen, including its geometry origin
	// (which may be non-zero on multi-monitor setups).
	avail := screens[0].AvailableGeometry()
	return [2]int{
		max(avail.X(), avail.X()+(avail.Width()-width)/2),
		max(avail.Y(), avail.Y()+(avail.Height()-height)/2),
	}
}

func SetWinPosition(window *qt.QWidget, x int, y int) {
	pos := normalizeWinPosition(window.Size(), x, y)
	if x != pos[0] || y != pos[1] {
		slog.Warn(
			"SetWinPosition: position is outside screens",
			"x", x, "y", y,
			"pos", pos,
		)
	}
	window.Move(pos[0], pos[1])
}

func SetWinSize(window *qt.QWidget, width int, height int) {
	if width <= 0 || height <= 0 {
		return
	}
	screen := window.Screen()
	if screen == nil {
		screen = qt.QGuiApplication_PrimaryScreen()
	}
	if screen != nil {
		avail := screen.AvailableGeometry()
		width = min(width, avail.Width())
		height = min(height, avail.Height())
	}
	if width <= 0 || height <= 0 {
		return
	}
	window.Resize(width, height)
}
