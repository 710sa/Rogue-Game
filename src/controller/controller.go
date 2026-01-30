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

func NewGameController(screen tcell.Screen, game *domain.Game) *GameController {
	return &GameController{
		game:   game,
		view:   view.NewGameView(),
		screen: screen,
	}
}

func (gc *GameController) Start() {
	for {
		gc.render()

		gc.handleInput()

		if gc.game.GetStatus() == domain.PausedState {
			return
		}

		if gc.game.GetStatus() == domain.MenuState { //подумать потом
			break
		}

		if gc.game.GetStatus() == domain.EndLevel { //подумать потом
			gc.game.NewLevel()
		}

		if gc.game.GetStatus() == domain.EndGame { //подумать потом
			break
		}

		if level := gc.game.GetCurrentLevel(); level.Player.CurrentHealth <= 0 { //переделать
			break
		}
		//gc.game.MoveEnemy()

		// если перс умер конец игры добавить

	}
}

func (gc *GameController) render() {
	gc.game.CreateRenderMap()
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
		if gc.view.ShowInventory {
			handled := gc.view.HandleMenuInput(ev, gc.game.GetPlayer())
			if handled {
				gc.render()
				return
			}

		}
		switch ev.Key() {
		case tcell.KeyEsc:
			gc.game.GoToPausedMenu()
		case tcell.KeyRune:
			switch ev.Rune() {
			case 'w', 'W': //(x, y)
				gc.game.MovePlayer(0, -1)
				gc.game.MoveEnemy()
			case 'a', 'A':
				gc.game.MovePlayer(-1, 0)
				gc.game.MoveEnemy()
			case 's', 'S':
				gc.game.MovePlayer(0, 1)
				gc.game.MoveEnemy()
			case 'd', 'D':
				gc.game.MovePlayer(1, 0)
				gc.game.MoveEnemy()
			case 'h', 'H':
				if gc.view.CurrentMenu != "weapon" {
					gc.view.ShowWeaponMenu(gc.screen, gc.game.GetPlayer())
				} else {
					gc.view.ShowInventory = false
					gc.view.CurrentMenu = ""
				}
			case 'j', 'J':
				if gc.view.CurrentMenu != "potion" {
					gc.view.ShowPotionMenu(gc.screen, gc.game.GetPlayer())
				} else {
					gc.view.ShowInventory = false
					gc.view.CurrentMenu = ""
				}
			case 'k', 'K':
				if gc.view.CurrentMenu != "food" {
					gc.view.ShowFoodMenu(gc.screen, gc.game.GetPlayer())
				} else {
					gc.view.ShowInventory = false
					gc.view.CurrentMenu = ""
				}
			case 'e', 'E':
				if gc.view.CurrentMenu != "scroll" {
					gc.view.ShowScrollMenu(gc.screen, gc.game.GetPlayer())
				} else {
					gc.view.ShowInventory = false
					gc.view.CurrentMenu = ""
				}
			case 'c', 'C':
				player := gc.game.GetPlayer()
				if player.CurrentWeapon != nil && player.SheathWeapon == nil {
					player.SheathWeapon = player.CurrentWeapon
					player.CurrentWeapon = nil
				} else if player.SheathWeapon != nil && player.CurrentWeapon == nil {
					player.CurrentWeapon = player.SheathWeapon
					player.SheathWeapon = nil
				}
			case 'm', 'M':
				gc.game.OnOffCheats()
			}
		}
	}
}
