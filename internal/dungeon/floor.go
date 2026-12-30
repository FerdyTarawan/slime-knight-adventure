package dungeon

import (
	"encoding/json"
	"fmt"
	"io"
)

// Floor holds a loaded dungeon floor grid, theme, auto-map state, and roaming FOEs.
type Floor struct {
	ID          string
	Name        string
	Stratum     int
	Width       int
	Height      int
	Theme       Theme
	PlayerStart PlayerStart
	Tiles       [][]Tile
	AutoMap     *AutoMap
	FOEs        []*FOE
}

type floorDTO struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Stratum     int                    `json:"stratum"`
	Width       int                    `json:"width"`
	Height      int                    `json:"height"`
	Theme       Theme                  `json:"theme"`
	PlayerStart playerStartDTO         `json:"playerStart"`
	Tiles       []string               `json:"tiles"`
	TileLegend  map[string]tileSpecDTO `json:"tileLegend"`
	FOEs        []foeDTO               `json:"foes"`
}

type playerStartDTO struct {
	X   int    `json:"x"`
	Y   int    `json:"y"`
	Dir string `json:"dir"`
}

type tileSpecDTO struct {
	Type       TileType `json:"type"`
	WallTex    string   `json:"wallTex"`
	FloorTex   string   `json:"floorTex"`
	CeilingTex string   `json:"ceilingTex"`
	OneWayDir  string   `json:"oneWayDir"`
}

type foeDTO struct {
	ID     string   `json:"id"`
	Sprite string   `json:"sprite"`
	X      int      `json:"x"`
	Y      int      `json:"y"`
	Patrol [][2]int `json:"patrol"`
}

// LoadFloor parses and validates a dungeon floor JSON definition.
func LoadFloor(r io.Reader) (*Floor, error) {
	var dto floorDTO
	if err := json.NewDecoder(r).Decode(&dto); err != nil {
		return nil, fmt.Errorf("decode floor json: %w", err)
	}
	if dto.Width <= 0 || dto.Height <= 0 {
		return nil, fmt.Errorf("invalid floor dimensions %dx%d", dto.Width, dto.Height)
	}
	if len(dto.Tiles) != dto.Height {
		return nil, fmt.Errorf("expected %d tile rows, got %d", dto.Height, len(dto.Tiles))
	}

	tiles := make([][]Tile, dto.Height)
	for y, row := range dto.Tiles {
		if len(row) != dto.Width {
			return nil, fmt.Errorf("row %d has width %d, expected %d", y, len(row), dto.Width)
		}
		tiles[y] = make([]Tile, dto.Width)
		for x := 0; x < dto.Width; x++ {
			key := string(row[x])
			spec, ok := dto.TileLegend[key]
			if !ok {
				return nil, fmt.Errorf("unknown tile symbol %q at (%d,%d)", key, x, y)
			}
			tile := Tile{
				Type:       spec.Type,
				WallTex:    spec.WallTex,
				FloorTex:   spec.FloorTex,
				CeilingTex: spec.CeilingTex,
			}
			if spec.OneWayDir != "" {
				dir, err := ParseDirection(spec.OneWayDir)
				if err != nil {
					return nil, fmt.Errorf("tile %q at (%d,%d): %w", key, x, y, err)
				}
				tile.OneWayDir = dir
				tile.HasOneWay = true
			}
			tiles[y][x] = tile
		}
	}

	startDir, err := ParseDirection(dto.PlayerStart.Dir)
	if err != nil {
		return nil, fmt.Errorf("playerStart: %w", err)
	}

	if dto.Theme.FogMaxDist <= 0 {
		dto.Theme.FogMaxDist = 5.5
	}
	if dto.Theme.AmbientTint == [3]uint8{0, 0, 0} {
		dto.Theme.AmbientTint = [3]uint8{255, 255, 255}
	}

	floor := &Floor{
		ID:      dto.ID,
		Name:    dto.Name,
		Stratum: dto.Stratum,
		Width:   dto.Width,
		Height:  dto.Height,
		Theme:   dto.Theme,
		PlayerStart: PlayerStart{
			X:   dto.PlayerStart.X,
			Y:   dto.PlayerStart.Y,
			Dir: startDir,
		},
		Tiles:   tiles,
		AutoMap: NewAutoMap(dto.Width, dto.Height),
	}

	if !floor.InBounds(floor.PlayerStart.X, floor.PlayerStart.Y) {
		return nil, fmt.Errorf("playerStart (%d,%d) out of bounds", floor.PlayerStart.X, floor.PlayerStart.Y)
	}
	startTile := floor.TileAt(floor.PlayerStart.X, floor.PlayerStart.Y)
	if startTile.Type == TileWall {
		return nil, fmt.Errorf("playerStart (%d,%d) is inside a wall", floor.PlayerStart.X, floor.PlayerStart.Y)
	}

	for _, f := range dto.FOEs {
		if !floor.InBounds(f.X, f.Y) {
			return nil, fmt.Errorf("foe %q start (%d,%d) out of bounds", f.ID, f.X, f.Y)
		}
		patrol := make([][2]int, len(f.Patrol))
		startIdx := 0
		for i, pt := range f.Patrol {
			if !floor.InBounds(pt[0], pt[1]) {
				return nil, fmt.Errorf("foe %q patrol point %d (%d,%d) out of bounds", f.ID, i, pt[0], pt[1])
			}
			patrol[i] = pt
			if pt[0] == f.X && pt[1] == f.Y {
				startIdx = i
			}
		}
		floor.FOEs = append(floor.FOEs, &FOE{
			ID:        f.ID,
			SpriteID:  f.Sprite,
			X:         f.X,
			Y:         f.Y,
			PrevX:     f.X,
			PrevY:     f.Y,
			Patrol:    patrol,
			PatrolIdx: startIdx,
		})
	}

	floor.AutoMap.RevealAround(floor.PlayerStart.X, floor.PlayerStart.Y)
	return floor, nil
}

