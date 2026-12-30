package resultlist

import (
	"fmt"
	"log/slog"
	"strings"

	common "codeberg.org/ilius/go-dict-commons"
	"github.com/ilius/ayandict/v3/pkg/dictmgr"
	qt "github.com/mappu/miqt/qt6"
)

type ApplicationIface interface {
	OnResultDisplay(terms []string)
	HasFavorite(term string) bool
	ResultsLabel() *qt.QLabel
}

type HeaderLabelIface interface {
	SetResult(common.SearchResultIface)
}

type ArticleViewIface interface {
	SetResult(common.SearchResultIface)
	SetSearchPaths([]string)
}

func NewResultList(
	articleView ArticleViewIface,
	headerLabel HeaderLabelIface,
	app ApplicationIface,
) *ResultList {
	widget := qt.NewQListWidget(nil)
	resultList := &ResultList{
		QListWidget: widget,
		HeaderLabel: headerLabel,
		ArticleView: articleView,
		app:         app,
	}
	widget.OnCurrentRowChanged(func(row int) {
		if row < 0 {
			return
		}
		resultList.onActivate(row)
	})
	widget.OnItemActivated(func(item *qt.QListWidgetItem) {
		row := widget.Row(item)
		if row < 0 {
			return
		}
		resultList.onActivate(row)
	})
	return resultList
}

type ResultList struct {
	*qt.QListWidget

	results []common.SearchResultIface

	currentResult common.SearchResultIface

	HeaderLabel HeaderLabelIface
	ArticleView ArticleViewIface

	app ApplicationIface
}

func (w *ResultList) QWidget() *qt.QWidget {
	return w.QListWidget.QWidget
}

func (w *ResultList) CurrentResult() common.SearchResultIface {
	return w.currentResult
}

func (w *ResultList) itemText(res common.SearchResultIface, isFavorite func(string) bool) string {
	terms := res.Terms()
	var text string
	switch len(terms) {
	case 0:
		text = ""
		slog.Error("empty terms", "res", res)
	case 1:
		text = terms[0]
	case 2:
		text = strings.Join(terms, ", ")
	default:
		text += fmt.Sprintf("%s (+%d)", terms[0], len(terms)-1)
	}
	symbol := dictmgr.DictSymbol(dictmgr.ResultDictKey(res))
	if symbol != "" {
		text = fmt.Sprintf("%s %s", text, symbol)
	}
	if len(terms) > 0 && isFavorite(terms[0]) {
		text += " ★"
	}
	return text
}

func (w *ResultList) setResults(results []common.SearchResultIface) {
	w.QListWidget.Clear()
	filtered := make([]common.SearchResultIface, 0, len(results))
	for _, res := range results {
		if res == nil {
			slog.Warn("ResultListWidget: SetResults: res == nil")
			continue
		}
		if len(res.Terms()) == 0 {
			slog.Error("empty terms", "res", res)
			continue
		}
		filtered = append(filtered, res)
	}
	w.results = filtered
	if len(filtered) == 0 {
		w.currentResult = nil
		return
	}
	for _, res := range filtered {
		w.AddItem(w.itemText(res, w.app.HasFavorite))
	}
}

func (w *ResultList) UpdateFavorite(term string, isFavorite bool) {
	itemIndex := 0
	for _, res := range w.results {
		if res == nil {
			continue
		}
		item := w.Item(itemIndex)
		itemIndex++
		if item == nil {
			continue
		}
		terms := res.Terms()
		if len(terms) == 0 || terms[0] != term {
			continue
		}
		item.SetText(w.itemText(res, func(t string) bool {
			if t == term {
				return isFavorite
			}
			return w.app.HasFavorite(t)
		}))
	}
}

func (w *ResultList) SetResults(results []common.SearchResultIface) {
	w.setResults(results)
	w.SetCurrentRow(0)
}

func (w *ResultList) Reload() {
	row := w.CurrentRow()
	w.setResults(w.results)
	if row < 0 || row >= len(w.results) {
		return
	}
	w.currentResult = nil
	w.SetCurrentRow(row)
}

func (w *ResultList) SetCurrentResult(resultIndex int) {
	w.SetCurrentRow(resultIndex)
}

func (w *ResultList) onActivate(row int) {
	if row >= len(w.results) {
		slog.Error("ResultListWidget: OnActivate: row index out of range", "row", row)
		return
	}
	res := w.results[row]
	if res == nil {
		slog.Error("ResultListWidget: OnActivate: res == nil", "row", row)
		return
	}
	if res == w.currentResult {
		slog.Debug("ResultList.onActivate: ignoring same result")
		return
	}
	w.HeaderLabel.SetResult(res)
	w.ArticleView.SetResult(res)
	resDir := res.ResourceDir()
	if resDir == "" {
		w.ArticleView.SetSearchPaths([]string{})
	} else {
		w.ArticleView.SetSearchPaths([]string{resDir})
	}
	w.app.OnResultDisplay(res.Terms())
	w.currentResult = res
	label := w.app.ResultsLabel()
	if label != nil {
		label.SetText(fmt.Sprintf("Results: %2d / %d", row+1, len(w.results)))
	}
}

func (w *ResultList) Clear() {
	w.QListWidget.Clear()
	w.results = nil
	w.currentResult = nil
}

func (w *ResultList) GoNext() {
	row := w.QListWidget.CurrentRow() + 1
	if row >= len(w.results) {
		return
	}
	w.SetCurrentRow(row)
}

func (w *ResultList) GoPrevious() {
	row := w.QListWidget.CurrentRow() - 1
	if row < 0 {
		return
	}
	w.SetCurrentRow(row)
}
