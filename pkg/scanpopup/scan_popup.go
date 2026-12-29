package scanpopup

import (
	"bytes"
	"fmt"
	"html/template"
	"log/slog"
	"sync"

	common "codeberg.org/ilius/go-dict-commons"
	"github.com/ilius/ayandict/v3/pkg/appinfo"
	"github.com/ilius/ayandict/v3/pkg/articleview"
	"github.com/ilius/ayandict/v3/pkg/audiocache"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/dictmgr"
	"github.com/ilius/ayandict/v3/pkg/favoritebutton"
	"github.com/ilius/ayandict/v3/pkg/qplatform"
	"github.com/ilius/ayandict/v3/pkg/qtcommon"
	"github.com/ilius/ayandict/v3/pkg/qtutils"
	qt "github.com/mappu/miqt/qt6"
)

const resultFlags = uint32(
	common.ResultFlag_FixAudio |
		common.ResultFlag_FixFileSrc |
		common.ResultFlag_FixWordLink |
		common.ResultFlag_ColorMapping |
		common.ResultFlag_QTextBrowser,
)

var aboutToDragCursor = qt.PointingHandCursor

var (
	openPopupsMu sync.Mutex
	openPopups   = map[*ScanPopup]struct{}{}

	popupPoolMu sync.Mutex
	popupPool   []*ScanPopup
)

func acquirePooledPopup() *ScanPopup {
	popupPoolMu.Lock()
	defer popupPoolMu.Unlock()
	if len(popupPool) == 0 {
		return nil
	}
	p := popupPool[len(popupPool)-1]
	popupPool = popupPool[:len(popupPool)-1]
	return p
}

func releasePooledPopup(p *ScanPopup) {
	popupPoolMu.Lock()
	defer popupPoolMu.Unlock()
	popupPool = append(popupPool, p)
}

func registerPopup(p *ScanPopup) {
	openPopupsMu.Lock()
	defer openPopupsMu.Unlock()
	openPopups[p] = struct{}{}
}

func unregisterPopup(p *ScanPopup) {
	openPopupsMu.Lock()
	defer openPopupsMu.Unlock()
	delete(openPopups, p)
}

func hasOpenPopupAt(query string, x int, y int) bool {
	openPopupsMu.Lock()
	defer openPopupsMu.Unlock()
	for p := range openPopups {
		if p.query != query {
			continue
		}
		pos := p.popup.Pos()
		if pos.X() == x && pos.Y() == y {
			return true
		}
	}
	return false
}

func popupScreen(pos *qt.QPoint) *qt.QScreen {
	if pos != nil {
		if screen := qt.QGuiApplication_ScreenAt(pos); screen != nil {
			return screen
		}
	}
	return qtutils.PrimaryScreen()
}

// popupPosition returns the top-left position of the scan popup.
// When pos is nil, the popup is centered on the primary screen.
// Otherwise, the popup is placed at the given pointer position, with a small
// vertical offset, and is kept horizontally within the screen's available area.
// Vertical position is not clamped here.
func popupPosition(conf *config.Config, pos *qt.QPoint) (int, int) {
	if pos == nil {
		// Center on the primary screen, falling back to (0, 0) if there is no screen.
		screen := popupScreen(nil)
		if screen == nil {
			return 0, 0
		}
		ss := screen.Size()
		return (ss.Width() - conf.ScanPopupWidth) / 2,
			(ss.Height() - conf.ScanPopupHeight) / 2
	}
	systemFont := qt.QApplication_Font()
	// Use the screen containing the pointer so multi-monitor setups use the
	// correct coordinates and available geometry.
	screen := popupScreen(pos)
	x := pos.X()
	if screen != nil && conf.ScanPopupWidth > 0 {
		// AvailableGeometry excludes taskbars/docks and may have a non-zero
		// origin on multi-monitor setups.
		avail := screen.AvailableGeometry()
		// Match the width clamp applied by SetWinSize so the popup fits.
		width := min(conf.ScanPopupWidth, avail.Width())
		minX := avail.X()
		maxX := avail.X() + avail.Width() - width
		// Clamp horizontally so the popup cannot go off-screen left or right.
		x = max(minX, min(x, maxX))
	}
	// vertical offset: 0.5em or half the font height. This was 1em in v3.0.0
	return x, pos.Y() + int(qtutils.FontPixelSize(systemFont, screen))/2
}

