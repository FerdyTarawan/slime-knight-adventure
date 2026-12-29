package app

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"slime-knight-adv/internal/assets"
	"slime-knight-adv/internal/audio"
	"slime-knight-adv/internal/camera"
	"slime-knight-adv/internal/dungeon"
	"slime-knight-adv/internal/events"
	"slime-knight-adv/internal/input"
	"slime-knight-adv/internal/raycast"
	"slime-knight-adv/internal/ui"
)

// ExploreScene manages step-based dungeon exploration and raycast rendering.
type ExploreScene struct {
	floor       *dungeon.Floor
	cam         *camera.Camera
	renderer    *raycast.Renderer
	registry    *assets.Registry
	audio       audio.Player
	inputCtrl   *input.Controller
	bus         *events.Bus
	viewportImg *ebiten.Image

	stepCount   int
	timeSec     float64
	systemMsg   string
	alertActive bool
}

// NewExploreScene wires all exploration dependencies explicitly.
func NewExploreScene(
	floor *dungeon.Floor,
	registry *assets.Registry,
	audioPlayer audio.Player,
	inputCtrl *input.Controller,
	bus *events.Bus,
) *ExploreScene {
	s := &ExploreScene{
		floor:       floor,
		cam:         camera.New(floor.PlayerStart),
		renderer:    raycast.NewRenderer(ui.ViewportWidth, ui.ViewportHeight),
		registry:    registry,
		audio:       audioPlayer,
		inputCtrl:   inputCtrl,
		bus:         bus,
		viewportImg: ebiten.NewImage(ui.ViewportWidth, ui.ViewportHeight),
		systemMsg:   "Oh wonderful, a sentient slime. Try not to die on B1F.",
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
			s.systemMsg = "Stairs down detected. Deeper strata stay sealed until M2."
		case tile != nil && tile.Type == dungeon.TileDoor:
			s.systemMsg = "Creaky door. Definitely nothing ominous behind it."
		case ev.StepCount%15 == 0:
			s.systemMsg = "Try peeking at the auto-map before hugging that Chaos FOE."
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
		s.systemMsg = "One-way root seal opened! Shortcut logged on your map."
	})

	s.bus.Subscribe(events.TypeFOEContact, func(e events.Event) {
		ev := e.(events.FOEContactEvent)
		if s.audio != nil {
			s.audio.Play("foe_alert")
		}
		s.alertActive = true
		s.systemMsg = fmt.Sprintf("ALERT! Chaos Anomaly (%s) contact! Combat lands in M2.", ev.FOEID)
	})
}

func (s *ExploreScene) OnEnter() {}
func (s *ExploreScene) OnExit()  {}

func (s *ExploreScene) Update(dt float64) error {
	s.timeSec += dt

	if s.inputCtrl.Handler().ActionIsJustPressed(input.ActionToggleMute) && s.audio != nil {
		s.audio.ToggleMute()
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

	if foe := s.floor.FOEAt(s.cam.GridX, s.cam.GridY); foe != nil {
		s.bus.Publish(events.FOEContactEvent{
			FOEID: foe.ID,
			X:     foe.X,
			Y:     foe.Y,
		})
	}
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
		ViewportImage: s.viewportImg,
		StepCount:     s.stepCount,
		SystemMessage: s.systemMsg,
		AlertActive:   s.alertActive,
		Muted:         muted,
		TimeSec:       s.timeSec,
	})
}
