package domain

import "math/rand"

func (l *Level) generateConnections() {
	l.GeneratePrimaryConnections()
	l.GenerateSecondaryConnections()
	l.generateDoors()
	l.generateCorridorsGeometry()
	l.addCorridorsToMap()
}

func (l *Level) GeneratePrimaryConnections() {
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

func (l *Level) GenerateSecondaryConnections() {
	for i := range len(l.RoomsList) - 1 {
		cur := l.RoomsList[i]
		next := l.RoomsList[i+1]

		if cur.SectorY == next.SectorY && cur.Connected[RIGHT] == nil {
			cur.Connected[RIGHT] = next
			next.Connected[LEFT] = cur
		} else if cur.SectorY == next.SectorY && cur.Connected[RIGHT] != nil && next.Connected[LEFT] == nil && next.Connected[TOP] == nil {
			next.Connected[TOP] = l.RoomsList[i-1]
			l.RoomsList[i-1].Connected[RIGHT] = next
		} else if cur.SectorY-next.SectorY == -1 && cur.Connected[BOTTOM] == nil {
			if cur.SectorX < next.SectorX {
				cur.Connected[BOTTOM] = next
				next.Connected[LEFT] = cur
			} else if cur.SectorX > next.SectorX && next.Connected[RIGHT] != nil {
				cur.Connected[BOTTOM] = l.RoomsList[i+2]
				l.RoomsList[i+2].Connected[RIGHT] = cur
			} else {
				cur.Connected[BOTTOM] = next
				next.Connected[RIGHT] = cur
			}
		} else if cur.SectorY-next.SectorY == -2 {
			cur.Connected[BOTTOM] = next
			next.Connected[TOP] = cur
		}
	}
}

func (l *Level)  generateDoors() {
	for _, room := range l.RoomsList {
		if room.Connected[TOP] != nil {
			doorX := room.X + 1 + rand.Intn(room.Width-2)
			doorY := room.Y - 1

			room.Doors[TOP] = Position{X: doorX, Y: doorY}

			if doorY >= 0 && doorY < l.Height && doorX >= 0 && doorX < l.Width {
				l.Cells[doorY][doorX].IType = "floor"
				l.Cells[doorY][doorX].Symbol = symFloor
			}
		}

		if room.Connected[RIGHT] != nil {
			doorX := room.X + room.Width
			doorY := room.Y + 1 + rand.Intn(room.Height-2)

			room.Doors[RIGHT] = Position{X: doorX, Y: doorY}

			if doorY >= 0 && doorY < l.Height && doorX >= 0 && doorX < l.Width {
				l.Cells[doorY][doorX].IType = "floor"
				l.Cells[doorY][doorX].Symbol = symFloor
			}
		}

		if room.Connected[BOTTOM] != nil {
			doorX := room.X + 1 + rand.Intn(room.Width-2)
			doorY := room.Y + room.Height

			room.Doors[BOTTOM] = Position{X: doorX, Y: doorY}

			if doorY >= 0 && doorY < l.Height && doorX >= 0 && doorX < l.Width {
				l.Cells[doorY][doorX].IType = "floor"
				l.Cells[doorY][doorX].Symbol = symFloor
			}
		}

		if room.Connected[LEFT] != nil {
			doorX := room.X - 1
			doorY := room.Y + 1 + rand.Intn(room.Height-2)

			room.Doors[LEFT] = Position{X: doorX, Y: doorY}

			if doorY >= 0 && doorY < l.Height && doorX >= 0 && doorX < l.Width {
				l.Cells[doorY][doorX].IType = "floor"
				l.Cells[doorY][doorX].Symbol = symFloor
			}
		}
	}
}

func (l *Level) generateCorridorsGeometry() {
	for _, room := range l.RoomsList {
		if room.Connected[RIGHT] != nil && room.Connected[RIGHT].Connected[LEFT] == room {
			l.generateLeftToRightCorridor(room, room.Connected[RIGHT])
		}

		if room.Connected[RIGHT] != nil && room.Connected[RIGHT].Connected[TOP] == room {
			l.generateRightToTopCorridor(room, room.Connected[RIGHT])
		}

		if room.Connected[BOTTOM] != nil {
			diffY := room.SectorY - room.Connected[BOTTOM].SectorY
			diffX := room.SectorX - room.Connected[BOTTOM].SectorX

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

func (l *Level) generateRightToTopCorridor(leftRoom, rightRoom *Room) {
	fromDoor := leftRoom.Doors[RIGHT]
	toDoor := rightRoom.Doors[TOP]

	corridor := Corridor{
		Type: RIGHT_TO_TOP_CORRIDOR,
		Points: []Position{
			fromDoor,
			{X: toDoor.X, Y: fromDoor.Y},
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
		case RIGHT_TO_TOP_CORRIDOR:
			l.drawHorisontalLine(cor.Points[0], cor.Points[1])
			l.drawVerticalLine(cor.Points[1], cor.Points[2])
		default:
			return
		}
	}
}

func (l *Level) drawHorisontalLine(point1, point2 Position) {
	for x := min(point1.X, point2.X); x <= max(point1.X, point2.X); x++ {
		l.Cells[point1.Y][x].Symbol = symFloor
		l.Cells[point1.Y][x].IType = "floor"
	}
}

func (l *Level) drawVerticalLine(point1, point2 Position) {
	for y := min(point1.Y, point2.Y); y <= max(point1.Y, point2.Y); y++ {
		l.Cells[y][point1.X].Symbol = symFloor
		l.Cells[y][point1.X].IType = "floor"
	}
}
