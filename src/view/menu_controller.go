package view

import (
	"src/domain"
	"time"

	"github.com/gdamore/tcell/v2"
)

func (gv *GameView) selectItem(index int, player *domain.Player) bool {
	var itemCount int
	switch gv.CurrentMenu {
	case "food":
		itemCount = len(player.Backpack.Food)
	case "weapon":
		itemCount = len(player.Backpack.Weapons)
	case "potion":
		itemCount = len(player.Backpack.Potions)
	case "scroll":
		itemCount = len(player.Backpack.Scrolls)
	default:
		return false
	}

	if itemCount > 9 {
		itemCount = 9
	}

	if index < 0 || index >= itemCount {
		return false
	}

	gv.SelectedIndex = index
	return gv.applySelectedItem(player)
}

func (gv *GameView) HandleMenuInput(event *tcell.EventKey, player *domain.Player) bool {
	if !gv.ShowInventory {
		return false
	}

	switch event.Key() {
	case tcell.KeyEscape:
		gv.ShowInventory = false
		return true

	case tcell.KeyEnter:
		return gv.applySelectedItem(player)

	case tcell.KeyUp:
		gv.moveSelection(-3, player)
		return true

	case tcell.KeyDown:
		gv.moveSelection(3, player)
		return true

	case tcell.KeyLeft:
		gv.moveSelection(-1, player)
		return true

	case tcell.KeyRight:
		gv.moveSelection(1, player)
		return true

	case tcell.KeyRune:
		switch event.Rune() {
		case '1':
			return gv.selectItem(0, player)
		case '2':
			return gv.selectItem(1, player)
		case '3':
		case '4':
			return gv.selectItem(3, player)
		case '5':
			return gv.selectItem(4, player)
		case '6':
			return gv.selectItem(5, player)
		case '7':
			return gv.selectItem(6, player)
		case '8':
			return gv.selectItem(7, player)
		case '9':
			return gv.selectItem(8, player)
		}
	}

	return false
}

func (gv *GameView) moveSelection(delta int, player *domain.Player) {
	itemCount := gv.getCurrentItemCount(player)
	if itemCount == 0 {
		return
	}

	newIndex := gv.SelectedIndex + delta
	if newIndex < 0 {
		newIndex = 0
	} else if newIndex >= itemCount {
		newIndex = itemCount - 1
	}

	gv.SelectedIndex = newIndex
}

func (gv *GameView) getCurrentItemCount(player *domain.Player) int {
	if player == nil {
		return 0
	}

	switch gv.CurrentMenu {
	case "food":
		count := len(player.Backpack.Food)
		if count > 9 {
			return 9
		}
		return count
	case "weapon":
		count := len(player.Backpack.Weapons)
		if count > 9 {
			return 9
		}
		return count
	case "potion":
		count := len(player.Backpack.Potions)
		if count > 9 {
			return 9
		}
		return count
	case "scroll":
		count := len(player.Backpack.Scrolls)
		if count > 9 {
			return 9
		}
		return count
	default:
		return 0
	}
}

func (gv *GameView) applySelectedItem(player *domain.Player) bool {
	item, ok := gv.getSelectedItem(player)
	if !ok {
		return false
	}

	switch gv.CurrentMenu {
	case "food":
		return gv.applyFood(item.(domain.Food), player)
	case "weapon":
		return gv.applyWeapon(item.(domain.Weapon), player)
	case "potion":
		return gv.applyPotion(item.(domain.Potion), player)
	case "scroll":
		return gv.applyScroll(item.(domain.Scroll), player)
	}

	return false
}

func (gv *GameView) getSelectedItem(player *domain.Player) (interface{}, bool) {
	switch gv.CurrentMenu {
	case "food":
		if gv.SelectedIndex < len(player.Backpack.Food) {
			return player.Backpack.Food[gv.SelectedIndex], true
		}
	case "weapon":
		if gv.SelectedIndex < len(player.Backpack.Weapons) {
			return player.Backpack.Weapons[gv.SelectedIndex], true
		}
	case "potion":
		if gv.SelectedIndex < len(player.Backpack.Potions) {
			return player.Backpack.Potions[gv.SelectedIndex], true
		}
	case "scroll":
		if gv.SelectedIndex < len(player.Backpack.Scrolls) {
			return player.Backpack.Scrolls[gv.SelectedIndex], true
		}
	}
	return nil, false
}

