package articleview

import (
	"fmt"
	"html"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	common "codeberg.org/ilius/go-dict-commons"
	"github.com/ilius/ayandict/v3/pkg/audiocache"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/dictmgr"
	"github.com/ilius/ayandict/v3/pkg/mp3duration"
	"github.com/ilius/ayandict/v3/pkg/qtutils"
	"github.com/ilius/ayandict/v3/pkg/utils"
	qt "github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/multimedia" // not in latest tag
)

// Source code of QTextEdit says:
// Zooming into HTML documents only works if the font-size is not set to a fixed size.
// https://github.com/qt/qtbase/blob/dev/src/widgets/widgets/qtextedit.cpp#L451
// https://bugreports.qt.io/browse/QTBUG-52751

const (
	maxMenuWidth = 400

	startFrag = "<!--StartFragment-->"
	endFrag   = "<!--EndFragment-->"
)

var (
	dummyParagRE = regexp.MustCompile(`<p [^<>]*><br />(</p>|$)`)
	audioUrlRE   = regexp.MustCompile(`href="[^<>"]+\.(mp3|spx|wav|ogg|oga|opus)"`)
)

type CursorAndCharFormat struct {
	Cursor *qt.QTextCursor
	Format *qt.QTextCharFormat
}

func filePathFromQUrl(qUrl *qt.QUrl) string {
	fpath := qUrl.Path()
	if fpath == "" {
		return ""
	}
	if filepath.Separator == '\\' {
		fpath = strings.TrimLeft(fpath, "/")
	}
	return fpath
}

type Owner interface {
	Query(string)
	IsPopup() bool
	QueryPopup(query string)
	AudioCache() *audiocache.AudioCache
}

type ArticleView struct {
	conf *config.Config

	audioCache *audiocache.AudioCache

	frame   *qt.QFrame
	Widget  *qt.QWidget // same as frame, used from outside
	Browser *qt.QTextBrowser

	onKeyPressEventCustom func(super func(*qt.QKeyEvent), event *qt.QKeyEvent)

	hasCustomMousePressEvent bool

	searchEntry *qt.QLineEdit
	searchFrame *qt.QFrame
	lastFormats []CursorAndCharFormat

	definitionStyleString string

	dpi   float64
	owner Owner

	mediaPlayer *multimedia.QMediaPlayer
	audioOutput *multimedia.QAudioOutput

	autoPlayTimer *qt.QTimer
	autoPlayText  string
	autoPlayCount int
	autoPlayMutex sync.Mutex

	dictKey string
}

func NewArticleView(conf *config.Config, owner Owner) *ArticleView {
	browser := qt.NewQTextBrowser(nil)
	// widget := webengine.NewQWebEngineView(nil)
	browser.SetReadOnly(true)
	browser.SetOpenExternalLinks(true)
	browser.SetOpenLinks(false)
	dpi := qtutils.ScreenDPI(nil)
	frame := qt.NewQFrame2()
	view := &ArticleView{
		audioCache:  owner.AudioCache(),
		conf:        conf,
		frame:       frame,
		Widget:      frame.QWidget,
		Browser:     browser,
		searchEntry: qt.NewQLineEdit(nil),
		searchFrame: qt.NewQFrame(nil),
		dpi:         dpi,
	}
	view.init()
	browser.OnKeyPressEvent(func(super func(*qt.QKeyEvent), event *qt.QKeyEvent) {
		switch event.Key() {
		case int(qt.Key_Plus), int(qt.Key_Equal): // "+", "="
			view.ZoomIn()
			return
		case int(qt.Key_Minus): // "-"
			view.ZoomOut()
			return
		}
		if view.onKeyPressEventCustom != nil {
			view.onKeyPressEventCustom(super, event)
			return
		}
		super(event)
	})
	view.owner = owner
	view.setupCustomHandlers()
	view.LoadUserStyle()
	return view
}

func (view *ArticleView) AudioCache() *audiocache.AudioCache {
	return view.audioCache
}

func (view *ArticleView) SetConfig(conf *config.Config) {
	view.conf = conf
}

func (view *ArticleView) StopAutoPlay() {
	if view.autoPlayTimer != nil {
		view.autoPlayTimer.Stop()
	}
	view.autoPlayText = ""
	view.autoPlayCount = 0
	if view.mediaPlayer != nil {
		view.mediaPlayer.Stop()
	}
}

