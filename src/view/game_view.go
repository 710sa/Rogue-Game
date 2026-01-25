// src/view/game_view.go
package view

import (
	"src/domain"

	"github.com/gdamore/tcell/v2"
)

type GameView struct{}

func NewGameView() *GameView {
	return &GameView{}
}

func (gv *GameView) RenderLevel(level domain.Level, screen tcell.Screen) {
	screen.Clear()

	gv.renderMap(level.Map, screen)

	gv.renderHUD(level.Player, screen)

	screen.Show()
}
