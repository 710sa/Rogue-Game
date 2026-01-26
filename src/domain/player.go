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
	MaxHealth     float32
	CurrentHealth float32
	Strength      int
	Agility       int
	Backpack      *Inventory
	currentWeapon *Weapon
	Gold          float32
	Sleep         bool
}

func CreatePlayer(x, y int) *Player {
	return &Player{
		pos:           Position{X: x, Y: y},
		symbol:        '🦸',
		MaxHealth:     500,
		CurrentHealth: 500,
		Strength:      70,
		Agility:       70,
		currentWeapon: nil,
		Backpack:      &Inventory{},
		Gold:          0,
		Sleep:         false,
	}
}