func IsPopupOpenAt(conf *config.Config, query string, pos *qt.QPoint) bool {
	x, y := popupPosition(conf, pos)
	return hasOpenPopupAt(query, x, y)
}

type FavoriteButtonInterface interface {
	SetChecked(bool)
	ToggleChecked() bool
	SetToolTips(inactive string, active string)
	QWidget() *qt.QWidget
}

type ScanPopupAppInterface interface {
	OnScanPopupShow()
	OnScanPopupClose()
	ShowWindowAndQuery(query string)
	AddHistoryAndFrequency(query string)
	HasFavorite(term string) bool
	SetFavoriteFromPopup(term string, favorite bool)
	ShowAbout()
	AudioCache() *audiocache.AudioCache
}

func NewScanPopup(
	conf *config.Config,
	query string,
	mode dictmgr.SearchMode,
	onClose func(),
	app ScanPopupAppInterface,
) *ScanPopup {
	p := acquirePooledPopup()
	if p == nil {
		p = &ScanPopup{
			conf:  conf,
			query: query,
			mode:  mode,
			popup: qt.NewQWidget2(),
			app:   app,
		}
		p.popup.OnCloseEvent(p.onCloseEvent)
		p.popup.OnShowEvent(p.onShowEvent)
		p.init()
	}
	p.conf = conf
	p.query = query
	p.mode = mode
	p.onClose = onClose
	p.app = app
	p.headerTemplate = loadHeaderTemplate(conf)
	p.articleView.SetConfig(conf)
	p.results = nil
	p.resultIndex = -1
	p.dragPos = nil
	p.shown = false
	p.closed = false
	p.headerLabel.SetText("")
	p.favoriteButton.SetChecked(false)
	p.nextButton.Hide()
	p.prevButton.Hide()
	p.favoriteButton.QWidget().Hide()
	p.applyFont()
	return p
}

func (p *ScanPopup) applyFont() {
	font := p.configFontWithFactor(p.conf.ScanPopupFontSizeFactor)
	p.popup.SetFont(font)
	p.articleView.Widget.SetFont(font)
	for _, w := range p.headerWidgets {
		w.SetFont(font)
	}
}

func (p *ScanPopup) onCloseEvent(super func(*qt.QCloseEvent), e *qt.QCloseEvent) {
	super(e)
	if p.closed {
		return
	}
	p.closed = true
	unregisterPopup(p)
	if p.shown {
		p.shown = false
		p.app.OnScanPopupClose()
	}
	onClose := p.onClose
	p.onClose = nil
	if onClose != nil {
		onClose()
	}
	p.articleView.StopAutoPlay()
	p.popup.Hide()
	releasePooledPopup(p)
}

func (p *ScanPopup) onShowEvent(super func(*qt.QShowEvent), e *qt.QShowEvent) {
	if !p.shown {
		p.shown = true
		p.app.OnScanPopupShow()
	}
	super(e)
}

func (p *ScanPopup) QueryPopup(query string) {
	pos := qt.QCursor_Pos()
	if IsPopupOpenAt(p.conf, query, pos) {
		return
	}
	p2 := NewScanPopup(
		p.conf,
		query,
		p.mode,
		nil, // onClose
		p.app,
	)
	p2.Run(pos, p.popup.WindowIcon())
}

type ScanPopup struct {
	// set by factory func:
	conf  *config.Config
	query string             // used in doMainQueryNoArg and Run
	mode  dictmgr.SearchMode // used in doQuery
	app   ScanPopupAppInterface

	popup *qt.QWidget

	onClose func()
	shown   bool
	closed  bool

	// set by init method:
	headerTemplate *template.Template
	articleView    *articleview.ArticleView
	nextButton     *qt.QPushButton
	prevButton     *qt.QPushButton
	favoriteButton FavoriteButtonInterface
	headerWidgets  []*qt.QWidget

	// set by doQuery
	results []common.SearchResultIface

	// set by doQuery, gotoNextResult, gotoPrevResult
	resultIndex int

	// dragPos: position of mouse relative to window, when drag starts
	dragPos *qt.QPoint

	// header label that you use to drag
	headerLabel *qt.QLabel
}

func (p *ScanPopup) Run(pos *qt.QPoint, icon *qt.QIcon) bool {
	x, y := popupPosition(p.conf, pos)
	if hasOpenPopupAt(p.query, x, y) {
		p.release()
		return false
	}
	p.popup.Move(x, y)
	p.popup.SetWindowIcon(icon)
	registerPopup(p)

	p.Query(p.query)
	return true
}

