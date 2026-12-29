package raycast

import (
	"math"
	"sort"

	"slime-knight-adv/internal/assets"
	"slime-knight-adv/internal/camera"
	"slime-knight-adv/internal/dungeon"
	"slime-knight-adv/internal/tween"
)

// Renderer is a pure-Go CPU raycaster that writes RGBA pixels into a pre-allocated framebuffer.
type Renderer struct {
	Width       int
	Height      int
	Framebuffer []byte
	ZBuffer     []float64
}

// NewRenderer allocates a Renderer with fixed pixel dimensions.
func NewRenderer(width, height int) *Renderer {
	return &Renderer{
		Width:       width,
		Height:      height,
		Framebuffer: make([]byte, width*height*4),
		ZBuffer:     make([]float64, width),
	}
}

// Render draws floor, ceiling, textured walls, fog, tinting, and billboard FOEs into Framebuffer.
// foeLerp smoothly interpolates FOE positions between PrevX/PrevY and X/Y in [0, 1].
func (r *Renderer) Render(floor *dungeon.Floor, cam *camera.Camera, reg *assets.Registry, foeLerp float64) {
	if r.Width <= 0 || r.Height <= 0 {
		return
	}

	dirX, dirY := cam.DirVector()
	planeX, planeY := cam.CameraPlane()
	fogColor := floor.Theme.FogColor
	fogMax := floor.Theme.FogMaxDist
	if fogMax <= 0 {
		fogMax = 5.5
	}
	tint := floor.Theme.AmbientTint

	defaultFloor := reg.Get(floor.Theme.DefaultFloorTex)
	defaultCeil := reg.Get(floor.Theme.DefaultCeilingTex)

	r.castFloorAndCeiling(floor, cam, reg, dirX, dirY, planeX, planeY, defaultFloor, defaultCeil, tint, fogColor, fogMax)
	r.castWalls(floor, cam, reg, dirX, dirY, planeX, planeY, tint, fogColor, fogMax)
	r.castBillboards(floor, cam, reg, dirX, dirY, planeX, planeY, tint, fogColor, fogMax, foeLerp)
}

func (r *Renderer) castFloorAndCeiling(
	floor *dungeon.Floor,
	cam *camera.Camera,
	reg *assets.Registry,
	dirX, dirY, planeX, planeY float64,
	defaultFloor, defaultCeil *assets.Texture,
	tint, fogColor [3]uint8,
	fogMax float64,
) {
	rayDirX0 := dirX - planeX
	rayDirY0 := dirY - planeY
	rayDirX1 := dirX + planeX
	rayDirY1 := dirY + planeY

	posZ := 0.5 * float64(r.Height)
	halfH := r.Height / 2

	for y := halfH; y < r.Height; y++ {
		p := y - halfH
		if p == 0 {
			// Fill horizon line with pure fog to avoid divide-by-zero.
			for x := 0; x < r.Width; x++ {
				r.setPixel(x, y, fogColor[0], fogColor[1], fogColor[2])
			}
			continue
		}

		rowDist := posZ / float64(p)
		floorStepX := rowDist * (rayDirX1 - rayDirX0) / float64(r.Width)
		floorStepY := rowDist * (rayDirY1 - rayDirY0) / float64(r.Width)

		floorX := cam.PosX + rowDist*rayDirX0
		floorY := cam.PosY + rowDist*rayDirY0

		fogFactor := tween.Clamp(rowDist/fogMax, 0, 1)
		ceilY := r.Height - y - 1

		for x := 0; x < r.Width; x++ {
			cellX := int(math.Floor(floorX))
			cellY := int(math.Floor(floorY))

			floorTex := defaultFloor
			ceilTex := defaultCeil
			if tile := floor.TileAt(cellX, cellY); tile != nil {
				if tile.FloorTex != "" {
					floorTex = reg.Get(tile.FloorTex)
				}
				if tile.CeilingTex != "" {
					ceilTex = reg.Get(tile.CeilingTex)
				}
			}

			fracX := floorX - math.Floor(floorX)
			fracY := floorY - math.Floor(floorY)

			fx := int(fracX * float64(floorTex.Width))
			fy := int(fracY * float64(floorTex.Height))
			fr, fg, fb, _ := floorTex.At(fx, fy)
			sr, sg, sb := shade(fr, fg, fb, 1.0, tint, fogColor, fogFactor)
			r.setPixel(x, y, sr, sg, sb)

			if ceilY >= 0 && ceilY < r.Height {
				cx := int(fracX * float64(ceilTex.Width))
				cy := int(fracY * float64(ceilTex.Height))
				cr, cg, cb, _ := ceilTex.At(cx, cy)
				sr, sg, sb = shade(cr, cg, cb, 0.92, tint, fogColor, fogFactor)
				r.setPixel(x, ceilY, sr, sg, sb)
			}

			floorX += floorStepX
			floorY += floorStepY
		}
	}
}

