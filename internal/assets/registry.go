package assets

import (
	"image"
	"image/draw"
	_ "image/png"
	"io/fs"
	"path"
)

// Registry loads textures by string ID, preferring PNG files in the provided fs.FS
// (e.g., future Aseprite exports under sprites/<id>.png) and falling back to procedural placeholders.
type Registry struct {
	fsys    fs.FS
	cache   map[string]*Texture
	missing *Texture
}

// NewRegistry creates a Registry backed by fsys (may be nil to use procedural placeholders only).
func NewRegistry(fsys fs.FS) *Registry {
	return &Registry{
		fsys:    fsys,
		cache:   make(map[string]*Texture),
		missing: genMissingTexture(),
	}
}

// Get returns the texture for id. It never returns nil.
func (r *Registry) Get(id string) *Texture {
	if id == "" {
		return r.missing
	}
	if tex, ok := r.cache[id]; ok {
		return tex
	}

	if r.fsys != nil {
		if tex, ok := r.loadPNG(path.Join("sprites", id+".png")); ok {
			r.cache[id] = tex
			return tex
		}
	}

	if tex := generateProcedural(id); tex != nil {
		r.cache[id] = tex
		return tex
	}

	r.cache[id] = r.missing
	return r.missing
}

func (r *Registry) loadPNG(filePath string) (*Texture, bool) {
	f, err := r.fsys.Open(filePath)
	if err != nil {
		return nil, false
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, false
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil, false
	}

	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), img, bounds.Min, draw.Src)

	return &Texture{
		Width:  w,
		Height: h,
		Pixels: rgba.Pix,
	}, true
}
