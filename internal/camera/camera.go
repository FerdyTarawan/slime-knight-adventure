package camera

import (
	"math"

	"slime-knight-adv/internal/dungeon"
	"slime-knight-adv/internal/tween"
)

const (
	moveDuration = 0.16
	turnDuration = 0.14
	bumpDuration = 0.09
	bumpDistance = 0.14
	bufferWindow = 0.45
	defaultFOV   = 0.66
)

// Action represents a logical grid navigation command.
type Action int

const (
	ActionNone Action = iota
	ActionMoveForward
	ActionMoveBackward
	ActionStrafeLeft
	ActionStrafeRight
	ActionTurnLeft
	ActionTurnRight
)

// StepOutcome reports the immediate logical result of a camera action.
type StepOutcome struct {
	Moved            bool
	Bumped           bool
	Turned           bool
	UnlockedShortcut bool
}

type transitionKind int

const (
	transNone transitionKind = iota
	transMove
	transTurn
	transBump
)

// Camera tracks both integer grid coordinates and smoothly interpolated render coordinates.
type Camera struct {
	GridX    int
	GridY    int
	Dir      dungeon.Direction
	PosX     float64
	PosY     float64
	Angle    float64
	FOVScale float64

	trans       transitionKind
	elapsed     float64
	duration    float64
	startX      float64
	startY      float64
	targetX     float64
	targetY     float64
	startAngle  float64
	targetAngle float64
	bumpDX      float64
	bumpDY      float64
	queued      Action
}

// New creates a camera centered on the given floor's starting tile and facing.
func New(start dungeon.PlayerStart) *Camera {
	px := float64(start.X) + 0.5
	py := float64(start.Y) + 0.5
	ang := start.Dir.AngleRad()
	return &Camera{
		GridX:       start.X,
		GridY:       start.Y,
		Dir:         start.Dir,
		PosX:        px,
		PosY:        py,
		Angle:       ang,
		FOVScale:    defaultFOV,
		startX:      px,
		startY:      py,
		targetX:     px,
		targetY:     py,
		startAngle:  ang,
		targetAngle: ang,
	}
}

// IsBusy reports whether a camera transition animation is currently playing.
func (c *Camera) IsBusy() bool {
	return c.trans != transNone
}

// Progress returns the normalized [0, 1] progress of the current move transition.
// When idle, it returns 1.0.
func (c *Camera) Progress() float64 {
	if c.trans != transMove || c.duration <= 0 {
		return 1.0
	}
	return tween.EaseOutCubic(c.elapsed / c.duration)
}

// TryAction attempts to execute a grid action immediately, or buffers it when near the end of a transition.
func (c *Camera) TryAction(action Action, floor *dungeon.Floor) StepOutcome {
	if action == ActionNone {
		return StepOutcome{}
	}
	if c.trans != transNone {
		if c.duration > 0 && c.elapsed/c.duration >= bufferWindow {
			c.queued = action
		}
		return StepOutcome{}
	}
	return c.execute(action, floor)
}

// Update advances active camera transitions and runs any buffered action when finished.
func (c *Camera) Update(dt float64, floor *dungeon.Floor) StepOutcome {
	if c.trans == transNone {
		return StepOutcome{}
	}

	c.elapsed += dt
	t := 1.0
	if c.duration > 0 {
		t = tween.Clamp(c.elapsed/c.duration, 0, 1)
	}

	switch c.trans {
	case transMove:
		eased := tween.EaseOutCubic(t)
		c.PosX = tween.Lerp(c.startX, c.targetX, eased)
		c.PosY = tween.Lerp(c.startY, c.targetY, eased)
	case transTurn:
		eased := tween.EaseOutQuad(t)
		c.Angle = tween.LerpAngle(c.startAngle, c.targetAngle, eased)
	case transBump:
		// Out-and-back nudge using a sine arch.
		arch := math.Sin(t * math.Pi)
		c.PosX = c.startX + c.bumpDX*bumpDistance*arch
		c.PosY = c.startY + c.bumpDY*bumpDistance*arch
	}

	if t >= 1.0 {
		c.PosX = c.targetX
		c.PosY = c.targetY
		c.Angle = c.targetAngle
		c.trans = transNone
		c.elapsed = 0

		if c.queued != ActionNone {
			next := c.queued
			c.queued = ActionNone
			return c.execute(next, floor)
		}
	}

	return StepOutcome{}
}

func (c *Camera) execute(action Action, floor *dungeon.Floor) StepOutcome {
	switch action {
	case ActionTurnLeft:
		return c.startTurn(c.Dir.Left())
	case ActionTurnRight:
		return c.startTurn(c.Dir.Right())
	case ActionMoveForward:
		dx, dy := c.Dir.Delta()
		return c.tryStep(dx, dy, floor)
	case ActionMoveBackward:
		dx, dy := c.Dir.Opposite().Delta()
		return c.tryStep(dx, dy, floor)
	case ActionStrafeLeft:
		dx, dy := c.Dir.Left().Delta()
		return c.tryStep(dx, dy, floor)
	case ActionStrafeRight:
		dx, dy := c.Dir.Right().Delta()
		return c.tryStep(dx, dy, floor)
	default:
		return StepOutcome{}
	}
}

func (c *Camera) startTurn(nextDir dungeon.Direction) StepOutcome {
	c.startAngle = c.Angle
	c.Dir = nextDir
	c.targetAngle = nextDir.AngleRad()
	c.targetX = float64(c.GridX) + 0.5
	c.targetY = float64(c.GridY) + 0.5
	c.trans = transTurn
	c.elapsed = 0
	c.duration = turnDuration
	return StepOutcome{Turned: true}
}

func (c *Camera) tryStep(dx, dy int, floor *dungeon.Floor) StepOutcome {
	nextX, nextY := c.GridX+dx, c.GridY+dy
	allowed, unlocks := floor.CanMove(c.GridX, c.GridY, nextX, nextY)
	if !allowed {
		c.startX = float64(c.GridX) + 0.5
		c.startY = float64(c.GridY) + 0.5
		c.targetX = c.startX
		c.targetY = c.startY
		c.targetAngle = c.Dir.AngleRad()
		c.bumpDX = float64(dx)
		c.bumpDY = float64(dy)
		c.trans = transBump
		c.elapsed = 0
		c.duration = bumpDuration
		return StepOutcome{Bumped: true}
	}

	c.startX = c.PosX
	c.startY = c.PosY
	c.GridX = nextX
	c.GridY = nextY
	c.targetX = float64(nextX) + 0.5
	c.targetY = float64(nextY) + 0.5
	c.targetAngle = c.Dir.AngleRad()
	c.trans = transMove
	c.elapsed = 0
	c.duration = moveDuration
	return StepOutcome{Moved: true, UnlockedShortcut: unlocks}
}

// DirVector returns the camera's forward unit vector derived from its interpolated Angle.
func (c *Camera) DirVector() (float64, float64) {
	return math.Cos(c.Angle), math.Sin(c.Angle)
}

// CameraPlane returns the camera plane vector perpendicular right of DirVector.
func (c *Camera) CameraPlane() (float64, float64) {
	dx, dy := c.DirVector()
	return -dy * c.FOVScale, dx * c.FOVScale
}
