// main.go
package main

import (
	"src/controller"
	"src/datalayer"
	"src/domain"
	"src/view"

	"github.com/gdamore/tcell/v2"
)

func main() {
	style := tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorGreen)
	svMngr := datalayer.NewSaveManager()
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
		status := gm.GetStatus()
		if status == domain.MenuState {
			choice := view.DrawMenu(screen, gm)
			switch choice {
			case 2: // NEW GAME
				gm = domain.NewGame()
				gm.ContinueGame()
				runGame(screen, gm)
			case 3: // LOAD GAME
				svgm, err := svMngr.LoadGame("savegame.json")
				if err != nil {
					view.ShowMessage(screen, "Нет файла сохранения", style)
				} else {
					view.ShowMessage(screen, "Успешная загрузка", style)
					gm = svgm
				}
			case 4: // SCOREBOARD
				continue
			case 5: // EXIT
				return
			}

		} else if status == domain.PausedState {
			pauseChoice := view.PausedMenu(screen, gm)
			switch pauseChoice {
			case 2: // CONTINUE
				runGame(screen, gm)
			case 3: // SAVE GAME
				err := svMngr.SaveGame(gm, "savegame.json")
				if err != nil {
					view.ShowMessage(screen, "Не удалось сохранить игру", style)
				} else {
					view.ShowMessage(screen, "Игра сохранена", style)
				}

			case 4: // LOAD GAME
				svgm, err := svMngr.LoadGame("savegame.json")
				if err != nil {
					view.ShowMessage(screen, "Нет файла сохранения", style)
				} else {
					view.ShowMessage(screen, "Успешная загрузка", style)
					gm = svgm
					if len(gm.Level.Items) == 0 {
						runGame(screen, gm)
					}
				}
			case 5: // EXIT TO MENU
				gm.GoToMenu()
			}
		} else if status == domain.PlayingState {
			runGame(screen, gm)
		}
	}
}

func runGame(screen tcell.Screen, gm *domain.Game) {
	if gm.GetStatus() != domain.PlayingState {
		gm.ContinueGame()
	}
	gameController := controller.NewGameController(screen, gm)
	gameController.Start()
}
