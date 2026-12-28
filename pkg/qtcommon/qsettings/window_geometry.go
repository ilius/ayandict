package qsettings

import (
	"github.com/ilius/ayandict/v3/pkg/qtutils"
	qt "github.com/mappu/miqt/qt6"
)

// we need this because passing dialog.QWidget to SetupWindowGeometrySave causes:
// panic: miqt: can only override virtual methods for directly constructed types [recovered]
type windowSaveInterface interface {
	OnMoveEvent(func(func(*qt.QMoveEvent), *qt.QMoveEvent))
	OnResizeEvent(func(func(*qt.QResizeEvent), *qt.QResizeEvent))
	NormalGeometry() *qt.QRect
	IsMaximized() bool
}

func SaveWindowGeometry(window windowSaveInterface, mainKey string) {
	geom := window.NormalGeometry()
	// what is window.SaveState()
	s := &WindowSettings{
		X:         geom.X(),
		Y:         geom.Y(),
		Width:     geom.Width(),
		Height:    geom.Height(),
		Maximized: window.IsMaximized(),
	}
	s.Save(mainKey)
}

func RestoreWindowGeometry(window *qt.QWidget, mainKey string) {
	s := &WindowSettings{}
	s.Load(mainKey)
	if s.Width > 0 && s.Height > 0 {
		qtutils.SetWinSize(window, s.Width, s.Height)
		qtutils.SetWinPosition(window, s.X, s.Y)
	}
	if s.Maximized {
		window.SetWindowState(qt.WindowMaximized)
	}
}

func SetupWindowGeometrySave(
	window windowSaveInterface,
	parent *qt.QObject,
	mainKey string,
) {
	timer := qt.NewQTimer2(parent)
	timer.SetSingleShot(true)
	timer.OnTimeout(func() {
		SaveWindowGeometry(window, mainKey)
	})
	trigger := func() {
		timer.Start(500)
	}

	window.OnMoveEvent(func(super func(*qt.QMoveEvent), event *qt.QMoveEvent) {
		super(event)
		trigger()
	})
	window.OnResizeEvent(func(super func(*qt.QResizeEvent), event *qt.QResizeEvent) {
		super(event)
		trigger()
	})
}
