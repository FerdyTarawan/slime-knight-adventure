package ui

import (
	"fmt"
	"image/color"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"slime-knight-adv/internal/combat"
	"slime-knight-adv/internal/party"
)

// CombatMenuMode tracks which command submenu is active in CombatScene.
type CombatMenuMode int

const (
	MenuMain CombatMenuMode = iota
	MenuSkill
	MenuOverride
	MenuTargetEnemy
	MenuTargetAlly
)

// CombatHUDState provides read-only data for rendering the 480x270 Combat screen.
type CombatHUDState struct {
	Engine       *combat.Engine
	Backdrop     *ebiten.Image
	Sprites      *SpriteCache
	MenuMode       CombatMenuMode
	Cursor         int
	MainItems      []string
	TargetCursor   int
	GameOverCursor int
	TimeSec        float64
	Muted          bool
}

// DrawCombatHUD renders the dimmed raycast battle scene, enemies, party strip, and [SYSTEM] menus.
func DrawCombatHUD(screen *ebiten.Image, st CombatHUDState) {
	screen.Fill(ColorBackdrop)

	// Dimmed/tinted raycast backdrop across upper battle area.
	if st.Backdrop != nil {
		op := &ebiten.DrawImageOptions{}
		bw, bh := st.Backdrop.Bounds().Dx(), st.Backdrop.Bounds().Dy()
		if bw > 0 && bh > 0 {
			op.GeoM.Scale(float64(ScreenWidth)/float64(bw), 178.0/float64(bh))
		}
		op.ColorScale.Scale(0.55, 0.50, 0.62, 1.0)
		screen.DrawImage(st.Backdrop, op)
	}
	vector.FillRect(screen, 0, 0, ScreenWidth, 178, color.RGBA{R: 12, G: 14, B: 22, A: 110}, false)

	eng := st.Engine

	// Top status strip: Round, Override gauge, Shield, 1-More banner.
	DrawPanel(screen, 8, 6, 464, 22)
	title := fmt.Sprintf("ROUND %d", eng.Round)
	if eng.IsFOEBattle {
		title += "  [FOE]"
	}
	DrawText(screen, title, 16, 11, ColorAccentGold)
	ovrColor := ColorTextPrimary
	if eng.Party.OverrideGauge >= 100 {
		ovrColor = ColorSystemTag
	}
	DrawText(screen, fmt.Sprintf("OVR: %d%%", eng.Party.OverrideGauge), 156, 11, ovrColor)
	if eng.ShieldHP > 0 {
		DrawText(screen, fmt.Sprintf("SHIELD: %d", eng.ShieldHP), 246, 11, ColorSystemTag)
	}
	if eng.Phase == combat.PhaseBonusAction {
		DrawText(screen, "1 MORE!", 398, 11, ColorAccentGold)
	}

	// Draw living enemies across the upper viewport.
	drawEnemies(screen, st)

	// Bottom log + party strip + command menu area.
	DrawPanel(screen, 8, 178, 464, 86)

	// Party strip on bottom-left (4 slimes).
	for i, m := range eng.Party.Members {
		y := 184 + i*19
		isActive := (eng.Phase == combat.PhaseSelecting || eng.Phase == combat.PhaseBonusAction) && i == eng.ActiveSlimeIdx
		if isActive {
			vector.FillRect(screen, 14, float32(y-1), 244, 17, color.RGBA{R: 34, G: 68, B: 70, A: 255}, false)
		}
		if st.MenuMode == MenuTargetAlly && i == st.TargetCursor {
			vector.StrokeRect(screen, 14, float32(y-1), 244, 17, 1, ColorAccentGold, false)
		}
		nameClr := ColorTextPrimary
		if !m.IsAlive() {
			nameClr = ColorAlertCrimson
		} else if isActive {
			nameClr = ColorAccentGold
		}
		DrawText(screen, fmt.Sprintf("%s[%s]", m.Name, m.Row.Short()), 18, float64(y+1), nameClr)
		DrawText(screen, fmt.Sprintf("HP%3d/%3d MP%2d", m.HP, m.EffectiveMaxHP(), m.MP), 92, float64(y+1), ColorTextPrimary)
		hpRatio := float32(m.HP) / float32(maxInt(1, m.EffectiveMaxHP()))
		vector.FillRect(screen, 206, float32(y+5), 48, 5, colorBarBG, false)
		hpClr := colorHPBar
		if !m.IsAlive() {
			hpClr = ColorAlertCrimson
		}
		vector.FillRect(screen, 206, float32(y+5), 48*hpRatio, 5, hpClr, false)
	}

	// Command / Log box on bottom-right.
	vector.StrokeLine(screen, 264, 182, 264, 260, 1, ColorPanelBorder, false)
	switch eng.Phase {
	case combat.PhaseSelecting, combat.PhaseBonusAction:
		drawCommandPanel(screen, st)
	case combat.PhaseResolving:
		DrawText(screen, "[RESOLVING]", 272, 186, ColorSystemTag)
		drawWrappedLine(screen, eng.LastLog.Message, 272, 206, 26, ColorTextPrimary)
		DrawText(screen, "Enter: Next", 272, 246, ColorTextMuted)
	case combat.PhaseVictory:
		DrawText(screen, "[SYSTEM]", 272, 186, ColorAccentGold)
		DrawText(screen, "Battle won! Review results.", 272, 206, ColorTextPrimary)
		DrawText(screen, "Enter: Continue", 272, 246, ColorAccentGold)
	case combat.PhaseDefeat:
		DrawText(screen, "[SYSTEM]", 272, 186, ColorAlertCrimson)
		DrawText(screen, "Signal lost. Choose option.", 272, 206, ColorTextPrimary)
		DrawText(screen, "W/S:Pick  Enter:Confirm", 272, 246, ColorAccentGold)
	case combat.PhaseFled:
		DrawText(screen, "[SYSTEM]", 272, 186, ColorSystemTag)
		drawWrappedLine(screen, eng.LastLog.Message, 272, 206, 26, ColorTextPrimary)
		DrawText(screen, "Enter: Return", 272, 246, ColorAccentGold)
	}

	// Centered modal overlays for Battle Results and Game Over.
	if eng.Phase == combat.PhaseVictory {
		drawVictoryOverlay(screen, eng)
	} else if eng.Phase == combat.PhaseDefeat {
		drawDefeatOverlay(screen, st.GameOverCursor)
	}
}

