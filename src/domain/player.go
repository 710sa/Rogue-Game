package domain

import (
	"math/rand"
)

type Inventory struct {
	Weapons []Weapon
	Food    []Food
	Potions []Potion
	Scrolls []Scroll
}

type Player struct {
	pos             Position
	symbol          rune
	MaxHealth       float32
	CurrentHealth   float32
	Strength        int
	Agility         int
	Backpack        *Inventory
	CurrentWeapon   *Weapon
	SheathWeapon    *Weapon
	Gold            float32
	Sleep           bool
	HealthBoosted   int
	AgilityBoosted  int
	StrengthBoosted int
}

func CreatePlayer(x, y int) *Player {
	return &Player{
		pos:           Position{X: x, Y: y},
		symbol:        '🦸',
		MaxHealth:     500,
		CurrentHealth: 500,
		Strength:      70,
		Agility:       70,
		CurrentWeapon: nil,
		Backpack:      &Inventory{},
		Gold:          0,
		Sleep:         false,
	}
}

func (l *Level) generatePlayerAndExit() {
	roomPlayerNum := rand.Intn(len(l.RoomsList))
	l.RoomsList[roomPlayerNum].StartRoom = true

	room := l.RoomsList[roomPlayerNum]
	room.Visited = true
	playerX := rand.Intn(room.Width) + room.X
	playerY := rand.Intn(room.Height) + room.Y

	l.Player.pos.X = playerX
	l.Player.pos.Y = playerY
	l.Cells[l.Player.pos.Y][l.Player.pos.X].Symbol = symPlayer
	l.Cells[l.Player.pos.Y][l.Player.pos.X].iType = "player"

	for {
		exitRoomNum := rand.Intn(len(l.RoomsList))

		if exitRoomNum != roomPlayerNum {
			room := l.RoomsList[exitRoomNum]
			exitX := rand.Intn(room.Width) + room.X
			exitY := rand.Intn(room.Height) + room.Y

			l.Cells[exitY][exitX].Symbol = symExit
			l.Cells[exitY][exitX].iType = "end"
			break
		}
	}
}
