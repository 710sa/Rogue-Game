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
	maxHealth     int
	currentHealth int
	strength      int
	agility       int
	backpack      Inventory
	currentWeapon *Weapon
	gold          int
}

func CreatePlayer(x, y int) *Player {
	return &Player{
		pos:           Position{X: x, Y: y},
		symbol:        '🦸',
		maxHealth:     100,
		currentHealth: 100,
		strength:      1,
		agility:       1,
		currentWeapon: nil,
		backpack:      Inventory{},
		gold:          0,
	}
}
