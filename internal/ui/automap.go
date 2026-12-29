package ui

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"slime-knight-adv/internal/camera"
	"slime-knight-adv/internal/dungeon"
)

var (
	mapUnseen   = color.RGBA{R: 12, G: 18, B: 22, A: 255}
	mapWall     = color.RGBA{R: 54, G: 84, B: 74, A: 255}
	mapFloor    = color.RGBA{R: 88, G: 122, B: 112, A: 255}
	mapSeenOnly = color.RGBA{R: 46, G: 64, B: 62, A: 255}
	mapDoor     = color.RGBA{R: 214, G: 162, B: 78, A: 255}
	mapShortcut = color.RGBA{R: 72, G: 218, B: 158, A: 255}
	mapStairs   = color.RGBA{R: 82, G: 216, B: 238, A: 255}
	mapFOE      = color.RGBA{R: 244, G: 76, B: 120, A: 255}
	mapPlayer   = color.RGBA{R: 248, G: 236, B: 146, A: 255}
)

// DrawAutoMap renders the pure auto-map inside the given panel rectangle.
func DrawAutoMap(dst *ebiten.Image, x, y, w, h float32, floor *dungeon.Floor, cam *camera.Camera, timeSec float64) {
	DrawPanel(dst, x, y, w, h)

	pad := float32(6)
	innerW := w - pad*2
	innerH := h - pad*2

	cellW := innerW / float32(floor.Width)
	cellH := innerH / float32(floor.Height)
	cell := cellW
	if cellH < cell {
		cell = cellH
	}
	offsetX := x + pad + (innerW-cell*float32(floor.Width))/2
	offsetY := y + pad + (innerH-cell*float32(floor.Height))/2

	for gy := 0; gy < floor.Height; gy++ {
		for gx := 0; gx < floor.Width; gx++ {
			px := offsetX + float32(gx)*cell
			py := offsetY + float32(gy)*cell

			if !floor.AutoMap.IsSeen(gx, gy) {
				vector.FillRect(dst, px, py, cell-0.5, cell-0.5, mapUnseen, false)
				continue
			}

			tile := floor.TileAt(gx, gy)
			clr := mapSeenOnly
			switch tile.Type {
			case dungeon.TileWall:
				clr = mapWall
			case dungeon.TileDoor:
				clr = mapDoor
			case dungeon.TileShortcut:
				clr = mapShortcut
			case dungeon.TileStairsDown:
				clr = mapStairs
			default:
				if floor.AutoMap.IsVisited(gx, gy) {
					clr = mapFloor
				}
			}
			vector.FillRect(dst, px, py, cell-0.5, cell-0.5, clr, false)
		}
	}

	// Render pulsing FOE marker if the FOE is inside a seen cell.
	pulse := 0.72 + 0.28*math.Sin(timeSec*5.0)
	foeColor := color.RGBA{
		R: uint8(float64(mapFOE.R) * pulse),
		G: uint8(float64(mapFOE.G) * pulse),
		B: uint8(float64(mapFOE.B) * pulse),
		A: 255,
	}
	for _, foe := range floor.FOEs {
		if !floor.AutoMap.IsSeen(foe.X, foe.Y) {
			continue
		}
		cx := offsetX + (float32(foe.X)+0.5)*cell
		cy := offsetY + (float32(foe.Y)+0.5)*cell
		vector.FillCircle(dst, cx, cy, cell*0.32, foeColor, false)
	}

	// Render player directional arrow.
	px := offsetX + (float32(cam.GridX)+0.5)*cell
	py := offsetY + (float32(cam.GridY)+0.5)*cell
	dx, dy := cam.Dir.Delta()
	fdx, fdy := float32(dx), float32(dy)
	tipX := px + fdx*cell*0.38
	tipY := py + fdy*cell*0.38
	baseX := px - fdx*cell*0.28
	baseY := py - fdy*cell*0.28
	perpX, perpY := -fdy*cell*0.28, fdx*cell*0.28

	vector.StrokeLine(dst, baseX+perpX, baseY+perpY, tipX, tipY, 1.5, mapPlayer, false)
	vector.StrokeLine(dst, baseX-perpX, baseY-perpY, tipX, tipY, 1.5, mapPlayer, false)
	vector.FillCircle(dst, px, py, cell*0.14, mapPlayer, false)
}
