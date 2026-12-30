package qdictmgr

import (
	"log/slog"
	"os"
	"path/filepath"
	"strconv"

	common "codeberg.org/ilius/go-dict-commons"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/dictmgr"
	"github.com/ilius/ayandict/v3/pkg/dictmgr/internal/dicts"
	"github.com/ilius/ayandict/v3/pkg/qtcommon"
	"github.com/ilius/ayandict/v3/pkg/qtcommon/qsettings"
	"github.com/ilius/ayandict/v3/pkg/qtutils"
	qt "github.com/mappu/miqt/qt6"
)

const (
	QS_dictManager = "dict_manager"

	dm_col_enable   = 0
	dm_col_header   = 1
	dm_col_symbol   = 2
	dm_col_entries  = 3
	dm_col_dictName = 4

	columns = 5
)

type DictManager struct {
	Dialog      *qt.QDialog
	TableWidget *qt.QTableWidget
	VolumeInput *qt.QSpinBox
	TextWidgets []qtcommon.HasSetFont

	infoMap map[string]common.Dictionary

	settingsMap map[string]*dicts.DictionarySettings

	app *qt.QApplication

	conf *config.Config

	toolbar   *qt.QToolBar
	buttonBox *qt.QDialogButtonBox
}

func makeDictInfoMap(infos []common.Dictionary) map[string]common.Dictionary {
	infoMap := make(map[string]common.Dictionary, len(infos))
	for _, info := range infos {
		infoMap[dicts.DictKey(info)] = info
	}
	return infoMap
}

// TODO: break down
func NewDictManager(
	app *qt.QApplication,
	parent *qt.QWidget,
	conf *config.Config,
) *DictManager {
	window := qt.NewQDialog(parent)
	window.SetWindowTitle("Dictionaries")
	qtutils.SetWinSize(
		window.QWidget,
		900, // width
		800, // height
	)

	infoMap := makeDictInfoMap(dicts.SnapshotDictList())

	qsettings.RestoreWindowGeometry(window.QWidget, QS_dictManager)

	table := qt.NewQTableWidget2()
	volumeInput := qt.NewQSpinBox2()
	toolbar := qt.NewQToolBar3()

	table.SetSelectionMode(qt.QAbstractItemView__SingleSelection)

	buttonBox := qt.NewQDialogButtonBox2()
	okButton := buttonBox.AddButton2("&OK", qt.QDialogButtonBox__AcceptRole)
	cancelButton := buttonBox.AddButton2("&Cancel", qt.QDialogButtonBox__RejectRole)

	okButton.OnClicked(window.Accept)
	cancelButton.OnClicked(window.Reject)

	dictMgr := &DictManager{
		Dialog:      window,
		TableWidget: table,
		VolumeInput: volumeInput,
		settingsMap: map[string]*dicts.DictionarySettings{},
		TextWidgets: []qtcommon.HasSetFont{
			table,
			toolbar,
			okButton,
			cancelButton,
		},
		infoMap:   infoMap,
		app:       app,
		conf:      conf,
		toolbar:   toolbar,
		buttonBox: buttonBox,
	}
	dictMgr.prepareWidgets()
	return dictMgr
}

func (dm *DictManager) newItem(text string) *qt.QTableWidgetItem {
	item := qt.NewQTableWidgetItem2(text)
	item.SetFlags(qt.ItemIsSelectable | qt.ItemIsEnabled)
	return item
}

