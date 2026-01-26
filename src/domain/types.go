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
	damage     int
	durability int
	symbol     rune
}

const (
	weaponKnife = "knife"
	weaponAxe   = "axe"
	weaponSword = "sword"
)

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
		weapon.symbol = '🔪'
		weapon.damage = 10 * level
		weapon.durability = 10 * level
	case weaponAxe:
		weapon.symbol = '🪓'
		weapon.damage = 10 * level
		weapon.durability = 10 * level
	case weaponSword:
		weapon.symbol = '🗡'
		weapon.damage = 10 * level
		weapon.durability = 10 * level
	}
	return weapon
}

type Food struct {
	Item
	symbol      rune
	healthBoost int
}

const (
	foodMeat  = "meat"
	foodApple = "apple"
	foodBread = "bread"
)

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
		food.symbol = '🥩'
		food.healthBoost = 10 * level
	case foodApple:
		food.symbol = '🍎'
		food.healthBoost = 10 * level
	case foodBread:
		food.symbol = '🥖'
		food.healthBoost = 10 * level
	}
	return food
}

type Potion struct {
	Item
	symbol   rune
	boost    int
	duration int
}

type Scroll struct {
	Item
	symbol rune
	boost  int
}

const (
	potionHealth   = "addhealthpotion"
	potionAgility  = "addagilitypotion"
	potionStrength = "addstrengthpotion"
)

func createPotion(level int, itemType, SubType string, pos Position) Potion {
	potion := Potion{
		Item: Item{
			itemType: itemType,
			SubType:  SubType,
			pos:      pos,
		},
	}
	switch SubType {
	case potionHealth:
		potion.symbol = '🧡'
		potion.boost = 10 * level
		potion.duration = 10 * level
	case potionAgility:
		potion.symbol = '⚡'
		potion.boost = 10 * level
		potion.duration = 10 * level
	case potionStrength:
		potion.symbol = '💪'
		potion.boost = 10 * level
		potion.duration = 10 * level
	}
	return potion
}

const (
	scrollHealth   = "addhealthscroll"
	scrollAgility  = "addagilityscroll"
	scrollStrength = "addstrengthscroll"
)

func createScroll(level int, itemType, SubType string, pos Position) Scroll {
	scroll := Scroll{
		Item: Item{
			itemType: itemType,
			SubType:  SubType,
			pos:      pos,
		},
	}
	switch SubType {
	case scrollHealth:
		scroll.symbol = '💓'
		scroll.boost = 10 * level
	case scrollAgility:
		scroll.symbol = '🎯'
		scroll.boost = 10 * level
	case scrollStrength:
		scroll.symbol = '🔩'
		scroll.boost = 10 * level
	}
	return scroll
}

const (
	itemWeapon = "weapon"
	itemFood   = "food"
	itemPotion = "potion"
	itemScroll = "scroll"
)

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
	itemPotion: {potionHealth, potionAgility, potionStrength},
	itemScroll: {scrollHealth, scrollAgility, scrollStrength},
}

func CreateRandomItem(level, x, y int) any {
	randomType := itemsTypes[rand.Intn(len(itemsTypes))]
	randomSubType := itemsSubTypes[randomType][rand.Intn(len(itemsSubTypes[randomType]))]
	return createItem(level, randomType, randomSubType, Position{x, y})
}
