package dungeon

import (
	"strings"
	"testing"
)

const testFloorJSON = `{
  "id": "test_f1",
  "name": "Test Floor",
  "stratum": 1,
  "width": 5,
  "height": 5,
  "theme": {
    "fogColor": [10, 20, 15],
    "fogMaxDist": 5.0,
    "ambientTint": [240, 255, 245],
    "defaultFloorTex": "moss_floor",
    "defaultCeilingTex": "root_ceiling"
  },
  "playerStart": { "x": 1, "y": 1, "dir": "E" },
  "tiles": [
    "#####",
    "#...#",
    "#.S.#",
    "#..>#",
    "#####"
  ],
  "tileLegend": {
    "#": { "type": "wall", "wallTex": "moss_stone" },
    ".": { "type": "floor" },
    "S": { "type": "shortcut", "wallTex": "shortcut_wall", "oneWayDir": "W" },
    ">": { "type": "stairs_down", "floorTex": "stairs_tile" }
  },
  "foes": [
    {
      "id": "foe_1",
      "sprite": "foe_root_stalker",
      "x": 3,
      "y": 1,
      "patrol": [[3, 1], [3, 2], [3, 3]]
    }
  ]
}`

func TestDirectionHelpers(t *testing.T) {
	if DirNorth.Right() != DirEast || DirEast.Right() != DirSouth || DirSouth.Right() != DirWest || DirWest.Right() != DirNorth {
		t.Fatal("Right() rotation mismatch")
	}
	if DirNorth.Left() != DirWest || DirWest.Left() != DirSouth || DirSouth.Left() != DirEast || DirEast.Left() != DirNorth {
		t.Fatal("Left() rotation mismatch")
	}
	if DirNorth.Opposite() != DirSouth || DirEast.Opposite() != DirWest {
		t.Fatal("Opposite() mismatch")
	}
}

func TestLoadFloorAndValidation(t *testing.T) {
	floor, err := LoadFloor(strings.NewReader(testFloorJSON))
	if err != nil {
		t.Fatalf("LoadFloor failed: %v", err)
	}
	if floor.Width != 5 || floor.Height != 5 {
		t.Fatalf("unexpected dimensions %dx%d", floor.Width, floor.Height)
	}
	if !floor.AutoMap.IsVisited(1, 1) {
		t.Fatal("player start should be marked visited")
	}
	if !floor.AutoMap.IsSeen(0, 0) || !floor.AutoMap.IsSeen(2, 2) {
		t.Fatal("3x3 neighborhood around player start should be marked seen")
	}
	if floor.AutoMap.IsSeen(4, 4) {
		t.Fatal("distant tile should not be seen yet")
	}

	// Invalid direction should error.
	badJSON := strings.Replace(testFloorJSON, `"dir": "E"`, `"dir": "X"`, 1)
	if _, err := LoadFloor(strings.NewReader(badJSON)); err == nil {
		t.Fatal("expected error for invalid playerStart direction")
	}
}

func TestCanMoveAndOneWayShortcut(t *testing.T) {
	floor, err := LoadFloor(strings.NewReader(testFloorJSON))
	if err != nil {
		t.Fatalf("LoadFloor failed: %v", err)
	}

	// Wall and out-of-bounds blocked.
	if ok, _ := floor.CanMove(1, 1, 0, 1); ok {
		t.Fatal("expected wall to block movement")
	}
	if ok, _ := floor.CanMove(0, 0, -1, 0); ok {
		t.Fatal("expected out-of-bounds to block movement")
	}

	// Shortcut at (2,2) has oneWayDir "W":
	// Entering from (1,2) moving East should be blocked.
	if ok, unlock := floor.CanMove(1, 2, 2, 2); ok || unlock {
		t.Fatalf("expected locked shortcut from West to block, got ok=%v unlock=%v", ok, unlock)
	}
	// Entering from (3,2) moving West should be allowed and unlock.
	if ok, unlock := floor.CanMove(3, 2, 2, 2); !ok || !unlock {
		t.Fatalf("expected locked shortcut from East (moving W) to unlock, got ok=%v unlock=%v", ok, unlock)
	}
	if !floor.IsSolid(2, 2) {
		t.Fatal("shortcut should still be solid before UnlockShortcut is called")
	}

	floor.UnlockShortcut(2, 2)
	if floor.IsSolid(2, 2) {
		t.Fatal("unlocked shortcut should no longer be solid")
	}
	if ok, unlock := floor.CanMove(1, 2, 2, 2); !ok || unlock {
		t.Fatalf("expected unlocked shortcut to allow entry from West without re-unlocking, got ok=%v unlock=%v", ok, unlock)
	}
}

func TestFOEPatrolStep(t *testing.T) {
	floor, err := LoadFloor(strings.NewReader(testFloorJSON))
	if err != nil {
		t.Fatalf("LoadFloor failed: %v", err)
	}

	foe := floor.FOEAt(3, 1)
	if foe == nil {
		t.Fatal("expected FOE at (3,1)")
	}

	floor.StepFOEs()
	if foe.PrevX != 3 || foe.PrevY != 1 || foe.X != 3 || foe.Y != 2 {
		t.Fatalf("unexpected FOE step state: prev=(%d,%d) cur=(%d,%d)", foe.PrevX, foe.PrevY, foe.X, foe.Y)
	}

	floor.StepFOEs()
	if foe.X != 3 || foe.Y != 3 {
		t.Fatalf("expected FOE at (3,3), got (%d,%d)", foe.X, foe.Y)
	}

	floor.StepFOEs()
	if foe.X != 3 || foe.Y != 1 {
		t.Fatalf("expected FOE to loop back to (3,1), got (%d,%d)", foe.X, foe.Y)
	}
}