func drawEnemies(screen *ebiten.Image, st CombatHUDState) {
	eng := st.Engine
	count := len(eng.Enemies)
	if count == 0 {
		return
	}
	spacing := ScreenWidth / (count + 1)
	for i, en := range eng.Enemies {
		if !en.IsAlive() {
			continue
		}
		cx := spacing * (i + 1)
		cy := 102

		// Target highlight box.
		if st.MenuMode == MenuTargetEnemy && i == st.TargetCursor {
			vector.StrokeRect(screen, float32(cx-36), float32(cy-40), 72, 82, 1.5, ColorAccentGold, false)
		}

		// Enemy sprite scaled 2x (64x64).
		if st.Sprites != nil {
			img := st.Sprites.Get(en.Template.Sprite)
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(2, 2)
			op.GeoM.Translate(float64(cx-32), float64(cy-32))
			if en.Broken {
				op.ColorScale.Scale(1.2, 0.85, 0.65, 0.9)
			}
			screen.DrawImage(img, op)
		}

		// Name + HP bar + BRK badge.
		nameLabel := en.Name
		if en.Broken {
			nameLabel += " [BRK]"
		}
		DrawText(screen, nameLabel, float64(cx-len(nameLabel)*3-4), 38, ColorTextPrimary)
		barW := float32(64)
		vector.FillRect(screen, float32(cx)-barW/2, 53, barW, 5, colorBarBG, false)
		ratio := float32(en.HP) / float32(maxInt(1, en.MaxHP))
		barClr := colorDangerHigh
		if en.Broken {
			barClr = ColorAccentGold
		}
		vector.FillRect(screen, float32(cx)-barW/2, 53, barW*ratio, 5, barClr, false)

		// Discovered weakness badges.
		if known := eng.Party.KnownWeaknesses[en.Template.ID]; len(known) > 0 {
			var tags []string
			for elem, aff := range known {
				if aff == party.AffinityWeak {
					tags = append(tags, "WK:"+elem.Short())
				} else if aff == party.AffinityResist {
					tags = append(tags, "RS:"+elem.Short())
				}
			}
			sort.Strings(tags)
			if len(tags) > 0 {
				label := strings.Join(tags, " ")
				DrawText(screen, label, float64(cx-len(label)*3-2), 140, ColorSystemTag)
			}
		}
	}
}