func (dm *DictManager) setItem(
	index int,
	dictKey string,
	ds *dicts.DictionarySettings,
) {
	table := dm.TableWidget
	info, ok := dm.infoMap[dictKey]
	if !ok {
		slog.Error("dictKey not in infoMap", "dictKey", dictKey)
		return
	}
	dictName := info.DictName()
	enabledItem := qt.NewQTableWidgetItem()
	if ds.Order < 0 {
		enabledItem.SetCheckState(qt.Unchecked)
	} else {
		enabledItem.SetCheckState(qt.Checked)
	}
	table.SetItem(
		index,         // row
		dm_col_enable, // column
		enabledItem,
	)

	headerItem := qt.NewQTableWidgetItem()
	if ds.HideTermsHeader {
		headerItem.SetCheckState(qt.Unchecked)
	} else {
		headerItem.SetCheckState(qt.Checked)
	}
	table.SetItem(
		index,         // row
		dm_col_header, // column
		headerItem,
	)

	symbolItem := dm.newItem(ds.Symbol)
	symbolItem.SetFlags(qt.ItemIsEnabled |
		qt.ItemIsSelectable |
		qt.ItemIsEditable)
	table.SetItem(
		index,         // row
		dm_col_symbol, // column
		symbolItem,
	)

	entriesText := ""
	entries, err := info.EntryCount()
	if err != nil {
		slog.Error("error from info.EntryCount: " + err.Error())
	} else {
		entriesText = strconv.FormatInt(int64(entries), 10)
	}
	table.SetItem(
		index,          // row
		dm_col_entries, // column
		dm.newItem(entriesText),
	)
	nameItem := dm.newItem(dictName)
	nameItem.SetData(int(qt.UserRole), qt.NewQVariant14(dictKey))
	table.SetItem(
		index,           // row
		dm_col_dictName, // column
		nameItem,
	)
}

func (dm *DictManager) toolbarUp() {
	table := dm.TableWidget
	// slog.Info("DictManager", "SelectedIndexes", table.SelectedItems())
	row := table.CurrentRow()
	if row < 1 {
		return
	}
	for col := range columns {
		item1 := table.TakeItem(row, col)
		item2 := table.TakeItem(row-1, col)
		table.SetItem(
			row-1,
			col, // column
			item1,
		)
		table.SetItem(
			row,
			col, // column
			item2,
		)
	}
	table.SetCurrentCell(row-1, table.CurrentColumn())
}

func (dm *DictManager) toolbarDown() {
	table := dm.TableWidget
	row := table.CurrentRow()
	if row > table.RowCount()-2 {
		return
	}
	for col := range columns {
		item1 := table.TakeItem(row, col)
		item2 := table.TakeItem(row+1, col)
		table.SetItem(
			row+1,
			col, // column
			item1,
		)
		table.SetItem(
			row,
			col, // column
			item2,
		)
	}
	table.SetCurrentCell(row+1, table.CurrentColumn())
}

func (dm *DictManager) openInfoFile() {
	table := dm.TableWidget
	row := table.CurrentRow()
	if row < 0 {
		return
	}
	nameItem := table.Item(row, dm_col_dictName)
	if nameItem == nil {
		return
	}
	dictKey := nameItem.Data(int(qt.UserRole)).ToString()
	dic := dicts.LookupDict(dictKey)
	if dic == nil {
		slog.Error("no dictionary was found with this key: " + dictKey)
		return
	}
	path := dic.InfoPath()
	if path == "" {
		return
	}
	url := qt.NewQUrl()
	url.SetScheme("file")
	url.SetPath2(path, qt.QUrl__TolerantMode)
	_ = qt.QDesktopServices_OpenUrl(url)
}

func (dm *DictManager) openFolder() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		slog.Error("error in os.UserHomeDir: " + err.Error())
		return
	}
	for _, p := range dm.conf.DirectoryList {
		if !filepath.IsAbs(p) {
			p = filepath.Join(homeDir, p)
		}
		url := qt.NewQUrl()
		url.SetScheme("file")
		url.SetPath2(p, qt.QUrl__TolerantMode)
		_ = qt.QDesktopServices_OpenUrl(url)
	}
}

