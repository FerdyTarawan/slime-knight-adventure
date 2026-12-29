package dungeon

import (
	"fmt"
	"math"
)

// Direction represents one of the four cardinal grid directions.
// Grid coordinates use +X = East and +Y = South.
type Direction int

const (
	DirNorth Direction = iota
	DirEast
	DirSouth
	DirWest
)

// Delta returns the integer grid offset (dx, dy) for moving one step in direction d.
func (d Direction) Delta() (int, int) {
	switch d {
	case DirNorth:
		return 0, -1
	case DirEast:
		return 1, 0
	case DirSouth:
		return 0, 1
	case DirWest:
		return -1, 0
	default:
		return 0, 0
	}
}

// Left returns the direction 90 degrees counter-clockwise from d.
func (d Direction) Left() Direction {
	return Direction((int(d) + 3) % 4)
}

// Right returns the direction 90 degrees clockwise from d.
func (d Direction) Right() Direction {
	return Direction((int(d) + 1) % 4)
}

// Opposite returns the direction 180 degrees from d.
func (d Direction) Opposite() Direction {
	return Direction((int(d) + 2) % 4)
}

// AngleRad returns the angle in radians matching +X = East (0), +Y = South (pi/2).
func (d Direction) AngleRad() float64 {
	switch d {
	case DirEast:
		return 0
	case DirSouth:
		return math.Pi / 2
	case DirWest:
		return math.Pi
	case DirNorth:
		return -math.Pi / 2
	default:
		return 0
	}
}

// String returns the single-letter compass label for d.
func (d Direction) String() string {
	switch d {
	case DirNorth:
		return "N"
	case DirEast:
		return "E"
	case DirSouth:
		return "S"
	case DirWest:
		return "W"
	default:
		return "?"
	}
}

// ParseDirection parses "N", "E", "S", or "W".
func ParseDirection(s string) (Direction, error) {
	switch s {
	case "N":
		return DirNorth, nil
	case "E":
		return DirEast, nil
	case "S":
		return DirSouth, nil
	case "W":
		return DirWest, nil
	default:
		return DirNorth, fmt.Errorf("invalid direction %q", s)
	}
}

// TileType classifies a grid cell's gameplay and rendering behavior.
type TileType string

const (
	TileWall       TileType = "wall"
	TileFloor      TileType = "floor"
	TileDoor       TileType = "door"
	TileShortcut   TileType = "shortcut"
	TileStairsDown TileType = "stairs_down"
)

// Tile holds resolved state for a single dungeon grid cell.
type Tile struct {
	Type       TileType
	WallTex    string
	FloorTex   string
	CeilingTex string
	OneWayDir  Direction
	HasOneWay  bool
	Unlocked   bool
}

// Theme defines rendering atmosphere for a dungeon floor.
type Theme struct {
	FogColor          [3]uint8 `json:"fogColor"`
	FogMaxDist        float64  `json:"fogMaxDist"`
	AmbientTint       [3]uint8 `json:"ambientTint"`
	DefaultFloorTex   string   `json:"defaultFloorTex"`
	DefaultCeilingTex string   `json:"defaultCeilingTex"`
}

// PlayerStart specifies the initial player cell and facing.
type PlayerStart struct {
	X   int
	Y   int
	Dir Direction
}
