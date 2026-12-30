package about

import (
	"github.com/ilius/ayandict/v3/pkg/appinfo"
	"github.com/ilius/ayandict/v3/pkg/qtutils"
	qt "github.com/mappu/miqt/qt6"
)

func linedLabel(text string, right int, bottom int) *qt.QWidget {
	label := qt.NewQLabel3(text)
	frame := qt.NewQFrame2()
	frame.SetFrameShape(qt.QFrame__Box)    // The border shape
	frame.SetFrameShadow(qt.QFrame__Plain) // Flat (not sunken/raised)
	frame.SetContentsMargins(
		1, // left
		1, // top
		right,
		bottom,
	)
	frameLayout := qt.NewQHBoxLayout(frame.QWidget)
	frameLayout.AddWidget3(
		label.QWidget,
		1,              // stretch
		qt.AlignCenter, // alignment
	)
	frameLayout.SetContentsMargins(
		3, // left
		0, // top
		3, // right
		0, // bottom
	)
	return frame.QWidget
}

func newKeyBindingsGrid(keyBindings [][3]string, hasWhile bool) *qt.QGridLayout {
	layout := qt.NewQGridLayout2()

	layout.SetVerticalSpacing(0)
	layout.SetHorizontalSpacing(0)

	layout.SetColumnStretch(0, 0)
	layout.SetColumnStretch(1, 0)
	layout.SetColumnStretch(2, 1)

	if hasWhile {
		layout.AddWidget4(
			qt.NewQLabel3("Key").QWidget,
			0,              // row
			0,              // column
			qt.AlignCenter, // param4
		)
		layout.AddWidget4(
			qt.NewQLabel3("[while]").QWidget,
			0,              // row
			1,              // column
			qt.AlignCenter, // param4
		)
	} else {
		layout.AddWidget5(
			qt.NewQLabel3("Key").QWidget,
			0,              // row
			0,              // column
			1,              // rowSpan
			2,              // columnSpan
			qt.AlignCenter, // param6
		)
	}
	layout.AddWidget4(
		qt.NewQLabel3("Action").QWidget,
		0,              // row
		2,              // column
		qt.AlignCenter, // param4
	)

	for rowI, data := range keyBindings {
		bottom := 0
		if rowI == len(keyBindings)-1 {
			bottom = 1
		}
		widget1 := linedLabel(
			data[0], // text
			0,       // right
			bottom,
		)
		if data[1] == "" {
			layout.AddWidget3(
				widget1,
				rowI+1,
				0, // column
				1, // rowSpan
				2, // columnSpan
			)
		} else {
			widget2 := linedLabel(
				data[1], // text
				0,       // right
				bottom,
			)
			layout.AddWidget3(
				widget1,
				rowI+1,
				0, // column
				1, // rowSpan
				1, // columnSpan
			)
			layout.AddWidget3(
				widget2,
				rowI+1,
				1, // column
				1, // rowSpan
				1, // columnSpan
			)
		}
		layout.AddWidget3(
			linedLabel(
				data[2], // text
				1,       // right
				bottom,
			),
			rowI+1,
			2, // column
			1, // rowSpan
			1, // columnSpan
		)
	}

	return layout
}

func showKeyBindings(parent *qt.QWidget, icon *qt.QIcon) {
	dialog := qt.NewQDialog(parent)
	dialog.SetAttribute(qt.WA_DeleteOnClose)
	dialog.SetWindowIcon(icon)
	dialog.SetWindowTitle("Keyboard Shortcuts")
	qtutils.SetWinSize(
		dialog.QWidget, // window
		800,            // width
		400,            // height
	)

	grid1 := newKeyBindingsGrid(appinfo.KeyBindings1, false)
	grid2 := newKeyBindingsGrid(appinfo.KeyBindings2, true)

	mainHBox := qt.NewQHBoxLayout2()
	mainHBox.AddLayout2(grid1.QLayout, 1)
	mainHBox.AddSpacing(10)
	mainHBox.AddLayout2(grid2.QLayout, 1)

	// Escape is handled natively by QDialog (rejects/closes); no key press override needed.
	buttonBox := qt.NewQDialogButtonBox2()
	closeButton := buttonBox.AddButton2(
		"  &Close  ",
		qt.QDialogButtonBox__RejectRole,
	)
	closeButton.SetAutoDefault(true)
	closeButton.SetDefault(true)
	closeButton.SetFocus()
	closeButton.OnClicked(func() {
		_ = dialog.Close()
	})

	mainBox := qt.NewQVBoxLayout2()
	mainBox.AddLayout2(mainHBox.Layout(), 1)
	mainBox.AddSpacing(10)
	mainBox.AddWidget(buttonBox.QWidget)
	dialog.SetLayout(mainBox.Layout())

	dialog.Exec()
}
