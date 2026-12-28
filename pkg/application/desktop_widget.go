package application

import (
	"log/slog"

	"github.com/ilius/ayandict/v3/pkg/qplatform"
	"github.com/ilius/ayandict/v3/pkg/qtcommon/qsettings"
	"github.com/ilius/ayandict/v3/pkg/utils"
	qt "github.com/mappu/miqt/qt6"
)

const dekstopWidgetSettingsName = "dekstop_widget"

func (app *Application) setupDekstopWidget() {
	if len(app.statusIconActions) == 0 {
		app.statusIconActions = app.createStatusIconActions()
	}
	pixmap, err := loadPNGPixmap(utils.IconPixName)
	if err != nil {
		slog.Error("failed to load icon image", "err", err)
		return
	}
	widget := qt.NewQWidget2()

	flags := qt.WindowStaysOnBottomHint | qt.Window | qt.FramelessWindowHint
	widget.SetWindowFlags(flags)

	layout := qt.NewQHBoxLayout(widget)

	label := qt.NewQLabel2()
	label.SetPixmap(pixmap)
	layout.AddWidget(label.QWidget)

	w := &DesktopWidget{
		QWidget: widget,
		app:     app,
	}
	app.desktopWidget = w
	w.init()
	w.Show()
}

type DesktopWidget struct {
	*qt.QWidget

	app *Application

	hideTimer      *qt.QTimer
	clickTimer     *qt.QTimer
	clickPosGlobal *qt.QPoint

	// dragPos: position of mouse relative to window, when drag starts
	dragPos *qt.QPoint

	// dragPosGlobal: position of mouse globally (in screen), when drag starts
	dragPosGlobal *qt.QPoint
}

func (w *DesktopWidget) init() {
	w.OnMousePressEvent(w.onMousePress)
	w.OnMouseMoveEvent(w.onMouseMove)
	w.OnMouseReleaseEvent(w.onMouseRelease)

	qsettings.RestoreWindowGeometry(w.QWidget, dekstopWidgetSettingsName)

	qsettings.SetupWindowGeometrySave(w, w.QObject, dekstopWidgetSettingsName)

	w.hideTimer = qt.NewQTimer2(w.QObject)
	w.hideTimer.SetSingleShot(true)
	w.hideTimer.OnTimeout(func() {
		qplatform.HideWindowFromTaskbar(w.QWidget)
	})
	w.hideTimer.Start(200)

	w.clickTimer = qt.NewQTimer2(w.QObject)
	w.clickTimer.SetSingleShot(true)
	w.clickTimer.OnTimeout(func() {
		if w.clickPosGlobal != nil && w.dragPosGlobal == w.clickPosGlobal {
			w.WindowHandle().StartSystemMove()
		}
	})

	// timer := qt.NewQTimer()
	// timer.SetSingleShot(true)
	// timer.OnTimeout(func() {
	// 	slog.Debug("------ OnTimeout: Lower")
	// 	w.Lower()
	// })
	// timer.Start(200)
}

func (w *DesktopWidget) popupMenu(event *qt.QMouseEvent) {
	if len(w.app.statusIconActions) == 0 {
		w.app.statusIconActions = w.app.createStatusIconActions()
	}
	menu := qt.NewQMenu(w.QWidget)
	menu.SetSeparatorsCollapsible(false)
	menuWidth := 0
	fm := w.FontMetrics()
	menu.AddActions(w.app.statusIconActions)
	for _, action := range w.app.statusIconActions {
		menuWidth = max(menuWidth, fm.HorizontalAdvance(action.Text()))
	}
	menuWidth += fm.HorizontalAdvance("M") + 32
	menu.SetMinimumWidth(menuWidth)
	menu.OnAboutToHide(func() {
		menu.DeleteLater()
	})
	menu.Popup(event.GlobalPos())
}

func (w *DesktopWidget) onMousePress(super func(*qt.QMouseEvent), event *qt.QMouseEvent) {
	switch event.Button() {
	case qt.RightButton:
		w.popupMenu(event)
	case qt.MiddleButton:
		w.dragPos = event.Pos()
		w.dragPosGlobal = event.GlobalPos()
		if !qplatform.CanMoveWindow() {
			w.WindowHandle().StartSystemMove()
		}
	case qt.LeftButton:
		w.dragPos = event.Pos()
		w.dragPosGlobal = event.GlobalPos()
		// On Wayland, we have to use QWindow.StartSystemMove
		// But then MouseReleaseEvent is never triggered and we can't detect a "click"
		// That's why we use a QTimer: after 100ms (can change this time with config)
		// we check if w.dragPosGlobal is the same pointer, then MouseRelease didn't
		// happen, so we assume user is trying to drag-move the window rather than clicking
		if !qplatform.CanMoveWindow() {
			w.clickPosGlobal = w.dragPosGlobal
			w.clickTimer.Start(conf.DesktopWidgetClickTime)
		}
	default:
		super(event)
	}
}

func (w *DesktopWidget) onMouseMove(super func(*qt.QMouseEvent), event *qt.QMouseEvent) {
	// event.Button() == qt.NoButton
	if w.dragPos == nil {
		super(event)
		return
	}
	w.Move(
		event.GlobalX()-w.dragPos.X(),
		event.GlobalY()-w.dragPos.Y(),
	)
}

func absInt(x int) int {
	return max(x, -x)
}

func (w *DesktopWidget) onMouseRelease(super func(*qt.QMouseEvent), event *qt.QMouseEvent) {
	if event.Button() != qt.LeftButton {
		super(event)
		return
	}
	if w.dragPosGlobal != nil {
		pos := event.GlobalPos()
		dx := absInt(pos.X() - w.dragPosGlobal.X())
		dy := absInt(pos.Y() - w.dragPosGlobal.Y())
		if dx < 2 && dy < 2 {
			w.app.statusIconActivate()
		}
		w.dragPosGlobal = nil
	}
	w.dragPos = nil
	super(event)
}