func (r *Renderer) castWalls(
	floor *dungeon.Floor,
	cam *camera.Camera,
	reg *assets.Registry,
	dirX, dirY, planeX, planeY float64,
	tint, fogColor [3]uint8,
	fogMax float64,
) {
	const maxSteps = 32

	for x := 0; x < r.Width; x++ {
		cameraX := 2*float64(x)/float64(r.Width) - 1
		rayDirX := dirX + planeX*cameraX
		rayDirY := dirY + planeY*cameraX

		mapX := int(math.Floor(cam.PosX))
		mapY := int(math.Floor(cam.PosY))

		deltaDistX := math.Abs(1 / rayDirX)
		if rayDirX == 0 {
			deltaDistX = 1e30
		}
		deltaDistY := math.Abs(1 / rayDirY)
		if rayDirY == 0 {
			deltaDistY = 1e30
		}

		var stepX, stepY int
		var sideDistX, sideDistY float64

		if rayDirX < 0 {
			stepX = -1
			sideDistX = (cam.PosX - float64(mapX)) * deltaDistX
		} else {
			stepX = 1
			sideDistX = (float64(mapX) + 1.0 - cam.PosX) * deltaDistX
		}
		if rayDirY < 0 {
			stepY = -1
			sideDistY = (cam.PosY - float64(mapY)) * deltaDistY
		} else {
			stepY = 1
			sideDistY = (float64(mapY) + 1.0 - cam.PosY) * deltaDistY
		}

		hit := false
		side := 0
		for steps := 0; steps < maxSteps; steps++ {
			if sideDistX < sideDistY {
				sideDistX += deltaDistX
				mapX += stepX
				side = 0
			} else {
				sideDistY += deltaDistY
				mapY += stepY
				side = 1
			}
			if floor.IsSolid(mapX, mapY) {
				hit = true
				break
			}
		}

		if !hit {
			r.ZBuffer[x] = fogMax * 2
			continue
		}

		var perpWallDist float64
		if side == 0 {
			perpWallDist = sideDistX - deltaDistX
		} else {
			perpWallDist = sideDistY - deltaDistY
		}
		if perpWallDist < 0.05 {
			perpWallDist = 0.05
		}
		r.ZBuffer[x] = perpWallDist

		lineHeight := int(float64(r.Height) / perpWallDist)
		drawStart := -lineHeight/2 + r.Height/2
		drawEnd := lineHeight/2 + r.Height/2
		if drawStart < 0 {
			drawStart = 0
		}
		if drawEnd >= r.Height {
			drawEnd = r.Height - 1
		}

		texID := "moss_stone"
		if tile := floor.TileAt(mapX, mapY); tile != nil {
			if tile.Type == dungeon.TileShortcut && !tile.Unlocked {
				if tile.WallTex != "" {
					texID = tile.WallTex
				} else {
					texID = "shortcut_wall"
				}
			} else if tile.WallTex != "" {
				texID = tile.WallTex
			}
		}
		tex := reg.Get(texID)

		var wallX float64
		if side == 0 {
			wallX = cam.PosY + perpWallDist*rayDirY
		} else {
			wallX = cam.PosX + perpWallDist*rayDirX
		}
		wallX -= math.Floor(wallX)

		texX := int(wallX * float64(tex.Width))
		if side == 0 && rayDirX > 0 {
			texX = tex.Width - texX - 1
		}
		if side == 1 && rayDirY < 0 {
			texX = tex.Width - texX - 1
		}

		sideShade := 1.0
		if side == 1 {
			sideShade = 0.80
		}
		fogFactor := tween.Clamp(perpWallDist/fogMax, 0, 1)

		step := float64(tex.Height) / float64(lineHeight)
		texPos := (float64(drawStart) - float64(r.Height)/2 + float64(lineHeight)/2) * step

		for y := drawStart; y <= drawEnd; y++ {
			texY := int(texPos) & (tex.Height - 1)
			if tex.Height&(tex.Height-1) != 0 {
				texY = int(texPos) % tex.Height
				if texY < 0 {
					texY += tex.Height
				}
			}
			texPos += step
			cr, cg, cb, _ := tex.At(texX, texY)
			sr, sg, sb := shade(cr, cg, cb, sideShade, tint, fogColor, fogFactor)
			r.setPixel(x, y, sr, sg, sb)
		}
	}
}

