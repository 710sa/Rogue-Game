package view

import (
	"src/domain"

	"github.com/gdamore/tcell/v2"
)


func DrawMenu(screen tcell.Screen, gm *domain.Game) int {
	style := tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorGreen)
	screen.SetStyle(style)

	selectedIndx := 2
	menu := []string{
		"GAME  MENU",
		"",
		"NEW   GAME",
		"LOAD  GAME",
		"SCOREBOARD",
		"EXIT  GAME",
		"",
	}

	pausedMenu := []string{
		"  PAUSED  ",
		"",
		" CONTINUE ",
		"LOAD  GAME",
		"SCOREBOARD",
		"EXIT  GAME",
		"",
	}
	for {
		screen.Clear()
		width, height := screen.Size()
		drawBorders(screen, 2, 2, width-2, height-2, style)
		if gm.GetStatus() == domain.PausedState {
			for i, line := range pausedMenu {
				x := width/2 - len(line)/2
				y := height/2 - len(menu)/2 + i

				currentStyle := style
				if i == selectedIndx {
					currentStyle = tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorRed)
				}
				drawText(screen, x, y, line, currentStyle)
			}
		} else {	

			for i, line := range menu {
				x := width/2 - len(line)/2
				y := height/2 - len(menu)/2 + i

				currentStyle := style
				if i == selectedIndx {
					currentStyle = tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorRed)
				}
				drawText(screen, x, y, line, currentStyle)
			}
		}

		screen.Show()
		event := screen.PollEvent()
		switch ev := event.(type) {
		case *tcell.EventKey:
			if ev.Key() == tcell.KeyEnter {
				return selectedIndx
			}
			menuNavigation(&selectedIndx, *ev)

			// case *tcell.EventResize:
			// 	continue
		}
	}
}

func menuNavigation(selectedIndx *int, ev tcell.EventKey) {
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
}
