package dungeon

// AutoMap tracks which dungeon cells the player has seen and visited.
type AutoMap struct {
	Width   int
	Height  int
	Visited [][]bool
	Seen    [][]bool
}

// NewAutoMap allocates a blank AutoMap matching the floor dimensions.
func NewAutoMap(width, height int) *AutoMap {
	visited := make([][]bool, height)
	seen := make([][]bool, height)
	for y := 0; y < height; y++ {
		visited[y] = make([]bool, width)
		seen[y] = make([]bool, width)
	}
	return &AutoMap{
		Width:   width,
		Height:  height,
		Visited: visited,
		Seen:    seen,
	}
}

// RevealAround marks (x, y) visited and marks the 3x3 neighborhood around (x, y) as seen.
func (m *AutoMap) RevealAround(x, y int) {
	if x >= 0 && x < m.Width && y >= 0 && y < m.Height {
		m.Visited[y][x] = true
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			nx, ny := x+dx, y+dy
			if nx >= 0 && nx < m.Width && ny >= 0 && ny < m.Height {
				m.Seen[ny][nx] = true
			}
		}
	}
}

// IsVisited reports whether the player has stepped on (x, y).
func (m *AutoMap) IsVisited(x, y int) bool {
	if x < 0 || x >= m.Width || y < 0 || y >= m.Height {
		return false
	}
	return m.Visited[y][x]
}

// IsSeen reports whether (x, y) has been revealed on the auto-map.
func (m *AutoMap) IsSeen(x, y int) bool {
	if x < 0 || x >= m.Width || y < 0 || y >= m.Height {
		return false
	}
	return m.Seen[y][x]
}
