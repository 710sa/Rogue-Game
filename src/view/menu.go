package view

import (
	"fmt"
	"src/domain"

	"github.com/gdamore/tcell/v2"
)

func PausedMenu(screen tcell.Screen, gm *domain.Game) int {
	style := tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorGreen)
	screen.SetStyle(style)

	selectedIndx := 2
	menu := []string{
		"   PAUSED   ",
		"",
		"  CONTINUE  ",
		" SAVE  GAME ",
		" LOAD  GAME ",
		"EXIT TO MENU",
		"",
	}
	for {
		screen.Clear()
		width, height := screen.Size()
		drawBorders(screen, 2, 2, width-2, height-2, style)
		for i, line := range menu {
			x := width/2 - len(line)/2
			y := height/2 - len(menu)/2 + i

			currentStyle := style
			if i == selectedIndx {
				currentStyle = tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorRed)
			}
			drawText(screen, x, y, line, currentStyle)
		}

		screen.Show()
		event := screen.PollEvent()
		switch ev := event.(type) {
		case *tcell.EventKey:
			if ev.Key() == tcell.KeyEnter {
				return selectedIndx
			}
			menuNavigation(&selectedIndx, *ev, domain.PauseMenu)
		}
	}
}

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

	for {
		screen.Clear()
		width, height := screen.Size()
		drawBorders(screen, 2, 2, width-2, height-2, style)
		for i, line := range menu {
			x := width/2 - len(line)/2
			y := height/2 - len(menu)/2 + i

			currentStyle := style
			if i == selectedIndx {
				currentStyle = tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorRed)
			}
			drawText(screen, x, y, line, currentStyle)
		}

		screen.Show()
		event := screen.PollEvent()
		switch ev := event.(type) {
		case *tcell.EventKey:
			if ev.Key() == tcell.KeyEnter {
				return selectedIndx
			}
			menuNavigation(&selectedIndx, *ev, domain.MainMenu)
		}
	}
}

func (gv *GameView) drawItemMenu(
	items []interface{},
	screen tcell.Screen,
	startX, startY int,
	title string,
	valuePrefix string,
	getName func(interface{}) string,
	getValue func(interface{}) float32,
) {
	cellWidth := 20
	cellHeight := 2

	drawText(screen, startX+2, startY, title,
		tcell.StyleDefault.Foreground(tcell.ColorYellow).Background(tcell.ColorBlack))

	maxItems := 9
	if len(items) > maxItems {
		items = items[:maxItems]
	}

	for i := 0; i < len(items); i++ {
		gridX := i % 3
		gridY := i / 3

		x := startX + 2 + (gridX * cellWidth)
		y := startY + 2 + (gridY * cellHeight)

		selected := i == gv.SelectedIndex

		textColor := tcell.ColorGreen
		valueColor := tcell.ColorGreen
		if selected {
			textColor = tcell.ColorRed
			valueColor = tcell.ColorDarkRed
		}

		itemName := getName(items[i])
		itemText := fmt.Sprintf("%d. %s", i+1, itemName)
		drawText(screen, x, y, itemText,
			tcell.StyleDefault.Foreground(textColor))

		itemValue := getValue(items[i])
		valueText := fmt.Sprintf("(%s%.f)", valuePrefix, itemValue)
		drawText(screen, x, y+1, valueText,
			tcell.StyleDefault.Foreground(valueColor))
	}

	for i := len(items); i < maxItems; i++ {
		gridX := i % 3
		gridY := i / 3
		x := startX + 2 + (gridX * cellWidth)
		y := startY + 2 + (gridY * cellHeight)

		drawText(screen, x, y, "-пусто-",
			tcell.StyleDefault.Foreground(tcell.ColorGray).Background(tcell.ColorBlack))
	}
}