func (dm *DictManager) setupTableColumns() {
	table := dm.TableWidget

	table.SetHorizontalHeaderItem(
		dm_col_enable,
		qt.NewQTableWidgetItem2(""),
	)
	table.SetHorizontalHeaderItem(
		dm_col_header,
		qt.NewQTableWidgetItem2("Terms\nHeader"),
	)
	table.SetHorizontalHeaderItem(
		dm_col_symbol,
		qt.NewQTableWidgetItem2("Sym"),
	)
	table.SetHorizontalHeaderItem(
		dm_col_entries,
		qt.NewQTableWidgetItem2("Entries"),
	)
	table.SetHorizontalHeaderItem(
		dm_col_dictName,
		qt.NewQTableWidgetItem2("Name"),
	)

	header := table.HorizontalHeader()
	header.SetSectionResizeMode2(dm_col_enable, qt.QHeaderView__ResizeToContents)
	header.SetSectionResizeMode2(dm_col_header, qt.QHeaderView__ResizeToContents)
	header.SetSectionResizeMode2(dm_col_symbol, qt.QHeaderView__ResizeToContents)
	header.SetSectionResizeMode2(dm_col_entries, qt.QHeaderView__ResizeToContents)
	header.SetSectionResizeMode2(dm_col_dictName, qt.QHeaderView__Stretch)
	header.ResizeSections(qt.QHeaderView__ResizeToContents)
}