// InBounds reports whether (x, y) is inside the floor grid.
func (f *Floor) InBounds(x, y int) bool {
	return x >= 0 && x < f.Width && y >= 0 && y < f.Height
}

// TileAt returns a pointer to the tile at (x, y), or nil if out of bounds.
func (f *Floor) TileAt(x, y int) *Tile {
	if !f.InBounds(x, y) {
		return nil
	}
	return &f.Tiles[y][x]
}

// IsSolid reports whether (x, y) blocks rays in the 3D raycaster.
// Locked one-way shortcuts appear solid until unlocked.
func (f *Floor) IsSolid(x, y int) bool {
	tile := f.TileAt(x, y)
	if tile == nil {
		return true
	}
	if tile.Type == TileWall {
		return true
	}
	if tile.Type == TileShortcut && !tile.Unlocked {
		return true
	}
	return false
}

// CanMove reports whether an entity can step from (fromX, fromY) to (toX, toY),
// and whether the step unlocks a one-way shortcut.
func (f *Floor) CanMove(fromX, fromY, toX, toY int) (allowed bool, unlocksShortcut bool) {
	tile := f.TileAt(toX, toY)
	if tile == nil {
		return false, false
	}
	switch tile.Type {
	case TileWall:
		return false, false
	case TileShortcut:
		if tile.Unlocked {
			return true, false
		}
		if !tile.HasOneWay {
			return false, false
		}
		dx, dy := toX-fromX, toY-fromY
		odx, ody := tile.OneWayDir.Delta()
		if dx == odx && dy == ody {
			return true, true
		}
		return false, false
	default:
		return true, false
	}
}

// UnlockShortcut marks the shortcut tile at (x, y) as permanently unlocked on this floor instance.
func (f *Floor) UnlockShortcut(x, y int) {
	tile := f.TileAt(x, y)
	if tile != nil && tile.Type == TileShortcut {
		tile.Unlocked = true
	}
}

// FOEAt returns the first FOE occupying (x, y), or nil if none.
func (f *Floor) FOEAt(x, y int) *FOE {
	for _, foe := range f.FOEs {
		if foe.X == x && foe.Y == y {
			return foe
		}
	}
	return nil
}

// StepFOEs advances all roaming FOEs on the floor by one turn.
func (f *Floor) StepFOEs() {
	for _, foe := range f.FOEs {
		foe.Step(f)
	}
}

// RemoveFOE removes the FOE matching id from the floor and reports whether one was removed.
func (f *Floor) RemoveFOE(id string) bool {
	for i, foe := range f.FOEs {
		if foe.ID == id {
			f.FOEs = append(f.FOEs[:i], f.FOEs[i+1:]...)
			return true
		}
	}
	return false
}
