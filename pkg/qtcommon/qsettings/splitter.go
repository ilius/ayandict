package qsettings

import (
	qt "github.com/mappu/miqt/qt6"
)

func SetupSplitterSizesSave(splitter *qt.QSplitter, mainKey string) {
	timer := qt.NewQTimer2(splitter.QObject)
	timer.SetSingleShot(true)
	timer.OnTimeout(func() {
		saveSplitterSizes(splitter, mainKey)
	})
	splitter.OnSplitterMoved(func(pos int, index int) {
		timer.Start(500)
	})
}

func saveSplitterSizes(splitter *qt.QSplitter, mainKey string) {
	saveJson(splitter.Sizes(), mainKey)
}

func RestoreSplitterSizes(splitter *qt.QSplitter, mainKey string) {
	sizes := loadJsonIntSlice(mainKey)
	if sizes == nil {
		return
	}
	splitter.SetSizes(sizes)
}