func drawCommandPanel(screen *ebiten.Image, st CombatHUDState) {
	eng := st.Engine
	active := eng.Party.Members[eng.ActiveSlimeIdx]
	switch st.MenuMode {
	case MenuMain:
		header := fmt.Sprintf("%s >", active.Name)
		if eng.Phase == combat.PhaseBonusAction {
			header = fmt.Sprintf("%s 1 MORE!", active.Name)
		}
		DrawText(screen, header, 272, 184, ColorAccentGold)
		for i, item := range st.MainItems {
			col := i / 3
			row := i % 3
			x := 274 + col*98
			y := 202 + row*18
			clr := ColorTextPrimary
			prefix := " "
			if i == st.Cursor {
				clr = ColorAccentGold
				prefix = ">"
			}
			if item == "Override" && eng.Party.OverrideGauge < 100 {
				clr = ColorTextMuted
			}
			DrawText(screen, prefix+item, float64(x), float64(y), clr)
		}
	case MenuSkill:
		DrawText(screen, "SKILLS (Esc:Back)", 272, 184, ColorSystemTag)
		for i, sk := range active.Skills {
			y := 202 + i*18
			clr := ColorTextPrimary
			prefix := " "
			if i == st.Cursor {
				clr = ColorAccentGold
				prefix = ">"
			}
			if active.MP < sk.MPCost {
				clr = ColorTextMuted
			}
			DrawText(screen, fmt.Sprintf("%s%s %dM %s", prefix, sk.Name, sk.MPCost, sk.Element.Short()), 272, float64(y), clr)
		}
	case MenuOverride:
		DrawText(screen, "[SYSTEM OVERRIDE]", 272, 184, ColorSystemTag)
		for i, ov := range eng.Overrides {
			y := 202 + i*18
			clr := ColorTextPrimary
			prefix := " "
			if i == st.Cursor {
				clr = ColorAccentGold
				prefix = ">"
			}
			cat := strings.ToUpper(string(ov.Category[:3]))
			DrawText(screen, fmt.Sprintf("%s[%s] %s", prefix, cat, ov.Name), 272, float64(y), clr)
		}
	case MenuTargetEnemy:
		DrawText(screen, "SELECT FOE", 272, 184, ColorSystemTag)
		if st.TargetCursor >= 0 && st.TargetCursor < len(eng.Enemies) {
			en := eng.Enemies[st.TargetCursor]
			DrawText(screen, fmt.Sprintf("> %s", en.Name), 272, 206, ColorAccentGold)
			DrawText(screen, fmt.Sprintf("HP: %d/%d", en.HP, en.MaxHP), 272, 224, ColorTextPrimary)
		}
		DrawText(screen, "A/D:Switch Enter:Hit", 272, 246, ColorTextMuted)
	case MenuTargetAlly:
		DrawText(screen, "SELECT ALLY", 272, 184, ColorSystemTag)
		if st.TargetCursor >= 0 && st.TargetCursor < len(eng.Party.Members) {
			ally := eng.Party.Members[st.TargetCursor]
			DrawText(screen, fmt.Sprintf("> %s", ally.Name), 272, 206, ColorAccentGold)
			DrawText(screen, fmt.Sprintf("HP: %d/%d", ally.HP, ally.EffectiveMaxHP()), 272, 224, ColorTextPrimary)
		}
		DrawText(screen, "W/S:Switch Enter:Heal", 272, 246, ColorTextMuted)
	}
}