func (dm *DictManager) prepareWidgets() {
	var selectedDictSettings *dicts.DictionarySettings

	table := dm.TableWidget
	volumeInput := dm.VolumeInput

	table.SetColumnCount(columns)

	dm.setupTableColumns()

	extraOptionsWidget := qt.NewQWidget2()
	extraOptionsVBox := qt.NewQVBoxLayout2()
	extraOptionsWidget.SetLayout(extraOptionsVBox.Layout())
	extraOptionsWidget.Hide()

	flagsCBWidget := NewDictFlagsCheckboxes(extraOptionsWidget.Hide)
	extraOptionsVBox.AddWidget(flagsCBWidget.QWidget)

	audioHBox := qt.NewQHBoxLayout2()
	audioHBox.AddSpacing(30)

	audioAutoPlayCheckbox := qt.NewQCheckBox3("Audio Auto-play")
	makeCheckMarkBig(audioAutoPlayCheckbox)
	audioHBox.AddWidget(audioAutoPlayCheckbox.QWidget)
	audioAutoPlayCheckbox.OnClickedWithChecked(func(checked bool) {
		if selectedDictSettings == nil {
			slog.Warn("OnClickedWithChecked: selectedDictSettings == nil")
			return
		}
		selectedDictSettings.AudioAutoPlayDisable = !checked
	})

	audioHBox.AddStretchWithStretch(1)

	audioHBox.AddWidget(qt.NewQLabel3("Audio Volume:").QWidget)
	volumeInput.SetMinimum(0)
	volumeInput.SetMaximum(999)
	audioHBox.AddWidget(volumeInput.QWidget)
	audioHBox.AddStretchWithStretch(3)
	extraOptionsVBox.AddLayout(audioHBox.Layout())
	volumeInput.OnValueChanged(func(value int) {
		if selectedDictSettings == nil {
			slog.Warn("ConnectValueChanged: selectedDictSettings == nil")
			return
		}
		selectedDictSettings.AudioVolume = value
	})

	mainVBox := qt.NewQVBoxLayout2()
	mainVBox.AddWidget3(
		table.QWidget,
		3, // stretch
		0, // alignment
	)
	mainVBox.AddWidget3(
		extraOptionsWidget,
		1, // stretch
		0, // alignment
	)

	mainHBox := qt.NewQHBoxLayout2()
	mainHBox.AddLayout2(mainVBox.Layout(), 1)

	toolbar := dm.toolbar
	toolbarVBox := qt.NewQVBoxLayout2()
	toolbarVBox.AddSpacing(80)
	toolbarVBox.AddWidget(toolbar.QWidget)
	toolbarVBox.SetContentsMargins(
		0, // left
		0, // top
		0, // right
		0, // bottom
	)

	mainHBox.AddLayout(toolbarVBox.Layout())
	toolbar.SetOrientation(qt.Vertical)

	style := qt.QApplication_Style()
	tbOpt := qt.NewQStyleOptionToolBar()
	toolbar.SetIconSize(qt.NewQSize2(48, 48))

	{
		icon := style.StandardIcon(
			qt.QStyle__SP_ArrowUp, // standardIcon
			tbOpt.QStyleOption,
			nil, // widget
		)
		action := toolbar.AddAction2(icon, "Up")
		action.OnTriggered(dm.toolbarUp)
	}
	_ = toolbar.AddSeparator()
	{
		icon := style.StandardIcon(
			qt.QStyle__SP_ArrowDown, // standardIcon
			tbOpt.QStyleOption,
			nil, // widget
		)
		action := toolbar.AddAction2(icon, "Down")
		action.OnTriggered(dm.toolbarDown)
	}
	_ = toolbar.AddSeparator()
	{
		icon := style.StandardIcon(
			qt.QStyle__SP_FileIcon, // standardIcon
			tbOpt.QStyleOption,
			nil, // widget
		)
		action := toolbar.AddAction2(icon, "Open Info File")
		action.OnTriggered(dm.openInfoFile)
	}
	_ = toolbar.AddSeparator()
	{
		icon := style.StandardIcon(
			qt.QStyle__SP_DirOpenIcon, // standardIcon
			tbOpt.QStyleOption,
			nil, // widget
		)
		action := toolbar.AddAction2(icon, "Open Directories")
		action.OnTriggered(dm.openFolder)
	}
	_ = toolbar.AddSeparator()
	{
		icon := style.StandardIcon(
			qt.QStyle__SP_BrowserReload, // standardIcon
			tbOpt.QStyleOption,
			nil, // widget
		)
		action := toolbar.AddAction2(icon, "Reload Dictionaries")
		action.OnTriggered(dm.reloadDictsClicked)
	}
	_ = toolbar.AddSeparator()
	{
		icon := style.StandardIcon(
			qt.QStyle__SP_DialogCloseButton, // standardIcon
			tbOpt.QStyleOption,
			nil, // widget
		)
		action := toolbar.AddAction2(icon, "Close All Dictionaries")
		action.OnTriggered(dictmgr.CloseDicts)
	}

	table.OnCurrentCellChanged(func(row, column, prevRow, prevColumn int) {
		if column < 3 || row < 0 {
			extraOptionsWidget.Hide()
			return
		}
		nameItem := table.Item(row, dm_col_dictName)
		if nameItem == nil {
			extraOptionsWidget.Hide()
			return
		}
		dictKey := nameItem.Data(int(qt.UserRole)).ToString()
		ds := dm.settingsMap[dictKey]
		if ds == nil {
			extraOptionsWidget.Hide()
			return
		}
		selectedDictSettings = ds
		flagsCBWidget.SetActiveDictSetting(ds)
		audioAutoPlayCheckbox.SetChecked(!ds.AudioAutoPlayDisable)
		volumeInput.SetValue(ds.AudioVolume)
		extraOptionsWidget.Show()
	})

	mainBox := qt.NewQVBoxLayout(dm.Dialog.QWidget)
	mainBox.AddLayout2(mainHBox.Layout(), 1)
	mainBox.AddWidget(dm.buttonBox.QWidget)

	dm.addTableItems()

	qsettings.SetupWindowGeometrySave(dm.Dialog, dm.Dialog.QObject, QS_dictManager)
}

func (dm *DictManager) Delete() {
	if dm == nil || dm.Dialog == nil {
		return
	}
	dm.Dialog.Delete()
	dm.Dialog = nil
	dm.TableWidget = nil
	dm.VolumeInput = nil
	dm.TextWidgets = nil
	dm.infoMap = nil
	dm.settingsMap = nil
	dm.toolbar = nil
	dm.buttonBox = nil
	dm.app = nil
	dm.conf = nil
}

