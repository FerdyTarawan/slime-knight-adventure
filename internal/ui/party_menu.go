package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"slime-knight-adv/internal/party"
)

// PartyMenuState describes the quick Field Party / Essence / Row overlay toggled by Tab or I.
type PartyMenuState struct {
	Party           *party.Party
	SelectedSlime   int
	PickingEssence  bool
	SelectedBagIdx  int
	StatusHint      string
}

// DrawPartyMenu renders the modal Party & Essence menu over the exploration screen.
func DrawPartyMenu(screen *ebiten.Image, st PartyMenuState) {
	vector.FillRect(screen, 0, 0, ScreenWidth, ScreenHeight, color.RGBA{R: 4, G: 8, B: 10, A: 180}, false)

	DrawPanel(screen, 28, 22, 424, 226)
	DrawText(screen, "[SYSTEM] SQUAD & ESSENCE CORE", 40, 32, ColorSystemTag)
	DrawText(screen, fmt.Sprintf("OVR: %d%%", st.Party.OverrideGauge), 368, 32, ColorAccentGold)

	// Left column: 4 slimes
	DrawText(screen, "SQUAD (W/S select, R swap row)", 40, 52, ColorTextMuted)
	for i, s := range st.Party.Members {
		y := 70 + i*34
		if i == st.SelectedSlime {
			vector.FillRect(screen, 38, float32(y-2), 204, 30, color.RGBA{R: 34, G: 66, B: 68, A: 255}, false)
		}
		essName := "None"
		if s.Essence != nil {
			essName = s.Essence.Name
		}
		DrawText(screen, fmt.Sprintf("%s Lv%d [%s] %s", s.Name, s.Level, s.Row.Short(), s.Job), 44, float64(y), ColorTextPrimary)
		DrawText(screen, fmt.Sprintf("HP:%d/%d MP:%d/%d  Ess:%s", s.HP, s.EffectiveMaxHP(), s.MP, s.MaxMP, essName), 44, float64(y+14), ColorTextMuted)
	}

	// Right column: Essence Bag
	headerClr := ColorTextMuted
	if st.PickingEssence {
		headerClr = ColorAccentGold
	}
	DrawText(screen, "ESSENCE BAG", 260, 52, headerClr)
	if len(st.Party.EssenceBag) == 0 {
		DrawText(screen, "(Empty)", 260, 74, ColorTextMuted)
	} else {
		for i := 0; i < len(st.Party.EssenceBag) && i < 6; i++ {
			e := st.Party.EssenceBag[i]
			y := 70 + i*22
			if st.PickingEssence && i == st.SelectedBagIdx {
				vector.FillRect(screen, 256, float32(y-2), 184, 18, color.RGBA{R: 48, G: 76, B: 56, A: 255}, false)
			}
			DrawText(screen, e.Name, 262, float64(y), ColorTextPrimary)
		}
	}

	// Footer controls
	if st.StatusHint != "" {
		DrawText(screen, st.StatusHint, 40, 212, ColorAccentGold)
	}
	controls := "Enter:Equip  X/Backspace:Unequip  R:Swap Row  Tab/Esc:Close"
	if st.PickingEssence {
		controls = "W/S:Pick Essence  Enter:Equip  Esc:Back"
	}
	DrawText(screen, controls, 40, 228, ColorTextMuted)
}