func menuNavigation(selectedIndx *int, ev tcell.EventKey, menuType int) {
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

func getFoodName(item interface{}) string {
	return item.(domain.Food).SubType
}

func getFoodValue(item interface{}) float32 {
	return item.(domain.Food).HealthBoost
}

func getWeaponName(item interface{}) string {
	return item.(domain.Weapon).SubType
}

func getWeaponValue(item interface{}) float32 {
	return item.(domain.Weapon).Damage
}

func getPotionName(item interface{}) string {
	return item.(domain.Potion).SubType
}

func getPotionValue(item interface{}) float32 {
	return item.(domain.Potion).Boost
}

func getScrollName(item interface{}) string {
	return item.(domain.Scroll).SubType
}

func getScrollValue(item interface{}) float32 {
	return item.(domain.Scroll).Boost
}

func (gv *GameView) ShowFoodMenu(screen tcell.Screen, player *domain.Player) {
	if len(player.Backpack.Food) == 0 {
		gv.ShowMessage(screen, "Нет еды в рюкзаке", tcell.StyleDefault)
		return
	}
	gv.CurrentMenu = "food"
	gv.SelectedIndex = 0
	gv.ShowInventory = true
}

func (gv *GameView) ShowWeaponMenu(screen tcell.Screen, player *domain.Player) {
	if len(player.Backpack.Weapons) == 0 {
		gv.ShowMessage(screen, "Нет оружия в рюкзаке", tcell.StyleDefault)
		return
	}
	gv.CurrentMenu = "weapon"
	gv.SelectedIndex = 0
	gv.ShowInventory = true
}

func (gv *GameView) ShowPotionMenu(screen tcell.Screen, player *domain.Player) {
	if len(player.Backpack.Potions) == 0 {
		gv.ShowMessage(screen, "Нет зелья в рюкзаке", tcell.StyleDefault)
		return
	}
	gv.CurrentMenu = "potion"
	gv.SelectedIndex = 0
	gv.ShowInventory = true
}

func (gv *GameView) ShowScrollMenu(screen tcell.Screen, player *domain.Player) {
	if len(player.Backpack.Scrolls) == 0 {
		gv.ShowMessage(screen, "Нет свитков в рюкзаке", tcell.StyleDefault)
		return
	}
	gv.CurrentMenu = "scroll"
	gv.SelectedIndex = 0
	gv.ShowInventory = true
}

func (gv *GameView) DrawMenu(screen tcell.Screen, player *domain.Player) {
	if !gv.ShowInventory {
		return
	}

	width, height := screen.Size()
	startX := width - 60
	startY := height - 9
	menuStyle := tcell.StyleDefault.Background(tcell.ColorBlack)
	for x := startX; x < width-3; x++ {
		for y := startY; y < height-1; y++ {
			screen.SetContent(x, y, ' ', nil, menuStyle)
		}
	}

	switch gv.CurrentMenu {
	case "food":
		items := make([]interface{}, len(player.Backpack.Food))
		for i, food := range player.Backpack.Food {
			items[i] = food
		}
		gv.drawItemMenu(items, screen, startX, startY,
			"Выбери еду", "+", getFoodName, getFoodValue)

	case "weapon":
		items := make([]interface{}, len(player.Backpack.Weapons))
		for i, weapon := range player.Backpack.Weapons {
			items[i] = weapon
		}
		gv.drawItemMenu(items, screen, startX, startY,
			"Выбери оружие", "", getWeaponName, getWeaponValue)

	case "potion":
		items := make([]interface{}, len(player.Backpack.Potions))
		for i, potion := range player.Backpack.Potions {
			items[i] = potion
		}
		gv.drawItemMenu(items, screen, startX, startY,
			"Выбери зелье", "+", getPotionName, getPotionValue)

	case "scroll":
		items := make([]interface{}, len(player.Backpack.Scrolls))
		for i, scroll := range player.Backpack.Scrolls {
			items[i] = scroll
		}
		gv.drawItemMenu(items, screen, startX, startY,
			"Выбери свиток", "+", getScrollName, getScrollValue)
	}

}
