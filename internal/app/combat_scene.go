package app

import (
	"github.com/hajimehoshi/ebiten/v2"
	ein "github.com/quasilyte/ebitengine-input"

	"slime-knight-adv/internal/audio"
	"slime-knight-adv/internal/combat"
	"slime-knight-adv/internal/input"
	"slime-knight-adv/internal/party"
	"slime-knight-adv/internal/ui"
)

var combatMainItems = []string{"Attack", "Skill", "Guard", "Row", "Override", "Flee"}

const resolveStepDelay = 0.60

// CombatResult describes how a battle ended when returning to ExploreScene.
type CombatResult struct {
	Victory     bool
	Defeat      bool
	Fled        bool
	RetryBattle bool
	RestartGame bool
	IsFOEBattle bool
	FOEID       string
}

// CombatScene drives the interactive menus and paced playback of a combat.Engine battle.
type CombatScene struct {
	engine    *combat.Engine
	backdrop  *ebiten.Image
	sprites   *ui.SpriteCache
	audio     audio.Player
	inputCtrl *input.Controller
	onFinish  func(CombatResult)

	menuMode       ui.CombatMenuMode
	cursor         int
	targetCursor   int
	gameOverCursor int
	pendingAct     combat.PlannedAction
	resolveTimer   float64
	finished       bool
	timeSec        float64
	playedEndSFX   bool
}

// NewCombatScene creates a CombatScene wrapping engine and a copied raycast backdrop snapshot.
func NewCombatScene(
	engine *combat.Engine,
	backdrop *ebiten.Image,
	sprites *ui.SpriteCache,
	audioPlayer audio.Player,
	inputCtrl *input.Controller,
	onFinish func(CombatResult),
) *CombatScene {
	return &CombatScene{
		engine:       engine,
		backdrop:     backdrop,
		sprites:      sprites,
		audio:        audioPlayer,
		inputCtrl:    inputCtrl,
		onFinish:     onFinish,
		menuMode:     ui.MenuMain,
		targetCursor: engine.FirstAliveEnemy(),
	}
}

func (s *CombatScene) OnEnter() {}
func (s *CombatScene) OnExit()  {}

func (s *CombatScene) Update(dt float64) error {
	s.timeSec += dt
	h := s.inputCtrl.Handler()

	if h.ActionIsJustPressed(input.ActionToggleMute) && s.audio != nil {
		s.audio.ToggleMute()
	}

	switch s.engine.Phase {
	case combat.PhaseSelecting, combat.PhaseBonusAction:
		s.updateMenu(h)
	case combat.PhaseResolving:
		s.resolveTimer += dt
		if h.ActionIsJustPressed(input.ActionConfirm) || s.resolveTimer >= resolveStepDelay {
			s.resolveTimer = 0
			entry, _ := s.engine.StepResolution()
			s.playCue(entry.SFXCue)
			if s.engine.Phase == combat.PhaseBonusAction {
				s.menuMode = ui.MenuMain
				s.cursor = 0
				s.targetCursor = s.engine.FirstAliveEnemy()
			}
			if s.engine.Phase == combat.PhaseSelecting {
				s.menuMode = ui.MenuMain
				s.cursor = 0
			}
		}
	case combat.PhaseVictory, combat.PhaseFled:
		if !s.playedEndSFX {
			s.playedEndSFX = true
			s.playCue(s.engine.LastLog.SFXCue)
		}
		if h.ActionIsJustPressed(input.ActionConfirm) && !s.finished {
			s.finished = true
			s.playCue("ui_select")
			if s.onFinish != nil {
				s.onFinish(CombatResult{
					Victory:     s.engine.Phase == combat.PhaseVictory,
					Fled:        s.engine.Phase == combat.PhaseFled,
					IsFOEBattle: s.engine.IsFOEBattle,
					FOEID:       s.engine.FOEID,
				})
			}
		}
	case combat.PhaseDefeat:
		if !s.playedEndSFX {
			s.playedEndSFX = true
			s.playCue(s.engine.LastLog.SFXCue)
		}
		if h.ActionIsJustPressed(input.ActionMoveForward) || h.ActionIsJustPressed(input.ActionMoveBackward) {
			s.gameOverCursor = 1 - s.gameOverCursor
			s.playCue("ui_move")
		}
		if h.ActionIsJustPressed(input.ActionConfirm) && !s.finished {
			s.finished = true
			s.playCue("ui_select")
			if s.onFinish != nil {
				s.onFinish(CombatResult{
					Defeat:      true,
					RetryBattle: s.gameOverCursor == 0,
					RestartGame: s.gameOverCursor == 1,
					IsFOEBattle: s.engine.IsFOEBattle,
					FOEID:       s.engine.FOEID,
				})
			}
		}
	}
	return nil
}

