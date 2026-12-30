package dungeon

import "math/rand/v2"

// DangerMeter tracks random encounter buildup as the player steps through a floor.
type DangerMeter struct {
	Value     float64
	SafeSteps int
}

// NewDangerMeter creates a DangerMeter with a short initial safe buffer.
func NewDangerMeter() *DangerMeter {
	return &DangerMeter{
		Value:     0,
		SafeSteps: 4,
	}
}

// Step advances the danger meter by one dungeon step and returns true if an encounter triggers.
func (d *DangerMeter) Step(rng *rand.Rand) bool {
	if d.SafeSteps > 0 {
		d.SafeSteps--
		return false
	}
	gain := 9.0 + float64(rng.IntN(9)) // 9..17 per step (~7-11 steps per encounter)
	d.Value += gain
	if d.Value >= 100.0 {
		d.Value = 0
		d.SafeSteps = 3
		return true
	}
	return false
}

// Reset clears accumulated danger and restores the initial safe-step buffer.
func (d *DangerMeter) Reset() {
	d.Value = 0
	d.SafeSteps = 4
}