func (view *ArticleView) readArticleStyle(stylePath string) error {
	if stylePath == "" {
		return nil
	}
	configDir := config.GetConfigDir()
	stylePath = utils.PathFromUnix(stylePath)
	if !filepath.IsAbs(stylePath) {
		stylePath = filepath.Join(configDir, stylePath)
	}
	_, err := os.Stat(stylePath)
	if err != nil {
		return err
	}
	styleBytes, err := os.ReadFile(stylePath)
	if err != nil {
		return err
	}
	view.definitionStyleString = "<style>" + string(styleBytes) + "</style>"
	return nil
}

func (view *ArticleView) LoadUserStyle() {
	err := view.readArticleStyle(view.conf.ArticleStyle)
	if err != nil {
		slog.Error("error in readArticleStyle", "err", err)
	}
}

func (view *ArticleView) Searching() bool {
	return view.searchFrame.IsVisible()
}

func (view *ArticleView) init() {
	mainFrame := view.frame
	mainLayout := qt.NewQVBoxLayout2()
	mainFrame.SetLayout(mainLayout.Layout())
	textBrowser := view.Browser
	searchFrame := view.searchFrame
	searchEntry := view.searchEntry

	// default ContentsMargins:
	// QFrame: 0, QVBoxLayout: 11, QTextBrowser: 1
	mainLayout.SetContentsMargins(
		0, // left
		0, // top
		0, // right
		0, // bottom
	)
	mainLayout.SetSpacing(10)

	searchLayout := qt.NewQHBoxLayout2()
	searchLayout.SetContentsMargins(
		0, // left
		0, // top
		0, // right
		0, // bottom
	)
	searchFrame.SetLayout(searchLayout.Layout())

	searchEntry.SetPlaceholderText("Find text...")
	searchEntry.OnReturnPressed(view.findNext)
	searchEntry.OnTextChanged(view.onSearchEntryChange)

	findButton := qt.NewQPushButton3("Find Next")
	findButton.OnClicked(view.findNext)

	searchLayout.AddWidget(qt.NewQLabel3("🔍").QWidget)
	searchLayout.AddWidget2(searchEntry.QWidget, 1)
	searchLayout.AddWidget(findButton.QWidget)

	mainLayout.AddWidget3(
		textBrowser.QWidget,
		1, // stretch
		0, // alignment
	)
	mainLayout.AddWidget3(
		searchFrame.QWidget,
		0, // stretch
		0, // alignment
	)

	searchFrame.SetVisible(false)

	view.autoPlayTimer = qt.NewQTimer2(view.Browser.QObject)
	view.autoPlayTimer.SetSingleShot(true)
	view.autoPlayTimer.OnTimeout(func() {
		view.autoPlay(view.autoPlayText, view.autoPlayCount)
	})

	// --- Shortcuts ---
	qt.NewQShortcut2(
		qt.NewQKeySequence2("Ctrl+F"),
		textBrowser.QObject,
	).OnActivated(view.showBar)
	qt.NewQShortcut2(
		qt.NewQKeySequence2("Ctrl+G"),
		textBrowser.QObject,
	).OnActivated(view.findNext)
}

func (view *ArticleView) findAll(query string) []*qt.QTextCursor {
	doc := view.Browser.Document()
	cursor := qt.NewQTextCursor2(doc)
	cursors := []*qt.QTextCursor{}
	options := qt.QTextDocument__FindFlag(0)
	// options |= qt.QTextDocument__FindCaseSensitively // TODO: add a checkbox
	for {
		cursor = doc.Find6(
			query, // subString
			cursor,
			options,
		)
		if cursor.IsNull() {
			break
		}
		cursors = append(cursors, cursor)
	}
	return cursors
}

func (view *ArticleView) onSearchEntryChange(query string) {
	view.highlightAll(query)
}

func (view *ArticleView) OnEscape() bool {
	return view.hideBar()
}

func (view *ArticleView) resetSearchState() {
	view.lastFormats = nil
	view.searchFrame.SetVisible(false)
}

func (view *ArticleView) SetHtml(s string) {
	view.resetSearchState()
	view.Browser.SetHtml(s)
}

