package raycast

import (
	"bytes"
	"math"
	"testing"

	gameassets "slime-knight-adv/assets"
	"slime-knight-adv/internal/assets"
	"slime-knight-adv/internal/camera"
	"slime-knight-adv/internal/dungeon"
)

func TestRenderRealMapAllDirections(t *testing.T) {
	data, err := gameassets.FS.ReadFile("maps/stratum1_f1.json")
	if err != nil {
		t.Fatalf("read embedded map: %v", err)
	}
	floor, err := dungeon.LoadFloor(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("LoadFloor: %v", err)
	}

	reg := assets.NewRegistry(gameassets.FS)
	renderer := NewRenderer(320, 192)

	dirs := []dungeon.Direction{
		dungeon.DirNorth,
		dungeon.DirEast,
		dungeon.DirSouth,
		dungeon.DirWest,
	}

	for _, dir := range dirs {
		cam := camera.New(dungeon.PlayerStart{
			X:   floor.PlayerStart.X,
			Y:   floor.PlayerStart.Y,
			Dir: dir,
		})
		renderer.Render(floor, cam, reg, 1.0)

		for x, z := range renderer.ZBuffer {
			if math.IsNaN(z) || math.IsInf(z, 0) || z <= 0 {
				t.Fatalf("dir %s column %d invalid ZBuffer value: %v", dir, x, z)
			}
		}

		// Verify framebuffer contains opaque rendered pixels.
		nonZero := false
		for i := 0; i < len(renderer.Framebuffer); i += 4 {
			if renderer.Framebuffer[i+3] != 255 {
				t.Fatalf("dir %s pixel %d alpha = %d, want 255", dir, i/4, renderer.Framebuffer[i+3])
			}
			if renderer.Framebuffer[i] != 0 || renderer.Framebuffer[i+1] != 0 || renderer.Framebuffer[i+2] != 0 {
				nonZero = true
			}
		}
		if !nonZero {
			t.Fatalf("dir %s produced all-black framebuffer", dir)
		}
	}
}
