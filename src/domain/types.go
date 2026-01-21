package domain

import "math/rand"

type Position struct {
	X, Y int
}

type Item struct {
	pos     Position
	subType string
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

func createWeapon(level int, subType string, pos Position) *Weapon {
	weapon := &Weapon{
		Item: Item{
			pos:     pos,
			subType: subType,
		},
	}
	switch subType {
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

type Treasure struct {
	Item
	symbol rune
	price  int
}

const (
	treasureGold   = "gold"
	treasureGem    = "gem"
	treasureJewels = "jewels"
)

func createTreasure(level int, subType string, pos Position) Treasure {
	treasure := Treasure{
		Item: Item{
			subType: subType,
			pos:     pos,
		},
	}
	switch subType {
	case treasureGold:
		treasure.symbol = '🌕'
		treasure.price = 20 * level
	case treasureGem:
		treasure.symbol = '💎'
		treasure.price = 20 * level
	case treasureJewels:
		treasure.symbol = '💍'
		treasure.price = 20 * level
	}
	return treasure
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

func createFood(level int, subType string, pos Position) Food {
	food := Food{
		Item: Item{
			subType: subType,
			pos:     pos,
		},
	}
	switch subType {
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

func createPotion(level int, subType string, pos Position) Potion {
	potion := Potion{
		Item: Item{
			subType: subType,
			pos:     pos,
		},
	}
	switch subType {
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

func createScroll(level int, subType string, pos Position) Scroll {
	scroll := Scroll{
		Item: Item{
			subType: subType,
			pos:     pos,
		},
	}
	switch subType {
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
	itemWeapon   = "weapon"
	itemFood     = "food"
	itemPotion   = "potion"
	itemScroll   = "scroll"
	itemTreasure = "treasure"
)

func createItem(level int, itemType, subType string, pos Position) any {
	switch itemType {
	case itemWeapon:
		return createWeapon(level, subType, pos)
	case itemFood:
		return createFood(level, subType, pos)
	case itemPotion:
		return createPotion(level, subType, pos)
	case itemScroll:
		return createScroll(level, subType, pos)
	case itemTreasure:
		return createTreasure(level, subType, pos)
	default:
		return nil
	}
}

var itemsTypes = []string{itemWeapon, itemFood, itemPotion, itemScroll, itemTreasure}
var itemsSubTypes = map[string][]string{
	itemWeapon:   {weaponAxe, weaponKnife, weaponSword},
	itemFood:     {foodApple, foodBread, foodMeat},
	itemPotion:   {potionHealth, potionAgility, potionStrength},
	itemScroll:   {scrollHealth, scrollAgility, scrollStrength},
	itemTreasure: {treasureGem, treasureGold, treasureJewels},
}

func CreateRandomItem(level, x, y int) any {
	randomType := itemsTypes[rand.Intn(len(itemsTypes))]
	randomSubType := itemsSubTypes[randomType][rand.Intn(len(itemsSubTypes[randomType]))]
	return createItem(level, randomType, randomSubType, Position{x, y})
}
