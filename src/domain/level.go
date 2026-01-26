package domain

import (
	"math/rand"
	"sort"
)

const (
	maxRooms               = 4
	roomChance             = 0.5
	TOP                    = 0
	RIGHT                  = 1
	BOTTOM                 = 2
	LEFT                   = 3
	LEFT_TO_RIGHT_CORRIDOR = 0
	LEFT_TURN_CORRIDOR     = 1
	RIGHT_TURN_CORRIDOR    = 2
	TOP_TO_BOTTOM_CORRIDOR = 3
)

type Cell struct {
	iType  string
	Symbol rune
	enemy  *Enemy
	item   any
}

type Level struct {
	Width, Height, Num int
	Rooms              [3][3]*Room
	RoomsList          []*Room
	Enemies            []*Enemy
	Player             *Player
	Cells              [][]Cell
	Items              []any
	Corridors          []Corridor
}

func InitLevel(levelNum int) *Level {
	level := &Level{
		Width:     90,
		Height:    30,
		Num:       levelNum,
		RoomsList: make([]*Room, 0, 9),
		Cells:     make([][]Cell, 30),
		Corridors: make([]Corridor, 0, 12),
	}

	for i := 0; i < level.Height; i++ {
		level.Cells[i] = make([]Cell, level.Width)
		for j := 0; j < level.Width; j++ {
			level.Cells[i][j].iType = "floor"
		}
	}

	return level
}

func (l *Level) canMoveTo(x, y int) int {
	switch l.Cells[y][x].iType {
	case "floor":
		return 0
	case "wall":
		return 1
	case "enemy":
		return 2
	case "item":
		return 3
	default:
		return 0
	}
}

func (l *Level) GenerateLevel() {
	l.generateRooms()
	l.generateConnections()
	l.generatePlayerAndExit()
	l.generateEnemies()
	l.generateItems()
}

func (l *Level) hasRoomAt(y, x int) bool {
	for _, room := range l.RoomsList {
		if room.sectorX == x && room.sectorY == y {
			return true
		}
	}
	return false
}

func (l *Level) generateRooms() {
	sectionWidth := l.Width / 3
	sectionHeight := l.Height / 3

	sectorIndent := 2
	minRoomSize := 3

	countRooms := 0

	for countRooms < maxRooms {
		for y := 0; y < 3; y++ {
			for x := 0; x < 3; x++ {
				if rand.Float64() < roomChance && !l.hasRoomAt(y, x) {
					availableWidth := sectionWidth - 2*sectorIndent
					availableHeight := sectionHeight - 2*sectorIndent

					roomWidth := rand.Intn(availableWidth-minRoomSize) + minRoomSize
					roomHeight := rand.Intn(availableHeight-minRoomSize) + minRoomSize

					roomX := rand.Intn(availableWidth-roomWidth) + (x * sectionWidth) + sectorIndent
					roomY := rand.Intn(availableHeight-roomHeight) + (y * sectionHeight) + sectorIndent

					room := &Room{
						X:         roomX,
						Y:         roomY,
						Width:     roomWidth,
						Height:    roomHeight,
						StartRoom: false,
						sectorX:   x,
						sectorY:   y,
						sectorNum: y*3 + x,
					}

					l.Rooms[y][x] = room

					l.RoomsList = append(l.RoomsList, room)

					l.addRoomToMap(room)

					countRooms++
				}
			}
		}
	}

	sort.Slice(l.RoomsList, func(i, j int) bool { return l.RoomsList[i].sectorNum < l.RoomsList[j].sectorNum })
}

func (l *Level) generateConnections() {
	l.generatePrimaryConnections()
	l.generateSecondaryConnections()
	l.generateDoors()
	l.generateCorridorsGeometry()
	l.addCorridorsToMap()
}

func (l *Level) generatePrimaryConnections() {
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if l.hasRoomAt(y, x) {
				if l.hasRoomAt(y-1, x) {
					l.Rooms[y][x].Connected[TOP] = l.Rooms[y-1][x]
				}

				if l.hasRoomAt(y, x+1) {
					l.Rooms[y][x].Connected[RIGHT] = l.Rooms[y][x+1]
				}

				if l.hasRoomAt(y+1, x) {
					l.Rooms[y][x].Connected[BOTTOM] = l.Rooms[y+1][x]
				}

				if l.hasRoomAt(y, x-1) {
					l.Rooms[y][x].Connected[LEFT] = l.Rooms[y][x-1]
				}
			}
		}
	}
}

