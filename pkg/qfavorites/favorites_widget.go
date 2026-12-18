package qfavorites

import (
	"log/slog"

	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/favorites"
	qt "github.com/mappu/miqt/qt6"
)

func NewFavoritesWidget(conf *config.Config) *FavoritesWidget {
	widget := qt.NewQListWidget(nil)
	widget.OnItemClicked(widget.ItemActivated)
	return &FavoritesWidget{
		QListWidget: widget,
		Data: &favorites.Favorites{
			Map: map[string]int{},
		},
		conf: conf,
	}
}

type FavoritesWidget struct {
	*qt.QListWidget
	Data *favorites.Favorites
	conf *config.Config
}

func (w *FavoritesWidget) Load() error {
	err := w.Data.Load(favorites.Path())
	if err != nil {
		return err
	}
	for _, term := range w.Data.List {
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

func (w *FavoritesWidget) HasFavorite(item string) bool {
	_, ok := w.Data.Map[item]
	return ok
}

func (w *FavoritesWidget) SelectFavorite(item string) bool {
	index, ok := w.Data.Map[item]
	if !ok {
		w.ClearCursor()
		return false
	}
	// the widget order is reversed, so our widget index
	// is N-index-1
	row := len(w.Data.List) - index - 1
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
	err := w.Save()
	if err != nil {
		slog.Error("error saving favorites: " + err.Error())
	}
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
	err := w.Save()
	if err != nil {
		slog.Error("error saving favorites: " + err.Error())
	}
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
