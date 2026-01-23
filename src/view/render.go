package view

import (
	"github.com/gdamore/tcell/v2"
)

func CreateScreen() (tcell.Screen, tcell.Style, error) {
	style := tcell.StyleDefault
	screen, err := tcell.NewScreen()
	if err == nil {
		err = screen.Init()
	}
	if err == nil {
		style = tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorGreen)
		screen.SetStyle(style)
	}

	return screen, style, err
}

func DrawBorders(scr tcell.Screen, x1, y1, x2, y2 int, style tcell.Style) {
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

func DrawText(scr tcell.Screen, x, y int, text string, style tcell.Style) {
	for i, letter := range text {
		scr.SetContent(x+i, y, letter, nil, style)
	}
}
