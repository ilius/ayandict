package application

import (
	"github.com/ilius/ayandict/v3/pkg/config"
)

func (app *Application) HasFavorite(term string) bool {
	return app.favoritesWidget.HasFavorite(term)
}

func (app *Application) setFavorite(term string, checked bool, selectTerm bool) {
	if config.PrivateMode || term == "" {
		return
	}
	if app.favoritesWidget.HasFavorite(term) == checked {
		if term == app.entry.Text() {
			app.queryFavoriteButton.SetChecked(checked)
		}
		active := app.resultList.CurrentResult()
		if active != nil && len(active.Terms()) > 0 && term == active.Terms()[0] {
			app.favoriteButton.SetChecked(checked)
		}
		return
	}
	app.favoritesWidget.SetFavorite(term, checked)
	if term == app.entry.Text() {
		app.queryFavoriteButton.SetChecked(checked)
	}
	active := app.resultList.CurrentResult()
	if active != nil && len(active.Terms()) > 0 {
		if term == active.Terms()[0] {
			app.favoriteButton.SetChecked(checked)
		}
	}
	if selectTerm {
		if checked {
			app.favoritesWidget.SelectFavorite(term)
		} else if active != nil && len(active.Terms()) > 0 {
			app.favoritesWidget.SelectFavorite(active.Terms()[0])
		} else {
			app.favoritesWidget.ClearCursor()
		}
	}
	if active != nil {
		app.resultList.UpdateFavorite(term, checked)
	}
}

func (app *Application) SetFavoriteFromPopup(term string, checked bool) {
	app.setFavorite(
		term,
		checked,
		false, // selectTerm
	)
}

func (app *Application) SetFavoriteFromFavoriteButtonMenu(term string, checked bool) {
	app.setFavorite(
		term,
		checked,
		true, // selectTerm
	)
}

func (app *Application) queryFavoriteButtonClicked(checked bool) {
	term := app.entry.Text()
	if term == "" {
		app.queryFavoriteButton.SetChecked(false)
		return
	}
	app.setFavorite(
		term,
		checked,
		true, // selectTerm
	)
}

func (app *Application) favoriteButtonClicked(checked bool) {
	result := app.resultList.CurrentResult()
	if result == nil || len(result.Terms()) == 0 {
		app.favoriteButton.SetChecked(false)
		return
	}
	app.setFavorite(
		result.Terms()[0],
		checked,
		true, // selectTerm
	)
}
