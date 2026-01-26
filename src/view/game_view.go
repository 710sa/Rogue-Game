// src/view/game_view.go
package view

import (
	"src/domain"

	"github.com/gdamore/tcell/v2"
)

type GameView struct {
	ShowInventary bool
}

func NewGameView() *GameView {
	return &GameView{
		ShowInventary: false,
	}
}

func (gv *GameView) RenderLevel(level domain.Level, screen tcell.Screen) {
	screen.Clear()

	gv.renderMap(level, screen)

	gv.renderHUD(level.Player, level.Num, screen)

	screen.Show()
}