func (gv *GameView) applyFood(food domain.Food, player *domain.Player) bool {
	if player.CurrentHealth != player.MaxHealth {
		player.CurrentHealth += float32(food.HealthBoost)
		if player.CurrentHealth > player.MaxHealth {
			player.CurrentHealth = player.MaxHealth
		}
		player.Stats.FoodUseCount++
		gv.removeFoodFromBackpack(player, gv.SelectedIndex)
		gv.ShowInventory = false
	}

	return true
}

func (gv *GameView) applyWeapon(weapon domain.Weapon, player *domain.Player) bool {
	if player.SheathWeapon != nil {
		player.Backpack.Weapons = append(player.Backpack.Weapons, *player.SheathWeapon)
		player.SheathWeapon = &weapon
	} else if player.CurrentWeapon != nil {
		player.Backpack.Weapons = append(player.Backpack.Weapons, *player.CurrentWeapon)
		player.CurrentWeapon = &weapon
	} else {
		player.SheathWeapon = &weapon
	}
	gv.removeWeaponFromBackpack(player, gv.SelectedIndex)

	gv.ShowInventory = false

	return true
}

func (gv *GameView) applyPotion(potion domain.Potion, player *domain.Player) bool {
	switch potion.SubType {
	case domain.PotionHealth:
		player.Stats.PotionsUseCount++
		player.CurrentHealth += potion.Boost
		player.MaxHealth += potion.Boost
		gv.removePotionFromBackpack(player, gv.SelectedIndex)
		gv.ShowInventory = false
		player.HealthBoosted += int(potion.Boost)
		go func() {
			time.Sleep(time.Duration(potion.Duration) * time.Second)
			player.MaxHealth -= potion.Boost
			if player.CurrentHealth-potion.Boost < 1 {
				player.CurrentHealth = 1
			} else {
				player.CurrentHealth -= potion.Boost
			}
			player.HealthBoosted = 0
		}()

	case domain.PotionAgility:
		player.Stats.PotionsUseCount++
		player.Agility += int(potion.Boost)
		player.AgilityBoosted += int(potion.Boost)
		gv.removePotionFromBackpack(player, gv.SelectedIndex)
		gv.ShowInventory = false
		go func() {
			time.Sleep(time.Duration(potion.Duration) * time.Second)
			player.Agility -= int(potion.Boost)
			player.AgilityBoosted = 0
		}()

	case domain.PotionStrength:
		player.Stats.PotionsUseCount++
		player.Strength += int(potion.Boost)
		gv.removePotionFromBackpack(player, gv.SelectedIndex)
		gv.ShowInventory = false
		player.StrengthBoosted += int(potion.Boost)
		go func() {
			time.Sleep(time.Duration(potion.Duration) * time.Second)
			player.Strength -= int(potion.Boost)
			player.StrengthBoosted = 0
		}()

	}

	return true
}

func (gv *GameView) applyScroll(scroll domain.Scroll, player *domain.Player) bool {
	switch scroll.SubType {
	case domain.ScrollHealth:
		player.Stats.ScrollUseCount++
		player.MaxHealth += scroll.Boost
	case domain.ScrollAgility:
		player.Stats.ScrollUseCount++
		player.Agility += int(scroll.Boost)
	case domain.ScrollStrength:
		player.Stats.ScrollUseCount++
		player.Strength += int(scroll.Boost)
	}
	gv.removeScrollFromBackpack(player, gv.SelectedIndex)
	gv.ShowInventory = false

	return true
}

func (gv *GameView) removeFoodFromBackpack(player *domain.Player, index int) {
	if index < 0 || index >= len(player.Backpack.Food) {
		return
	}
	player.Backpack.Food = append(player.Backpack.Food[:index], player.Backpack.Food[index+1:]...)
}

func (gv *GameView) removeWeaponFromBackpack(player *domain.Player, index int) {
	if index < 0 || index >= len(player.Backpack.Weapons) {
		return
	}
	player.Backpack.Weapons = append(player.Backpack.Weapons[:index], player.Backpack.Weapons[index+1:]...)
}

func (gv *GameView) removePotionFromBackpack(player *domain.Player, index int) {
	if index < 0 || index >= len(player.Backpack.Potions) {
		return
	}
	player.Backpack.Potions = append(player.Backpack.Potions[:index], player.Backpack.Potions[index+1:]...)
}

func (gv *GameView) removeScrollFromBackpack(player *domain.Player, index int) {
	if index < 0 || index >= len(player.Backpack.Scrolls) {
		return
	}
	player.Backpack.Scrolls = append(player.Backpack.Scrolls[:index], player.Backpack.Scrolls[index+1:]...)
}
