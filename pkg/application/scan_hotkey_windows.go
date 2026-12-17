//go:build windows

package application

import (
	"log/slog"
	"strings"
	"time"
	"unsafe"

	"github.com/ilius/ayandict/v3/pkg/hotkey"
	qt "github.com/mappu/miqt/qt6"
)

type winMSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct {
		X int32
		Y int32
	}
}

var (
	scanHotkeyFilter          *qt.QAbstractNativeEventFilter
	scanHotkeyHandler         *hotkey.Handler
	scanHotkeyTimer           *qt.QTimer
	scanHotkeyReleaseTimer    *qt.QTimer
	scanHotkeyReleaseDeadline time.Time
	scanHotkeySequence        string
)

func (app *Application) setupScanHotkey() {
	scanHotkeyTimer = qt.NewQTimer()
	scanHotkeyTimer.SetSingleShot(true)
	scanHotkeyTimer.OnTimeout(func() {
		app.QueryPopup(qt.QGuiApplication_Clipboard().Text())
	})
	scanHotkeyReleaseTimer = qt.NewQTimer()
	scanHotkeyReleaseTimer.SetSingleShot(true)
	scanHotkeyReleaseTimer.OnTimeout(func() {
		handler := scanHotkeyHandler
		if handler == nil {
			return
		}
		if handler.ChordKeysDown() && time.Now().Before(scanHotkeyReleaseDeadline) {
			scanHotkeyReleaseTimer.Start(10)
			return
		}
		handler.CompleteScanSelection()
	})
	app.reloadScanHotkey()
}

func (app *Application) reloadScanHotkey() {
	app.stopScanHotkey()
	value := ""
	if conf != nil {
		value = strings.TrimSpace(conf.ScanPopupWindowsHotkey)
	}
	if value == "" {
		return
	}
	hwnd := app.window.WinId()
	handler, err := hotkey.Start(hwnd, value, func() {
		if scanHotkeyTimer != nil {
			scanHotkeyTimer.Start(60)
		}
	})
	if err != nil {
		slog.Error("failed to register scan popup hotkey", "hotkey", value, "err", err)
		return
	}
	filter := qt.NewQAbstractNativeEventFilter()
	filter.OnNativeEventFilter(func(eventType []byte, message unsafe.Pointer, result *uintptr) bool {
		if message == nil {
			return false
		}
		msg := (*winMSG)(message)
		if msg.Message != hotkey.WMHotKey {
			return false
		}
		switch handler.HandleHotkey(int(msg.WParam)) {
		case hotkey.ActionHandled:
			return true
		case hotkey.ActionScanSelection:
			if scanHotkeyReleaseTimer != nil {
				scanHotkeyReleaseDeadline = time.Now().Add(hotkey.SequenceTimeout)
				scanHotkeyReleaseTimer.Start(10)
			}
			return true
		default:
			return false
		}
	})
	app.InstallNativeEventFilter(filter)
	scanHotkeyFilter = filter
	scanHotkeyHandler = handler
	scanHotkeySequence = value
	slog.Info("registered scan popup hotkey", "hotkey", value)
}

func (app *Application) stopScanHotkey() {
	if scanHotkeyTimer != nil {
		scanHotkeyTimer.Stop()
	}
	if scanHotkeyReleaseTimer != nil {
		scanHotkeyReleaseTimer.Stop()
	}
	if scanHotkeyFilter != nil {
		app.RemoveNativeEventFilter(scanHotkeyFilter)
		scanHotkeyFilter.Delete()
		scanHotkeyFilter = nil
	}
	if scanHotkeyHandler != nil {
		scanHotkeyHandler.Close()
		scanHotkeyHandler = nil
	}
	if scanHotkeySequence != "" {
		slog.Info("unregistered scan popup hotkey", "hotkey", scanHotkeySequence)
		scanHotkeySequence = ""
	}
}
