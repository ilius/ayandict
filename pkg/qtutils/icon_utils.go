package qtutils

import (
	qt "github.com/mappu/miqt/qt6"
)

func WidgetFontPixelSize(widget *qt.QWidget) float64 {
	font := widget.Font()
	if pixels := font.PixelSize(); pixels > 0 {
		return float64(pixels)
	}
	screen := widget.Screen()
	if screen != nil {
		dpi := screen.PhysicalDotsPerInch()
		points := font.PointSizeF()
		if dpi > 0 && points > 0 {
			return points * dpi / 72.0
		}
	}
	return float64(widget.FontMetrics().Height())
}

func NewFilledPathIcon(path *qt.QPainterPath, color *qt.QColor) *qt.QIcon {
	const size = 64
	pixmap := qt.NewQPixmap2(size, size)
	pixmap.FillWithFillColor(qt.NewQColor2(qt.Transparent))
	painter := qt.NewQPainter2(pixmap.QPaintDevice)
	painter.SetRenderHint(qt.QPainter__Antialiasing)
	painter.SetPenWithStyle(qt.NoPen)
	painter.SetBrush(qt.NewQBrush3(color))
	painter.DrawPath(path)
	painter.End()
	return qt.NewQIcon2(pixmap)
}
