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
	Pos             Position
	Symbol          rune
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
	Stats           *GameStats
}

func CreatePlayer(x, y int) *Player {
	return &Player{
		Pos:           Position{X: x, Y: y},
		Symbol:        '🦸',
		MaxHealth:     500,
		CurrentHealth: 500,
		Strength:      70,
		Agility:       70,
		CurrentWeapon: nil,
		Backpack:      &Inventory{},
		Gold:          0,
		Sleep:         false,
		Stats: &GameStats{
			MaxLevel: 1,
			Gold:     0,
		},
	}
}

func (l *Level) generatePlayerAndExit() {
	roomPlayerNum := rand.Intn(len(l.RoomsList))
	l.RoomsList[roomPlayerNum].StartRoom = true

	room := l.RoomsList[roomPlayerNum]
	room.Visited = true
	playerX := rand.Intn(room.Width) + room.X
	playerY := rand.Intn(room.Height) + room.Y

	l.Player.Pos.X = playerX
	l.Player.Pos.Y = playerY
	l.Cells[l.Player.Pos.Y][l.Player.Pos.X].Symbol = symPlayer
	l.Cells[l.Player.Pos.Y][l.Player.Pos.X].IType = "player"

	for {
		exitRoomNum := rand.Intn(len(l.RoomsList))

		if exitRoomNum != roomPlayerNum {
			room := l.RoomsList[exitRoomNum]
			exitX := rand.Intn(room.Width) + room.X
			exitY := rand.Intn(room.Height) + room.Y

			l.Cells[exitY][exitX].Symbol = symExit
			l.Cells[exitY][exitX].IType = "end"
			break
		}
	}
}