func (l *Level) generateSecondaryConnections() {
	for i := range len(l.RoomsList) - 1 {
		cur := l.RoomsList[i]
		next := l.RoomsList[i+1]

		if cur.sectorY == next.sectorY && cur.Connected[RIGHT] == nil {
			cur.Connected[RIGHT] = next
			next.Connected[LEFT] = cur
		} else if cur.sectorY-next.sectorY == -1 && cur.Connected[BOTTOM] == nil {
			if cur.sectorX < next.sectorX {
				cur.Connected[BOTTOM] = next
				next.Connected[LEFT] = cur
			} else if cur.sectorX > next.sectorX && next.Connected[RIGHT] != nil {
				cur.Connected[BOTTOM] = l.RoomsList[i+2]
				l.RoomsList[i+2].Connected[RIGHT] = cur
			} else {
				cur.Connected[BOTTOM] = next
				next.Connected[RIGHT] = cur
			}
		} else if cur.sectorY-next.sectorY == -2 {
			cur.Connected[BOTTOM] = next
			next.Connected[TOP] = cur
		}
	}
}

func (l *Level) generateDoors() {
	for _, room := range l.RoomsList {
		if room.Connected[TOP] != nil {
			doorX := room.X + 1 + rand.Intn(room.Width-2)
			doorY := room.Y - 1

			room.Doors[TOP] = Position{X: doorX, Y: doorY}

			// Устанавливаем дверь в ПРАВИЛЬНОЕ место!
			if doorY >= 0 && doorY < l.Height && doorX >= 0 && doorX < l.Width {
				l.Cells[doorY][doorX].iType = "floor"
				l.Cells[doorY][doorX].Symbol = '🟢' // Или '🚪' для двери
			}
		}

		if room.Connected[RIGHT] != nil {
			doorX := room.X + room.Width
			doorY := room.Y + 1 + rand.Intn(room.Height-2)

			room.Doors[RIGHT] = Position{X: doorX, Y: doorY}

			if doorY >= 0 && doorY < l.Height && doorX >= 0 && doorX < l.Width {
				l.Cells[doorY][doorX].iType = "floor"
				l.Cells[doorY][doorX].Symbol = '🟢'
			}
		}

		if room.Connected[BOTTOM] != nil {
			doorX := room.X + 1 + rand.Intn(room.Width-2)
			doorY := room.Y + room.Height

			room.Doors[BOTTOM] = Position{X: doorX, Y: doorY}

			if doorY >= 0 && doorY < l.Height && doorX >= 0 && doorX < l.Width {
				l.Cells[doorY][doorX].iType = "floor"
				l.Cells[doorY][doorX].Symbol = '🟢'
			}
		}

		if room.Connected[LEFT] != nil {
			doorX := room.X - 1
			doorY := room.Y + 1 + rand.Intn(room.Height-2)

			room.Doors[LEFT] = Position{X: doorX, Y: doorY}

			if doorY >= 0 && doorY < l.Height && doorX >= 0 && doorX < l.Width {
				l.Cells[doorY][doorX].iType = "floor"
				l.Cells[doorY][doorX].Symbol = '🟢'
			}
		}
	}
}

func (l *Level) generateCorridorsGeometry() {
	for _, room := range l.RoomsList {
		if room.Connected[RIGHT] != nil && room.Connected[RIGHT].Connected[LEFT] == room {
			l.generateLeftToRightCorridor(room, room.Connected[RIGHT])
		}

		if room.Connected[BOTTOM] != nil {
			diffY := room.sectorY - room.Connected[BOTTOM].sectorY
			diffX := room.sectorX - room.Connected[BOTTOM].sectorX

			if diffY == -1 && diffX < 0 {
				l.generateRightTurnCorridor(room, room.Connected[BOTTOM])
			} else if diffY == -1 && diffX > 0 {
				l.generateLeftTurnCorridor(room, room.Connected[BOTTOM])
			} else {
				l.generateTopToBottomCorridor(room, room.Connected[BOTTOM])
			}
		}
	}
}

