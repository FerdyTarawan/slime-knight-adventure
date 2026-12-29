package events

import "testing"

func TestBusSubscribeAndPublishOrder(t *testing.T) {
	bus := NewBus()
	var calls []string

	bus.Subscribe(TypePlayerStepped, func(e Event) {
		ev, ok := e.(PlayerSteppedEvent)
		if !ok {
			t.Fatalf("expected PlayerSteppedEvent, got %T", e)
		}
		if ev.StepCount != 3 {
			t.Fatalf("expected StepCount 3, got %d", ev.StepCount)
		}
		calls = append(calls, "first")
	})
	bus.Subscribe(TypePlayerStepped, func(Event) {
		calls = append(calls, "second")
	})
	bus.Subscribe(TypePlayerBumped, func(Event) {
		calls = append(calls, "bumped")
	})

	bus.Publish(PlayerSteppedEvent{X: 2, Y: 1, Dir: "E", StepCount: 3})

	if len(calls) != 2 || calls[0] != "first" || calls[1] != "second" {
		t.Fatalf("unexpected handler call order: %v", calls)
	}
}

func TestBusIgnoresNilHandlerAndNilEvent(t *testing.T) {
	bus := NewBus()
	bus.Subscribe(TypePlayerBumped, nil)
	bus.Publish(nil)
	bus.Publish(PlayerBumpedEvent{X: 1, Y: 1, Dir: "N"})
}
