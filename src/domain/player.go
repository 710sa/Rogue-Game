package domain

type Inventory struct {
	Weapons   []Weapon
	Food      []Food
	Potions   []Potion
	Scrolls   []Scroll
	Treasures []Treasure
}

type Player struct {
	pos           Position
	symbol        rune
	maxHealth     int
	currentHealth int
	strength      int
	agility       int
	currentWeapon *Weapon
}

func createPlayer() *Player {
	return &Player{
		pos:           Position{x: 0, y: 0},
		symbol:        '🦸',
		maxHealth:     100,
		currentHealth: 100,
		strength:      1,
		agility:       1,
		currentWeapon: nil,
	}
}
