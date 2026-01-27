// src/controller/game_controller.go
package controller

import (
	"src/domain"
	"src/view"

	"github.com/gdamore/tcell/v2"
)

type GameController struct {
	game   *domain.Game
	view   *view.GameView
	screen tcell.Screen
}

func NewGameController(screen tcell.Screen) *GameController {
	return &GameController{
		game:   domain.NewGame(),
		view:   view.NewGameView(),
		screen: screen,
	}
}

func (gc *GameController) Start() {
	for {
		gc.render()

		gc.handleInput()

		if gc.game.GetStatus() == domain.MenuState { //подумать потом
			break
		}

		if gc.game.GetStatus() == domain.EndLevel { //подумать потом
			gc.game.NewLevel()
		}

		if gc.game.GetStatus() == domain.EndGame { //подумать потом
			break
		}

		gc.game.MoveEnemy()

		// если перс умер конец игры добавить

	}
}

func (gc *GameController) render() {
	level := gc.game.GetCurrentLevel()
	gc.view.RenderLevel(level, gc.screen)
}

func (gc *GameController) handleInput() {
	ev := gc.screen.PollEvent()
	if ev == nil {
		return
	}

	switch ev := ev.(type) {
	case *tcell.EventKey:
		switch ev.Key() {
		case tcell.KeyEsc:
			gc.game.GoToMenu()
		case tcell.KeyRune:
			switch ev.Rune() {
			case 'w', 'W': //(x, y)
				gc.game.MovePlayer(0, -1)
			case 'a', 'A':
				gc.game.MovePlayer(-1, 0)
			case 's', 'S':
				gc.game.MovePlayer(0, 1)
			case 'd', 'D':
				gc.game.MovePlayer(1, 0)
			case 'h', 'H':
				gc.view.ShowItems(gc.game.GetCurrentLevel(), gc.screen)
			case 'j', 'J':
				//TODO potion usage
			case 'k', 'K':
				//TODO food usage
			case 'e', 'E':
				//TODO scroll usage

			}
		}
	}
}
