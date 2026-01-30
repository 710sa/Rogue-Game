package domain

type Cell struct {
	iType          string
	Symbol         rune
	enemy          *Enemy
	item           any
	originalSymbol rune
	originalType   string
}

type Level struct {
	Width, Height, Num int
	Rooms              [3][3]*Room
	RoomsList          []*Room
	Enemies            []*Enemy
	Player             *Player
	RenderMap          [][]rune
	Cells              [][]Cell
	Items              []any
	Corridors          []Corridor
	Messages           []string
	Cheats             bool
}

func InitLevel(levelNum int) *Level {
	level := &Level{
		Width:     90,
		Height:    30,
		Num:       levelNum,
		RoomsList: make([]*Room, 0, 9),
		Cells:     make([][]Cell, 30),
		RenderMap: make([][]rune, 30),
		Corridors: make([]Corridor, 0, 12),
		Cheats:    false,
	}

	for i := 0; i < level.Height; i++ {
		level.Cells[i] = make([]Cell, level.Width)
		level.RenderMap[i] = make([]rune, level.Width)
		for j := 0; j < level.Width; j++ {
			level.Cells[i][j].iType = "empty"
			level.RenderMap[i][j] = ' '
		}
	}

	return level
}

func (l *Level) GenerateLevel() {
	for {
		l.generateRooms()
		l.generateConnections()
		l.generatePlayerAndExit()
		l.generateEnemies()
		l.generateItems()

		if l.allConnect() {
			break
		}
	}
}

func (l *Level) allConnect() bool {
	connect := true

	start := Position{
		X: l.RoomsList[0].sectorX,
		Y: l.RoomsList[0].sectorY,
	}
	l.RoomsList[0].connect = true

	q := NewQueue(9)
	q.enqueue(start)

	for !q.isEmpty() {
		currentPos := q.dequeue()
		currentRoom := l.Rooms[currentPos.Y][currentPos.X]

		for i := 0; i < 4; i++ {
			nextRoom := currentRoom.Connected[i]

			if nextRoom == nil {
				continue
			}

			if !nextRoom.connect {
				nextRoomPos := Position{
					X: nextRoom.sectorX,
					Y: nextRoom.sectorY,
				}

				q.enqueue(nextRoomPos)

				nextRoom.connect = true
			}
		}
	}

	for _, room := range l.RoomsList {
		if !room.connect {
			connect = false
			break
		}
	}

	return connect
}