func (p *ScanPopup) release() {
	p.closed = true
	p.shown = false
	p.onClose = nil
	p.results = nil
	p.resultIndex = -1
	p.dragPos = nil
	p.popup.Hide()
	releasePooledPopup(p)
}

func (p *ScanPopup) IsClosed() bool {
	return p.closed
}

func (app *ScanPopup) IsPopup() bool {
	return true
}

func (p *ScanPopup) configFontWithFactor(factor float64) *qt.QFont {
	font := qtcommon.ConfigFont(p.conf)
	screen := p.popup.Screen()
	if screen == nil {
		screen = qtutils.PrimaryScreen()
	}
	pixels := qtutils.FontPixelSize(font, screen)
	font.SetPixelSize(max(1, int(pixels*factor+0.5)))
	return font
}

func (p *ScanPopup) newHeaderButton(text string) *qt.QPushButton {
	button := qt.NewQPushButton3(text)
	// buttons have no ContentsMargins by default
	// setting "margin: 0px;" stylesheet mimimizes both the height and width
	// margin: top, right, bottom, left
	// "margin: 0px 5px 0px 5px;"
	button.SetStyleSheet("margin: 0px;")
	if p.conf.ScanPopupHeaderIcons {
		button.OnResizeEvent(func(super func(*qt.QResizeEvent), event *qt.QResizeEvent) {
			super(event)
			button.SetFixedWidth(event.Size().Height())
			iconSize := int(qtutils.WidgetFontPixelSize(button.QWidget)*6/11 + 0.5)
			button.SetIconSize(qt.NewQSize2(iconSize, iconSize))
		})
	}
	return button
}

func triangleIcon(color *qt.QColor, up bool) *qt.QIcon {
	path := qt.NewQPainterPath()
	if up {
		path.MoveTo2(32, 4)
		path.LineTo2(60, 60)
		path.LineTo2(4, 60)
	} else {
		path.MoveTo2(4, 4)
		path.LineTo2(60, 4)
		path.LineTo2(32, 60)
	}
	path.CloseSubpath()
	return qtutils.NewFilledPathIcon(path, color)
}

var (
	defaultHeaderTemplateOnce sync.Once
	defaultHeaderTemplateTpl  *template.Template
)

func defaultHeaderTemplate() *template.Template {
	defaultHeaderTemplateOnce.Do(func() {
		defaultHeaderTemplateTpl = template.Must(
			template.New("popupheader").Parse(config.Default().ScanPopupHeaderTemplate),
		)
	})
	return defaultHeaderTemplateTpl
}

func loadHeaderTemplate(conf *config.Config) *template.Template {
	tpl, err := template.New("popupheader").Parse(conf.ScanPopupHeaderTemplate)
	if err != nil {
		slog.Error("error parsing scan popup template", "err", err)
		return defaultHeaderTemplate()
	}
	return tpl
}

func ReloadConfig(conf *config.Config) {
	tpl := loadHeaderTemplate(conf)
	openPopupsMu.Lock()
	popups := make([]*ScanPopup, 0, len(openPopups))
	for p := range openPopups {
		popups = append(popups, p)
	}
	openPopupsMu.Unlock()
	for _, p := range popups {
		p.conf = conf
		p.articleView.SetConfig(conf)
		p.headerTemplate = tpl
		if p.resultIndex >= 0 && p.resultIndex < len(p.results) {
			p.updateHeader(p.results[p.resultIndex])
		}
	}
}

