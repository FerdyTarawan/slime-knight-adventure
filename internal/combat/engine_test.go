package combat

import (
	"bytes"
	"math/rand/v2"
	"testing"

	gameassets "slime-knight-adv/assets"
	"slime-knight-adv/internal/party"
)

func loadTestData(t *testing.T) (*party.Party, *EnemyDatabase, []SystemOverride, map[string]party.Essence) {
	t.Helper()
	eData, err := gameassets.FS.ReadFile("data/essences.json")
	if err != nil {
		t.Fatal(err)
	}
	essList, essByID, err := party.LoadEssences(bytes.NewReader(eData))
	if err != nil {
		t.Fatal(err)
	}
	var starters []party.Essence
	for _, e := range essList {
		if e.Starter {
			starters = append(starters, e)
		}
	}
	oData, err := gameassets.FS.ReadFile("data/overrides.json")
	if err != nil {
		t.Fatal(err)
	}
	overrides, err := LoadOverrides(bytes.NewReader(oData))
	if err != nil {
		t.Fatal(err)
	}
	mData, err := gameassets.FS.ReadFile("data/enemies.json")
	if err != nil {
		t.Fatal(err)
	}
	db, err := LoadEnemies(bytes.NewReader(mData))
	if err != nil {
		t.Fatal(err)
	}
	return party.NewStarterParty(starters), db, overrides, essByID
}

func TestWeaknessBreakAndOneMore(t *testing.T) {
	p, db, overrides, essByID := loadTestData(t)
	// Root Stalker (125 HP) is weak to Fire so it survives the first hit and triggers 1-More.
	rng := rand.New(rand.NewPCG(7, 11))
	eng := NewEngine(rng, p, []EnemyTemplate{db.ByID["foe_root_stalker"]}, overrides, essByID, true, "foe_1")

	// Queue actions: Pip Flame Coat (idx 2, Fire -> Weak!), rest Guard.
	if err := eng.SubmitAction(PlannedAction{Kind: ActSkill, SkillIdx: 2, TargetEnemyIdx: 0}); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < 4; i++ {
		if err := eng.SubmitAction(PlannedAction{Kind: ActGuard}); err != nil {
			t.Fatal(err)
		}
	}
	if eng.Phase != PhaseResolving {
		t.Fatalf("expected PhaseResolving, got %d", eng.Phase)
	}

	// Guards resolve first (AGI+100), then Root Stalker (AGI 10), then Pip (AGI 8).
	var entry ActionLogEntry
	var done bool
	for i := 0; i < 6 && eng.Phase == PhaseResolving; i++ {
		entry, done = eng.StepResolution()
	}
	if done {
		t.Fatalf("expected bonus action pause, not done: %+v", entry)
	}
	if eng.Phase != PhaseBonusAction || eng.ActiveSlimeIdx != 0 {
		t.Fatalf("expected PhaseBonusAction for Pip (0), got phase=%d active=%d log=%s", eng.Phase, eng.ActiveSlimeIdx, entry.Message)
	}
	if !eng.Enemies[0].Broken {
		t.Fatal("expected Root Stalker to be Broken")
	}

	// Bonus Flame Coat finishes or hits without granting a second 1-More.
	if _, err := eng.SubmitBonusAction(PlannedAction{Kind: ActSkill, SkillIdx: 2, TargetEnemyIdx: 0}); err != nil {
		t.Fatal(err)
	}
	if eng.Phase == PhaseBonusAction {
		t.Fatal("1-More must be capped at once per slime per round")
	}
}

func TestSystemOverrides(t *testing.T) {
	p, db, overrides, essByID := loadTestData(t)
	rng := rand.New(rand.NewPCG(1, 3))

	// Aegis Protocol adds shield HP.
	eng := NewEngine(rng, p, []EnemyTemplate{db.ByID["moss_sporeling"]}, overrides, essByID, false, "")
	p.OverrideGauge = 100
	if _, err := eng.TriggerOverride(1); err != nil {
		t.Fatalf("Aegis Protocol failed: %v", err)
	}
	if eng.ShieldHP != 24 || p.OverrideGauge != 0 {
		t.Fatalf("unexpected shield/gauge: shield=%d gauge=%d", eng.ShieldHP, p.OverrideGauge)
	}

	// Emergency Warp escapes even FOEs.
	foeEng := NewEngine(rng, p, []EnemyTemplate{db.ByID["foe_root_stalker"]}, overrides, essByID, true, "foe_1")
	p.OverrideGauge = 100
	if _, err := foeEng.TriggerOverride(2); err != nil {
		t.Fatalf("Emergency Warp failed: %v", err)
	}
	if foeEng.Phase != PhaseFled {
		t.Fatalf("expected PhaseFled, got %d", foeEng.Phase)
	}

	// Luminous Lance damages all enemies.
	offEng := NewEngine(rng, p, []EnemyTemplate{db.ByID["moss_sporeling"], db.ByID["gloom_mite"]}, overrides, essByID, false, "")
	p.OverrideGauge = 100
	if _, err := offEng.TriggerOverride(0); err != nil {
		t.Fatalf("Luminous Lance failed: %v", err)
	}
	if offEng.Enemies[0].HP >= offEng.Enemies[0].MaxHP || offEng.Enemies[1].HP >= offEng.Enemies[1].MaxHP {
		t.Fatal("expected Luminous Lance to damage all enemies")
	}
}

func TestDefeatState(t *testing.T) {
	p, db, overrides, essByID := loadTestData(t)
	for _, m := range p.Members {
		m.HP = 1
	}
	rng := rand.New(rand.NewPCG(9, 10))
	eng := NewEngine(rng, p, []EnemyTemplate{db.ByID["foe_root_stalker"]}, overrides, essByID, true, "foe_1")

	// Queue guards; foe still kills remaining 1HP slimes eventually.
	for round := 0; round < 6 && eng.Phase != PhaseDefeat; round++ {
		if eng.Phase == PhaseSelecting {
			for i := 0; i < p.AliveCount(); i++ {
				_ = eng.SubmitAction(PlannedAction{Kind: ActGuard})
			}
		}
		for eng.Phase == PhaseResolving {
			eng.StepResolution()
		}
	}
	if eng.Phase != PhaseDefeat {
		t.Fatalf("expected PhaseDefeat, got %d", eng.Phase)
	}
}
