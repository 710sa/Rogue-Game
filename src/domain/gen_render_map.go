package domain

func (g *Game) clearMap() {
	for y := range g.level.Height {
		for x := range g.level.Width {
			g.level.RenderMap[y][x] = ' '
		}
	}
}

func (g *Game) addFullRoomToMap(room *Room) {
	for i := room.Y; i < room.Y+room.Height; i++ {
		for j := room.X; j < room.X+room.Width; j++ {
			g.level.RenderMap[i][j] = symFloor
		}
	}
	g.addWallsToMap(room)
}

func (g *Game) addWallsToMap(room *Room) {
	for i := room.X - 1; i <= room.X+room.Width; i++ {
		g.level.RenderMap[room.Y-1][i] = symWall
		g.level.RenderMap[room.Y+room.Height][i] = symWall
	}

	for i := room.Y; i <= room.Y+room.Height; i++ {
		g.level.RenderMap[i][room.X-1] = symWall
		g.level.RenderMap[i][room.X+room.Width] = symWall
	}

	for i := 0; i < 4; i++ {
		if room.Connected[i] != nil {
			g.level.RenderMap[room.Doors[i].Y][room.Doors[i].X] = ' '
		}
	}
}

func (g *Game) addRooms() {
	pl := g.player
	for _, room := range g.level.RoomsList {
		if pl.pos.Y >= room.Y && pl.pos.X >= room.X && pl.pos.Y < (room.Y+room.Height) && pl.pos.X < (room.X+room.Width) {
			g.addFullRoomToMap(room)
		} else if room.Visited {
			g.addWallsToMap(room)
		}
	}
}

func (g *Game) playerEnemyInOneRoom(en *Enemy) bool {
	sectionWidth := g.level.Width / 3
	sectionHeight := g.level.Height / 3

	roomEn := g.level.Rooms[en.pos.Y/sectionHeight][en.pos.X/sectionWidth]

	var res bool = false

	if roomEn != nil {
		if en.pos.Y >= roomEn.Y && en.pos.X >= roomEn.X && en.pos.Y < (roomEn.Y+roomEn.Height) && en.pos.X < (roomEn.X+roomEn.Width) && g.level.Player.pos.Y >= roomEn.Y && g.level.Player.pos.X >= roomEn.X && g.level.Player.pos.Y < (roomEn.Y+roomEn.Height) && g.level.Player.pos.X < (roomEn.X+roomEn.Width) {
			res = true
		}
	}
	return res
}

func (g *Game) addEnemies() {
	for _, en := range g.level.Enemies {
		if g.playerEnemyInOneRoom(en) {
			g.level.RenderMap[en.pos.Y][en.pos.X] = en.symbol
		}
	}
}

func (g *Game) playerItemInOneRoom(item any) {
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

	sectionWidth := g.level.Width / 3
	sectionHeight := g.level.Height / 3

	roomIt := g.level.Rooms[pos.Y/sectionHeight][pos.X/sectionWidth]

	if roomIt != nil {
		if pos.Y >= roomIt.Y && pos.X >= roomIt.X && pos.Y < (roomIt.Y+roomIt.Height) && pos.X < (roomIt.X+roomIt.Width) && g.level.Player.pos.Y >= roomIt.Y && g.level.Player.pos.X >= roomIt.X && g.level.Player.pos.Y < (roomIt.Y+roomIt.Height) && g.level.Player.pos.X < (roomIt.X+roomIt.Width) {
			g.level.RenderMap[pos.Y][pos.X] = sym
		}
	}
}

func (g *Game) addItems() {
	for _, item := range g.level.Items {
		g.playerItemInOneRoom(item)
	}
}

func (g *Game) fieldOfView() {
	pl := g.level.Player
	radius := 5

	for dx := -radius; dx <= radius; dx++ {
		for dy := -radius; dy <= radius; dy++ {
			x := pl.pos.X + dx
			y := pl.pos.Y + dy
			if x >= 0 && x < g.level.Width && y >= 0 && y < g.level.Height {
				if g.isVisible(x, y) {
					g.level.RenderMap[y][x] = g.level.Cells[y][x].Symbol
				}
			}
		}
	}
}

func (g *Game) isVisible(targetX, targetY int) bool {
	start := g.level.Player.pos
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

		if g.level.Cells[y][x].iType == "wall" || g.level.Cells[y][x].iType == "empty" {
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
