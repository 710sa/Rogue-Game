package view

import (
	"fmt"
	"src/domain"

	"github.com/gdamore/tcell/v2"
)

func drawBorders(scr tcell.Screen, x1, y1, x2, y2 int, style tcell.Style) {
	scr.SetContent(x1, y1, tcell.RuneULCorner, nil, style)
	scr.SetContent(x2, y1, tcell.RuneURCorner, nil, style)
	scr.SetContent(x1, y2, tcell.RuneLLCorner, nil, style)
	scr.SetContent(x2, y2, tcell.RuneLRCorner, nil, style)

	for i := x1 + 1; i < x2; i++ {
		scr.SetContent(i, y1, tcell.RuneHLine, nil, style)
		scr.SetContent(i, y2, tcell.RuneHLine, nil, style)
	}
	for j := y1 + 1; j < y2; j++ {
		scr.SetContent(x1, j, tcell.RuneVLine, nil, style)
		scr.SetContent(x2, j, tcell.RuneVLine, nil, style)
	}
}

func drawText(scr tcell.Screen, x, y int, text string, style tcell.Style) {
	for i, letter := range text {
		scr.SetContent(x+i, y, letter, nil, style)
	}
}

func (gv *GameView) renderMap(level domain.Level, screen tcell.Screen) {
	style := tcell.StyleDefault
	width, height := screen.Size()
	drawBorders(screen, 2, 2, width-2, height-8, style)
	for y := 0; y < len(level.Cells); y++ {
		i := 0
		for x := 0; x < len(level.Cells[y]); x++ {
			//style := gv.getStyleForCell(gameMap[y][x])
			screen.SetContent(x+i+3, y+3, level.Cells[y][x].Symbol, nil, style)
			i += 2
		}
	}
}

// func (gv *GameView) getStyleForCell(cell rune) tcell.Style {
// 	switch cell {
// 	case '#': // стены
// 		return tcell.StyleDefault.Foreground(tcell.ColorGray)
// 	case '.': // пол
// 		return tcell.StyleDefault.Foreground(tcell.ColorWhite)
// 	default: // другие символы
// 		return tcell.StyleDefault.Foreground(tcell.ColorWhite)
// 	}
// }

func (gv *GameView) renderHUD(player *domain.Player, screen tcell.Screen) {
	width, height := screen.Size()
	style := tcell.StyleDefault
	drawBorders(screen, 2, height-7, width-2, height-1, style)

	stats := []string{
		"HP: " + fmt.Sprintf("%d/%d", player.CurrentHealth, player.MaxHealth),
		"Сила: " + fmt.Sprintf("%d", player.Strength),
		"Ловкость: " + fmt.Sprintf("%d", player.Agility),
		"Золото: " + fmt.Sprintf("%d", player.Gold),
	}

	for i, stat := range stats {
		drawText(screen, 4, height-6+i, stat, tcell.StyleDefault)
	}
}

func (gv *GameView) ShowItems(l domain.Level, screen tcell.Screen) {
	_, height := screen.Size()
	str := ""
	for i, el := range l.Player.Backpack.Food {
		str += fmt.Sprintf(str, i, el.SubType)
	}
	drawText(screen, 30, height-6+1, str, tcell.StyleDefault)
}
