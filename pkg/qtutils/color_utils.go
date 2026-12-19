package qtutils

import qt "github.com/mappu/miqt/qt6"

func HSVString(hue int, sat int, value int) string {
	color := qt.NewQColor()
	color.SetHsv(hue, sat, value)
	return color.ToQVariant().ToString()
}
