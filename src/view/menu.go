package view

import (
	"github.com/gdamore/tcell/v2"
)

func DrawMenu() {
	screen, style, err := CreateScreen()
	if err != nil {
		panic(err)
	}
	defer func() {
		screen.Fini()
	}()

	selectedIndx := 2
	nonSelectedStyle := style
	selectedStyle := tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorRed)
	menu := []string{
		"GAME  MENU",
		"",
		"NEW   GAME",
		"LOAD  GAME",
		"SCOREBOARD",
		"EXIT  GAME",
		"",
	}

	for {
		screen.Clear()
		width, height := screen.Size()
		DrawBorders(screen, 2, 2, width-2, height-2, style)
		for i, line := range menu {
			x := width/2 - len(line)/2
			y := height/2 - len(menu)/2 + i
			if i == selectedIndx {
				style = selectedStyle
			}
			DrawText(screen, x, y, line, style)
			style = nonSelectedStyle

		}

		screen.Show()
		event := screen.PollEvent()
		switch ev := event.(type) {
		case *tcell.EventKey:
			menuNavigation(&selectedIndx, *ev)

		case *tcell.EventResize:
			continue
		}
	}
}

func menuNavigation(selectedIndx *int, ev tcell.EventKey) {
	if ev.Key() == tcell.KeyEsc || ev.Key() == tcell.KeyCtrlC {
		return
	}
	if ev.Key() == tcell.KeyUp || (ev.Key() == tcell.KeyRune && (ev.Rune() == 'w' || ev.Rune() == 'W')) {
		if *selectedIndx > 2 {
			*selectedIndx--
		} else {
			*selectedIndx = 5
		}
	}
	if ev.Key() == tcell.KeyDown || (ev.Key() == tcell.KeyRune && (ev.Rune() == 's' || ev.Rune() == 'S')) {
		if *selectedIndx < 5 {
			*selectedIndx++
		} else {
			*selectedIndx = 2
		}
	}
	if ev.Key() == tcell.KeyEnter {
		switch *selectedIndx {
		case 2:
			return
		case 3:
			return
		case 4:
			return
		case 5:
			return
		}
	}
}
