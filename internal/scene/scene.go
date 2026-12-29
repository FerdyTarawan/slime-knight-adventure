package scene

import "github.com/hajimehoshi/ebiten/v2"

// Scene represents a self-contained game screen (Explore, Combat, Village Hub, etc.).
type Scene interface {
	OnEnter()
	OnExit()
	Update(dt float64) error
	Draw(screen *ebiten.Image)
}

// Manager coordinates lifecycle transitions for the active Scene.
type Manager struct {
	current Scene
}

// NewManager creates an empty scene manager.
func NewManager() *Manager {
	return &Manager{}
}

// Set exits the current scene (if any) and enters next.
func (m *Manager) Set(next Scene) {
	if m.current != nil {
		m.current.OnExit()
	}
	m.current = next
	if m.current != nil {
		m.current.OnEnter()
	}
}

// Update delegates fixed-timestep updates to the active scene.
func (m *Manager) Update(dt float64) error {
	if m.current == nil {
		return nil
	}
	return m.current.Update(dt)
}

// Draw delegates rendering to the active scene.
func (m *Manager) Draw(screen *ebiten.Image) {
	if m.current == nil {
		return
	}
	m.current.Draw(screen)
}
