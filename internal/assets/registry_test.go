package assets

import "testing"

func TestRegistryProceduralTextures(t *testing.T) {
	reg := NewRegistry(nil)
	ids := []string{
		"moss_stone",
		"moss_floor",
		"root_ceiling",
		"wood_door",
		"shortcut_wall",
		"stairs_tile",
		"foe_root_stalker",
		"enemy_moss_sporeling",
		"enemy_gloom_mite",
		"enemy_thorn_hopper",
	}

	for _, id := range ids {
		tex := reg.Get(id)
		if tex == nil {
			t.Fatalf("Get(%q) returned nil", id)
		}
		if tex.Width != 32 || tex.Height != 32 {
			t.Fatalf("Get(%q) size = %dx%d, want 32x32", id, tex.Width, tex.Height)
		}
	}

	foe := reg.Get("foe_root_stalker")
	_, _, _, a := foe.At(0, 0)
	if a != 0 {
		t.Fatalf("expected foe_root_stalker corner pixel alpha=0, got %d", a)
	}

	// Unknown ID should return a non-nil missing checkerboard texture.
	missing := reg.Get("does_not_exist")
	if missing == nil || missing.Width != 32 || missing.Height != 32 {
		t.Fatal("expected valid fallback missing texture")
	}
}
