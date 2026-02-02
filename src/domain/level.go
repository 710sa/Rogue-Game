package domain

type Cell struct {
	IType          string
	Symbol         rune
	Enemy          *Enemy
	Item           any
	OriginalSymbol rune
	OriginalType   string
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
	CurrentComplexity  string
	Cheats             bool
}

func InitLevel(levelNum int) *Level {
	level := &Level{
		Width:             90,
		Height:            30,
		Num:               levelNum,
		RoomsList:         make([]*Room, 0, 9),
		Cells:             make([][]Cell, 30),
		RenderMap:         make([][]rune, 30),
		Corridors:         make([]Corridor, 0, 12),
		CurrentComplexity: NORMAL,
		Cheats:            false,
	}

	for i := 0; i < level.Height; i++ {
		level.Cells[i] = make([]Cell, level.Width)
		level.RenderMap[i] = make([]rune, level.Width)
		for j := 0; j < level.Width; j++ {
			level.Cells[i][j].IType = "empty"
			level.RenderMap[i][j] = ' '
		}
	}

	return level
}

func (l *Level) GenerateLevel() {
	for {
		if l.Num != 1 {
			proc := l.Player.CurrentHealth * 100 / l.Player.MaxHealth
			if proc <= 25 {
				l.CurrentComplexity = EASY
			} else if proc > 25 && proc <= 75 {
				l.CurrentComplexity = NORMAL
			} else {
				l.CurrentComplexity = HARD
			}
		}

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
		X: l.RoomsList[0].SectorX,
		Y: l.RoomsList[0].SectorY,
	}
	l.RoomsList[0].Connect = true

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

			if !nextRoom.Connect {
				nextRoomPos := Position{
					X: nextRoom.SectorX,
					Y: nextRoom.SectorY,
				}

				q.enqueue(nextRoomPos)

				nextRoom.Connect = true
			}
		}
	}

	for _, room := range l.RoomsList {
		if !room.Connect {
			connect = false
			break
		}
	}

	return connect
}

func (l *Level) RestoreItemsToCells() {
    for _, item := range l.Items {
        var pos Position
        var sym rune
        var itemType string
        
        switch i := item.(type) {
        case *Weapon:
            pos = i.Pos
            sym = i.Symbol
            itemType = i.ItemType
        case *Food:
            pos = i.Pos
            sym = i.Symbol
            itemType = i.ItemType
        case *Potion:
            pos = i.Pos
            sym = i.Symbol
            itemType = i.ItemType
        case *Scroll:
            pos = i.Pos
            sym = i.Symbol
            itemType = i.ItemType
        default:
            continue
        }
        if pos.Y < 0 || pos.Y >= l.Height || pos.X < 0 || pos.X >= l.Width {
            continue
        }
        cell := &l.Cells[pos.Y][pos.X]
        cell.Item = item
        cell.Symbol = sym
        cell.IType = itemType
        l.RenderMap[pos.Y][pos.X] = sym
    }
}
