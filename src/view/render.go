package view

import (
	"github.com/gdamore/tcell/v2"
)

func DrawMenu() {
	screen, err := tcell.NewScreen()
	if err != nil {
		panic(err)
	}
	if err = screen.Init(); err != nil {
		panic(err)
	}
	defer func() {
		screen.Fini()
	}()

	screen.Clear()

	style := tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorGreen)
	screen.SetStyle(style)

}

func drawBorders(scr tcell.Screen, x1, y1, x2, y2 int, style tcell.Style) {
	scr.SetContent(x1, y1, tcell.RuneULCorner, nil, style)
	scr.SetContent(x2, y1, tcell.RuneURCorner, nil, style)
	scr.SetContent(x1, y2, tcell.RuneLLCorner, nil, style)
	scr.SetContent(x2, y2, tcell.RuneLRCorner, nil, style)

	for i := x1 + 1; i < x2; i++ {
		scr.SetContent(i, y1, tcell.RuneHLine, nil, style)
		scr.SetContent(i, y2, tcell.RuneHLine, nil, style)
	}

}
