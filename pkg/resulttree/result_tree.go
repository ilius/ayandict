package resulttree

import (
	"fmt"
	"log/slog"
	"slices"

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

func NewResultTree(
	articleView ArticleViewIface,
	headerLabel HeaderLabelIface,
	app ApplicationIface,
) *ResultTree {
	widget := qt.NewQTreeWidget(nil)
	resultTree := &ResultTree{
		QTreeWidget: widget,
		HeaderLabel: headerLabel,
		ArticleView: articleView,
		app:         app,
	}
	widget.SetHeaderHidden(true)
	widget.OnCurrentItemChanged(func(current, previous *qt.QTreeWidgetItem) {
		resultTree.ItemActivated(current, 0)
	})
	widget.OnItemActivated(func(item *qt.QTreeWidgetItem, column int) {
		if item == nil {
			return
		}
		termIndex := 0
		for item.Parent() != nil {
			termIndex = item.Parent().IndexOfChild(item) + 1
			item = item.Parent()
		}
		resultIndex := widget.IndexOfTopLevelItem(item)
		if resultIndex < 0 {
			return
		}
		resultTree.onActivate(resultIndex, termIndex)
	})
	return resultTree
}

type ResultTree struct {
	*qt.QTreeWidget

	results []common.SearchResultIface

	currentResult common.SearchResultIface

	HeaderLabel HeaderLabelIface
	ArticleView ArticleViewIface

	app ApplicationIface
}

func (w *ResultTree) QWidget() *qt.QWidget {
	return w.QTreeWidget.QWidget
}

func (w *ResultTree) CurrentResult() common.SearchResultIface {
	return w.currentResult
}

func (w *ResultTree) topLevelText(res common.SearchResultIface, isFavorite func(string) bool) string {
	terms := res.Terms()
	text := terms[0]
	if len(terms) > 1 {
		text = fmt.Sprintf("%s (+%d)", text, len(terms)-1)
	}
	symbol := dictmgr.DictSymbol(dictmgr.ResultDictKey(res))
	if symbol != "" {
		text = fmt.Sprintf("%s %s", text, symbol)
	}
	if isFavorite(terms[0]) {
		text += " ★"
	}
	return text
}

func (w *ResultTree) childText(term string, isFavorite func(string) bool) string {
	if isFavorite(term) {
		return term + " ★"
	}
	return term
}

func (w *ResultTree) setResults(results []common.SearchResultIface) {
	w.QTreeWidget.Clear()
	filtered := make([]common.SearchResultIface, 0, len(results))
	for _, res := range results {
		if res == nil {
			slog.Warn("ResultTreeWidget: SetResults: res == nil")
			continue
		}
		terms := res.Terms()
		if len(terms) == 0 {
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
		terms := res.Terms()
		text := w.topLevelText(res, w.app.HasFavorite)
		toplevelItem := qt.NewQTreeWidgetItem2([]string{text})
		w.AddTopLevelItem(toplevelItem)
		for _, term := range terms[1:] {
			toplevelItem.AddChild(qt.NewQTreeWidgetItem2([]string{
				w.childText(term, w.app.HasFavorite),
			}))
		}
	}
}

func (w *ResultTree) UpdateFavorite(term string, isFavorite bool) {
	isFav := func(t string) bool {
		if t == term {
			return isFavorite
		}
		return w.app.HasFavorite(t)
	}
	topLevelIndex := 0
	for _, res := range w.results {
		if res == nil {
			continue
		}
		terms := res.Terms()
		if len(terms) == 0 {
			continue
		}
		toplevelItem := w.TopLevelItem(topLevelIndex)
		topLevelIndex++
		if toplevelItem == nil {
			continue
		}
		if terms[0] == term {
			toplevelItem.SetText(0, w.topLevelText(res, isFav))
		}
		for i, childTerm := range terms[1:] {
			if childTerm != term {
				continue
			}
			child := toplevelItem.Child(i)
			if child != nil {
				child.SetText(0, w.childText(childTerm, isFav))
			}
		}
	}
}

func (w *ResultTree) SetResults(results []common.SearchResultIface) {
	w.setResults(results)
	w.SetCurrentItem(w.TopLevelItem(0))
}

func (w *ResultTree) Reload() {
	count := w.TopLevelItemCount()
	expanded := map[int]struct{}{}
	for index := range count {
		item := w.TopLevelItem(index)
		if item != nil && item.IsExpanded() {
			expanded[index] = struct{}{}
		}
	}
	current := w.indexListFromItem(w.CurrentItem())
	w.setResults(w.results)
	item := w.indexListToItem(current)
	if item != nil {
		w.currentResult = nil
		w.SetCurrentItem(item)
	}
	for index := range expanded {
		item := w.TopLevelItem(index)
		if item != nil {
			item.SetExpanded(true)
		}
	}
}

func (w *ResultTree) SetCurrentResult(resultIndex int) {
	w.SetCurrentItem(w.TopLevelItem(resultIndex))
}

func (w *ResultTree) onActivate(resultIndex int, termIndex int) {
	if resultIndex >= len(w.results) {
		slog.Error("ResultTreeWidget: OnActivate: row index out of range", "row", resultIndex)
		return
	}
	res := w.results[resultIndex]
	if res == nil {
		slog.Error("ResultTreeWidget: OnActivate: res == nil", "row", resultIndex)
		return
	}
	if res == w.currentResult {
		slog.Debug("ResultTree.onActivate: ignoring same result")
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
		if termIndex > 0 {
			label.SetText(fmt.Sprintf(
				"Results: %2d / %d (term %d)",
				resultIndex+1, len(w.results), termIndex+1,
			))
		} else {
			label.SetText(fmt.Sprintf(
				"Results: %2d / %d",
				resultIndex+1, len(w.results),
			))
		}
	}
}

func (w *ResultTree) Clear() {
	w.QTreeWidget.Clear()
	w.results = nil
	w.currentResult = nil
}

func (w *ResultTree) indexListFromItem(item *qt.QTreeWidgetItem) []int {
	if item == nil {
		return nil
	}
	indexList := []int{}
	for item.Parent() != nil {
		parent := item.Parent()
		indexList = append(indexList, parent.IndexOfChild(item))
		item = parent
	}
	indexList = append(indexList, w.IndexOfTopLevelItem(item))
	slices.Reverse(indexList)
	return indexList
}

func (w *ResultTree) indexListToItem(indexList []int) *qt.QTreeWidgetItem {
	if len(indexList) == 0 {
		return nil
	}
	item := w.TopLevelItem(indexList[0])
	for _, index := range indexList[1:] {
		if item == nil {
			return nil
		}
		item = item.Child(index)
	}
	return item
}

func (w *ResultTree) GoNext() {
	top := w.CurrentItem()
	if top == nil {
		return
	}
	for top.Parent() != nil {
		top = top.Parent()
	}
	topRow := w.IndexOfTopLevelItem(top)
	if topRow < 0 {
		return
	}
	nextTopRow := topRow + 1
	if nextTopRow >= w.TopLevelItemCount() {
		return
	}
	item := w.TopLevelItem(nextTopRow)
	w.SetCurrentItem(item)
	w.ScrollToItem(item)
}

func (w *ResultTree) GoPrevious() {
	top := w.CurrentItem()
	if top == nil {
		return
	}
	for top.Parent() != nil {
		top = top.Parent()
	}
	topRow := w.IndexOfTopLevelItem(top)
	if topRow < 1 {
		return
	}
	item := w.TopLevelItem(topRow - 1)
	w.SetCurrentItem(item)
	w.ScrollToItem(item)
}
