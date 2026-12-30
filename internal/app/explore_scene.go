package app

import (
	"fmt"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"slime-knight-adv/internal/assets"
	"slime-knight-adv/internal/audio"
	"slime-knight-adv/internal/camera"
	"slime-knight-adv/internal/dungeon"
	"slime-knight-adv/internal/events"
	"slime-knight-adv/internal/input"
	"slime-knight-adv/internal/party"
	"slime-knight-adv/internal/raycast"
	"slime-knight-adv/internal/ui"
)

// ExploreScene manages step-based dungeon exploration, danger meter, party menu, and raycast rendering.
type ExploreScene struct {
	floor       *dungeon.Floor
	cam         *camera.Camera
	renderer    *raycast.Renderer
	registry    *assets.Registry
	audio       audio.Player
	inputCtrl   *input.Controller
	bus         *events.Bus
	party       *party.Party
	danger      *dungeon.DangerMeter
	rng         *rand.Rand
	viewportImg *ebiten.Image

	onEncounter func(backdrop *ebiten.Image, isFOE bool, foeID string)

	stepCount   int
	timeSec     float64
	systemMsg   string
	alertActive bool
	foeGrace    int // prevents instant re-trigger immediately after fleeing a FOE

	menuOpen       bool
	menuSlime      int
	pickingEssence bool
	menuBagIdx     int
	menuHint       string
}

// NewExploreScene wires all exploration dependencies explicitly.
func NewExploreScene(
	floor *dungeon.Floor,
	registry *assets.Registry,
	audioPlayer audio.Player,
	inputCtrl *input.Controller,
	bus *events.Bus,
	p *party.Party,
	danger *dungeon.DangerMeter,
	rng *rand.Rand,
	onEncounter func(backdrop *ebiten.Image, isFOE bool, foeID string),
) *ExploreScene {
	s := &ExploreScene{
		floor:       floor,
		cam:         camera.New(floor.PlayerStart),
		renderer:    raycast.NewRenderer(ui.ViewportWidth, ui.ViewportHeight),
		registry:    registry,
		audio:       audioPlayer,
		inputCtrl:   inputCtrl,
		bus:         bus,
		party:       p,
		danger:      danger,
		rng:         rng,
		viewportImg: ebiten.NewImage(ui.ViewportWidth, ui.ViewportHeight),
		onEncounter: onEncounter,
		systemMsg:   "Oh wonderful, a sentient slime. Don't die on B1F.",
	}
	s.registerListeners()
	return s
}

func (s *ExploreScene) registerListeners() {
	s.bus.Subscribe(events.TypePlayerStepped, func(e events.Event) {
		ev := e.(events.PlayerSteppedEvent)
		if s.audio != nil {
			s.audio.Play("step")
		}
		s.alertActive = false
		tile := s.floor.TileAt(ev.X, ev.Y)
		switch {
		case tile != nil && tile.Type == dungeon.TileStairsDown:
			s.systemMsg = "Stairs down detected. Deeper strata arrive in M3."
		case tile != nil && tile.Type == dungeon.TileDoor:
			s.systemMsg = "Creaky door. Definitely nothing ominous behind it."
		case ev.StepCount%15 == 0:
			s.systemMsg = "Check Tab/I to equip Essences or swap rows."
		}
	})

	s.bus.Subscribe(events.TypePlayerTurned, func(events.Event) {
		if s.audio != nil {
			s.audio.Play("turn")
		}
	})

	s.bus.Subscribe(events.TypePlayerBumped, func(events.Event) {
		if s.audio != nil {
			s.audio.Play("bump")
		}
		s.alertActive = false
		s.systemMsg = "That is a solid wall. Bold strategy, little slime."
	})

	s.bus.Subscribe(events.TypeShortcutUnlocked, func(events.Event) {
		if s.audio != nil {
			s.audio.Play("shortcut")
		}
		s.alertActive = false
		s.systemMsg = "One-way root seal opened! Shortcut logged on map."
	})

	s.bus.Subscribe(events.TypeFOEContact, func(e events.Event) {
		ev := e.(events.FOEContactEvent)
		s.alertActive = true
		s.systemMsg = fmt.Sprintf("ALERT! %s engaged!", ev.FOEID)
	})
}

// ResetToStart repositions the camera at floor start and clears danger after a Game Over retry.
func (s *ExploreScene) ResetToStart() {
	s.cam = camera.New(s.floor.PlayerStart)
	s.danger.Reset()
	s.foeGrace = 0
	s.alertActive = false
	s.systemMsg = "Rewinding signal... Try again from the entrance."
}

