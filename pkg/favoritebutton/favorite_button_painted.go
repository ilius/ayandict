package favoritebutton

import (
	"log/slog"
	"math"

	"github.com/ilius/ayandict/v3/pkg/config"
	"github.com/ilius/ayandict/v3/pkg/qtutils"
	qt "github.com/mappu/miqt/qt6"
)

func NewPaintedFavoriteButton(
	conf *config.Config,
	onClick func(bool),
) *PaintedFavoriteButton {
	activeHue := conf.FavoriteButtonHue
	qButton := qt.NewQPushButton2()
	qButton.SetStyleSheet("QPushButton{margin: 0px;}")
	activeColor, inactiveColor := getButtonColors(qButton.QWidget, activeHue)
	button := &PaintedFavoriteButton{
		QPushButton:  qButton,
		activeIcon:   starIcon(activeColor),
		inactiveIcon: starIcon(inactiveColor),
	}
	qButton.OnResizeEvent(func(super func(*qt.QResizeEvent), event *qt.QResizeEvent) {
		super(event)
		qButton.SetFixedWidth(event.Size().Height())
		iconSize := int(qtutils.WidgetFontPixelSize(qButton.QWidget) * 10 / 11)
		qButton.SetIconSize(qt.NewQSize2(iconSize, iconSize))
	})
	if !config.PrivateMode {
		button.OnClicked(func() {
			onClick(button.ToggleChecked())
		})
	}
	button.SetChecked(false)
	return button
}

func starIcon(color *qt.QColor) *qt.QIcon {
	const (
		cx    = 32.0
		cy    = 32.0
		outer = 30.0
		inner = 12.5
	)
	path := qt.NewQPainterPath()
	for i := range 10 {
		r := outer
		if i%2 == 1 {
			r = inner
		}
		angle := -math.Pi/2 + float64(i)*math.Pi/5
		x := cx + r*math.Cos(angle)
		y := cy + r*math.Sin(angle)
		if i == 0 {
			path.MoveTo2(x, y)
		} else {
			path.LineTo2(x, y)
		}
	}
	path.CloseSubpath()
	return qtutils.NewFilledPathIcon(path, color)
}

// returns activeColor, inactiveColor
func getButtonColors(button *qt.QWidget, activeHue int) (*qt.QColor, *qt.QColor) {
	bg := button.Palette().Color(
		qt.QPalette__Normal,
		qt.QPalette__Base,
	)
	fg := button.Palette().Color(
		qt.QPalette__Normal,
		qt.QPalette__ButtonText,
	)
	slog.Debug(
		"PaintedFavoriteButton",
		"bg.V", bg.Value(),
		"fg.V", fg.Value(),
		"bg.L", bg.Lightness(),
		"fg.L", fg.Lightness(),
		"bg", bg.ToQVariant().ToString(),
		"fg", fg.ToQVariant().ToString(),
	)
	// "dusk" color scheme: bg.V=127 fg.V=0 bg.L=127 fg.L=0 bg=#7f7f7f fg=#000000
	active := qt.NewQColor()
	inactive := qt.NewQColor()
	if bg.Value() < 130 { // dark BG
		active.SetHsv(
			activeHue,        // hue
			110,              // saturation
			255-bg.Value()/6, // value
		)
		inactive.SetHsv(
			0,                 // hue
			0,                 // saturation
			fg.Value()*94/100, // value
		)
		return active, inactive
	}
	// light BG
	active.SetHsv(
		activeHue,      // hue
		100,            // saturation
		bg.Value()*3/4, // value
	)
	inactive.SetHsv(
		0,            // hue
		0,            // saturation
		bg.Value()/2, // value
	)
	return active, inactive
}

type PaintedFavoriteButton struct {
	*qt.QPushButton
	checked bool

	activeIcon   *qt.QIcon
	inactiveIcon *qt.QIcon

	inactiveTooltip string
	activeTooltip   string
}

func (b *PaintedFavoriteButton) QWidget() *qt.QWidget {
	return b.QPushButton.QWidget
}

func (b *PaintedFavoriteButton) SetChecked(checked bool) {
	b.checked = checked
	if checked {
		b.SetToolTip(b.activeTooltip)
		b.SetIcon(b.activeIcon)
	} else {
		b.SetToolTip(b.inactiveTooltip)
		b.SetIcon(b.inactiveIcon)
	}
}

func (b *PaintedFavoriteButton) ToggleChecked() bool {
	b.SetChecked(!b.checked)
	return b.checked
}

func (b *PaintedFavoriteButton) SetToolTips(inactive string, active string) {
	b.inactiveTooltip = inactive
	b.activeTooltip = active
	b.SetToolTip(inactive)
}
