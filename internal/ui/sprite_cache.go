package ui

import (
	"github.com/hajimehoshi/ebiten/v2"

	"slime-knight-adv/internal/assets"
)

// SpriteCache converts pure-Go *assets.Texture buffers to reusable *ebiten.Image sprites.
type SpriteCache struct {
	reg   *assets.Registry
	cache map[string]*ebiten.Image
}

// NewSpriteCache creates an empty cache backed by reg.
func NewSpriteCache(reg *assets.Registry) *SpriteCache {
	return &SpriteCache{
		reg:   reg,
		cache: make(map[string]*ebiten.Image),
	}
}

// Get returns a cached *ebiten.Image for the given asset ID.
func (c *SpriteCache) Get(id string) *ebiten.Image {
	if img, ok := c.cache[id]; ok {
		return img
	}
	tex := c.reg.Get(id)
	img := ebiten.NewImage(tex.Width, tex.Height)
	img.WritePixels(tex.Pixels)
	c.cache[id] = img
	return img
}