func (s *CombatScene) updateMenu(h *ein.Handler) {
	switch s.menuMode {
	case ui.MenuMain:
		if h.ActionIsJustPressed(input.ActionMoveForward) {
			s.cursor = (s.cursor + len(combatMainItems) - 1) % len(combatMainItems)
			s.playCue("ui_move")
		} else if h.ActionIsJustPressed(input.ActionMoveBackward) {
			s.cursor = (s.cursor + 1) % len(combatMainItems)
			s.playCue("ui_move")
		} else if h.ActionIsJustPressed(input.ActionStrafeLeft) || h.ActionIsJustPressed(input.ActionTurnLeft) ||
			h.ActionIsJustPressed(input.ActionStrafeRight) || h.ActionIsJustPressed(input.ActionTurnRight) {
			s.cursor = (s.cursor + 3) % len(combatMainItems)
			s.playCue("ui_move")
		} else if h.ActionIsJustPressed(input.ActionCancel) && s.engine.Phase == combat.PhaseSelecting {
			if s.engine.CancelSelection() {
				s.playCue("ui_move")
			}
		} else if h.ActionIsJustPressed(input.ActionConfirm) {
			s.activateMainItem()
		}

	case ui.MenuSkill:
		active := s.engine.Party.Members[s.engine.ActiveSlimeIdx]
		n := len(active.Skills)
		if h.ActionIsJustPressed(input.ActionCancel) || n == 0 {
			s.menuMode = ui.MenuMain
			s.cursor = 1
			s.playCue("ui_move")
			return
		}
		if h.ActionIsJustPressed(input.ActionMoveForward) {
			s.cursor = (s.cursor + n - 1) % n
			s.playCue("ui_move")
		} else if h.ActionIsJustPressed(input.ActionMoveBackward) {
			s.cursor = (s.cursor + 1) % n
			s.playCue("ui_move")
		} else if h.ActionIsJustPressed(input.ActionConfirm) {
			sk := active.Skills[s.cursor]
			if active.MP < sk.MPCost {
				s.playCue("bump")
				return
			}
			s.pendingAct = combat.PlannedAction{Kind: combat.ActSkill, SkillIdx: s.cursor}
			s.playCue("ui_select")
			switch sk.Target {
			case party.TargetSingleEnemy:
				s.targetCursor = s.engine.FirstAliveEnemy()
				s.menuMode = ui.MenuTargetEnemy
			case party.TargetSingleAlly:
				s.targetCursor = s.engine.ActiveSlimeIdx
				s.menuMode = ui.MenuTargetAlly
			default:
				s.commitAction(s.pendingAct)
			}
		}

	case ui.MenuOverride:
		n := len(s.engine.Overrides)
		if h.ActionIsJustPressed(input.ActionCancel) || n == 0 {
			s.menuMode = ui.MenuMain
			s.cursor = 4
			s.playCue("ui_move")
			return
		}
		if h.ActionIsJustPressed(input.ActionMoveForward) {
			s.cursor = (s.cursor + n - 1) % n
			s.playCue("ui_move")
		} else if h.ActionIsJustPressed(input.ActionMoveBackward) {
			s.cursor = (s.cursor + 1) % n
			s.playCue("ui_move")
		} else if h.ActionIsJustPressed(input.ActionConfirm) {
			entry, err := s.engine.TriggerOverride(s.cursor)
			if err != nil {
				s.playCue("bump")
				return
			}
			s.playCue(entry.SFXCue)
			if s.engine.Phase == combat.PhaseSelecting || s.engine.Phase == combat.PhaseBonusAction {
				s.menuMode = ui.MenuMain
				s.cursor = 0
			}
		}

	case ui.MenuTargetEnemy:
		if h.ActionIsJustPressed(input.ActionCancel) {
			s.menuMode = ui.MenuMain
			s.cursor = 0
			s.playCue("ui_move")
			return
		}
		if h.ActionIsJustPressed(input.ActionStrafeLeft) || h.ActionIsJustPressed(input.ActionTurnLeft) || h.ActionIsJustPressed(input.ActionMoveForward) {
			s.cycleEnemyTarget(-1)
			s.playCue("ui_move")
		} else if h.ActionIsJustPressed(input.ActionStrafeRight) || h.ActionIsJustPressed(input.ActionTurnRight) || h.ActionIsJustPressed(input.ActionMoveBackward) {
			s.cycleEnemyTarget(1)
			s.playCue("ui_move")
		} else if h.ActionIsJustPressed(input.ActionConfirm) {
			s.pendingAct.TargetEnemyIdx = s.targetCursor
			s.commitAction(s.pendingAct)
		}

	case ui.MenuTargetAlly:
		if h.ActionIsJustPressed(input.ActionCancel) {
			s.menuMode = ui.MenuSkill
			s.cursor = s.pendingAct.SkillIdx
			s.playCue("ui_move")
			return
		}
		if h.ActionIsJustPressed(input.ActionMoveForward) || h.ActionIsJustPressed(input.ActionStrafeLeft) {
			s.cycleAllyTarget(-1)
			s.playCue("ui_move")
		} else if h.ActionIsJustPressed(input.ActionMoveBackward) || h.ActionIsJustPressed(input.ActionStrafeRight) {
			s.cycleAllyTarget(1)
			s.playCue("ui_move")
		} else if h.ActionIsJustPressed(input.ActionConfirm) {
			s.pendingAct.TargetAllyIdx = s.targetCursor
			s.commitAction(s.pendingAct)
		}
	}
}

