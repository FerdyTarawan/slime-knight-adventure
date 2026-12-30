package app

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	gameassets "slime-knight-adv/assets"
	"slime-knight-adv/internal/assets"
	"slime-knight-adv/internal/audio"
	"slime-knight-adv/internal/combat"
	"slime-knight-adv/internal/dungeon"
	"slime-knight-adv/internal/events"
	"slime-knight-adv/internal/input"
	"slime-knight-adv/internal/party"
	"slime-knight-adv/internal/scene"
	"slime-knight-adv/internal/ui"
)

const fixedDT = 1.0 / 60.0

type slimeSnapshot struct {
	hp  int
	mp  int
	row party.Row
}

type partySnapshot struct {
	members       []slimeSnapshot
	overrideGauge int
}

func captureParty(p *party.Party) partySnapshot {
	snap := partySnapshot{
		members:       make([]slimeSnapshot, len(p.Members)),
		overrideGauge: p.OverrideGauge,
	}
	for i, m := range p.Members {
		snap.members[i] = slimeSnapshot{hp: m.HP, mp: m.MP, row: m.Row}
	}
	return snap
}

func (s partySnapshot) restore(p *party.Party) {
	p.OverrideGauge = s.overrideGauge
	for i, ms := range s.members {
		if i >= len(p.Members) {
			break
		}
		p.Members[i].HP = ms.hp
		p.Members[i].MP = ms.mp
		p.Members[i].Row = ms.row
		p.Members[i].ClampHP()
	}
}

// Game implements ebiten.Game and hosts top-level services and the scene manager.
type Game struct {
	inputCtrl       *input.Controller
	scenes          *scene.Manager
	explore         *ExploreScene
	registry        *assets.Registry
	party           *party.Party
	starterEssences []party.Essence
	enemyDB         *combat.EnemyDatabase
	overrides       []combat.SystemOverride
	essByID         map[string]party.Essence
	sprites         *ui.SpriteCache
	audio           audio.Player
	rng             *rand.Rand
}

// NewGame constructs the application, loads embedded data, and starts ExploreScene.
func NewGame() (*Game, error) {
	essData, err := gameassets.FS.ReadFile("data/essences.json")
	if err != nil {
		return nil, fmt.Errorf("read essences.json: %w", err)
	}
	essList, essByID, err := party.LoadEssences(bytes.NewReader(essData))
	if err != nil {
		return nil, fmt.Errorf("load essences: %w", err)
	}
	var starters []party.Essence
	for _, e := range essList {
		if e.Starter {
			starters = append(starters, e)
		}
	}

	enemyData, err := gameassets.FS.ReadFile("data/enemies.json")
	if err != nil {
		return nil, fmt.Errorf("read enemies.json: %w", err)
	}
	enemyDB, err := combat.LoadEnemies(bytes.NewReader(enemyData))
	if err != nil {
		return nil, fmt.Errorf("load enemies: %w", err)
	}

	ovrData, err := gameassets.FS.ReadFile("data/overrides.json")
	if err != nil {
		return nil, fmt.Errorf("read overrides.json: %w", err)
	}
	overrides, err := combat.LoadOverrides(bytes.NewReader(ovrData))
	if err != nil {
		return nil, fmt.Errorf("load overrides: %w", err)
	}

	seed := uint64(time.Now().UnixNano())
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))

	reg := assets.NewRegistry(gameassets.FS)
	audioSvc := audio.NewService(gameassets.FS)
	ctrl := input.NewController()
	mgr := scene.NewManager()

	g := &Game{
		inputCtrl:       ctrl,
		scenes:          mgr,
		registry:        reg,
		starterEssences: starters,
		enemyDB:         enemyDB,
		overrides:       overrides,
		essByID:         essByID,
		sprites:         ui.NewSpriteCache(reg),
		audio:           audioSvc,
		rng:             rng,
	}
	if err := g.initRun(); err != nil {
		return nil, err
	}
	mgr.Set(g.explore)
	return g, nil
}

func (g *Game) initRun() error {
	mapData, err := gameassets.FS.ReadFile("maps/stratum1_f1.json")
	if err != nil {
		return fmt.Errorf("read initial floor map: %w", err)
	}
	floor, err := dungeon.LoadFloor(bytes.NewReader(mapData))
	if err != nil {
		return fmt.Errorf("load initial floor: %w", err)
	}
	g.party = party.NewStarterParty(g.starterEssences)
	bus := events.NewBus()
	danger := dungeon.NewDangerMeter()
	g.explore = NewExploreScene(floor, g.registry, g.audio, g.inputCtrl, bus, g.party, danger, g.rng, g.startCombat)
	return nil
}

func (g *Game) restartRun(fromScene scene.Scene) {
	if err := g.initRun(); err != nil {
		// Fall back to healing and resetting the current exploration scene if reload fails.
		g.party.FullHeal()
		g.explore.ResetToStart()
	}
	g.scenes.Set(scene.NewExitTransition(g.scenes, fromScene, g.explore, 0.42))
}

func (g *Game) startCombat(backdrop *ebiten.Image, isFOE bool, foeID string) {
	var templates []combat.EnemyTemplate
	if isFOE {
		templates = []combat.EnemyTemplate{g.enemyDB.ByID["foe_root_stalker"]}
	} else {
		enc := g.enemyDB.Encounters[g.rng.IntN(len(g.enemyDB.Encounters))]
		for _, eid := range enc.Enemies {
			templates = append(templates, g.enemyDB.ByID[eid])
		}
	}

	snap := captureParty(g.party)
	cs := g.buildCombatScene(backdrop, templates, snap, isFOE, foeID)
	if g.audio != nil {
		if isFOE {
			g.audio.Play("encounter_foe")
		} else {
			g.audio.Play("encounter")
		}
	}
	g.scenes.Set(scene.NewEncounterTransition(g.scenes, g.explore, cs, isFOE, 0.55))
}

func (g *Game) buildCombatScene(
	backdrop *ebiten.Image,
	templates []combat.EnemyTemplate,
	snap partySnapshot,
	isFOE bool,
	foeID string,
) *CombatScene {
	eng := combat.NewEngine(g.rng, g.party, templates, g.overrides, g.essByID, isFOE, foeID)
	var cs *CombatScene
	cs = NewCombatScene(eng, backdrop, g.sprites, g.audio, g.inputCtrl, func(res CombatResult) {
		if res.Defeat {
			if res.RetryBattle {
				snap.restore(g.party)
				retryScene := g.buildCombatScene(backdrop, templates, snap, isFOE, foeID)
				if g.audio != nil {
					if isFOE {
						g.audio.Play("encounter_foe")
					} else {
						g.audio.Play("encounter")
					}
				}
				g.scenes.Set(scene.NewExitTransition(g.scenes, cs, retryScene, 0.42))
				return
			}
			g.restartRun(cs)
			return
		}

		g.explore.ApplyCombatResult(res)
		g.scenes.Set(scene.NewExitTransition(g.scenes, cs, g.explore, 0.42))
	})
	return cs
}

func (g *Game) Update() error {
	g.inputCtrl.Update()
	return g.scenes.Update(fixedDT)
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.scenes.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ui.ScreenWidth, ui.ScreenHeight
}
