// main.go
package main

import (
	"src/controller"
	"src/domain"
	"src/view"

	"github.com/gdamore/tcell/v2"
)

func main() {
	screen, err := tcell.NewScreen()
	if err != nil {
		panic(err)
	}
	if err := screen.Init(); err != nil {
		panic(err)
	}
	defer screen.Fini()
	gm := domain.NewGame()
	for {
		choice := view.DrawMenu(screen, gm)

		switch choice {
		case 2: // NEW GAME
			runGame(screen)
		case 3: // LOAD GAME

		case 4: // SCOREBOARD

		case 5: // EXIT GAME
			return
		}
	}
}

func runGame(screen tcell.Screen) {
	gameController := controller.NewGameController(screen)
	gameController.Start()
}
