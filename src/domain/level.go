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
	Cells              [][]Cell
	Items              []any
	Corridors          []Corridor
	Messages           []string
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
			level.Cells[i][j].IType = "empty"
		}
	}

	return level
}

func (l *Level) GenerateLevel() {
	l.generateRooms()
	l.generateConnections()
	l.generatePlayerAndExit()
	l.generateEnemies()
	l.generateItems()
}
