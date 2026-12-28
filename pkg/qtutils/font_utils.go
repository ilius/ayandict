package qtutils

import (
	"log/slog"

	qt "github.com/mappu/miqt/qt6"
)

// ScreenDPI returns the physical DPI of the screen, falling back to PrimaryScreen()
// if screen is nil. If the DPI is non-positive or no screen is available, it defaults to 96.0.
func ScreenDPI(screen *qt.QScreen) float64 {
	if screen == nil {
		screen = PrimaryScreen()
	}
	if screen != nil {
		if screenDPI := screen.PhysicalDotsPerInch(); screenDPI > 0 {
			return screenDPI
		}
	}
	return 96.0
}

func FontPixelSize(font *qt.QFont, screen *qt.QScreen) float64 {
	pixels := font.PixelSize()
	if pixels > 0 {
		return float64(pixels)
	}

	points := font.PointSizeF()
	dpi := ScreenDPI(screen)
	return points * dpi / 72.0
}

func FontPointSize(font *qt.QFont, dpi float64) float64 {
	points := font.PointSizeF()
	if points > 0 {
		return points
	}
	pixels := font.PixelSize()
	if pixels <= 0 {
		slog.Error("bad font size", "points", font.PointSizeF(), "pixels", pixels)
	}
	return float64(pixels) * 72.0 / dpi
}