func drawVictoryOverlay(screen *ebiten.Image, eng *combat.Engine) {
	vector.FillRect(screen, 0, 0, ScreenWidth, ScreenHeight, color.RGBA{R: 6, G: 10, B: 14, A: 140}, false)
	DrawPanel(screen, 56, 34, 368, 138)
	DrawText(screen, "[SYSTEM] BATTLE RESULTS", 72, 46, ColorAccentGold)
	vector.StrokeLine(screen, 70, 62, 410, 62, 1, ColorPanelInner, false)

	DrawText(screen, fmt.Sprintf("XP EARNED:   +%d", eng.RewardXP), 72, 70, ColorTextPrimary)

	lvlText := "None"
	if len(eng.LevelUps) > 0 {
		lvlText = strings.Join(eng.LevelUps, ", ")
	}
	DrawText(screen, fmt.Sprintf("LEVEL UPS:   %s", lvlText), 72, 88, ColorSystemTag)

	DrawText(screen, "ESSENCE DROPS:", 72, 108, ColorTextMuted)
	if len(eng.DroppedEssences) == 0 {
		DrawText(screen, "  - None", 72, 124, ColorTextPrimary)
	} else {
		maxShown := len(eng.DroppedEssences)
		if maxShown > 2 {
			maxShown = 2
		}
		for i := 0; i < maxShown; i++ {
			e := eng.DroppedEssences[i]
			line := fmt.Sprintf("  + %s", e.Name)
			DrawText(screen, line, 72, float64(122+i*14), ColorSystemTag)
		}
		if len(eng.DroppedEssences) > 2 {
			DrawText(screen, fmt.Sprintf("  (+%d more in bag)", len(eng.DroppedEssences)-2), 240, 136, ColorTextMuted)
		}
	}

	DrawText(screen, "Enter: Return to Dungeon", 148, 152, ColorAccentGold)
}

func drawDefeatOverlay(screen *ebiten.Image, cursor int) {
	vector.FillRect(screen, 0, 0, ScreenWidth, ScreenHeight, color.RGBA{R: 12, G: 4, B: 8, A: 170}, false)
	DrawPanel(screen, 90, 46, 300, 118)
	DrawText(screen, "[SYSTEM] GAME OVER", 168, 60, ColorAlertCrimson)
	DrawText(screen, "Squad incapacitated.", 168, 80, ColorTextPrimary)

	options := []string{"Retry Battle", "Restart Game"}
	for i, opt := range options {
		y := 106 + i*20
		clr := ColorTextPrimary
		prefix := "  "
		if i == cursor {
			vector.FillRect(screen, 132, float32(y-2), 216, 17, color.RGBA{R: 58, G: 28, B: 36, A: 255}, false)
			clr = ColorAccentGold
			prefix = "> "
		}
		DrawText(screen, prefix+opt, 174, float64(y), clr)
	}
}

func drawWrappedLine(screen *ebiten.Image, msg string, x, y float64, maxChars int, clr color.Color) {
	if len(msg) <= maxChars {
		DrawText(screen, msg, x, y, clr)
		return
	}
	cut := strings.LastIndex(msg[:maxChars], " ")
	if cut <= 0 {
		cut = maxChars
	}
	DrawText(screen, msg[:cut], x, y, clr)
	DrawText(screen, strings.TrimSpace(msg[cut:]), x, y+15, clr)
}