func (l *Level) generateLeftToRightCorridor(leftRoom, rightRoom *Room) {
	fromDoor := leftRoom.Doors[RIGHT]
	toDoor := rightRoom.Doors[LEFT]

	corridor := Corridor{
		Type: LEFT_TO_RIGHT_CORRIDOR,
		Points: []Position{
			fromDoor,
			{X: (fromDoor.X + toDoor.X) / 2, Y: fromDoor.Y},
			{X: (fromDoor.X + toDoor.X) / 2, Y: toDoor.Y},
			toDoor,
		},
	}

	l.Corridors = append(l.Corridors, corridor)
}

func (l *Level) generateTopToBottomCorridor(leftRoom, rightRoom *Room) {
	fromDoor := leftRoom.Doors[BOTTOM]
	toDoor := rightRoom.Doors[TOP]

	corridor := Corridor{
		Type: TOP_TO_BOTTOM_CORRIDOR,
		Points: []Position{
			fromDoor,
			{X: fromDoor.X, Y: (fromDoor.Y + toDoor.Y) / 2},
			{X: toDoor.X, Y: (fromDoor.Y + toDoor.Y) / 2},
			toDoor,
		},
	}

	l.Corridors = append(l.Corridors, corridor)
}

func (l *Level) generateRightTurnCorridor(leftRoom, rightRoom *Room) {
	fromDoor := leftRoom.Doors[BOTTOM]
	toDoor := rightRoom.Doors[LEFT]

	corridor := Corridor{
		Type: RIGHT_TURN_CORRIDOR,
		Points: []Position{
			fromDoor,
			{X: fromDoor.X, Y: toDoor.Y},
			toDoor,
		},
	}

	l.Corridors = append(l.Corridors, corridor)
}

func (l *Level) generateLeftTurnCorridor(leftRoom, rightRoom *Room) {
	fromDoor := leftRoom.Doors[BOTTOM]
	toDoor := rightRoom.Doors[RIGHT]

	corridor := Corridor{
		Type: LEFT_TURN_CORRIDOR,
		Points: []Position{
			fromDoor,
			{X: fromDoor.X, Y: toDoor.Y},
			toDoor,
		},
	}

	l.Corridors = append(l.Corridors, corridor)
}

func (l *Level) addRoomToMap(room *Room) {
	for i := room.Y; i < room.Y+room.Height; i++ {
		for j := room.X; j < room.X+room.Width; j++ {
			l.Cells[i][j].Symbol = '🟢'
			l.Cells[i][j].iType = "floor"
		}
	}

	for i := room.X - 1; i <= room.X+room.Width; i++ {
		l.Cells[room.Y-1][i].Symbol = '🟥'
		l.Cells[room.Y-1][i].iType = "wall"
		l.Cells[room.Y+room.Height][i].Symbol = '🟥'
		l.Cells[room.Y+room.Height][i].iType = "wall"
	}

	for i := room.Y; i <= room.Y+room.Height; i++ {
		l.Cells[i][room.X-1].Symbol = '🟥'
		l.Cells[i][room.X-1].iType = "wall"
		l.Cells[i][room.X+room.Width].Symbol = '🟥'
		l.Cells[i][room.X+room.Width].iType = "wall"
	}
}

func (l *Level) generatePlayerAndExit() {
	roomPlayerNum := rand.Intn(len(l.RoomsList))
	l.RoomsList[roomPlayerNum].StartRoom = true

	room := l.RoomsList[roomPlayerNum]
	playerX := rand.Intn(room.Width) + room.X
	playerY := rand.Intn(room.Height) + room.Y

	l.Player = CreatePlayer(playerX, playerY)
	l.Cells[l.Player.pos.Y][l.Player.pos.X].Symbol = l.Player.symbol

	for {
		exitRoomNum := rand.Intn(len(l.RoomsList))

		if exitRoomNum != roomPlayerNum {
			room := l.RoomsList[exitRoomNum]
			exitX := rand.Intn(room.Width) + room.X
			exitY := rand.Intn(room.Height) + room.Y

			l.Cells[exitY][exitX].Symbol = '⏩'
			break
		}
	}
}

