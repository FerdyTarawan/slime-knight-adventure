package audio

import "testing"

func TestGeneratePCM(t *testing.T) {
	ids := []string{
		"step", "turn", "bump", "shortcut", "foe_alert", "encounter", "encounter_foe",
		"hit", "weakness", "break", "heal", "override",
		"flee", "victory", "defeat", "ui_move", "ui_select",
	}
	for _, id := range ids {
		pcm := GeneratePCM(id)
		if len(pcm) == 0 {
			t.Fatalf("GeneratePCM(%q) returned empty buffer", id)
		}
		if len(pcm)%4 != 0 {
			t.Fatalf("GeneratePCM(%q) length %d is not 4-byte stereo-aligned", id, len(pcm))
		}
		nonZero := false
		for _, b := range pcm {
			if b != 0 {
				nonZero = true
				break
			}
		}
		if !nonZero {
			t.Fatalf("GeneratePCM(%q) produced silence", id)
		}
	}

	if got := GeneratePCM("unknown_sfx"); got != nil {
		t.Fatalf("expected nil for unknown SFX id, got %d bytes", len(got))
	}
}