func (p *ScanPopup) init() {
	font := p.configFontWithFactor(p.conf.ScanPopupFontSizeFactor)

	popup := p.popup
	flags := qt.WindowStaysOnTopHint | qt.Tool | qt.FramelessWindowHint
	if qplatform.CanMoveWindow() {
		if p.conf.ScanPopupBypassWindowManager {
			flags |= qt.BypassWindowManagerHint
		}
	}
	popup.SetWindowFlags(flags)
	popup.SetFont(font)

	p.headerTemplate = loadHeaderTemplate(p.conf)

	p.articleView = articleview.NewArticleView(p.conf, p)
	p.articleView.Widget.SetFont(font)
	p.articleView.OnKeyPressEvent(p.onArticleViewKeyPressEvent)

	popup.OnKeyPressEvent(p.onKeyPress)

	popup.OnMousePressEvent(p.onMousePress)
	popup.OnMouseMoveEvent(p.onMouseMove)
	popup.OnMouseReleaseEvent(p.onMouseRelease)

	p.articleView.OnMousePressEvent(func(super func(ev *qt.QMouseEvent), ev *qt.QMouseEvent) {
		popup.ActivateWindow()
		super(ev)
	})

	popupLayout := qt.NewQVBoxLayout(popup)

	nextButton := p.newHeaderButton(" next ")
	nextButton.OnClicked(p.gotoNextResult)
	nextButton.SetToolTip("Next result (Alt+Down)")
	p.nextButton = nextButton

	prevButton := p.newHeaderButton(" prev ")
	prevButton.OnClicked(p.gotoPrevResult)
	prevButton.SetToolTip("Previous result (Alt+Up)")
	p.prevButton = prevButton

	if p.conf.ScanPopupHeaderIcons {
		p.favoriteButton = favoritebutton.NewPaintedFavoriteButton(
			p.conf,
			p.favoriteButtonClicked,
		)
	} else {
		p.favoriteButton = favoritebutton.NewMinimalFavoriteButton(
			p.conf,
			p.favoriteButtonClicked,
		)
	}
	p.favoriteButton.SetToolTips(
		"Add this term to favorites (F)",
		"Remove this term from favorites (F)",
	)

	mainButton := p.newHeaderButton(" main ")
	mainButton.OnClicked(p.moveToMainWindow)
	mainButton.SetToolTip("Open in main window (Enter)")

	closeButton := p.newHeaderButton(" close ")
	closeButton.OnClicked(func() {
		_ = popup.Close()
	})
	closeButton.SetToolTip("Close (Esc)")

	if p.conf.ScanPopupHeaderIcons {
		mainButton.SetText("📖") // 📖📔📗↩️🔍
		closeButton.SetText("❌")
		bg := p.popup.Palette().Color(qt.QPalette__Normal, qt.QPalette__Base)
		fg := p.popup.Palette().Color(qt.QPalette__Normal, qt.QPalette__ButtonText)
		c := qt.NewQColor()
		if bg.Value() < 130 { // dark BG
			c.SetHsv(
				0,                 // hue
				0,                 // saturation
				fg.Value()*92/100, // value
			)
		} else {
			c.SetHsv(
				0,            // hue
				0,            // saturation
				bg.Value()/2, // value
			)
		}
		nextButton.SetText("")
		prevButton.SetText("")
		nextButton.SetIcon(triangleIcon(c, false))
		prevButton.SetIcon(triangleIcon(c, true))
	}

	headerBox := qt.NewQHBoxLayout2()
	headerBox.AddSpacing(10)
	{
		label := qt.NewQLabel2()
		label.SetAutoFillBackground(true)
		label.SetBackgroundRole(qt.QPalette__ToolTipBase)
		label.OnMousePressEvent(p.onMousePress)
		label.OnMouseMoveEvent(p.onMouseMove)
		label.OnMouseReleaseEvent(p.onMouseRelease)
		// label.SetFont(font)
		p.headerLabel = label
		label.SetCursor(qt.NewQCursor2(aboutToDragCursor))
		headerBox.AddWidget2(label.QWidget, 1)
	}

	p.headerWidgets = []*qt.QWidget{
		nextButton.QWidget,
		prevButton.QWidget,
		p.favoriteButton.QWidget(),
		mainButton.QWidget,
		closeButton.QWidget,
	}
	for _, button := range p.headerWidgets {
		button.SetSizePolicy2(qt.QSizePolicy__Minimum, qt.QSizePolicy__Expanding)
		button.SetFont(font)
		button.SetFocusPolicy(qt.NoFocus)
		headerBox.AddWidget(button)
	}

	popupLayout.SetContentsMargins(
		5, // left
		0, // top
		5, // right
		5, // bottom
	)
	popupLayout.SetSpacing(0)
	headerBox.SetContentsMargins(
		0, // left
		0, // top
		0, // right
		0, // bottom
	)
	headerBox.SetSpacing(0)

	popupLayout.AddWidget(p.outlineHeaderLayout(headerBox.QLayout))
	popupLayout.AddWidget2(p.articleView.Widget, 10)
}

func (p *ScanPopup) AudioCache() *audiocache.AudioCache {
	return p.app.AudioCache()
}

