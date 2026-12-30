package dungeon

import (
	"math/rand/v2"
	"testing"
)

func TestDangerMeterDeterministic(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 99))
	dm := NewDangerMeter()

	for i := 0; i < 4; i++ {
		if dm.Step(rng) {
			t.Fatalf("unexpected encounter during safe step %d", i)
		}
		if dm.Value != 0 {
			t.Fatalf("expected 0 danger during safe step %d, got %v", i, dm.Value)
		}
	}

	triggered := false
	for i := 0; i < 20; i++ {
		if dm.Step(rng) {
			triggered = true
			if dm.Value != 0 {
				t.Fatalf("expected danger reset to 0 on trigger, got %v", dm.Value)
			}
			break
		}
	}
	if !triggered {
		t.Fatal("expected DangerMeter to trigger an encounter within 20 steps")
	}
}
