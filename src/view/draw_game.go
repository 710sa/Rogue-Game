package view

//"github.com/gdamore/tcell/v2"

func DrawGame() {
	screen, style, err := CreateScreen()
	if err != nil {
		panic(err)
	}
	defer func() {
		screen.Fini()
	}()
	for {
		screen.Clear()
		width, height := screen.Size()
		DrawBorders(screen, 2, 2, width-2, height-2, style)
	}
}
