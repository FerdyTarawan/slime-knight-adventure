package input

import (
	ein "github.com/quasilyte/ebitengine-input"
)

// Action identifiers mapped to physical keys/gamepad buttons.
const (
	ActionMoveForward ein.Action = iota + 1
	ActionMoveBackward
	ActionStrafeLeft
	ActionStrafeRight
	ActionTurnLeft
	ActionTurnRight
	ActionConfirm
	ActionCancel
	ActionToggleMute
	ActionMenu
	ActionSwapRow
)

// Controller wraps ebitengine-input with the game's default logical action bindings.
type Controller struct {
	system  ein.System
	handler *ein.Handler
}

// NewController initializes the input system and registers default keyboard bindings.
func NewController() *Controller {
	c := &Controller{}
	c.system.Init(ein.SystemConfig{
		DevicesEnabled: ein.AnyDevice,
	})

	keymap := ein.Keymap{
		ActionMoveForward:  {ein.KeyW, ein.KeyUp},
		ActionMoveBackward: {ein.KeyS, ein.KeyDown},
		ActionStrafeLeft:   {ein.KeyA},
		ActionStrafeRight:  {ein.KeyD},
		ActionTurnLeft:     {ein.KeyQ, ein.KeyLeft},
		ActionTurnRight:    {ein.KeyE, ein.KeyRight},
		ActionConfirm:      {ein.KeyEnter, ein.KeySpace},
		ActionCancel:       {ein.KeyEscape, ein.KeyBackspace},
		ActionToggleMute:   {ein.KeyM},
		ActionMenu:         {ein.KeyTab, ein.KeyI},
		ActionSwapRow:      {ein.KeyR},
	}

	c.handler = c.system.NewHandler(0, keymap)
	return c
}

// Update advances the underlying input system once per tick.
func (c *Controller) Update() {
	c.system.Update()
}

// Handler returns the player 1 input handler for action queries.
func (c *Controller) Handler() *ein.Handler {
	return c.handler
}
