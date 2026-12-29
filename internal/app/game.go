package app

import (
	"bytes"
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	gameassets "slime-knight-adv/assets"
	"slime-knight-adv/internal/assets"
	"slime-knight-adv/internal/audio"
	"slime-knight-adv/internal/dungeon"
	"slime-knight-adv/internal/events"
	"slime-knight-adv/internal/input"
	"slime-knight-adv/internal/scene"
	"slime-knight-adv/internal/ui"
)

const fixedDT = 1.0 / 60.0

// Game implements ebiten.Game and hosts top-level services and the scene manager.
type Game struct {
	inputCtrl *input.Controller
	scenes    *scene.Manager
}

// NewGame constructs the application, loads the initial dungeon floor, and starts ExploreScene.
func NewGame() (*Game, error) {
	data, err := gameassets.FS.ReadFile("maps/stratum1_f1.json")
	if err != nil {
		return nil, fmt.Errorf("read initial floor map: %w", err)
	}
	floor, err := dungeon.LoadFloor(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("load initial floor: %w", err)
	}

	reg := assets.NewRegistry(gameassets.FS)
	audioSvc := audio.NewService(gameassets.FS)
	ctrl := input.NewController()
	bus := events.NewBus()
	mgr := scene.NewManager()
	mgr.Set(NewExploreScene(floor, reg, audioSvc, ctrl, bus))

	return &Game{
		inputCtrl: ctrl,
		scenes:    mgr,
	}, nil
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
