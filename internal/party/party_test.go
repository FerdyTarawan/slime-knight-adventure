package party

import (
	"bytes"
	"testing"

	gameassets "slime-knight-adv/assets"
)

func TestLoadEssencesAndStarterParty(t *testing.T) {
	data, err := gameassets.FS.ReadFile("data/essences.json")
	if err != nil {
		t.Fatalf("read essences.json: %v", err)
	}
	list, byID, err := LoadEssences(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("LoadEssences: %v", err)
	}
	if len(list) < 3 || byID["ember_core"].Name == "" {
		t.Fatalf("unexpected essences loaded: %d", len(list))
	}

	var starters []Essence
	for _, e := range list {
		if e.Starter {
			starters = append(starters, e)
		}
	}
	p := NewStarterParty(starters)
	if len(p.Members) != 4 {
		t.Fatalf("expected 4 starter slimes, got %d", len(p.Members))
	}
	if p.Members[0].Row != RowFront || p.Members[2].Row != RowBack {
		t.Fatal("unexpected starter row formation")
	}

	// Equip Ember Core onto Lumi (index 2).
	if !p.EquipEssence(2, 0) {
		t.Fatal("EquipEssence failed")
	}
	if p.Members[2].AffinityFor(ElemFire) != AffinityResist {
		t.Fatalf("expected Fire resist, got %s", p.Members[2].AffinityFor(ElemFire))
	}
	if p.Members[2].AffinityFor(ElemIce) != AffinityWeak {
		t.Fatalf("expected Ice weak, got %s", p.Members[2].AffinityFor(ElemIce))
	}
	if p.Members[2].EffectiveMAG() != p.Members[2].MAG+2 {
		t.Fatalf("expected +2 MAG bonus from Ember Core")
	}

	// Unequip returns it to the bag.
	p.UnequipEssence(2)
	if p.Members[2].Essence != nil {
		t.Fatal("expected nil essence after unequip")
	}
	if len(p.EssenceBag) != len(starters) {
		t.Fatalf("expected %d essences in bag, got %d", len(starters), len(p.EssenceBag))
	}
}

func TestRowSwapXPAndOverrideClamp(t *testing.T) {
	p := NewStarterParty(nil)
	p.SwapRow(0)
	if p.Members[0].Row != RowBack {
		t.Fatalf("expected Back row, got %s", p.Members[0].Row)
	}

	p.Members[0].HP = 10
	if !p.Members[0].GainXP(35) {
		t.Fatal("expected level up at 35 XP")
	}
	if p.Members[0].Level != 2 || p.Members[0].HP != p.Members[0].EffectiveMaxHP() {
		t.Fatalf("unexpected level-up state: lvl=%d hp=%d/%d", p.Members[0].Level, p.Members[0].HP, p.Members[0].EffectiveMaxHP())
	}

	p.AddOverride(200)
	if p.OverrideGauge != 100 {
		t.Fatalf("expected OverrideGauge clamped at 100, got %d", p.OverrideGauge)
	}
	p.AddOverride(-300)
	if p.OverrideGauge != 0 {
		t.Fatalf("expected OverrideGauge clamped at 0, got %d", p.OverrideGauge)
	}
}
