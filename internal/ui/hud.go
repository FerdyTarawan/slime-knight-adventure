package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"slime-knight-adv/internal/camera"
	"slime-knight-adv/internal/dungeon"
	"slime-knight-adv/internal/party"
)

// Layout constants matching docs/ARCHITECTURE.md for 480x270.
const (
	ViewportX      = 8
	ViewportY      = 8
	ViewportWidth  = 320
	ViewportHeight = 192

	AutoMapX      = 340
	AutoMapY      = 8
	AutoMapWidth  = 132
	AutoMapHeight = 122

	StatusX      = 340
	StatusY      = 134
	StatusWidth  = 132
	StatusHeight = 66

	SystemBarX      = 8
	SystemBarY      = 204
	SystemBarWidth  = 464
	SystemBarHeight = 58
)

var (
	colorDangerLow  = color.RGBA{R: 72, G: 210, B: 140, A: 255}
	colorDangerMid  = color.RGBA{R: 236, G: 196, B: 84, A: 255}
	colorDangerHigh = color.RGBA{R: 242, G: 76, B: 112, A: 255}
	colorHPBar      = color.RGBA{R: 84, G: 216, B: 146, A: 255}
	colorMPBar      = color.RGBA{R: 96, G: 184, B: 238, A: 255}
	colorBarBG      = color.RGBA{R: 24, G: 38, B: 42, A: 255}
)

// HUDState contains read-only presentation data rendered by DrawExplorationHUD.
type HUDState struct {
	Floor         *dungeon.Floor
	Camera        *camera.Camera
	Party         *party.Party
	DangerValue   float64
	ViewportImage *ebiten.Image
	StepCount     int
	SystemMessage string
	AlertActive   bool
	Muted         bool
	TimeSec       float64
}

// DrawExplorationHUD renders the exploration interface onto the 480x270 canvas.
func DrawExplorationHUD(screen *ebiten.Image, st HUDState) {
	screen.Fill(ColorBackdrop)

	// 3D Raycast Viewport frame + image.
	DrawPanel(screen, ViewportX-2, ViewportY-2, ViewportWidth+4, ViewportHeight+4)
	if st.ViewportImage != nil {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(ViewportX, ViewportY)
		screen.DrawImage(st.ViewportImage, op)
	}

	// Auto-Map panel.
	DrawAutoMap(screen, AutoMapX, AutoMapY, AutoMapWidth, AutoMapHeight, st.Floor, st.Camera, st.TimeSec)

	// Floor, Compass & Danger Meter status panel.
	DrawPanel(screen, StatusX, StatusY, StatusWidth, StatusHeight)
	DrawText(screen, fmt.Sprintf("S%d B1F  DIR:%s", st.Floor.Stratum, st.Camera.Dir), StatusX+7, StatusY+7, ColorAccentGold)
	DrawText(screen, fmt.Sprintf("(%d,%d) STP:%d", st.Camera.GridX, st.Camera.GridY, st.StepCount), StatusX+7, StatusY+21, ColorTextPrimary)

	// Danger bar.
	DrawText(screen, "DNG", StatusX+7, StatusY+35, ColorTextMuted)
	barX := float32(StatusX + 34)
	barY := float32(StatusY + 39)
	barW := float32(88)
	barH := float32(7)
	vector.FillRect(screen, barX, barY, barW, barH, colorBarBG, false)
	ratio := float32(st.DangerValue / 100.0)
	if ratio < 0 {
		ratio = 0
	} else if ratio > 1 {
		ratio = 1
	}
	dngClr := colorDangerLow
	if st.DangerValue >= 70 {
		dngClr = colorDangerHigh
	} else if st.DangerValue >= 40 {
		dngClr = colorDangerMid
	}
	vector.FillRect(screen, barX, barY, barW*ratio, barH, dngClr, false)

	hint := "Tab:Party M:Mute"
	if st.Muted {
		hint = "Tab:Party [MUTE]"
	}
	DrawText(screen, hint, StatusX+7, StatusY+49, ColorTextMuted)

	// Bottom System + compact 4-slime party strip.
	DrawPanel(screen, SystemBarX, SystemBarY, SystemBarWidth, SystemBarHeight)
	tagColor := ColorSystemTag
	msgColor := ColorTextPrimary
	if st.AlertActive {
		tagColor = ColorAlertCrimson
		msgColor = ColorAlertCrimson
	}
	DrawText(screen, "[SYSTEM]", SystemBarX+8, SystemBarY+6, tagColor)
	DrawText(screen, st.SystemMessage, SystemBarX+72, SystemBarY+6, msgColor)

	if st.Party != nil {
		slotW := 112
		for i, m := range st.Party.Members {
			sx := SystemBarX + 8 + i*slotW
			sy := SystemBarY + 21
			hpRatio := float32(m.HP) / float32(maxInt(1, m.EffectiveMaxHP()))
			mpRatio := float32(m.MP) / float32(maxInt(1, m.MaxMP))
			essTag := "-"
			if m.Essence != nil {
				essTag = m.Essence.ShortName
			}
			DrawText(screen, fmt.Sprintf("%s[%s] %s", m.Name, m.Row.Short(), essTag), float64(sx), float64(sy), ColorTextPrimary)
			vector.FillRect(screen, float32(sx), float32(sy+14), 50, 4, colorBarBG, false)
			vector.FillRect(screen, float32(sx), float32(sy+14), 50*hpRatio, 4, colorHPBar, false)
			vector.FillRect(screen, float32(sx+54), float32(sy+14), 40, 4, colorBarBG, false)
			vector.FillRect(screen, float32(sx+54), float32(sy+14), 40*mpRatio, 4, colorMPBar, false)
			DrawText(screen, fmt.Sprintf("H%d M%d", m.HP, m.MP), float64(sx), float64(sy+20), ColorTextMuted)
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
