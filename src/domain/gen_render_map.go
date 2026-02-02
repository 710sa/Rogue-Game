package domain

func (g *Game) clearMap() {
	if g.Level.RenderMap == nil {
		g.Level.RenderMap = make([][]rune, g.Level.Height)
		for i := range g.Level.RenderMap {
			g.Level.RenderMap[i] = make([]rune, g.Level.Width)
		}
	}
	for y := 0; y < g.Level.Height; y++ {
		for x := 0; x < g.Level.Width; x++ {
			g.Level.RenderMap[y][x] = ' '
		}
	}
}

func (g *Game) addFullRoomToMap(room *Room) {
	for i := room.Y; i < room.Y+room.Height; i++ {
		for j := room.X; j < room.X+room.Width; j++ {
			g.Level.RenderMap[i][j] = symFloor
		}
	}
	g.addWallsToMap(room)
}

func (g *Game) addWallsToMap(room *Room) {
	for i := room.X - 1; i <= room.X+room.Width; i++ {
		g.Level.RenderMap[room.Y-1][i] = symWall
		g.Level.RenderMap[room.Y+room.Height][i] = symWall
	}

	for i := room.Y; i <= room.Y+room.Height; i++ {
		g.Level.RenderMap[i][room.X-1] = symWall
		g.Level.RenderMap[i][room.X+room.Width] = symWall
	}

	for i := 0; i < 4; i++ {
		if room.Connected[i] != nil {
			g.Level.RenderMap[room.Doors[i].Y][room.Doors[i].X] = ' '
		}
	}
}

func (g *Game) addRooms() {
	pl := g.Player
	for _, room := range g.Level.RoomsList {
		if pl.Pos.Y >= room.Y && pl.Pos.X >= room.X && pl.Pos.Y < (room.Y+room.Height) && pl.Pos.X < (room.X+room.Width) {
			g.addFullRoomToMap(room)
		} else if room.Visited {
			g.addWallsToMap(room)
		}
	}
}

func (g *Game) playerEnemyInOneRoom(en *Enemy) bool {
	sectionWidth := g.Level.Width / 3
	sectionHeight := g.Level.Height / 3

	roomEn := g.Level.Rooms[en.Pos.Y/sectionHeight][en.Pos.X/sectionWidth]

	var res bool = false

	if roomEn != nil {
		if en.Pos.Y >= roomEn.Y && en.Pos.X >= roomEn.X && en.Pos.Y < (roomEn.Y+roomEn.Height) && en.Pos.X < (roomEn.X+roomEn.Width) && g.Level.Player.Pos.Y >= roomEn.Y && g.Level.Player.Pos.X >= roomEn.X && g.Level.Player.Pos.Y < (roomEn.Y+roomEn.Height) && g.Level.Player.Pos.X < (roomEn.X+roomEn.Width) {
			res = true
		}
	}
	return res
}

func (g *Game) addEnemies() {
	for _, en := range g.Level.Enemies {
		if g.playerEnemyInOneRoom(en) {
			g.Level.RenderMap[en.Pos.Y][en.Pos.X] = en.Symbol
		}
	}
}

func (g *Game) playerItemInOneRoom(item any) {
	var pos Position
	var sym rune

	switch i := item.(type) {
	case *Weapon:
		pos = i.Pos
		sym = i.Symbol
	case *Food:
		pos = i.Pos
		sym = i.Symbol
	case *Potion:
		pos = i.Pos
		sym = i.Symbol
	case *Scroll:
		pos = i.Pos
		sym = i.Symbol
	default:
		return
	}

	sectionWidth := g.Level.Width / 3
	sectionHeight := g.Level.Height / 3

	roomIt := g.Level.Rooms[pos.Y/sectionHeight][pos.X/sectionWidth]

	if roomIt != nil {
		if pos.Y >= roomIt.Y && pos.X >= roomIt.X && pos.Y < (roomIt.Y+roomIt.Height) && pos.X < (roomIt.X+roomIt.Width) && g.Level.Player.Pos.Y >= roomIt.Y && g.Level.Player.Pos.X >= roomIt.X && g.Level.Player.Pos.Y < (roomIt.Y+roomIt.Height) && g.Level.Player.Pos.X < (roomIt.X+roomIt.Width) {
			g.Level.RenderMap[pos.Y][pos.X] = sym
		}
	}
}

func (g *Game) addItems() {
	for _, item := range g.Level.Items {
		g.playerItemInOneRoom(item)
	}
}

func (g *Game) fieldOfView() {
	pl := g.Level.Player
	radius := 5

	for dx := -radius; dx <= radius; dx++ {
		for dy := -radius; dy <= radius; dy++ {
			x := pl.Pos.X + dx
			y := pl.Pos.Y + dy
			if x >= 0 && x < g.Level.Width && y >= 0 && y < g.Level.Height {
				if g.isVisible(x, y) {
					g.Level.RenderMap[y][x] = g.Level.Cells[y][x].Symbol
				}
			}
		}
	}
}

func (g *Game) isVisible(targetX, targetY int) bool {
	start := g.Level.Player.Pos
	end := Position{
		X: targetX,
		Y: targetY,
	}

	deltaX := abs(end.X - start.X)
	deltaY := abs(end.Y - start.Y)

	var signX, signY int
	if start.X < end.X {
		signX = 1
	} else {
		signX = -1
	}
	if start.Y < end.Y {
		signY = 1
	} else {
		signY = -1
	}

	d := deltaX - deltaY
	x, y := start.X, start.Y

	for {
		if x == end.X && y == end.Y {
			break
		}

		if g.Level.Cells[y][x].IType == "wall" || g.Level.Cells[y][x].IType == "empty" {
			return false
		}

		d2 := d * 2
		if d2 > -deltaY {
			d -= deltaY
			x += signX
		}
		if d2 < deltaX {
			d += deltaX
			y += signY
		}
	}
	return true
}

func (g *Game) CreateRenderMap() {
	g.clearMap()
	g.addRooms()
	g.addEnemies()
	g.addItems()
	g.fieldOfView()
}
