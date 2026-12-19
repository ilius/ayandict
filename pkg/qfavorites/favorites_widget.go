package qfavorites

import (
	"log/slog"
	"time"

	"github.com/ilius/ayandict/v3/pkg/asyncsave"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/favorites"
	qt "github.com/mappu/miqt/qt6"
)

func NewFavoritesWidget(conf *config.Config) *FavoritesWidget {
	widget := qt.NewQListWidget(nil)
	widget.OnItemClicked(widget.ItemActivated)
	w := &FavoritesWidget{
		QListWidget: widget,
		Data: &favorites.Favorites{
			Map: map[string]int{},
		},
		conf: conf,
	}
	w.saver = asyncsave.New(500*time.Millisecond, func() {
		err := w.Save()
		if err != nil {
			slog.Error("error saving favorites: " + err.Error())
		}
	})
	return w
}

type FavoritesWidget struct {
	*qt.QListWidget
	Data  *favorites.Favorites
	conf  *config.Config
	saver *asyncsave.Saver
}

func (w *FavoritesWidget) Load() error {
	err := w.Data.Load(favorites.Path())
	if err != nil {
		return err
	}
	for _, term := range w.Data.Items() {
		w.InsertItem2(0, term)
	}
	return nil
}

func (w *FavoritesWidget) Save() error {
	if config.PrivateMode {
		return nil
	}
	return w.Data.Save(favorites.Path())
}

func (w *FavoritesWidget) ScheduleSave() {
	if config.PrivateMode {
		return
	}
	if w.saver != nil {
		w.saver.Trigger()
	}
}

func (w *FavoritesWidget) Flush() {
	if config.PrivateMode {
		return
	}
	if w.saver != nil {
		w.saver.Flush()
	}
}

func (w *FavoritesWidget) SaveChan() chan<- time.Time {
	if w.saver != nil {
		return w.saver.SaveChan()
	}
	return nil
}

func (w *FavoritesWidget) HasFavorite(item string) bool {
	return w.Data.Has(item)
}

func (w *FavoritesWidget) SelectFavorite(item string) bool {
	index, ok := w.Data.GetIndex(item)
	if !ok {
		w.ClearCursor()
		return false
	}
	// the widget order is reversed, so our widget index
	// is N-index-1
	row := w.Data.Len() - index - 1
	if w.CurrentRow() != row {
		w.SetCurrentRow(row)
	}
	return true
}

func (w *FavoritesWidget) ClearCursor() {
	if w.CurrentRow() >= 0 {
		w.ClearSelection()
		w.SetCurrentRow(-1)
	}
}

func (w *FavoritesWidget) AddFavorite(item string) {
	if config.PrivateMode || w.HasFavorite(item) {
		return
	}
	w.Data.Add(item)
	w.InsertItem2(0, item)
	w.ScheduleSave()
}

func (w *FavoritesWidget) RemoveFavorite(item string) {
	if config.PrivateMode {
		return
	}
	index := w.Data.Remove(item)
	if index < 0 {
		return
	}
	// the widget order is reversed, so our widget index
	// is N-index-1
	_ = w.TakeItem(w.Count() - index - 1)
	w.ScheduleSave()
}

func (w *FavoritesWidget) SetFavorite(item string, favorite bool) {
	if config.PrivateMode || favorite == w.HasFavorite(item) {
		return
	}
	if favorite {
		w.AddFavorite(item)
	} else {
		w.RemoveFavorite(item)
	}
}
