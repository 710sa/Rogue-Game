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
	drawBorders(screen, 2, 2, width-2, height-15, style)
	for y := 0; y < len(level.RenderMap); y++ {
		i := 0
		for x := 0; x < len(level.RenderMap[y]); x++ {
			if level.Cheats {
				screen.SetContent(x+i+3, y+3, level.Cells[y][x].Symbol, nil, style)
			} else {
				screen.SetContent(x+i+3, y+3, level.RenderMap[y][x], nil, style)
			}
			i += 2
		}
	}
}

func (gv *GameView) renderHUD(l domain.Level, screen tcell.Screen) {
	width, height := screen.Size()
	player := l.Player
	style := tcell.StyleDefault
	weapon := ""
	sheathWeapon := ""
	var damage float32 = 0
	if player.CurrentWeapon != nil {
		weapon = player.CurrentWeapon.SubType
		damage = player.CurrentWeapon.Damage
	} else {
		weapon = ""
		damage = 0
	}
	if player.SheathWeapon != nil {
		sheathWeapon = player.SheathWeapon.SubType
	} else {
		sheathWeapon = ""
	}
	drawBorders(screen, 2, height-14, width-250, height-2, style)
	drawBorders(screen, width-249, height-14, width-2, height-2, style)

	stats := []string{
		"HP: " + fmt.Sprintf("%.f/%.f", player.CurrentHealth, player.MaxHealth),
		"Сила: " + fmt.Sprintf("%d", player.Strength),
		"Ловкость: " + fmt.Sprintf("%d", player.Agility),
		"Оружие в ножнах: " + fmt.Sprintf("%s", sheathWeapon),
		"Оружие в руках: " + fmt.Sprintf("%s", weapon),
		"Урон оружия: " + fmt.Sprintf("%.f", damage),
		"Золото: " + fmt.Sprintf("%.f", player.Gold),
		"Сложность на уровне: " + fmt.Sprintf("%s", l.CurrentСomplexity),
	}

	for i, stat := range stats {
		drawText(screen, 4, height-13+i, stat, tcell.StyleDefault)
	}

	c := 0
	for i := len(l.Messages) - 1; i >= 0; i-- {
		drawText(screen, width-247, height-13+c, l.Messages[i], tcell.StyleDefault)
		c++
	}
}

func (gv *GameView) DrawHints(screen tcell.Screen, l domain.Level) {
	style := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
	text := fmt.Sprintf("Оружие('H'):  %d  Еда('K'):  %d  Свитки('E'):  %d  Зелье('J'):  %d     HealthBoost: +%d  AgilityBoost: +%d  StrengthBoost: +%d            LEVEL: %d",
		len(l.Player.Backpack.Weapons),
		len(l.Player.Backpack.Food),
		len(l.Player.Backpack.Scrolls),
		len(l.Player.Backpack.Potions),
		l.Player.HealthBoosted,
		l.Player.AgilityBoosted,
		l.Player.StrengthBoosted,
		l.Num,
	)

	x1 := 3
	y := 1

	for i, ch := range text {
		screen.SetContent(x1+i, y, ch, nil, style)
	}
}
