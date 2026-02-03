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
	hsrMngr := datalayer.NewHighScoreManager()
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
				showHighScores(screen, hsrMngr)
			case 5: // EXIT
				return
			}

		} else if status == domain.GameOverState {
			err := hsrMngr.SaveFinalStats(gm)
			if err != nil {
				view.ShowMessage(screen, "Ошибка сохранения результата", style)
			}
			screen.Clear()
			view.ShowMessage(screen, "ПОТРАЧЕНО", style)

			gm.GoToMenu()

		} else if status == domain.EndGame {
			err := hsrMngr.SaveFinalStats(gm)
			if err != nil {
				view.ShowMessage(screen, "Ошибка сохранения результата", style)
			}
			screen.Clear()
			view.ShowMessage(screen, "ПОБЕДА", style)

			gm.GoToMenu()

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

func showHighScores(screen tcell.Screen, hsrMngr *datalayer.HighScoreManager) {
	stats, err := hsrMngr.GetTopStats(10)
	if err != nil {
		stats = []datalayer.StatsSave{}
	}

	hsView := view.NewHighScoresView(screen)
	hsView.DrawHighScores(stats)
	for {
		ev := screen.PollEvent()
		switch ev := ev.(type) {
		case *tcell.EventKey:
			if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyEnter {
				return
			}
		case *tcell.EventResize:
			screen.Sync()
			hsView.DrawHighScores(stats)
		}
	}
}