func (view *ArticleView) SetSearchPaths(p []string) {
	view.Browser.SetSearchPaths(p)
}

func (view *ArticleView) playAudioMPV(urlStr string) {
	path, err := exec.LookPath("mpv")
	if err != nil {
		slog.Error("error in LookPath", "err", err)
		return
	}
	args := []string{
		path,
		"--no-video",
		urlStr,
	}
	volume := dictmgr.AudioVolume(view.dictKey) * view.conf.AudioVolume / 100
	args = append(args, "--volume="+strconv.FormatInt(int64(volume), 10))
	cmd := exec.Cmd{
		Path: path,
		Args: args,
		// Stdout: os.Stdout, // messes up terminal input (blocks echoing)
		Stderr: os.Stderr,
	}
	err = cmd.Start()
	if err != nil {
		slog.Error("error in mpv: Start", "err", err)
		return
	}
	err = cmd.Wait()
	if err != nil {
		slog.Error("error in mpv: Wait", "err", err)
	}
}

// we want to change volume based on view.dictKey
// for our use case, it's okay to reuse a single QAudioOutput
func (view *ArticleView) getAudioOutput() *multimedia.QAudioOutput {
	if view.audioOutput == nil {
		view.audioOutput = multimedia.NewQAudioOutput3(view.Browser.QObject)
	}
	view.audioOutput.SetVolume(
		float32(dictmgr.AudioVolume(view.dictKey)) * float32(view.conf.AudioVolume) / 10000,
	)
	return view.audioOutput
}

// must not block for long, or Qt will freeze
// player.Play does not wait for audio to finish
// but this still slows down search-on-type
// that's one reason I added conf.AudioAutoPlayMinScore
// that and also playing audio for unfinished word was annoying
func (view *ArticleView) playAudio(qUrl *qt.QUrl) {
	urlStr := qUrl.ToLocalFile()
	slog.Info("Playing audio", "url", urlStr)
	if view.conf.AudioMPV {
		go view.playAudioMPV(urlStr)
		return
	}
	audioOutput := view.getAudioOutput()
	player := view.mediaPlayer
	if player == nil {
		player = multimedia.NewQMediaPlayer2(view.Browser.QObject)
		view.mediaPlayer = player
	}
	player.SetSource(qUrl)
	player.SetAudioOutput(audioOutput)
	player.Play() // does not block
	// player.OnPlaybackStateChanged is called when playing audio is finished
}

func (view *ArticleView) autoPlay(text string, count int) {
	if !view.autoPlayMutex.TryLock() {
		return
	}
	defer view.autoPlayMutex.Unlock()
	matches := audioUrlRE.FindAllString(text, count)
	lastIndex := len(matches) - 1
	for index, match := range matches {
		urlStr, err := strconv.Unquote(match[5:])
		if err != nil {
			slog.Error("error", "err", err)
			continue
		}
		qUrl := qt.NewQUrl4(urlStr, qt.QUrl__TolerantMode)
		// slog.Info("Playing audio", urlStr)
		isRemote := qUrl.Scheme() != "file"
		if isRemote {
			qUrlLocal, err := view.audioCache.Get(urlStr)
			if err != nil {
				slog.Error("error", "err", err)
			} else {
				qUrl = qUrlLocal
				isRemote = false
			}
		}
		view.playAudio(qUrl)
		// slog.Info("Duration:", player.Duration())
		// player.Duration() is always zero
		if isRemote {
			time.Sleep(2000 * time.Millisecond)
			continue
		}
		fpath := filePathFromQUrl(qUrl)
		if fpath == "" {
			continue
		}
		// slog.Info("Calculating duration of", fpath)
		duration, err := mp3duration.Calculate(fpath)
		if err != nil {
			slog.Error("error in mp3duration.Calculate", "fpath", fpath, "err", err)
			continue
		}
		if index < lastIndex {
			duration += view.conf.AudioAutoPlayWaitBetween
		}
		// slog.Info("Sleeping", duration)
		time.Sleep(duration)
	}
}

func (view *ArticleView) autoPlayOnResult(text string) *qt.QTimer {
	if !view.conf.Audio {
		return nil
	}
	if view.conf.AudioAutoPlay <= 0 {
		return nil
	}
	view.autoPlayTimer.Stop()
	view.autoPlayText = text
	view.autoPlayCount = view.conf.AudioAutoPlay
	return view.autoPlayTimer
}