func (p *ScanPopup) favoriteTerm() string {
	if p.resultIndex < 0 || p.resultIndex >= len(p.results) {
		return ""
	}
	res := p.results[p.resultIndex]
	if res == nil {
		return ""
	}
	terms := res.Terms()
	if len(terms) == 0 {
		return ""
	}
	return terms[0]
}

func (p *ScanPopup) favoriteButtonClicked(checked bool) {
	if config.PrivateMode {
		return
	}
	term := p.favoriteTerm()
	if term == "" {
		p.favoriteButton.SetChecked(false)
		return
	}
	p.app.SetFavoriteFromPopup(term, checked)
}

func (p *ScanPopup) outlineHeaderLayout(layout *qt.QLayout) *qt.QWidget {
	frame := qt.NewQFrame2()
	frame.SetFrameShape(qt.QFrame__Box)
	frame.SetFrameShadow(qt.QFrame__Sunken)
	frame.SetContentsMargins(
		1, // left
		1, // top
		1, // right
		1, // bottom
	)
	frameLayout := qt.NewQHBoxLayout(frame.QWidget)
	frameLayout.AddLayout2(layout, 1)
	frameLayout.SetContentsMargins(
		0, // left
		0, // top
		0, // right
		0, // bottom
	)
	return frame.QWidget
}

func (p *ScanPopup) onQueryNoResult(message string, args ...any) {
	p.results = nil
	p.resultIndex = -1
	p.headerLabel.SetText(appinfo.APP_DESC)
	p.articleView.SetHtml(fmt.Sprintf(message, args...))
	p.nextButton.Hide()
	p.prevButton.Hide()
	p.favoriteButton.QWidget().Hide()
	p.favoriteButton.SetChecked(false)
	p.popup.Show()
	p.popup.ActivateWindow()
}

type ScanPopupHeaderTemplateInput struct {
	DictName string
	Score    uint8
}

func (p *ScanPopup) updateHeader(res common.SearchResultIface) {
	if res == nil {
		return
	}
	tpl := p.headerTemplate
	if tpl == nil {
		tpl = defaultHeaderTemplate()
		p.headerTemplate = tpl
	}
	headerBuf := bytes.NewBuffer(nil)
	dictName := res.DictName()
	err := tpl.Execute(headerBuf, ScanPopupHeaderTemplateInput{
		DictName: dictName,
		Score:    res.Score() >> 1,
	})
	if err != nil {
		slog.Error("error encoding popup header", "err", err)
		return
	}
	if p.headerLabel != nil {
		p.headerLabel.SetText(headerBuf.String())
	}
}

func (p *ScanPopup) setResult(res common.SearchResultIface) *qt.QTimer {
	if res == nil {
		slog.Error("popup result is nil")
		return nil
	}
	if p.headerTemplate == nil {
		slog.Error("popup header template is not set")
		return nil
	}
	p.updateHeader(res)
	terms := res.Terms()
	if len(terms) == 0 {
		p.favoriteButton.SetChecked(false)
		return nil
	}
	p.favoriteButton.SetChecked(p.app.HasFavorite(terms[0]))
	return p.articleView.SetPopupResult(
		res,
		p.conf.ScanPopupTermsStyle,
	)
}

func (p *ScanPopup) Query(query string) {
	p.query = query
	p.popup.SetWindowTitle(query)

	results := dictmgr.LookupHTML(
		query,
		p.conf,
		p.mode,
		resultFlags,
		0, // limit
	)
	if len(results) == 0 {
		slog.Info("scan popup", "min_score", p.conf.ScanPopupMinScore, "score", 0, "query", query)
		p.onQueryNoResult("No results for %#v", query)
		return
	}
	res := results[0]
	slog.Info("scan popup", "min_score", p.conf.ScanPopupMinScore, "score", res.Score()/2, "query", query)
	if p.conf.ScanPopupMinScore > int(res.Score())/2 {
		p.onQueryNoResult(
			"Top result for %#v has score of %%%v", // message
			query,                                  // args
			res.Score()/2,                          // args
		)
		return
	}
	p.results = results
	p.resultIndex = 0
	p.nextButton.Show()
	p.prevButton.Show()
	p.favoriteButton.QWidget().Show()
	playTimer := p.setResult(res)
	p.autoResize()
	if p.conf.ScanPopupHistory {
		p.app.AddHistoryAndFrequency(query)
	}
	p.popup.Show()
	p.popup.ActivateWindow()
	if playTimer != nil {
		qt.QCoreApplication_ProcessEvents()
		playTimer.Start(0)
	}
}

