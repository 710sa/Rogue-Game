package domain

import "math/rand"

type Position struct {
	X, Y int
}

type Item struct {
	pos      Position
	itemType string
	SubType  string
}

type Weapon struct {
	Item
	Damage     float32
	durability int
	symbol     rune
}

func createWeapon(level int, itemType, SubType string, pos Position) *Weapon {
	weapon := &Weapon{
		Item: Item{
			pos:      pos,
			itemType: itemType,
			SubType:  SubType,
		},
	}
	switch SubType {
	case weaponKnife:
		weapon.symbol = symWeaponKnife
		weapon.Damage = 2 * float32(level)
		weapon.durability = 10 * level
	case weaponAxe:
		weapon.symbol = symWeaponAxe
		weapon.Damage = 3 * float32(level)
		weapon.durability = 10 * level
	case weaponSword:
		weapon.symbol = symWeaponSword
		weapon.Damage = 4 * float32(level)
		weapon.durability = 10 * level
	}
	return weapon
}

type Food struct {
	Item
	symbol      rune
	HealthBoost float32
}

func createFood(level int, itemType, SubType string, pos Position) Food {
	food := Food{
		Item: Item{
			itemType: itemType,
			SubType:  SubType,
			pos:      pos,
		},
	}
	switch SubType {
	case foodMeat:
		food.symbol = symFoodMeat
		food.HealthBoost = 8 * float32(level)
	case foodApple:
		food.symbol = symFoodApple
		food.HealthBoost = 3 * float32(level)
	case foodBread:
		food.symbol = symFoodBread
		food.HealthBoost = 5 * float32(level)
	}
	return food
}

type Potion struct {
	Item
	symbol   rune
	Boost    float32
	Duration int
}

type Scroll struct {
	Item
	symbol rune
	Boost  float32
}

func createPotion(level int, itemType, SubType string, pos Position) Potion {
	potion := Potion{
		Item: Item{
			itemType: itemType,
			SubType:  SubType,
			pos:      pos,
		},
	}
	switch SubType {
	case PotionHealth:
		potion.symbol = symPotHealth
		potion.Boost = 100 * float32(level)
		potion.Duration = 10 * level
	case PotionAgility:
		potion.symbol = symPotAgility
		potion.Boost = 5 * float32(level)
		potion.Duration = 10 * level

	case PotionStrength:
		potion.symbol = symPotStrength
		potion.Boost = 5 * float32(level)
		potion.Duration = 10 * level
	}
	return potion
}

func createScroll(level int, itemType, SubType string, pos Position) Scroll {
	scroll := Scroll{
		Item: Item{
			itemType: itemType,
			SubType:  SubType,
			pos:      pos,
		},
	}
	switch SubType {
	case ScrollHealth:
		scroll.symbol = symScrollHealth
		scroll.Boost = 10 * float32(level)
	case ScrollAgility:
		scroll.symbol = symScrollAgility
		scroll.Boost = 5 * float32(level)
	case ScrollStrength:
		scroll.symbol = symScrollStrength
		scroll.Boost = 5 * float32(level)
	}
	return scroll
}

func createItem(level int, itemType, SubType string, pos Position) any {
	switch itemType {
	case itemWeapon:
		return createWeapon(level, itemType, SubType, pos)
	case itemFood:
		return createFood(level, itemType, SubType, pos)
	case itemPotion:
		return createPotion(level, itemType, SubType, pos)
	case itemScroll:
		return createScroll(level, itemType, SubType, pos)
	default:
		return nil
	}
}

var itemsTypes = []string{itemWeapon, itemFood, itemPotion, itemScroll}
var itemsSubTypes = map[string][]string{
	itemWeapon: {weaponAxe, weaponKnife, weaponSword},
	itemFood:   {foodApple, foodBread, foodMeat},
	itemPotion: {PotionHealth, PotionAgility, PotionStrength},
	itemScroll: {ScrollHealth, ScrollAgility, ScrollStrength},
}

func CreateRandomItem(level, x, y int) any {
	randomType := itemsTypes[rand.Intn(len(itemsTypes))]
	randomSubType := itemsSubTypes[randomType][rand.Intn(len(itemsSubTypes[randomType]))]
	return createItem(level, randomType, randomSubType, Position{x, y})
}
