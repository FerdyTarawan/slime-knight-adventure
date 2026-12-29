package assets

// Texture is a pure-Go RGBA image buffer sampled by the raycaster and UI.
type Texture struct {
	Width  int
	Height int
	Pixels []uint8 // RGBA, length = Width * Height * 4
}

// NewTexture allocates a blank RGBA texture of the given dimensions.
func NewTexture(width, height int) *Texture {
	return &Texture{
		Width:  width,
		Height: height,
		Pixels: make([]uint8, width*height*4),
	}
}

// Set writes an RGBA pixel at (x, y) if in bounds.
func (t *Texture) Set(x, y int, r, g, b, a uint8) {
	if x < 0 || x >= t.Width || y < 0 || y >= t.Height {
		return
	}
	i := (y*t.Width + x) * 4
	t.Pixels[i] = r
	t.Pixels[i+1] = g
	t.Pixels[i+2] = b
	t.Pixels[i+3] = a
}

// At returns the RGBA values at (x, y) clamped/wrapped safely.
func (t *Texture) At(x, y int) (r, g, b, a uint8) {
	if t.Width <= 0 || t.Height <= 0 || len(t.Pixels) < 4 {
		return 255, 0, 255, 255
	}
	if x < 0 {
		x = 0
	} else if x >= t.Width {
		x = t.Width - 1
	}
	if y < 0 {
		y = 0
	} else if y >= t.Height {
		y = t.Height - 1
	}
	i := (y*t.Width + x) * 4
	return t.Pixels[i], t.Pixels[i+1], t.Pixels[i+2], t.Pixels[i+3]
}
