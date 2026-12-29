package dungeon

// FOE is a visible roaming elite entity that moves on the grid in response to player steps.
type FOE struct {
	ID        string
	SpriteID  string
	X         int
	Y         int
	PrevX     int
	PrevY     int
	Patrol    [][2]int
	PatrolIdx int
}

// Step advances the FOE one waypoint along its patrol loop if the target tile is walkable.
func (f *FOE) Step(floor *Floor) {
	f.PrevX = f.X
	f.PrevY = f.Y

	if len(f.Patrol) == 0 {
		return
	}

	nextIdx := (f.PatrolIdx + 1) % len(f.Patrol)
	nx, ny := f.Patrol[nextIdx][0], f.Patrol[nextIdx][1]
	allowed, _ := floor.CanMove(f.X, f.Y, nx, ny)
	if !allowed {
		return
	}

	f.X = nx
	f.Y = ny
	f.PatrolIdx = nextIdx
}
