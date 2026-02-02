package domain

import "math/rand"

type Position struct {
	X, Y int
}

type Item struct {
	Pos      Position
	ItemType string
	SubType  string
}

type Weapon struct {
	Item
	Damage     float32
	Durability int
	Symbol     rune
}

func createWeapon(level int, itemType, SubType string, pos Position) *Weapon {
	weapon := &Weapon{
		Item: Item{
			Pos:      pos,
			ItemType: itemType,
			SubType:  SubType,
		},
	}
	switch SubType {
	case weaponKnife:
		weapon.Symbol = symWeaponKnife
		weapon.Damage = 2 * float32(level)
		weapon.Durability = 10 * level
	case weaponAxe:
		weapon.Symbol = symWeaponAxe
		weapon.Damage = 3 * float32(level)
		weapon.Durability = 10 * level
	case weaponSword:
		weapon.Symbol = symWeaponSword
		weapon.Damage = 4 * float32(level)
		weapon.Durability = 10 * level
	}
	return weapon
}

type Food struct {
	Item
	Symbol      rune
	HealthBoost float32
}

func createFood(level int, itemType, SubType string, pos Position) *Food {
	food := &Food{
		Item: Item{
			ItemType: itemType,
			SubType:  SubType,
			Pos:      pos,
		},
	}
	switch SubType {
	case foodMeat:
		food.Symbol = symFoodMeat
		food.HealthBoost = 8 * float32(level)
	case foodApple:
		food.Symbol = symFoodApple
		food.HealthBoost = 3 * float32(level)
	case foodBread:
		food.Symbol = symFoodBread
		food.HealthBoost = 5 * float32(level)
	}
	return food
}

type Potion struct {
	Item
	Symbol   rune
	Boost    float32
	Duration int
}

type Scroll struct {
	Item
	Symbol rune
	Boost  float32
}

func createPotion(level int, itemType, SubType string, pos Position) *Potion {
	potion := &Potion{
		Item: Item{
			ItemType: itemType,
			SubType:  SubType,
			Pos:      pos,
		},
	}
	switch SubType {
	case PotionHealth:
		potion.Symbol = symPotHealth
		potion.Boost = 100 * float32(level)
		potion.Duration = 10 * level
	case PotionAgility:
		potion.Symbol = symPotAgility
		potion.Boost = 5 * float32(level)
		potion.Duration = 10 * level

	case PotionStrength:
		potion.Symbol = symPotStrength
		potion.Boost = 5 * float32(level)
		potion.Duration = 10 * level
	}
	return potion
}

func createScroll(level int, itemType, SubType string, pos Position) *Scroll {
	scroll := &Scroll{
		Item: Item{
			ItemType: itemType,
			SubType:  SubType,
			Pos:      pos,
		},
	}
	switch SubType {
	case ScrollHealth:
		scroll.Symbol = symScrollHealth
		scroll.Boost = 10 * float32(level)
	case ScrollAgility:
		scroll.Symbol = symScrollAgility
		scroll.Boost = 5 * float32(level)
	case ScrollStrength:
		scroll.Symbol = symScrollStrength
		scroll.Boost = 5 * float32(level)
	}
	return scroll
}

func createItem(level int, itemType, SubType string, pos Position) any {
	switch itemType {
	case itemWeapon:
		return *createWeapon(level, itemType, SubType, pos)
	case itemFood:
		return *createFood(level, itemType, SubType, pos)
	case itemPotion:
		return *createPotion(level, itemType, SubType, pos)
	case itemScroll:
		return *createScroll(level, itemType, SubType, pos)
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
