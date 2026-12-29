package events

// Type identifies a gameplay event category.
type Type string

const (
	TypePlayerStepped    Type = "player.stepped"
	TypePlayerTurned     Type = "player.turned"
	TypePlayerBumped     Type = "player.bumped"
	TypeShortcutUnlocked Type = "shortcut.unlocked"
	TypeFOEContact       Type = "foe.contact"
)

// Event is implemented by all typed events published through Bus.
type Event interface {
	EventType() Type
}

// PlayerSteppedEvent fires after a valid grid step completes.
type PlayerSteppedEvent struct {
	X         int
	Y         int
	Dir       string
	StepCount int
}

func (PlayerSteppedEvent) EventType() Type { return TypePlayerStepped }

// PlayerTurnedEvent fires after a 90-degree turn completes.
type PlayerTurnedEvent struct {
	Dir string
}

func (PlayerTurnedEvent) EventType() Type { return TypePlayerTurned }

// PlayerBumpedEvent fires when the player tries to step into a blocked tile.
type PlayerBumpedEvent struct {
	X   int
	Y   int
	Dir string
}

func (PlayerBumpedEvent) EventType() Type { return TypePlayerBumped }

// ShortcutUnlockedEvent fires when a one-way shortcut is opened from its valid side.
type ShortcutUnlockedEvent struct {
	X int
	Y int
}

func (ShortcutUnlockedEvent) EventType() Type { return TypeShortcutUnlocked }

// FOEContactEvent fires when the player and a roaming FOE occupy the same tile.
type FOEContactEvent struct {
	FOEID string
	X     int
	Y     int
}

func (FOEContactEvent) EventType() Type { return TypeFOEContact }

// Handler receives a published event.
type Handler func(Event)

// Bus is a synchronous, in-process typed event bus for decoupling domain logic from UI/audio.
type Bus struct {
	handlers map[Type][]Handler
}

// NewBus constructs an empty Event Bus.
func NewBus() *Bus {
	return &Bus{
		handlers: make(map[Type][]Handler),
	}
}

// Subscribe registers a listener for the given event type.
func (b *Bus) Subscribe(t Type, h Handler) {
	if h == nil {
		return
	}
	b.handlers[t] = append(b.handlers[t], h)
}

// Publish synchronously dispatches e to all listeners subscribed to e.EventType() in order.
func (b *Bus) Publish(e Event) {
	if e == nil {
		return
	}
	for _, h := range b.handlers[e.EventType()] {
		h(e)
	}
}