func (s *CombatScene) activateMainItem() {
	switch combatMainItems[s.cursor] {
	case "Attack":
		s.pendingAct = combat.PlannedAction{Kind: combat.ActAttack}
		s.targetCursor = s.engine.FirstAliveEnemy()
		s.menuMode = ui.MenuTargetEnemy
		s.playCue("ui_select")
	case "Skill":
		s.menuMode = ui.MenuSkill
		s.cursor = 0
		s.playCue("ui_select")
	case "Guard":
		s.commitAction(combat.PlannedAction{Kind: combat.ActGuard})
	case "Row":
		s.commitAction(combat.PlannedAction{Kind: combat.ActSwapRow})
	case "Override":
		if s.engine.Party.OverrideGauge < 100 {
			s.playCue("bump")
			return
		}
		s.menuMode = ui.MenuOverride
		s.cursor = 0
		s.playCue("ui_select")
	case "Flee":
		s.commitAction(combat.PlannedAction{Kind: combat.ActFlee})
	}
}

func (s *CombatScene) commitAction(act combat.PlannedAction) {
	s.playCue("ui_select")
	if s.engine.Phase == combat.PhaseBonusAction {
		entry, err := s.engine.SubmitBonusAction(act)
		if err == nil {
			s.playCue(entry.SFXCue)
		}
		s.menuMode = ui.MenuMain
		s.cursor = 0
		s.resolveTimer = 0
		return
	}

	_ = s.engine.SubmitAction(act)
	s.menuMode = ui.MenuMain
	s.cursor = 0
	s.resolveTimer = 0
}

func (s *CombatScene) cycleEnemyTarget(dir int) {
	n := len(s.engine.Enemies)
	if n == 0 {
		return
	}
	for step := 1; step <= n; step++ {
		idx := (s.targetCursor + dir*step + n*4) % n
		if s.engine.Enemies[idx].IsAlive() {
			s.targetCursor = idx
			return
		}
	}
}

func (s *CombatScene) cycleAllyTarget(dir int) {
	n := len(s.engine.Party.Members)
	if n == 0 {
		return
	}
	for step := 1; step <= n; step++ {
		idx := (s.targetCursor + dir*step + n*4) % n
		if s.engine.Party.Members[idx].IsAlive() {
			s.targetCursor = idx
			return
		}
	}
}

func (s *CombatScene) playCue(cue string) {
	if s.audio != nil && cue != "" {
		s.audio.Play(cue)
	}
}

func (s *CombatScene) Draw(screen *ebiten.Image) {
	muted := false
	if s.audio != nil {
		muted = s.audio.IsMuted()
	}
	ui.DrawCombatHUD(screen, ui.CombatHUDState{
		Engine:         s.engine,
		Backdrop:       s.backdrop,
		Sprites:        s.sprites,
		MenuMode:       s.menuMode,
		Cursor:         s.cursor,
		MainItems:      combatMainItems,
		TargetCursor:   s.targetCursor,
		GameOverCursor: s.gameOverCursor,
		TimeSec:        s.timeSec,
		Muted:          muted,
	})
}