func (view *ArticleView) SetResult(res common.SearchResultIface) {
	view.StopAutoPlay()
	view.dictKey = dictmgr.ResultDictKey(res)
	text := strings.Join(
		res.DefinitionsHTML(),
		"\n<br/>\n",
	)
	text2 := text
	if view.definitionStyleString != "" {
		text2 = view.definitionStyleString + text2
	}
	view.SetHtml(text2)
	if dictmgr.AudioAutoPlay(dictmgr.ResultDictKey(res)) && res.Score()/2 >= view.conf.AudioAutoPlayMinScore {
		timer := view.autoPlayOnResult(text)
		if timer != nil {
			timer.Start(0)
		}
	}
}

func (view *ArticleView) SetPopupResult(
	res common.SearchResultIface,
	headerStyle string,
) *qt.QTimer {
	var header string
	if dictmgr.DictShowTerms(dictmgr.ResultDictKey(res)) {
		terms := res.Terms()
		extra := ""
		if len(terms) > 2 {
			extra = fmt.Sprintf(" (+%d)", len(terms)-2)
			terms = terms[:2]
		}
		// termsJoined, _ := joinWithMaxLen(terms, " | ", maxTermsTextLength)
		termsJoined := html.EscapeString(strings.Join(terms, " | ")) + extra
		header = fmt.Sprintf(
			`<p %s>%s</p>`,
			headerStyle,
			termsJoined,
		)
	}
	view.StopAutoPlay()
	view.dictKey = dictmgr.ResultDictKey(res)
	text := strings.Join(
		res.DefinitionsHTML(),
		"\n<br/>\n",
	)
	text2 := text
	if view.definitionStyleString != "" {
		text2 = view.definitionStyleString + text2
	}
	view.SetHtml(header + text2)
	return view.autoPlayOnResult(text)
}

func (view *ArticleView) onContextMenuEvent(_ func(*qt.QContextMenuEvent), event *qt.QContextMenuEvent) {
	event.Ignore()
	menu := view.createContextMenu(event.Pos())
	menu.Popup(event.GlobalPos())
}

func (view *ArticleView) createContextMenuWithSelection(menu *qt.QMenu, selected string) {
	// LINE SEPARATOR and PARAGRAPH SEPARATOR appear instead of newline
	selected = strings.ReplaceAll(selected, "\u2028", " ")
	selected = strings.ReplaceAll(selected, "\u2029", " ")
	trimmed := strings.Trim(selected, utils.QueryForceTrimChars+" ")
	if trimmed != "" {
		selected = trimmed
	}
	// slog.Info(fmt.Sprintf("%#v", selected))
	{
		label := "Query Selection"
		if len(selected) < 20 {
			label = "Query: " + selected
		}
		menu.AddActionWithText(label).OnTriggered(func() {
			view.owner.Query(selected)
		})
	}
	{
		label := "Popup Selection"
		if len(selected) < 20 {
			label = "Popup: " + selected
		}
		menu.AddActionWithText(label).OnTriggered(func() {
			view.owner.QueryPopup(selected)
		})
	}
	menu.AddActionWithText("Copy Selection").OnTriggered(func() {
		qt.QGuiApplication_Clipboard().SetText2(strings.TrimSpace(selected), qt.QClipboard__Clipboard)
	})
	menu.AddActionWithText("Copy Selection HTML").OnTriggered(func() {
		qt.QGuiApplication_Clipboard().SetText2(view.selectedHTML(), qt.QClipboard__Clipboard)
	})
}

func (view *ArticleView) createContextMenuNoSelection(menu *qt.QMenu, pos *qt.QPoint) {
	cursor := view.Browser.CursorForPosition(pos)
	cursor.Select(qt.QTextCursor__WordUnderCursor) // it doesn't actually select the word in GUI

	cursorUrl := view.findLinkOnCursor(cursor)
	if cursorUrl != "" {
		menu.AddActionWithText("Copy Link Target").OnTriggered(func() {
			qt.QGuiApplication_Clipboard().SetText2(cursorUrl, qt.QClipboard__Clipboard)
		})
	}

	cursorWord := strings.Trim(cursor.SelectedText(), utils.Punctuation)
	if cursorWord != "" {
		slog.Debug("Right-clicked on word", "word", fmt.Sprintf("%#v", cursorWord))
		menu.AddActionWithText("Query: " + cursorWord).OnTriggered(func() {
			view.owner.Query(cursorWord)
		})
		menu.AddActionWithText("Popup: " + cursorWord).OnTriggered(func() {
			view.owner.QueryPopup(cursorWord)
		})

	}
}

