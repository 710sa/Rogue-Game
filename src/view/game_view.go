package view

import (
	"src/domain"
	"time"

	"github.com/gdamore/tcell/v2"
)

type GameView struct {
	ShowInventory  bool
	CurrentMenu    string
	SelectedIndex  int
	MenuItems      []string
	OnItemSelected func(itemIndex int) bool // Коллбек для применения предмета
}

func NewGameView() *GameView {
	return &GameView{
		ShowInventory: false,
	}
}

func (gv *GameView) ShowMessage(screen tcell.Screen, msg string, style tcell.Style) {
	width, height := screen.Size()
	msgStyle := tcell.StyleDefault.Background(tcell.ColorBlack)
	for x := width/2 - len(msg)/2 - 2; x < width/2+len(msg)/2+2; x++ {
		screen.SetContent(x, height-3, ' ', nil, msgStyle)
	}
	drawText(screen, width/2-len(msg)/2, height-3, msg, style)
	screen.Show()
	time.Sleep(1500 * time.Millisecond)
}

func (gv *GameView) RenderLevel(level domain.Level, screen tcell.Screen) {
	screen.Clear()

	gv.renderMap(level, screen)
	gv.renderHUD(level.Player, screen)
	gv.DrawHints(screen, level)
	gv.DrawMenu(screen, level.Player)

	screen.Show()
}
