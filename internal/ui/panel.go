package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// DrawPanel renders a System-styled framed box with a crisp pixel border and corner accents.
func DrawPanel(dst *ebiten.Image, x, y, w, h float32) {
	vector.FillRect(dst, x, y, w, h, ColorPanelBG, false)
	vector.StrokeRect(dst, x+0.5, y+0.5, w-1, h-1, 1, ColorPanelBorder, false)
	vector.StrokeRect(dst, x+2.5, y+2.5, w-5, h-5, 1, ColorPanelInner, false)

	// Corner ticks echoing a luminous LitRPG System window.
	vector.FillRect(dst, x, y, 3, 1, ColorAccentGold, false)
	vector.FillRect(dst, x, y, 1, 3, ColorAccentGold, false)
	vector.FillRect(dst, x+w-3, y, 3, 1, ColorAccentGold, false)
	vector.FillRect(dst, x+w-1, y, 1, 3, ColorAccentGold, false)
	vector.FillRect(dst, x, y+h-1, 3, 1, ColorAccentGold, false)
	vector.FillRect(dst, x, y+h-3, 1, 3, ColorAccentGold, false)
	vector.FillRect(dst, x+w-3, y+h-1, 3, 1, ColorAccentGold, false)
	vector.FillRect(dst, x+w-1, y+h-3, 1, 3, ColorAccentGold, false)
}

// DrawText renders crisp single-line bitmap text at (x, y).
func DrawText(dst *ebiten.Image, s string, x, y float64, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, defaultFace, op)
}
