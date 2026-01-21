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

	//Items              []Item
	//Corridors []Corridor
}

type Point struct {
	X, Y int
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
			X:      roomX,
			Y:      roomY,
			Width:  roomWidth,
			Height: roomHeight,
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

func (l *Level) GeneratePlayerAndEnemies() {
	roomPlayerNum := rand.Intn(len(l.Rooms))

	room := l.Rooms[roomPlayerNum]
	playerX := rand.Intn(room.Width) + room.X
	playerY := rand.Intn(room.Height) + room.Y

	l.Player = CreatePlayer(playerX, playerY)
	l.addPlayerToMap()

	for i, room := range l.Rooms {
		if i == roomPlayerNum {
			continue
		}

		countEnemies := rand.Intn(3)
		if countEnemies == 0 {
			continue
		}

		positionsAllEnemies := make(map[Point]struct{})

		added := 0
		maxAttempts := 100
		for attempt := 0; attempt < maxAttempts && added < countEnemies; attempt++ {
			enemyX := rand.Intn(room.Width) + room.X
			enemyY := rand.Intn(room.Height) + room.Y

			pos := Point{X: enemyX, Y: enemyY}

			if _, ok := positionsAllEnemies[pos]; ok {
				continue
			}

			positionsAllEnemies[pos] = struct{}{}

			enemie := CreateRandomEnemy(l.Num, enemyX, enemyY)
			l.addEnemieToMap(*enemie)
			l.Enemies = append(l.Enemies, enemie)
			added++
		}
	}
}

func (l *Level) addPlayerToMap() {
	player := l.Player
	l.Map[player.pos.Y][player.pos.X] = player.symbol
}

func (l *Level) addEnemieToMap(enemie Enemy) {
	l.Map[enemie.pos.Y][enemie.pos.X] = enemie.symbol
}

func (l *Level) PrintMap() {
	for _, row := range l.Map {
		for _, cell := range row {
			fmt.Print(string(rune(cell)))
		}
		fmt.Println()
	}
}
