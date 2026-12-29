package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"slime-knight-adv/internal/app"
	"slime-knight-adv/internal/ui"
)

func main() {
	game, err := app.NewGame()
	if err != nil {
		log.Fatalf("failed to initialize game: %v", err)
	}

	ebiten.SetWindowSize(ui.ScreenWidth*2, ui.ScreenHeight*2)
	ebiten.SetWindowTitle("Slime Knight Adventure")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
