package about

import (
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/ilius/ayandict/v3/pkg/appinfo"
	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/doccompile"
	"github.com/ilius/ayandict/v3/pkg/qtutils"
	"github.com/ilius/ayandict/v3/pkg/resources"
	"github.com/ilius/ayandict/v3/pkg/resources/resourceutil"
	"github.com/ilius/ayandict/v3/pkg/utils"
	qt "github.com/mappu/miqt/qt6"
)

var isMac = runtime.GOOS == "darwin"

var (
	docsMu sync.Mutex
)

func ensureOfflineDocs(docsFS fs.FS) (string, error) {
	docsMu.Lock()
	defer docsMu.Unlock()
	docsDir := filepath.Join(config.Paths.CacheDir(), "doc")
	indexPath := filepath.Join(docsDir, "index.html")
	if docsFS == nil {
		return "", fmt.Errorf("embedded docs are not available")
	}
	if err := doccompile.CompileFS(docsFS, docsDir); err != nil {
		return "", err
	}
	return indexPath, nil
}

func addTabWithIcon(
	tabWidget *qt.QTabWidget,
	widget *qt.QWidget,
	label string,
	filename string,
) {
	if isMac {
		_ = tabWidget.AddTab(widget, label)
		return
	}
	icon, err := resourceutil.LoadPNGIcon(resources.Res, filename)
	if err != nil {
		slog.Error("error loading icon", "filename", filename)
	}
	if icon == nil {
		_ = tabWidget.AddTab(widget, label)
		return
	}
	_ = tabWidget.AddTab2(widget, icon, label)
}

func ShowAbout(dialog *qt.QDialog, icon *qt.QIcon, docsFS fs.FS) {
	widget := dialog.QWidget
	widget.SetWindowTitle(fmt.Sprintf("About %s", appinfo.APP_DESC))
	qtutils.SetWinSize(
		widget, // window
		700,    // width
		500,    // height
	)
	widget.SetWindowIcon(icon)

	topHBox := qt.NewQFrame(nil)
	topHBoxLayout := qt.NewQHBoxLayout(topHBox.QWidget)

	{
		pixmap, err := resourceutil.LoadPNGPixmap(resources.Res, utils.IconPixName)
		if err != nil {
			slog.Error("failed to load icon image", "err", err)
		} else {
			label := qt.NewQLabel2()
			label.SetPixmap(pixmap)
			label.SetMinimumWidth(80)
			topHBoxLayout.AddWidget3(
				label.QWidget,
				0,              // stretch
				qt.AlignCenter, // alignment
			)
		}
	}

	topLabel := qt.NewQLabel3(fmt.Sprintf(
		"%s version %s\nUsing Qt %v and Go %v",
		appinfo.APP_DESC,
		appinfo.VERSION,
		qt.QLibraryInfo_Version().ToString(),
		runtime.Version()[2:],
	))
	topHBoxLayout.AddWidget(topLabel.QWidget)
	topHBoxLayout.AddStretch()

	tabWidget := qt.NewQTabWidget2()
	tabWidget.SetSizePolicy2(qt.QSizePolicy__Expanding, qt.QSizePolicy__Expanding)
	tabWidget.SetIconSize(qt.NewQSize2(22, 22))

	// tabWidget.SetTabPosition(qt.QTabWidget__West)
	// tabBar := tabWidget.TabBar()
	// tabWidget.SetStyleSheet(`
	// QTabBar::tab {
	// 	direction: ltr;
	// 	padding: 15px;
	// }`)

	aboutLabel := qt.NewQLabel3(appinfo.ABOUT)
	aboutLabel.SetTextInteractionFlags(qt.TextSelectableByMouse)
	aboutLabel.SetAlignment(qt.AlignTop)
	aboutLabel.SetWordWrap(true)
	addTabWithIcon(
		tabWidget,
		aboutLabel.QWidget,
		"About",                     // label
		"dialog-information-22.png", // filename
	)

	authorsLabel := qt.NewQLabel3(appinfo.AUTHORS)
	authorsLabel.SetTextInteractionFlags(qt.TextSelectableByMouse)
	authorsLabel.SetAlignment(qt.AlignTop)
	addTabWithIcon(
		tabWidget,
		authorsLabel.QWidget,
		"Authors",       // label
		"author-22.png", // filename
	)

	licenseWidget := qt.NewQTextEdit2()
	licenseWidget.SetReadOnly(true)
	licenseWidget.SetPlainText(appinfo.LICENSE)
	addTabWithIcon(
		tabWidget,
		licenseWidget.QWidget,
		"License",        // label
		"license-22.png", // filename
	)

	// Escape is handled natively by QDialog (rejects/closes); no key press override needed.
	buttonBox := qt.NewQDialogButtonBox2()
	keyBindingsButton := buttonBox.AddButton2("&Keyboard Shortcuts", qt.QDialogButtonBox__ActionRole)
	keyBindingsButton.SetAutoDefault(false)
	keyBindingsButton.OnClicked(func() {
		showKeyBindings(widget, icon)
	})
	websiteButton := buttonBox.AddButton2("&Website", qt.QDialogButtonBox__ActionRole)
	websiteButton.SetAutoDefault(false)
	websiteButton.OnClicked(func() {
		qt.QDesktopServices_OpenUrl(qt.NewQUrl3(appinfo.WEBSITE))
	})
	docsButton := buttonBox.AddButton2("&Docs", qt.QDialogButtonBox__ActionRole)
	docsButton.SetAutoDefault(false)
	docsButton.OnClicked(func() {
		indexPath, err := ensureOfflineDocs(docsFS)
		if err != nil {
			slog.Error("failed to compile offline docs", "err", err)
			return
		}
		url := qt.QUrl_FromLocalFile(indexPath).ToString()
		if err := utils.OpenInDefaultBrowser(url); err != nil {
			slog.Error("failed to open docs in browser", "err", err)
		}
	})
	closeButton := buttonBox.AddButton2("  &Close  ", qt.QDialogButtonBox__RejectRole)
	closeButton.SetAutoDefault(true)
	closeButton.SetDefault(true)
	closeButton.SetFocus()
	closeButton.OnClicked(func() {
		_ = widget.Close()
	})

	mainBox := qt.NewQVBoxLayout(widget)
	mainBox.AddWidget(topHBox.QWidget)
	mainBox.AddWidget(tabWidget.QWidget)
	mainBox.AddWidget(buttonBox.QWidget)
}
