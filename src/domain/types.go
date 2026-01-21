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

func createWeapon(subType string, pos Position) *Weapon {
	weapon := &Weapon{
		Item: Item{
			pos:     pos,
			subType: subType,
		},
	}
	switch subType {
	case weaponKnife:
		weapon.symbol = '🔪'
		weapon.damage = 10
		weapon.durability = 10
	case weaponAxe:
		weapon.symbol = '🪓'
		weapon.damage = 10
		weapon.durability = 10
	case weaponSword:
		weapon.symbol = '🗡'
		weapon.damage = 10
		weapon.durability = 10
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

func createTreasure(subType string, pos Position) Treasure {
	treasure := Treasure{
		Item: Item{
			subType: subType,
			pos:     pos,
		},
	}
	switch subType {
	case treasureGold:
		treasure.symbol = '🌕'
		treasure.price = 20
	case treasureGem:
		treasure.symbol = '💎'
		treasure.price = 20
	case treasureJewels:
		treasure.symbol = '💍'
		treasure.price = 20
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

func createFood(subType string, pos Position) Food {
	food := Food{
		Item: Item{
			subType: subType,
			pos:     pos,
		},
	}
	switch subType {
	case foodMeat:
		food.symbol = '🥩'
		food.healthBoost = 10
	case foodApple:
		food.symbol = '🍎'
		food.healthBoost = 10
	case foodBread:
		food.symbol = '🥖'
		food.healthBoost = 10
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
	symbol     rune
	effectType string
	boost      int
}

const (
	boostHealth   = "addhealth"
	boostAgility  = "addagility"
	boostStrength = "addstrength"
)

func createPotion(subType string, pos Position) Potion {
	potion := Potion{
		Item: Item{
			subType: subType,
			pos:     pos,
		},
	}
	switch subType {
	case boostHealth:
		potion.symbol = '🧡'
		potion.boost = 10
		potion.duration = 10
	case boostAgility:
		potion.symbol = '⚡'
		potion.boost = 10
		potion.duration = 10
	case boostStrength:
		potion.symbol = '💪'
		potion.boost = 10
		potion.duration = 10
	}
	return potion
}

func createScroll(subType string, pos Position) Scroll {
	scroll := Scroll{
		Item: Item{
			subType: subType,
			pos:     pos,
		},
	}
	switch subType {
	case boostHealth:
		scroll.symbol = '💓'
		scroll.boost = 10
	case boostAgility:
		scroll.symbol = '🎯'
		scroll.boost = 10
	case boostStrength:
		scroll.symbol = '🔩'
		scroll.boost = 10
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

func createItem(itemType, subType string, pos Position) any {
	switch itemType {
	case itemWeapon:
		return createWeapon(subType, pos)
	case itemFood:
		return createFood(subType, pos)
	case itemPotion:
		return createPotion(subType, pos)
	case itemScroll:
		return createScroll(subType, pos)
	case itemTreasure:
		return createTreasure(subType, pos)
	default:
		return nil
	}
}

var itemsTypes = []string{itemWeapon, itemFood, itemPotion, itemScroll, itemTreasure}
var itemsSubTypes = map[string][]string{
	itemWeapon:   {weaponAxe, weaponKnife, weaponSword},
	itemFood:     {foodApple, foodBread, foodMeat},
	itemPotion:   {boostHealth, boostAgility, boostStrength},
	itemScroll:   {boostHealth, boostAgility, boostStrength},
	itemTreasure: {treasureGem, treasureGold, treasureJewels},
}

func CreateRandomItem(level, x, y int) any {
	randomType := itemsTypes[rand.Intn(len(itemsTypes))]
	randomSubType := itemsSubTypes[randomType][rand.Intn(len(itemsSubTypes[randomType]))]
	return createItem(randomType, randomSubType, Position{x, y})
}