func (view *ArticleView) createContextMenu(pos *qt.QPoint) *qt.QMenu {
	menu := qt.NewQMenu(view.Browser.QWidget)
	menuWidth := 0
	fm := menu.FontMetrics()
	updateMenuWidth := func(text string) {
		menuWidth = max(menuWidth, fm.HorizontalAdvance(text))
	}

	selected := view.Browser.TextCursor().SelectedText()

	if selected == "" {
		view.createContextMenuNoSelection(menu, pos)
	} else {
		view.createContextMenuWithSelection(menu, selected)
	}

	for _, action := range menu.Actions() {
		updateMenuWidth(action.Text())
	}

	addActionWithText := func(text string, onTrigger func()) {
		menu.AddActionWithText(text).OnTriggered(onTrigger)
		updateMenuWidth(text)
	}

	addActionWithText("Copy All (HTML)", func() {
		qt.QGuiApplication_Clipboard().SetText2(
			view.Browser.ToHtml(),
			qt.QClipboard__Clipboard,
		)
	})
	addActionWithText("Copy All (Plaintext)", func() {
		qt.QGuiApplication_Clipboard().SetText2(
			view.Browser.ToPlainText(),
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

func (view *ArticleView) selectedHTML() string {
	text := view.Browser.TextCursor().Selection().ToHtml()
	body := strings.Index(text, "<body>")
	if body >= 0 {
		text = text[body+6:]
	}
	endBody := strings.Index(text, "</body>")
	if endBody >= 0 {
		text = text[:endBody]
	}
	start := strings.Index(text, startFrag)
	if start >= 0 {
		text = text[start+len(startFrag):]
	}
	end := strings.Index(text, endFrag)
	if end >= 0 {
		text = text[:end]
	}
	text = strings.TrimSpace(text)
	text = dummyParagRE.ReplaceAllString(text, "")
	return text
}

func (view *ArticleView) ZoomIn() {
	doc := view.Browser.Document()
	font := doc.DefaultFont()
	points := qtutils.FontPointSize(font, view.dpi)
	if points <= 0 {
		return
	}
	font.SetPointSizeF(points * view.conf.ArticleZoomFactor)
	doc.SetDefaultFont(font)
}

func (view *ArticleView) ZoomOut() {
	doc := view.Browser.Document()
	font := doc.DefaultFont()
	points := qtutils.FontPointSize(font, view.dpi)
	if points <= 0 {
		return
	}
	font.SetPointSizeF(points / view.conf.ArticleZoomFactor)
	doc.SetDefaultFont(font)
}

func (view *ArticleView) findLinkOnCursor(cursor *qt.QTextCursor) string {
	text := cursor.Selection().ToHtml()
	// slog.Info("findLinkOnCursor:", text)
	start := strings.Index(text, startFrag)
	if start >= 0 {
		text = text[start:]
	}
	start = strings.Index(text, "href=")
	if start < 0 {
		return ""
	}
	text = text[start+5:]
	end := strings.Index(text[1:], text[:1])
	if end < 0 {
		slog.Warn("findLinkOnCursor: did not find end quote")
		return ""
	}
	urlStr, err := strconv.Unquote(text[:end+2])
	if err != nil {
		slog.Error("findLinkOnCursor: error in Unquote", "err", err)
		return ""
	}
	return urlStr
}

func (view *ArticleView) setupAnchorClicked() {
	view.Browser.OnAnchorClicked(func(qUrl *qt.QUrl) {
		// Best-effort fallback for links that were not rewritten by the
		// FixWordLink preprocessing. Qt's QUrl normalizes the host (lowercases
		// it, IDNA-encodes non-ASCII, rejects spaces), so percent-encoded and
		// Unicode targets must be handled in hrefWordLinkSub before Qt parses
		// the HTML.
		switch strings.ToLower(qUrl.Scheme()) {
		case "bword", "entry":
			if term := qUrl.Host(); term != "" {
				view.owner.Query(term)
			} else {
				slog.Debug("AnchorClicked", "url", qUrl.ToString())
			}
			return
		}
		path := qUrl.Path()
		switch qUrl.Scheme() {
		case "":
			view.owner.Query(path)
			return
		case "file":
			switch filepath.Ext(path) {
			case ".mp3", ".spx", ".wav", ".ogg", ".oga", ".opus":
				view.playAudio(qUrl)
				return
			}
		case "http", "https":
			switch filepath.Ext(path) {
			case ".mp3", ".spx", ".wav", ".ogg", ".oga", ".opus":
				qUrlLocal, err := view.audioCache.Get(qUrl.ToString()) // qt.QUrl__None
				if err != nil {
					slog.Error("error", "err", err)
				} else {
					qUrl = qUrlLocal
				}
				view.playAudio(qUrl)
				return
			}
		}
		qt.QDesktopServices_OpenUrl(qUrl)
	})
}

func (view *ArticleView) updateSelectionClipboard() {
	clipboard := qt.QGuiApplication_Clipboard()
	if !clipboard.SupportsSelection() {
		return
	}
	cursor := view.Browser.TextCursor()
	if !cursor.HasSelection() {
		return
	}
	text := cursor.SelectedText()
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	clipboard.SetText2(text, qt.QClipboard__Selection)
}

func (view *ArticleView) setupMouseReleaseEvent() {
	view.Browser.OnMouseReleaseEvent(func(super func(*qt.QMouseEvent), event *qt.QMouseEvent) {
		switch event.Button() {
		case qt.MiddleButton:
			selected := view.Browser.TextCursor().SelectedText()
			if selected != "" {
				view.owner.Query(strings.Trim(selected, utils.QueryForceTrimChars))
			}
			return
		}
		super(event)
		view.updateSelectionClipboard()
	})
}

func (view *ArticleView) setupWheelEvent() {
	view.Browser.OnWheelEvent(func(super func(*qt.QWheelEvent), event *qt.QWheelEvent) {
		if event.Modifiers()&qt.ControlModifier == 0 {
			super(event)
			return
		}
		delta := event.AngleDelta().Y()
		if delta == 0 {
			return
		}
		if delta > 0 {
			view.ZoomIn()
		} else {
			view.ZoomOut()
		}
	})
}

// TODO: break down
func (view *ArticleView) setupCustomHandlers() {
	if view.owner == nil {
		panic("view.owner is not set")
	}

	// mediaPlayer is created lazily in playAudio on first use:
	// constructing QMediaPlayer eagerly would initialize Qt Multimedia
	// (FFmpeg backend) at startup, which can crash the app on X11 systems
	// without working GPU drivers (e.g. VMs) by hitting a fatal X11 error.

	copyAction := qt.NewQAction5("Copy", view.Browser.QObject)
	view.Browser.AddAction(copyAction)
	copyAction.SetShortcut(qt.NewQKeySequence7("Ctrl+C", qt.QKeySequence__PortableText))
	copyAction.OnTriggered(func() {
		text := view.Browser.TextCursor().SelectedText()
		if text == "" {
			return
		}
		text = strings.TrimSpace(text)
		qt.QGuiApplication_Clipboard().SetText2(text, qt.QClipboard__Clipboard)
	})

	view.setupAnchorClicked()

	// menuStyleOpt := qt.NewQStyleOptionMenuItem()
	// style := app.Style()
	// queryMenuIcon := style.StandardIcon(qt.QStyle__SP_ArrowUp, menuStyleOpt, nil)

	// we set this on right-button MouseRelease when no text is selected
	// and read it when Query is selected from context menu
	// may not be pretty or concurrent-safe! but seems to work!

	view.Browser.OnContextMenuEvent(view.onContextMenuEvent)
	view.Browser.OnSelectionChanged(func() {
		view.updateSelectionClipboard()
	})
	view.setupMouseReleaseEvent()
	view.setupWheelEvent()
}

func (view *ArticleView) OnKeyPressEvent(fn func(super func(*qt.QKeyEvent), event *qt.QKeyEvent)) {
	if view.onKeyPressEventCustom != nil {
		panic("ArticleView.OnKeyPressEvent is called twice")
	}
	view.onKeyPressEventCustom = fn
}

func (view *ArticleView) OnMousePressEvent(fn func(super func(ev *qt.QMouseEvent), ev *qt.QMouseEvent)) {
	if view.hasCustomMousePressEvent {
		panic("ArticleView.OnMousePressEvent called twice")
	}
	view.hasCustomMousePressEvent = true
	view.Browser.OnMousePressEvent(fn)
}

func (view *ArticleView) clearHighlights() {
	for _, cc := range view.lastFormats {
		cc.Cursor.SetCharFormat(cc.Format)
		cc.Cursor.ClearSelection()
	}
	activeCursor := view.Browser.TextCursor()
	if !activeCursor.IsNull() && activeCursor.HasSelection() {
		activeCursor.ClearSelection()
		view.Browser.SetTextCursor(activeCursor)
	}
	view.lastFormats = nil
}

func (view *ArticleView) highlightAll(query string) {
	activeCursor := view.Browser.TextCursor()
	view.clearHighlights()
	if query == "" {
		return
	}

	palette := view.Browser.Palette()

	// Colors from theme
	allBg := palette.ColorWithCr(qt.QPalette__Highlight)
	allBg.SetAlphaF(0.8)

	currentFg := palette.ColorWithCr(qt.QPalette__HighlightedText)

	formatAll := qt.NewQTextCharFormat()
	formatAll.SetBackground(qt.NewQBrush3(allBg))

	formatCurrent := qt.NewQTextCharFormat()
	formatCurrent.SetForeground(qt.NewQBrush3(currentFg))
	formatCurrent.SetFontWeight(int(qt.QFont__Bold))

	cursors := view.findAll(query)
	lastFormats := []CursorAndCharFormat{}
	for _, cursor := range cursors {
		lastFormats = append(lastFormats, CursorAndCharFormat{
			Cursor: cursor,
			Format: cursor.CharFormat(),
		})
	}
	currentMatch := false
	if !activeCursor.IsNull() && activeCursor.HasSelection() {
		start := activeCursor.SelectionStart()
		end := activeCursor.SelectionEnd()
		for _, cursor := range cursors {
			if cursor.SelectionStart() == start && cursor.SelectionEnd() == end {
				currentMatch = true
				break
			}
		}
	}
	if currentMatch {
		lastFormats = append(lastFormats, CursorAndCharFormat{
			Cursor: activeCursor,
			Format: activeCursor.CharFormat(),
		})
	}
	for _, cursor := range cursors {
		cursor.MergeCharFormat(formatAll)
	}
	if currentMatch {
		view.Browser.SetTextCursor(activeCursor)
		// Emphasize the current match
		activeCursor.MergeCharFormat(formatCurrent)
	}

	view.lastFormats = lastFormats
}

func (view *ArticleView) findNext() {
	query := view.searchEntry.Text()
	if query == "" {
		return
	}

	flags := qt.QTextDocument__FindFlag(0)
	// flags |= qt.QTextDocument__FindCaseSensitively // TODO: add a checkbox
	found := view.Browser.Find2(query, flags)
	if !found {
		cursor := qt.NewQTextCursor2(view.Browser.Document())
		cursor.MovePosition3(
			qt.QTextCursor__Start,      // op
			qt.QTextCursor__MoveAnchor, // param2
			0,                          // n
		)
		view.Browser.SetTextCursor(cursor)
		view.Browser.Find2(query, flags)
	}

	view.highlightAll(query)
	view.Browser.EnsureCursorVisible()
}

func (view *ArticleView) showBar() {
	query := view.searchEntry.Text()

	activeCursor := view.Browser.TextCursor()
	if !activeCursor.IsNull() && activeCursor.HasSelection() {
		query = activeCursor.SelectedText()
		view.searchEntry.SetText(query)
	}

	view.searchFrame.SetVisible(true)
	view.searchEntry.SetFocus()
	view.searchEntry.SelectAll()
	view.highlightAll(query)
}

func (view *ArticleView) hideBar() bool {
	if !view.Searching() {
		return false
	}
	view.searchFrame.SetVisible(false)
	view.clearHighlights()
	view.Browser.SetFocus()
	return true
}
