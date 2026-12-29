package camera

import (
	"math"
	"strings"
	"testing"

	"slime-knight-adv/internal/dungeon"
)

const camTestFloorJSON = `{
  "id": "cam_test",
  "name": "Cam Test",
  "stratum": 1,
  "width": 5,
  "height": 5,
  "playerStart": { "x": 1, "y": 1, "dir": "E" },
  "tiles": [
    "#####",
    "#...#",
    "#.#.#",
    "#...#",
    "#####"
  ],
  "tileLegend": {
    "#": { "type": "wall", "wallTex": "moss_stone" },
    ".": { "type": "floor" }
  }
}`

func mustLoadFloor(t *testing.T) *dungeon.Floor {
	t.Helper()
	f, err := dungeon.LoadFloor(strings.NewReader(camTestFloorJSON))
	if err != nil {
		t.Fatalf("LoadFloor: %v", err)
	}
	return f
}

func TestMoveAndTweenCompletion(t *testing.T) {
	floor := mustLoadFloor(t)
	cam := New(floor.PlayerStart)

	out := cam.TryAction(ActionMoveForward, floor)
	if !out.Moved {
		t.Fatal("expected forward move to succeed")
	}
	if cam.GridX != 2 || cam.GridY != 1 {
		t.Fatalf("expected grid (2,1), got (%d,%d)", cam.GridX, cam.GridY)
	}

	cam.Update(0.08, floor)
	if cam.PosX <= 1.5 || cam.PosX >= 2.5 {
		t.Fatalf("expected interpolated PosX between 1.5 and 2.5, got %v", cam.PosX)
	}

	cam.Update(0.20, floor)
	if cam.IsBusy() || math.Abs(cam.PosX-2.5) > 1e-6 {
		t.Fatalf("expected settled PosX=2.5, got PosX=%v busy=%v", cam.PosX, cam.IsBusy())
	}
}

func TestBumpRevertsPosition(t *testing.T) {
	floor := mustLoadFloor(t)
	cam := New(floor.PlayerStart)

	// Facing East at (1,1); backing up hits wall at (0,1).
	out := cam.TryAction(ActionMoveBackward, floor)
	if !out.Bumped || out.Moved {
		t.Fatalf("expected bump, got %+v", out)
	}
	cam.Update(0.045, floor)
	if cam.PosX >= 1.5 {
		t.Fatalf("expected westward bump nudge below 1.5, got %v", cam.PosX)
	}
	cam.Update(0.10, floor)
	if math.Abs(cam.PosX-1.5) > 1e-6 || cam.GridX != 1 {
		t.Fatalf("expected bump to settle back at (1.5,1.5), got PosX=%v GridX=%d", cam.PosX, cam.GridX)
	}
}

func TestTurnNorthWestWrap(t *testing.T) {
	floor := mustLoadFloor(t)
	cam := New(dungeon.PlayerStart{X: 1, Y: 1, Dir: dungeon.DirNorth})

	out := cam.TryAction(ActionTurnLeft, floor)
	if !out.Turned {
		t.Fatal("expected turn left")
	}
	if cam.Dir != dungeon.DirWest {
		t.Fatalf("expected DirWest, got %v", cam.Dir)
	}

	cam.Update(0.07, floor)
	dx, dy := cam.DirVector()
	// Halfway between North (0,-1) and West (-1,0) should be in the (-,-) quadrant.
	if dx >= 0 || dy >= 0 {
		t.Fatalf("expected smooth NW turn vector, got (%v, %v)", dx, dy)
	}
}

func TestInputBuffering(t *testing.T) {
	floor := mustLoadFloor(t)
	cam := New(floor.PlayerStart)

	if !cam.TryAction(ActionMoveForward, floor).Moved {
		t.Fatal("first move failed")
	}
	// Advance past bufferWindow (45% of 0.16s = 0.072s).
	cam.Update(0.10, floor)
	cam.TryAction(ActionMoveForward, floor)

	// Finishing first move should immediately trigger the buffered second move to (3,1).
	out := cam.Update(0.10, floor)
	if !out.Moved || cam.GridX != 3 || cam.GridY != 1 {
		t.Fatalf("expected buffered move to (3,1), got out=%+v grid=(%d,%d)", out, cam.GridX, cam.GridY)
	}
}
