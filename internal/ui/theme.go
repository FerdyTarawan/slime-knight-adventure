package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"
)

// Logical screen dimensions (16:9 pixel-art canvas).
const (
	ScreenWidth  = 480
	ScreenHeight = 270
)

// Palette defines the System & Stratum 1 pixel-art UI colors.
var (
	ColorBackdrop     = color.RGBA{R: 10, G: 16, B: 18, A: 255}
	ColorPanelBG      = color.RGBA{R: 16, G: 26, B: 30, A: 245}
	ColorPanelBorder  = color.RGBA{R: 96, G: 182, B: 176, A: 255}
	ColorPanelInner   = color.RGBA{R: 38, G: 72, B: 74, A: 255}
	ColorAccentGold   = color.RGBA{R: 236, G: 204, B: 120, A: 255}
	ColorTextPrimary  = color.RGBA{R: 232, G: 244, B: 238, A: 255}
	ColorTextMuted    = color.RGBA{R: 138, G: 166, B: 162, A: 255}
	ColorSystemTag    = color.RGBA{R: 128, G: 232, B: 214, A: 255}
	ColorAlertCrimson = color.RGBA{R: 242, G: 92, B: 124, A: 255}
)

var defaultFace = text.NewGoXFace(basicfont.Face7x13)