func (dm *DictManager) addTableItems() {
	table := dm.TableWidget
	var dictList []common.Dictionary
	globalSettings := map[string]*dicts.DictionarySettings{}
	dicts.Read(func() {
		dictList = make([]common.Dictionary, len(dicts.DictList))
		copy(dictList, dicts.DictList)
		for key, ds := range dicts.DictSettingsMap {
			if ds != nil {
				globalSettings[key] = ds.Clone()
			}
		}
	})
	table.SetRowCount(len(dictList))
	for index, dic := range dictList {
		dictKey := dicts.DictKey(dic)
		ds := dm.settingsMap[dictKey]
		if ds == nil {
			if global := globalSettings[dictKey]; global != nil {
				ds = global
			} else {
				slog.Info("dict manager: found new dict", "dictName", dic.DictName())
				ds = dicts.NewDictSettings(dic, index)
				ds.Hash = dicts.Hash(dic)
			}
			dm.settingsMap[dictKey] = ds
		}
		dm.setItem(index, dictKey, ds)
	}
}

func (dm *DictManager) reloadDictsClicked() {
	slog.Info("Reloading dictionaries")
	InitDicts(dm.conf, true)
	dm.infoMap = makeDictInfoMap(dicts.SnapshotDictList())
	dm.TableWidget.Clear()
	dm.setupTableColumns()
	dm.addTableItems()
}

func (dm *DictManager) updateMap() map[string]int {
	table := dm.TableWidget
	order := map[string]int{}
	count := table.RowCount()
	for index := range count {
		enableItem := table.Item(index, dm_col_enable)
		headerItem := table.Item(index, dm_col_header)
		symbolItem := table.Item(index, dm_col_symbol)
		nameItem := table.Item(index, dm_col_dictName)
		if enableItem == nil || headerItem == nil || symbolItem == nil || nameItem == nil {
			slog.Error("dict manager: missing table item", "row", index)
			continue
		}
		disable := enableItem.CheckState() != qt.Checked
		hideHeader := headerItem.CheckState() != qt.Checked
		symbol := symbolItem.Text()
		dictKey := nameItem.Data(int(qt.UserRole)).ToString()
		value := index + 1
		if disable {
			value = -value
		}
		order[dictKey] = value
		ds := dm.settingsMap[dictKey]
		if ds == nil {
			ds = &dicts.DictionarySettings{}
			dm.settingsMap[dictKey] = ds
		}
		ds.HideTermsHeader = hideHeader
		ds.Symbol = symbol
		ds.Order = value
	}
	return order
}

// Run shows the dialog, if it Cancel was clicked it returns false
// if OK was clicked, then applies and saves changes
// and returs true
func (dm *DictManager) Run() bool {
	if dm.Dialog.Exec() != int(qt.QDialog__Accepted) {
		return false
	}
	order := dm.updateMap()
	var settingsCopy map[string]*dicts.DictionarySettings
	dicts.Write(func() {
		for dictKey := range order {
			ds := dm.settingsMap[dictKey]
			if ds == nil {
				continue
			}
			global := dicts.DictSettingsMap[dictKey]
			if global == nil {
				dicts.DictSettingsMap[dictKey] = ds.Clone()
			} else {
				global.HideTermsHeader = ds.HideTermsHeader
				global.Symbol = ds.Symbol
				global.Order = ds.Order
				global.Flags = ds.Flags
				global.AudioAutoPlayDisable = ds.AudioAutoPlayDisable
				global.AudioVolume = ds.AudioVolume
			}
		}
		dicts.DictsOrder = order
		dicts.ReorderLocked(order)

		for _, dic := range dicts.DictList {
			disabled := dic.Disabled()
			dic.SetDisabled(order[dicts.DictKey(dic)] < 0)
			if disabled && !dic.Disabled() {
				err := dic.Load()
				if err != nil {
					slog.Error("error in dic.Load: " + err.Error())
				}
			}
		}

		settingsCopy = make(map[string]*dicts.DictionarySettings, len(dicts.DictSettingsMap))
		for key, ds := range dicts.DictSettingsMap {
			if ds != nil {
				settingsCopy[key] = ds.Clone()
			}
		}
	})

	err := dicts.SaveDictsSettings(settingsCopy)
	if err != nil {
		slog.Error("error in saving dicts settings: " + err.Error())
	}
	return true
}
