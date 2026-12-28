package headerlabel

import (
	"html/template"
	"log/slog"
	"strings"

	common "codeberg.org/ilius/go-dict-commons"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/headerlib"
	"github.com/ilius/ayandict/v3/pkg/utils"
	qt "github.com/mappu/miqt/qt6"
)

const maxMenuWidth = 400

type Owner interface {
	Query(string)
	// IsPopup() bool
	QueryPopup(query string)
}

type HeaderLabel struct {
	*qt.QLabel

	result common.SearchResultIface

	text string

	owner Owner

	headerTpl *template.Template
}

func NewHeaderLabel(
	conf *config.Config,
	owner Owner,
	headerTpl *template.Template,
) *HeaderLabel {
	qLabel := qt.NewQLabel2()
	qLabel.SetTextInteractionFlags(qt.TextSelectableByMouse)
	// | qt.TextSelectableByKeyboard
	qLabel.SetContentsMargins(
		0, // left
		0, // top
		0, // right
		0, // bottom
	)
	qLabel.SetTextFormat(qt.RichText)
	qLabel.SetWordWrap(conf.HeaderWordWrap)
	qLabel.SetSizePolicy2(qt.QSizePolicy__Expanding, qt.QSizePolicy__Minimum)
	if headerTpl == nil {
		headerTpl = headerlib.DefaultHeaderTemplate()
	}
	label := &HeaderLabel{
		QLabel:    qLabel,
		headerTpl: headerTpl,
	}
	qLabel.OnContextMenuEvent(func(super func(*qt.QContextMenuEvent), event *qt.QContextMenuEvent) {
		event.Ignore()
		menu := label.createContextMenu(qLabel.SelectedText() != "")
		menu.Popup(event.GlobalPos())
	})
	label.owner = owner
	return label
}

func (label *HeaderLabel) SetText(text string) {
	if text == "" {
		label.result = nil
	}
	if text == label.text {
		return
	}
	label.QLabel.SetText(text)
	label.text = text
	// label.QLabel.AdjustSize()
	parent := label.QLabel.ParentWidget()
	if parent != nil {
		parent.AdjustSize()
	}
}

func (label *HeaderLabel) SetHeaderTemplate(tpl *template.Template) {
	if tpl == nil {
		tpl = headerlib.DefaultHeaderTemplate()
	}
	label.headerTpl = tpl
	if label.result != nil {
		label.SetResult(label.result)
	}
}

func (label *HeaderLabel) SetResult(res common.SearchResultIface) {
	label.result = res
	if res == nil {
		label.SetText("")
		return
	}
	if label.headerTpl == nil {
		label.headerTpl = headerlib.DefaultHeaderTemplate()
	}
	header, err := headerlib.GetHeader(
		label.headerTpl,
		res,
		200, // maxTermsTextLength
	)
	if err != nil {
		slog.Error("error formatting header label: " + err.Error())
		return
	}
	label.SetText(header)
}

func (label *HeaderLabel) addQueryAction(menu *qt.QMenu, term string) string {
	text := "Query: " + term
	menu.AddActionWithText(text).OnTriggered(func() {
		res := label.result
		if res == nil {
			return
		}
		label.owner.Query(term)
	})
	return text
}

func (label *HeaderLabel) addPopupAction(menu *qt.QMenu, term string) string {
	text := "Popup: " + term
	menu.AddActionWithText(text).OnTriggered(func() {
		label.owner.QueryPopup(term)
	})
	return text
}

func (label *HeaderLabel) createContextMenu(selection bool) *qt.QMenu {
	menu := qt.NewQMenu(label.QLabel.QWidget)
	menuWidth := 0
	fm := menu.FontMetrics()
	updateMenuWidth := func(text string) {
		menuWidth = max(menuWidth, fm.HorizontalAdvance(text))
	}
	addActionWithText := func(text string, onTrigger func()) {
		menu.AddActionWithText(text).OnTriggered(onTrigger)
		updateMenuWidth(text)
	}
	if selection {
		addActionWithText("Query Selected", func() {
			text := label.SelectedText()
			if text != "" {
				label.owner.Query(strings.Trim(text, utils.QueryForceTrimChars))
			}
		})
		addActionWithText("Copy Selected", func() {
			text := label.SelectedText()
			if text == "" {
				return
			}
			qt.QGuiApplication_Clipboard().SetText2(strings.TrimSpace(text), qt.QClipboard__Clipboard)
		})
	}
	if label.result != nil {
		terms := label.result.Terms()
		if len(terms) > 10 {
			terms = terms[:10]
		}
		for _, term := range terms {
			updateMenuWidth(label.addQueryAction(menu, term))
			updateMenuWidth(label.addPopupAction(menu, term))
		}
	}

	addActionWithText("Copy All (Plaintext)", func() {
		qt.QGuiApplication_Clipboard().SetText2(
			plaintextFromHTML(label.Text()),
			qt.QClipboard__Clipboard,
		)
	})
	addActionWithText("Copy All (HTML)", func() {
		qt.QGuiApplication_Clipboard().SetText2(
			label.Text(),
			qt.QClipboard__Clipboard,
		)
	})

	menuWidth += fm.HorizontalAdvance("M")/2 + 60
	menuWidth = min(menuWidth, maxMenuWidth)
	menu.SetMinimumWidth(menuWidth)
	menu.OnAboutToHide(func() {
		menu.DeleteLater()
	})

	return menu
}

func plaintextFromHTML(htext string) string {
	doc := qt.NewQTextDocument()
	doc.SetHtml(htext)
	return doc.ToPlainText()
}
