package ui

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"slime-knight-adv/internal/camera"
	"slime-knight-adv/internal/dungeon"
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
	AutoMapHeight = 132

	StatusX      = 340
	StatusY      = 146
	StatusWidth  = 132
	StatusHeight = 54

	SystemBarX      = 8
	SystemBarY      = 204
	SystemBarWidth  = 464
	SystemBarHeight = 58
)

// HUDState contains read-only presentation data rendered by ExplorationHUD.
type HUDState struct {
	Floor         *dungeon.Floor
	Camera        *camera.Camera
	ViewportImage *ebiten.Image
	StepCount     int
	SystemMessage string
	AlertActive   bool
	Muted         bool
	TimeSec       float64
}

// DrawExplorationHUD renders the complete Milestone 1 exploration interface onto screen.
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

	// Floor & Compass status panel.
	DrawPanel(screen, StatusX, StatusY, StatusWidth, StatusHeight)
	DrawText(screen, fmt.Sprintf("S%d B1F  DIR: %s", st.Floor.Stratum, st.Camera.Dir), StatusX+8, StatusY+9, ColorAccentGold)
	DrawText(screen, fmt.Sprintf("POS: (%d, %d)", st.Camera.GridX, st.Camera.GridY), StatusX+8, StatusY+24, ColorTextPrimary)
	DrawText(screen, fmt.Sprintf("STEPS: %d", st.StepCount), StatusX+8, StatusY+38, ColorTextMuted)

	// Bottom System bar.
	DrawPanel(screen, SystemBarX, SystemBarY, SystemBarWidth, SystemBarHeight)
	tagColor := ColorSystemTag
	msgColor := ColorTextPrimary
	if st.AlertActive {
		tagColor = ColorAlertCrimson
		msgColor = ColorAlertCrimson
	}
	DrawText(screen, "[SYSTEM]", SystemBarX+10, SystemBarY+10, tagColor)
	DrawText(screen, st.SystemMessage, SystemBarX+10, SystemBarY+26, msgColor)
	hint := "WASD/Arrows: Move  Q/E: Turn  M: Mute"
	if st.Muted {
		hint = "WASD/Arrows: Move  Q/E: Turn  M: Unmute [MUTED]"
	}
	DrawText(screen, hint, SystemBarX+10, SystemBarY+41, ColorTextMuted)
}
