package view

import (
	"fmt"
	"src/datalayer"

	"github.com/gdamore/tcell/v2"
)

type HighScoresView struct {
	screen tcell.Screen
}

func NewHighScoresView(screen tcell.Screen) *HighScoresView {
	return &HighScoresView{
		screen: screen,
	}
}

func (v *HighScoresView) DrawHighScores(stats []datalayer.StatsSave) {
	v.screen.Clear()
	style := tcell.StyleDefault.Foreground(tcell.ColorGreen).Background(tcell.ColorBlack)
	width, height := v.screen.Size()

	title := "ТАБЛИЦА РЕКОРДОВ"
	titleX := (width - len(title)) / 2
	v.drawText(titleX, 2, title, style)
	v.drawTable(stats, width, height)
	hint := "Нажмите ESC для возврата в меню"
	hintX := (width - len(hint)) / 2
	v.drawText(hintX, height-2, hint, style)

	v.screen.Show()
}

func (v *HighScoresView) drawTable(stats []datalayer.StatsSave, width, height int) {
	startY := 5
	maxRows := height - startY - 3
	style := tcell.StyleDefault.Foreground(tcell.ColorGreen)
	headers := []string{"Gold", "Level", "Frags", "Eats", "Drink", "Read", "PHits", "EHits", "Steps"}
	colWidths := []int{12, 12, 10, 8, 8, 8, 8, 8, 8, 8}
	colheader := []int{12, 10, 8, 8, 8, 8, 8, 8, 0, 0}
	x := 10
	for i, header := range headers {
		v.drawText(x, startY, header, style)
		x += colheader[i]
	}

	v.drawLine(startY+1, width)

	for i, stat := range stats {
		if i >= maxRows {
			break
		}

		rowY := startY + 2 + i
		place := fmt.Sprintf("%d.", i+1)
		v.drawText(4, rowY, place, style)
		x = 10
		v.drawText(x, rowY, fmt.Sprintf("%10.0f", stat.Gold), tcell.StyleDefault.Foreground(tcell.ColorGold))
		x += colWidths[1]
		v.drawText(x, rowY, fmt.Sprintf("%8d", stat.MaxLevel), style)
		x += colWidths[2]
		v.drawText(x, rowY, fmt.Sprintf("%6d", stat.Frags), style)
		x += colWidths[3]
		v.drawText(x, rowY, fmt.Sprintf("%6d", stat.FoodUseCount), style)
		x += colWidths[4]
		v.drawText(x, rowY, fmt.Sprintf("%6d", stat.PotionsUseCount), style)
		x += colWidths[5]
		v.drawText(x, rowY, fmt.Sprintf("%6d", stat.ScrollUseCount), style)
		x += colWidths[6]
		v.drawText(x, rowY, fmt.Sprintf("%6d", stat.PlayerHitsCount), style)
		x += colWidths[7]
		v.drawText(x, rowY, fmt.Sprintf("%6d", stat.EnemyHitsCount), style)
		x += colWidths[8]
		v.drawText(x, rowY, fmt.Sprintf("%8d", stat.StepsCount), style)
	}
}

func (v *HighScoresView) drawLine(y, width int) {
	for x := 2; x < width-2; x++ {
		v.screen.SetContent(x, y, '─', nil, tcell.StyleDefault)
	}
}

func (v *HighScoresView) drawText(x, y int, text string, style tcell.Style) {
	for i, ch := range text {
		v.screen.SetContent(x+i, y, ch, nil, style)
	}
}
