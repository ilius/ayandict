package frequencytable

import (
	"log/slog"
	"strconv"
	"time"

	"github.com/ilius/ayandict/v3/pkg/activity"
	"github.com/ilius/ayandict/v3/pkg/asyncsave"
	"github.com/ilius/ayandict/v3/pkg/config"
	qt "github.com/mappu/miqt/qt6"
)

func NewFrequencyView(
	storage *activity.ActivityStorage,
	maxSize int,
) *FrequencyTable {
	widget := qt.NewQTableWidget2()
	widget.SetColumnCount(2)

	widget.OnItemClicked(func(item *qt.QTableWidgetItem) {
		widget.ItemActivated(item)
	})

	view := &FrequencyTable{
		QTableWidget: widget,
		storage:      storage,
		maxSize:      maxSize,
		KeyMap:       map[string]int{},
		Counts:       map[string]int{},
	}
	view.saver = asyncsave.New(500*time.Millisecond, func() {
		view.SaveNoError()
	})
	return view
}

type FrequencyTable struct {
	*qt.QTableWidget

	storage *activity.ActivityStorage

	maxSize int

	Counts map[string]int
	Keys   []string
	KeyMap map[string]int

	saver *asyncsave.Saver
}

func (view *FrequencyTable) ScheduleSave() {
	if config.PrivateMode {
		return
	}
	if view.saver != nil {
		view.saver.Trigger()
	}
}

func (view *FrequencyTable) Flush() {
	if config.PrivateMode {
		return
	}
	if view.saver != nil {
		view.saver.Flush()
	}
}

func (view *FrequencyTable) SaveChan() chan<- time.Time {
	if view.saver != nil {
		return view.saver.SaveChan()
	}
	return nil
}

func (view *FrequencyTable) Clear() {
	view.storage.ClearFrequency()
	view.Counts = map[string]int{}
	view.Keys = []string{}
	view.KeyMap = map[string]int{}
	view.QTableWidget.SetRowCount(0)
}

func (view *FrequencyTable) newItem(text string) *qt.QTableWidgetItem {
	item := qt.NewQTableWidgetItem2(text)
	item.SetFlags(qt.ItemIsSelectable | qt.ItemIsEnabled)
	return item
}

func (view *FrequencyTable) addNew(key string, count int) {
	index := len(view.Keys)
	view.KeyMap[key] = index
	view.Keys = append(view.Keys, key)
	view.Counts[key] = count

	for index > 0 && count >= view.Counts[view.Keys[index-1]] {
		index = view.moveUp(key)
	}

	view.InsertRow(index)
	view.setItemForKey(index, key)
	view.Trim()
}

func (view *FrequencyTable) moveUp(key string) int {
	index := view.KeyMap[key]
	prevKey := view.Keys[index-1]

	view.Keys[index-1] = key
	view.Keys[index] = prevKey
	view.KeyMap[key] = index - 1
	view.KeyMap[prevKey] = index

	return index - 1
}

func (view *FrequencyTable) setItemForKey(index int, key string) {
	view.SetItem(
		index, // row
		0,     // column
		view.newItem(key),
	)
	view.SetItem(
		index, // row
		1,     // column
		view.newItem(
			strconv.FormatInt(int64(view.Counts[key]), 10),
		),
	)
}

func (view *FrequencyTable) Add(key string, plus int) {
	if config.PrivateMode {
		return
	}
	view.storage.AddFrequency(key, plus)
	index, ok := view.KeyMap[key]
	if !ok {
		view.addNew(key, plus)
		return
	}
	count := view.Counts[key] + plus
	view.Counts[key] = count

	view.RemoveRow(index)

	for index > 0 && count >= view.Counts[view.Keys[index-1]] {
		index = view.moveUp(key)
	}

	view.InsertRow(index)
	view.setItemForKey(index, key)
}

func (view *FrequencyTable) Load() error {
	countList, err := view.storage.LoadFrequency()
	if err != nil {
		return err
	}
	for _, item := range countList {
		view.addNew(item.Word, item.Count)
	}
	return nil
}

func (view *FrequencyTable) Trim() {
	// to avoid trimming on every new item
	if len(view.Counts)-view.maxSize < 10 {
		return
	}
	newKeys := view.Keys[:view.maxSize]
	newKeyMap := map[string]int{}
	newCounts := map[string]int{}
	for _, key := range newKeys {
		newKeyMap[key] = view.KeyMap[key]
		newCounts[key] = view.Counts[key]
	}
	view.Keys = newKeys
	view.KeyMap = newKeyMap
	view.Counts = newCounts
	view.SetRowCount(view.maxSize)
}

func (view *FrequencyTable) Save() error {
	if config.PrivateMode {
		return nil
	}
	return view.storage.SaveFrequency()
}

func (view *FrequencyTable) SaveNoError() {
	err := view.Save()
	if err != nil {
		slog.Error("Error saving frequency: " + err.Error())
	}
}
