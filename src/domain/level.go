package domain

import (
	"fmt"
	"math/rand"
)

type Level struct {
	Width, Height, Num int
	Rooms              []Room
	Enemies            []*Enemy
	Player             *Player
	Map                [][]rune
	Items              []any
	//Corridors []Corridor
}

func InitLevel(levelNum int) *Level {
	level := &Level{
		Width:  90,
		Height: 30,
		Num:    levelNum,
		Rooms:  make([]Room, 0, 9),
		Map:    make([][]rune, 30),
	}

	for i := 0; i < level.Height; i++ {
		level.Map[i] = make([]rune, level.Width)
		for j := 0; j < level.Width; j++ {
			level.Map[i][j] = ' '
		}
	}

	return level
}

func (l *Level) GenerateRooms() {
	sectionWidth := l.Width / 3
	sectionHeight := l.Height / 3

	for i := 0; i < 9; i++ {
		sectionX := i % 3
		sectionY := i / 3

		roomWidth := rand.Intn(sectionWidth-2-3) + 3
		roomHeight := rand.Intn(sectionHeight-2-3) + 3

		roomX := rand.Intn(sectionWidth-roomWidth-1) + (sectionX * sectionWidth) + 1
		roomY := rand.Intn(sectionHeight-roomHeight-1) + (sectionY * sectionHeight) + 1

		room := Room{
			X:         roomX,
			Y:         roomY,
			Width:     roomWidth,
			Height:    roomHeight,
			StartRoom: false,
		}

		l.Rooms = append(l.Rooms, room)

		l.addRoomToMap(room)
	}
}

func (l *Level) addRoomToMap(room Room) {
	for i := room.Y; i < room.Y+room.Height; i++ {
		for j := room.X; j < room.X+room.Width; j++ {
			l.Map[i][j] = '.'
		}
	}

	for i := room.X - 1; i <= room.X+room.Width; i++ {
		l.Map[room.Y-1][i] = '#'
		l.Map[room.Y+room.Height][i] = '#'
	}

	for i := room.Y; i <= room.Y+room.Height; i++ {
		l.Map[i][room.X-1] = '#'
		l.Map[i][room.X+room.Width] = '#'
	}

}

func (l *Level) GeneratePlayerAndExit() {
	roomPlayerNum := rand.Intn(len(l.Rooms))
	l.Rooms[roomPlayerNum].StartRoom = true

	room := l.Rooms[roomPlayerNum]
	playerX := rand.Intn(room.Width) + room.X
	playerY := rand.Intn(room.Height) + room.Y

	l.Player = CreatePlayer(playerX, playerY)
	l.Map[l.Player.pos.Y][l.Player.pos.X] = l.Player.symbol

	for {
		exitRoomNum := rand.Intn(len(l.Rooms))

		if exitRoomNum != roomPlayerNum {
			room := l.Rooms[exitRoomNum]
			exitX := rand.Intn(room.Width) + room.X
			exitY := rand.Intn(room.Height) + room.Y

			l.Map[exitY][exitX] = '>'
			break
		}
	}
}

func (l *Level) GenerateEnemies() {
	for _, room := range l.Rooms {
		if room.StartRoom {
			continue
		}

		countEnemies := rand.Intn(3)
		if countEnemies == 0 {
			continue
		}

		added := 0
		maxAttempts := 100
		for attempt := 0; attempt < maxAttempts && added < countEnemies; attempt++ {
			enemyX := rand.Intn(room.Width) + room.X
			enemyY := rand.Intn(room.Height) + room.Y

			if l.Map[enemyY][enemyX] != '.' {
				continue
			}

			enemie := CreateRandomEnemy(l.Num, enemyX, enemyY)
			l.Map[enemie.pos.Y][enemie.pos.X] = enemie.symbol
			l.Enemies = append(l.Enemies, enemie)
			added++
		}
	}
}

func (l *Level) addItemToMap(item any) {
	var pos Position
	var sym rune

	switch i := item.(type) {
	case *Weapon:
		pos = i.pos
		sym = i.symbol
	case Food:
		pos = i.pos
		sym = i.symbol
	case Potion:
		pos = i.pos
		sym = i.symbol
	case Scroll:
		pos = i.pos
		sym = i.symbol
	default:
		return
	}

	l.Map[pos.Y][pos.X] = sym
}

func (l *Level) GenerateItems() {
	for _, room := range l.Rooms {
		if room.StartRoom {
			continue
		}

		countItems := rand.Intn(3)
		if countItems == 0 {
			continue
		}

		added := 0
		maxAttempts := 100
		for attempt := 0; attempt < maxAttempts && added < countItems; attempt++ {
			itemX := rand.Intn(room.Width) + room.X
			itemY := rand.Intn(room.Height) + room.Y

			if l.Map[itemY][itemX] != '.' {
				continue
			}

			item := CreateRandomItem(l.Num, itemX, itemY)
			l.addItemToMap(item)
			l.Items = append(l.Items, item)
			added++
		}
	}
}

func (l *Level) PrintMap() {
	for _, row := range l.Map {
		for _, col := range row {
			fmt.Print(string(rune(col)))
		}
		fmt.Println()
	}
}
