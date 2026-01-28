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
			screen.SetContent(x+i+3, y+3, level.Cells[y][x].Symbol, nil, style)
			i += 2
		}
	}
}

func (gv *GameView) renderHUD(player *domain.Player, screen tcell.Screen) {
	width, height := screen.Size()
	style := tcell.StyleDefault
	weapon := ""
	if player.CurrentWeapon != nil {
		weapon = player.CurrentWeapon.SubType
	}
	drawBorders(screen, 2, height-10, width-2, height-1, style)

	stats := []string{
		"HP: " + fmt.Sprintf("%.f/%.f", player.CurrentHealth, player.MaxHealth),
		"Сила: " + fmt.Sprintf("%d", player.Strength),
		"Ловкость: " + fmt.Sprintf("%d", player.Agility),
		"Оружие: " + fmt.Sprintf("%s", weapon),
		"Золото: " + fmt.Sprintf("%.f", player.Gold),
	}

	for i, stat := range stats {
		drawText(screen, 4, height-6+i, stat, tcell.StyleDefault)
	}
}

func (gv *GameView) DrawHints(screen tcell.Screen, l domain.Level) {
	text := fmt.Sprintf("W:%d F:%d S:%d P:%d",
		len(l.Player.Backpack.Weapons),
		len(l.Player.Backpack.Food),
		len(l.Player.Backpack.Scrolls),
		len(l.Player.Backpack.Potions))
	hints := "'E' - Свитки  'H' - Оружие  'J' - Зелье  'K' - Еда"

	x1 := 3
	x2 := 87
	y := 1

	for i, ch := range text {
		screen.SetContent(x1+i, y, ch, nil, tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack))
	}
	for i, ch := range hints {
		screen.SetContent(x2+i, y, ch, nil, tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack))
	}
}

func (gv *GameView) UpdateScreen(screen tcell.Screen) {
	screen.Show()
}
