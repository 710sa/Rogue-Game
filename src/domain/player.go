package domain

type Inventory struct {
	Weapons []Weapon
	Food    []Food
	Potions []Potion
	Scrolls []Scroll
}

type Player struct {
	pos           Position
	symbol        rune
	MaxHealth     int
	CurrentHealth int
	Strength      int
	Agility       int
	backpack      Inventory
	currentWeapon *Weapon
	Gold          int
}

func CreatePlayer(x, y int) *Player {
	return &Player{
		pos:           Position{X: x, Y: y},
		symbol:        '🦸',
		MaxHealth:     100,
		CurrentHealth: 100,
		Strength:      1,
		Agility:       1,
		currentWeapon: nil,
		backpack:      Inventory{},
		Gold:          0,
	}
}
