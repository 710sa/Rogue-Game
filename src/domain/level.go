package domain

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
			level.Cells[i][j].iType = "empty"
		}
	}

	return level
}

func (l *Level) canMoveTo(x, y int) int {
	switch l.Cells[y][x].iType {
	case "floor":
		return floor
	case "wall", "empty":
		return wall
	case "enemy":
		return enemy
	case "item":
		return item
	case "end":
		return end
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