type spriteDraw struct {
	x, y     float64
	distSq   float64
	spriteID string
}

func (r *Renderer) castBillboards(
	floor *dungeon.Floor,
	cam *camera.Camera,
	reg *assets.Registry,
	dirX, dirY, planeX, planeY float64,
	tint, fogColor [3]uint8,
	fogMax float64,
	foeLerp float64,
) {
	if len(floor.FOEs) == 0 {
		return
	}

	sprites := make([]spriteDraw, 0, len(floor.FOEs))
	t := tween.Clamp(foeLerp, 0, 1)
	for _, foe := range floor.FOEs {
		fx := tween.Lerp(float64(foe.PrevX), float64(foe.X), t) + 0.5
		fy := tween.Lerp(float64(foe.PrevY), float64(foe.Y), t) + 0.5
		dx := fx - cam.PosX
		dy := fy - cam.PosY
		sprites = append(sprites, spriteDraw{
			x:        dx,
			y:        dy,
			distSq:   dx*dx + dy*dy,
			spriteID: foe.SpriteID,
		})
	}

	sort.Slice(sprites, func(i, j int) bool {
		return sprites[i].distSq > sprites[j].distSq
	})

	det := planeX*dirY - dirX*planeY
	if math.Abs(det) < 1e-9 {
		return
	}
	invDet := 1.0 / det

	for _, sp := range sprites {
		transformX := invDet * (dirY*sp.x - dirX*sp.y)
		transformY := invDet * (-planeY*sp.x + planeX*sp.y)
		if transformY <= 0.1 {
			continue
		}

		spriteScreenX := int(float64(r.Width) / 2 * (1 + transformX/transformY))
		spriteHeight := int(math.Abs(float64(r.Height) / transformY * 0.85))
		spriteWidth := spriteHeight

		drawStartY := -spriteHeight/2 + r.Height/2 + int(float64(r.Height)*0.06/transformY)
		drawEndY := drawStartY + spriteHeight
		if drawStartY < 0 {
			drawStartY = 0
		}
		if drawEndY >= r.Height {
			drawEndY = r.Height - 1
		}

		drawStartX := -spriteWidth/2 + spriteScreenX
		drawEndX := spriteWidth/2 + spriteScreenX
		if drawStartX < 0 {
			drawStartX = 0
		}
		if drawEndX >= r.Width {
			drawEndX = r.Width - 1
		}

		tex := reg.Get(sp.spriteID)
		fogFactor := tween.Clamp(transformY/fogMax, 0, 1)

		for stripe := drawStartX; stripe <= drawEndX; stripe++ {
			if transformY >= r.ZBuffer[stripe] {
				continue
			}
			texX := int(float64(stripe-(-spriteWidth/2+spriteScreenX)) * float64(tex.Width) / float64(spriteWidth))
			for y := drawStartY; y <= drawEndY; y++ {
				texY := int(float64(y-(-spriteHeight/2+r.Height/2+int(float64(r.Height)*0.06/transformY))) * float64(tex.Height) / float64(spriteHeight))
				cr, cg, cb, ca := tex.At(texX, texY)
				if ca < 128 {
					continue
				}
				sr, sg, sb := shade(cr, cg, cb, 1.0, tint, fogColor, fogFactor)
				r.setPixel(stripe, y, sr, sg, sb)
			}
		}
	}
}

func shade(r, g, b uint8, mul float64, tint, fog [3]uint8, fogFactor float64) (uint8, uint8, uint8) {
	rf := float64(r) * mul * (float64(tint[0]) / 255.0)
	gf := float64(g) * mul * (float64(tint[1]) / 255.0)
	bf := float64(b) * mul * (float64(tint[2]) / 255.0)

	outR := rf*(1-fogFactor) + float64(fog[0])*fogFactor
	outG := gf*(1-fogFactor) + float64(fog[1])*fogFactor
	outB := bf*(1-fogFactor) + float64(fog[2])*fogFactor
	return uint8(tween.Clamp(outR, 0, 255)), uint8(tween.Clamp(outG, 0, 255)), uint8(tween.Clamp(outB, 0, 255))
}

func (r *Renderer) setPixel(x, y int, cr, cg, cb uint8) {
	i := (y*r.Width + x) * 4
	r.Framebuffer[i] = cr
	r.Framebuffer[i+1] = cg
	r.Framebuffer[i+2] = cb
	r.Framebuffer[i+3] = 255
}