// ApplyCombatResult updates the floor and message bar after returning from CombatScene.
func (s *ExploreScene) ApplyCombatResult(res CombatResult) {
	s.alertActive = false
	if res.Victory {
		if res.IsFOEBattle && res.FOEID != "" {
			s.floor.RemoveFOE(res.FOEID)
			s.systemMsg = "FOE neutralized! Impressive work for gelatin."
		} else {
			s.systemMsg = "Hostiles cleared. Press Tab/I to inspect drops."
		}
	} else if res.Fled {
		if res.IsFOEBattle {
			s.foeGrace = 2
		}
		s.systemMsg = "Escaped safely. Tactical retreat counts as survival."
	} else if res.Defeat {
		s.party.FullHeal()
		s.ResetToStart()
	}
}

func (s *ExploreScene) OnEnter() {}
func (s *ExploreScene) OnExit()  {}

func (s *ExploreScene) Update(dt float64) error {
	s.timeSec += dt
	h := s.inputCtrl.Handler()

	if h.ActionIsJustPressed(input.ActionToggleMute) && s.audio != nil {
		s.audio.ToggleMute()
	}

	if h.ActionIsJustPressed(input.ActionMenu) {
		s.menuOpen = !s.menuOpen
		s.pickingEssence = false
		s.menuHint = ""
		if s.audio != nil {
			s.audio.Play("ui_select")
		}
		return nil
	}

	if s.menuOpen {
		s.updatePartyMenu()
		return nil
	}

	action := s.pollAction()
	if action != camera.ActionNone {
		out := s.cam.TryAction(action, s.floor)
		s.handleOutcome(out)
	}

	out := s.cam.Update(dt, s.floor)
	s.handleOutcome(out)
	return nil
}

func (s *ExploreScene) updatePartyMenu() {
	h := s.inputCtrl.Handler()
	if h.ActionIsJustPressed(input.ActionCancel) {
		if s.pickingEssence {
			s.pickingEssence = false
			s.menuHint = ""
		} else {
			s.menuOpen = false
		}
		if s.audio != nil {
			s.audio.Play("ui_move")
		}
		return
	}

	if s.pickingEssence {
		n := len(s.party.EssenceBag)
		if n == 0 {
			s.pickingEssence = false
			return
		}
		if h.ActionIsJustPressed(input.ActionMoveForward) {
			s.menuBagIdx = (s.menuBagIdx + n - 1) % n
			if s.audio != nil {
				s.audio.Play("ui_move")
			}
		} else if h.ActionIsJustPressed(input.ActionMoveBackward) {
			s.menuBagIdx = (s.menuBagIdx + 1) % n
			if s.audio != nil {
				s.audio.Play("ui_move")
			}
		} else if h.ActionIsJustPressed(input.ActionConfirm) {
			if s.party.EquipEssence(s.menuSlime, s.menuBagIdx) {
				s.menuHint = "Essence equipped!"
				if s.menuBagIdx >= len(s.party.EssenceBag) {
					s.menuBagIdx = 0
				}
				if s.audio != nil {
					s.audio.Play("ui_select")
				}
			}
			s.pickingEssence = false
		}
		return
	}

	n := len(s.party.Members)
	if h.ActionIsJustPressed(input.ActionMoveForward) {
		s.menuSlime = (s.menuSlime + n - 1) % n
		s.menuHint = ""
		if s.audio != nil {
			s.audio.Play("ui_move")
		}
	} else if h.ActionIsJustPressed(input.ActionMoveBackward) {
		s.menuSlime = (s.menuSlime + 1) % n
		s.menuHint = ""
		if s.audio != nil {
			s.audio.Play("ui_move")
		}
	} else if h.ActionIsJustPressed(input.ActionSwapRow) || h.ActionIsJustPressed(input.ActionStrafeLeft) || h.ActionIsJustPressed(input.ActionStrafeRight) {
		s.party.SwapRow(s.menuSlime)
		s.menuHint = fmt.Sprintf("%s moved to %s row.", s.party.Members[s.menuSlime].Name, s.party.Members[s.menuSlime].Row)
		if s.audio != nil {
			s.audio.Play("ui_move")
		}
	} else if h.ActionIsJustPressed(input.ActionConfirm) {
		if len(s.party.EssenceBag) == 0 {
			s.menuHint = "Essence bag is empty."
			if s.audio != nil {
				s.audio.Play("bump")
			}
			return
		}
		s.pickingEssence = true
		s.menuBagIdx = 0
		s.menuHint = ""
		if s.audio != nil {
			s.audio.Play("ui_select")
		}
	}
}

