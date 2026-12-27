package application

import (
	"encoding/json"
	"log/slog"
	"os"
	"path"

	"github.com/ilius/ayandict/v3/pkg/qtcommon/qsettings"
	"github.com/ilius/ayandict/v3/pkg/qtutils"
	qt "github.com/mappu/miqt/qt6"
)

var mainWindowPath = path.Join(stateDir, qsettings.QS_mainwindow+".json")

type MainWindowSettings struct {
	X            int  `json:"x"`
	Y            int  `json:"y"`
	Width        int  `json:"w"`
	Height       int  `json:"h"`
	Maximized    bool `json:"max"`
	SearchMode   int  `json:"searchmode"`
	ActivityType int  `json:"activitytype"`
}

func (s *MainWindowSettings) Save() {
	b, err := json.Marshal(s)
	if err != nil {
		slog.Error("error encoding main window settings", "err", err, "path", mainWindowPath)
		return
	}
	err = os.WriteFile(mainWindowPath, b, 0o644)
	if err != nil {
		slog.Error("error saving main window settings", "err", err, "path", mainWindowPath)
	}
}

func (s *MainWindowSettings) Load() {
	b, err := os.ReadFile(mainWindowPath)
	if err != nil {
		if !os.IsNotExist(err) {
			slog.Error("error reading main window settings", "err", err, "path", mainWindowPath)
		}
		return
	}
	err = json.Unmarshal(b, s)
	if err != nil {
		slog.Error("error decoding main window settings", "err", err, "path", mainWindowPath)
	}
}

func (app *Application) saveMainWindowSettings() {
	// slog.Debug("Saving main window geometry")
	pos := app.window.Pos()
	size := app.window.Size()
	// what is window.SaveState()
	s := &MainWindowSettings{
		X:            pos.X(),
		Y:            pos.Y(),
		Width:        size.Width(),
		Height:       size.Height(),
		Maximized:    app.window.IsMaximized(),
		SearchMode:   app.searchModeCombo.CurrentIndex(),
		ActivityType: app.activityTypeCombo.CurrentIndex(),
	}
	s.Save()
}

func (app *Application) restoreMainWindowSettings() {
	s := &MainWindowSettings{}
	s.Load()
	window := app.window
	qtutils.SetWinPosition(window.QWidget, s.X, s.Y)
	qtutils.SetWinSize(window.QWidget, s.Width, s.Height)
	if s.Maximized {
		window.ShowMaximized()
	}
	if s.SearchMode > 0 {
		app.searchModeCombo.SetCurrentIndex(s.SearchMode)
	}
	app.activityTypeCombo.SetCurrentIndex(s.ActivityType)
}

func (app *Application) scheduleMainWindowSettingsSave() {
	if app.mainWindowSettingsTimer == nil {
		app.mainWindowSettingsTimer = qt.NewQTimer()
		app.mainWindowSettingsTimer.SetSingleShot(true)
		app.mainWindowSettingsTimer.OnTimeout(app.saveMainWindowSettings)
	}
	app.mainWindowSettingsTimer.Start(500)
}

func (app *Application) setupMainWindowSettings() {
	app.window.OnMoveEvent(func(super func(*qt.QMoveEvent), event *qt.QMoveEvent) {
		super(event)
		app.scheduleMainWindowSettingsSave()
	})
	app.window.OnResizeEvent(func(super func(*qt.QResizeEvent), event *qt.QResizeEvent) {
		super(event)
		app.scheduleMainWindowSettingsSave()
	})
}
