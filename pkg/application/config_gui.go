package application

import (
	"log/slog"
	"reflect"
	"sync"

	template "github.com/ilius/ayandict/v3/internal/tmpl/html"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/dictmgr/qdictmgr"
	"github.com/ilius/ayandict/v3/pkg/headerlib"
	"github.com/ilius/ayandict/v3/pkg/qlocalserver"
	"github.com/ilius/ayandict/v3/pkg/qtcommon"
	"github.com/ilius/ayandict/v3/pkg/scanpopup"
	qt "github.com/mappu/miqt/qt6"
)

var (
	conf      = &config.Config{}
	confMutex sync.Mutex

	headerTpl *template.Template
)

func LoadConfig() bool {
	confMutex.Lock()
	defer confMutex.Unlock()
	newConf, err := config.Load()
	if err != nil {
		slog.Error("failed to load config: " + err.Error())
		if headerTpl == nil {
			headerTpl = headerlib.DefaultHeaderTemplate()
		}
		qlocalserver.SetHeaderTemplate(headerTpl)
		return false
	}
	conf = newConf

	{
		tpl, err := headerlib.LoadHeaderTemplate(conf)
		if err != nil {
			slog.Error("error loading header template: " + err.Error())
			tpl = headerlib.DefaultHeaderTemplate()
		}
		headerTpl = tpl
		qlocalserver.SetHeaderTemplate(tpl)
	}
	return true
}

func shouldReloadDicts(currentList []string, newList []string) bool {
	if len(currentList) != len(newList) {
		return true
	}
	if len(newList) == 0 {
		return false
	}
	return !reflect.DeepEqual(newList, currentList)
}

func (app *Application) reloadFont() {
	font := qtcommon.ConfigFont(conf)
	// app.SetFont only applies to future widgets (DictManager for example)
	qt.QApplication_SetFont(font)
	for _, w := range qt.QApplication_AllWidgets() {
		w.SetFont(font)
	}
}

func (app *Application) reloadConfig() {
	slog.Info("Reloading config")
	currentDirList := conf.DirectoryList
	fontFamily := conf.FontFamily
	fontSize := conf.FontSize

	if !LoadConfig() {
		return
	}

	if conf.FontFamily != fontFamily || conf.FontSize != fontSize {
		app.reloadFont()
	}
	app.articleView.LoadUserStyle()

	if conf.Style != currentStyle {
		app.ReloadUserStyle()
	}
	if shouldReloadDicts(currentDirList, conf.DirectoryList) {
		app.destroyDictManager()
		qdictmgr.InitDicts(conf, true)
	}
	app.headerLabel.SetHeaderTemplate(headerTpl)
	app.headerLabel.SetWordWrap(conf.HeaderWordWrap)
	scanpopup.ReloadConfig(conf)
	app.audioCache.ReloadConfig()

	app.updateMiscButtonsPadding()
	app.updateTrayMenu()
	app.reloadScanHotkey()
}

func OpenConfig() {
	err := config.EnsureExists(conf)
	if err != nil {
		slog.Error("error checking/creating config file: "+err.Error(), "path", config.Path())
	}
	url := qt.NewQUrl()
	url.SetScheme("file")
	url.SetPath2(config.Path(), qt.QUrl__TolerantMode)
	_ = qt.QDesktopServices_OpenUrl(url)
}