func (l *Level) generateEnemies() {
	for _, room := range l.RoomsList {
		if room.StartRoom {
			continue
		}

		countEnemies := rand.Intn(5)
		if countEnemies == 0 {
			continue
		}

		added := 0
		maxAttempts := 100
		for attempt := 0; attempt < maxAttempts && added < countEnemies; attempt++ {
			enemyX := rand.Intn(room.Width) + room.X
			enemyY := rand.Intn(room.Height) + room.Y

			if l.Cells[enemyY][enemyX].Symbol != '🟢' {
				continue
			}

			enemie := CreateRandomEnemy(l.Num, enemyX, enemyY)
			l.Cells[enemie.pos.Y][enemie.pos.X].enemy = enemie
			l.Cells[enemie.pos.Y][enemie.pos.X].Symbol = enemie.symbol
			l.Cells[enemie.pos.Y][enemie.pos.X].iType = "enemy"
			l.Enemies = append(l.Enemies, enemie)
			added++
		}
	}
}

func (l *Level) addCorridorsToMap() {
	for _, cor := range l.Corridors {
		switch cor.Type {
		case LEFT_TO_RIGHT_CORRIDOR:
			l.drawHorisontalLine(cor.Points[0], cor.Points[1])
			l.drawVerticalLine(cor.Points[1], cor.Points[2])
			l.drawHorisontalLine(cor.Points[2], cor.Points[3])
		case LEFT_TURN_CORRIDOR:
			l.drawVerticalLine(cor.Points[0], cor.Points[1])
			l.drawHorisontalLine(cor.Points[1], cor.Points[2])
		case RIGHT_TURN_CORRIDOR:
			l.drawVerticalLine(cor.Points[0], cor.Points[1])
			l.drawHorisontalLine(cor.Points[1], cor.Points[2])
		case TOP_TO_BOTTOM_CORRIDOR:
			l.drawVerticalLine(cor.Points[0], cor.Points[1])
			l.drawHorisontalLine(cor.Points[1], cor.Points[2])
			l.drawVerticalLine(cor.Points[2], cor.Points[3])
		default:
			return
		}
	}
}

func (l *Level) drawHorisontalLine(point1, point2 Position) {
	for x := min(point1.X, point2.X); x <= max(point1.X, point2.X); x++ {
		l.Cells[point1.Y][x].Symbol = '🟢'
	}
}

func (l *Level) drawVerticalLine(point1, point2 Position) {
	for y := min(point1.Y, point2.Y); y <= max(point1.Y, point2.Y); y++ {
		l.Cells[y][point1.X].Symbol = '🟢'
	}
}

func (l *Level) addItemToMap(item any) {
	var pos Position
	var sym rune
	var itemtype string

	switch i := item.(type) {
	case *Weapon:
		pos = i.pos
		sym = i.symbol
		itemtype = i.itemType
	case Food:
		pos = i.pos
		sym = i.symbol
		itemtype = i.itemType
	case Potion:
		pos = i.pos
		sym = i.symbol
		itemtype = i.itemType
	case Scroll:
		pos = i.pos
		sym = i.symbol
		itemtype = i.itemType
	default:
		return
	}

	l.Cells[pos.Y][pos.X].Symbol = sym
	l.Cells[pos.Y][pos.X].iType = itemtype
}

func (l *Level) generateItems() {
	for _, room := range l.RoomsList {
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

			if l.Cells[itemY][itemX].Symbol != '🟢' {
				continue
			}

			item := CreateRandomItem(l.Num, itemX, itemY)
			l.Cells[itemY][itemX].item = item
			l.Cells[itemY][itemX].iType = "item"
			l.addItemToMap(item)
			l.Items = append(l.Items, item)
			added++
		}
	}
}

// func (l *Level) PrintMap() {
// 	for _, row := range l.Cells {
// 		for _, col := range row {
// 			fmt.Print(string(rune(col.Symbol)))
// 		}
// 		fmt.Println()
// 	}
// }