func (p *ScanPopup) gotoNextResult() {
	index := p.resultIndex + 1
	if index < 0 || index >= len(p.results) {
		return
	}
	res := p.results[index]
	p.resultIndex = index
	playTimer := p.setResult(res)
	// if conf.ScanPopupHistory {
	// 	p.addHistory(res.Terms()[0])
	// }
	if playTimer != nil {
		playTimer.Start(0)
	}
}

func (p *ScanPopup) gotoPrevResult() {
	index := p.resultIndex - 1
	if index < 0 || index >= len(p.results) {
		return
	}
	res := p.results[index]
	p.resultIndex = index
	playTimer := p.setResult(res)
	// if conf.ScanPopupHistory {
	// 	p.addHistory(res.Terms()[0])
	// }
	if playTimer != nil {
		playTimer.Start(0)
	}
}

func (p *ScanPopup) moveToMainWindow() {
	p.popup.Close()
	p.app.ShowWindowAndQuery(p.query)
}

func (p *ScanPopup) onKeyPress(super func(*qt.QKeyEvent), event *qt.QKeyEvent) {
	switch event.Key() {
	case int(qt.Key_Escape):
		p.popup.Close()
	case int(qt.Key_Return), int(qt.Key_Enter):
		if p.articleView.Searching() {
			super(event)
		} else {
			p.moveToMainWindow()
		}
	case int(qt.Key_F):
		if p.favoriteTerm() != "" {
			p.favoriteButtonClicked(p.favoriteButton.ToggleChecked())
		} else {
			super(event)
		}
	default:
		super(event)
	}
}

func (p *ScanPopup) onArticleViewKeyPressEvent(super func(*qt.QKeyEvent), event *qt.QKeyEvent) {
	switch event.Key() {
	case int(qt.Key_Up):
		if event.Modifiers()&qt.AltModifier > 0 {
			p.gotoPrevResult()
		} else {
			super(event)
		}
	case int(qt.Key_Down):
		if event.Modifiers()&qt.AltModifier > 0 {
			p.gotoNextResult()
		} else {
			super(event)
		}
	case int(qt.Key_F1):
		p.popup.Close()
		p.app.ShowAbout()
	case int(qt.Key_F):
		if p.favoriteTerm() != "" {
			p.favoriteButtonClicked(p.favoriteButton.ToggleChecked())
		} else {
			super(event)
		}
	default:
		super(event)
	}
}

func (p *ScanPopup) onMousePress(super func(*qt.QMouseEvent), event *qt.QMouseEvent) {
	if event.Button() != qt.LeftButton {
		super(event)
		return
	}
	p.popup.ActivateWindow()
	if qplatform.CanMoveWindow() {
		p.dragPos = event.WindowPos().ToPoint()
		p.headerLabel.SetCursor(qt.NewQCursor2(qt.DragMoveCursor))
	} else {
		p.popup.WindowHandle().StartSystemMove()
	}
}

func (p *ScanPopup) onMouseMove(super func(*qt.QMouseEvent), event *qt.QMouseEvent) {
	if p.dragPos == nil {
		super(event)
		return
	}
	p.popup.Move(
		event.GlobalX()-p.dragPos.X(),
		event.GlobalY()-p.dragPos.Y(),
	)
}

func (p *ScanPopup) onMouseRelease(super func(*qt.QMouseEvent), event *qt.QMouseEvent) {
	p.dragPos = nil
	p.headerLabel.SetCursor(qt.NewQCursor2(aboutToDragCursor))
	super(event)
}

func (p *ScanPopup) autoResize() {
	height := p.conf.ScanPopupHeight
	if height > 0 {
		pos := p.popup.Pos()
		screen := qt.QGuiApplication_ScreenAt(pos)
		if screen == nil {
			screen = p.popup.Screen()
		}
		if screen == nil {
			screen = qtutils.PrimaryScreen()
		}
		if screen != nil {
			avail := screen.AvailableGeometry()
			if pos.Y()+height > avail.Y()+avail.Height() {
				fontPixels := qtutils.FontPixelSize(p.popup.Font(), screen)
				height = max(1, int(fontPixels*10+0.5))
			}
		}
	}
	qtutils.SetWinSize(
		p.popup, // window
		p.conf.ScanPopupWidth,
		height,
	)
}