func (s *ExploreScene) pollAction() camera.Action {
	h := s.inputCtrl.Handler()
	switch {
	case h.ActionIsJustPressed(input.ActionMoveForward):
		return camera.ActionMoveForward
	case h.ActionIsJustPressed(input.ActionMoveBackward):
		return camera.ActionMoveBackward
	case h.ActionIsJustPressed(input.ActionStrafeLeft):
		return camera.ActionStrafeLeft
	case h.ActionIsJustPressed(input.ActionStrafeRight):
		return camera.ActionStrafeRight
	case h.ActionIsJustPressed(input.ActionTurnLeft):
		return camera.ActionTurnLeft
	case h.ActionIsJustPressed(input.ActionTurnRight):
		return camera.ActionTurnRight
	default:
		return camera.ActionNone
	}
}

func (s *ExploreScene) handleOutcome(out camera.StepOutcome) {
	if out.Turned {
		s.bus.Publish(events.PlayerTurnedEvent{Dir: s.cam.Dir.String()})
		return
	}
	if out.Bumped {
		s.bus.Publish(events.PlayerBumpedEvent{
			X:   s.cam.GridX,
			Y:   s.cam.GridY,
			Dir: s.cam.Dir.String(),
		})
		return
	}
	if !out.Moved {
		return
	}

	s.stepCount++
	if s.foeGrace > 0 {
		s.foeGrace--
	}
	if out.UnlockedShortcut {
		s.floor.UnlockShortcut(s.cam.GridX, s.cam.GridY)
		s.bus.Publish(events.ShortcutUnlockedEvent{X: s.cam.GridX, Y: s.cam.GridY})
	}

	s.floor.AutoMap.RevealAround(s.cam.GridX, s.cam.GridY)
	s.floor.StepFOEs()

	s.bus.Publish(events.PlayerSteppedEvent{
		X:         s.cam.GridX,
		Y:         s.cam.GridY,
		Dir:       s.cam.Dir.String(),
		StepCount: s.stepCount,
	})

	if foe := s.floor.FOEAt(s.cam.GridX, s.cam.GridY); foe != nil && s.foeGrace == 0 {
		s.bus.Publish(events.FOEContactEvent{
			FOEID: foe.ID,
			X:     foe.X,
			Y:     foe.Y,
		})
		s.triggerEncounter(true, foe.ID)
		return
	}

	if s.danger.Step(s.rng) {
		s.alertActive = true
		s.systemMsg = "Hostiles approaching!"
		s.triggerEncounter(false, "")
	}
}

func (s *ExploreScene) triggerEncounter(isFOE bool, foeID string) {
	if s.onEncounter == nil {
		return
	}
	s.renderer.Render(s.floor, s.cam, s.registry, 1.0)
	backdrop := ebiten.NewImage(ui.ViewportWidth, ui.ViewportHeight)
	backdrop.WritePixels(s.renderer.Framebuffer)
	s.onEncounter(backdrop, isFOE, foeID)
}

func (s *ExploreScene) Draw(screen *ebiten.Image) {
	s.renderer.Render(s.floor, s.cam, s.registry, s.cam.Progress())
	s.viewportImg.WritePixels(s.renderer.Framebuffer)

	muted := false
	if s.audio != nil {
		muted = s.audio.IsMuted()
	}

	ui.DrawExplorationHUD(screen, ui.HUDState{
		Floor:         s.floor,
		Camera:        s.cam,
		Party:         s.party,
		DangerValue:   s.danger.Value,
		ViewportImage: s.viewportImg,
		StepCount:     s.stepCount,
		SystemMessage: s.systemMsg,
		AlertActive:   s.alertActive,
		Muted:         muted,
		TimeSec:       s.timeSec,
	})

	if s.menuOpen {
		ui.DrawPartyMenu(screen, ui.PartyMenuState{
			Party:          s.party,
			SelectedSlime:  s.menuSlime,
			PickingEssence: s.pickingEssence,
			SelectedBagIdx: s.menuBagIdx,
			StatusHint:     s.menuHint,
		})
	}
}
