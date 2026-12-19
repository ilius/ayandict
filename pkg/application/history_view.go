package application

import (
	"log/slog"
	"time"

	"github.com/ilius/ayandict/v3/pkg/activity"
	"github.com/ilius/ayandict/v3/pkg/asyncsave"
	"github.com/ilius/ayandict/v3/pkg/config"
	qt "github.com/mappu/miqt/qt6"
)

type HistoryView struct {
	storage *activity.ActivityStorage
	maxSize int

	*qt.QListWidget

	doQuery func(string)
	saver   *asyncsave.Saver
}

func NewHistoryView(
	storage *activity.ActivityStorage,
	maxSize int,
	doQuery func(query string),
) *HistoryView {
	widget := qt.NewQListWidget(nil)
	h := &HistoryView{
		storage:     storage,
		maxSize:     maxSize,
		QListWidget: widget,
		doQuery:     doQuery,
	}
	h.saver = asyncsave.New(500*time.Millisecond, func() {
		h.Save()
	})
	h.setupCustomHandlers()
	return h
}

func (h *HistoryView) Load() error {
	history, err := h.storage.LoadHistory()
	if err != nil {
		return err
	}
	h.AddHistoryList(history)
	return nil
}

func (h *HistoryView) Save() {
	if config.PrivateMode {
		return
	}
	err := h.storage.SaveHistory()
	if err != nil {
		slog.Error("error saving history: " + err.Error())
	}
}

func (h *HistoryView) ScheduleSave() {
	if config.PrivateMode {
		return
	}
	if h.saver != nil {
		h.saver.Trigger()
	}
}

func (h *HistoryView) Flush() {
	if config.PrivateMode {
		return
	}
	if h.saver != nil {
		h.saver.Flush()
	}
}

func (h *HistoryView) SaveChan() chan<- time.Time {
	if h.saver != nil {
		return h.saver.SaveChan()
	}
	return nil
}

func (h *HistoryView) Add(query string) {
	if config.PrivateMode {
		return
	}
	slog.Debug("HistoryView: Add", "query", query)
	if !h.storage.AddHistory(query) {
		return
	}

	h.InsertItem2(0, query)
	h.TrimHistory(h.maxSize)
	if conf.HistoryAutoSave {
		h.ScheduleSave()
	}
	h.SetCurrentRow(0)
}

func (h *HistoryView) AddHistoryList(list []string) {
	for _, query := range list {
		h.InsertItem2(0, query)
	}
}

func (h *HistoryView) TrimHistory(maxSize int) {
	count := h.Count()
	if count <= maxSize {
		return
	}
	for i := maxSize; i < count; i++ {
		_ = h.TakeItem(maxSize)
	}
}

func (h *HistoryView) ClearHistory() {
	h.storage.ClearHistory()
	h.Clear()
	h.Save()
}

func (h *HistoryView) setupCustomHandlers() {
	doQuery := h.doQuery
	if doQuery == nil {
		panic("doQuery is not set")
	}

	h.OnMousePressEvent(func(super func(*qt.QMouseEvent), event *qt.QMouseEvent) {
		super(event)
		// slog.Info("HistoryView", "SelectedItems", h.SelectedItems())
		index := h.CurrentIndex()
		if index == nil {
			return
		}
		if index.Row() < 0 {
			return
		}
		h.Activated(index)
	})

	h.OnItemActivated(func(item *qt.QListWidgetItem) {
		doQuery(item.Text())
	})

	// we are doing query on MousePressEvent (before release, with any button)
	// so we don't need.OnItemClicked
	// unless we decide to have right-click do something else
	// view.OnItemClicked(func(item *qt.QListWidgetItem) {
	// 	doQuery(item.Text())
	// })
}

func (h *HistoryView) ClearCursor() {
	h.ClearSelection()
	h.ClearFocus()
	h.SetCurrentRow(-1)
}

func (h *HistoryView) GoBack() {
	row := h.CurrentRow() + 1
	if row > h.Count()-1 {
		return
	}
	h.SetCurrentRow(row)
	h.SetFocus()
	h.doQuery(h.Item(row).Text())
}

func (h *HistoryView) GoForward() {
	row := h.CurrentRow() - 1
	if row < 0 {
		return
	}
	h.SetCurrentRow(row)
	h.SetFocus()
	h.doQuery(h.Item(row).Text())
}
