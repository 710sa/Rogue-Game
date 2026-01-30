package domain

import (
	"math/rand"
	"sort"
)

func (l *Level) hasRoomAt(y, x int) bool {
	for _, room := range l.RoomsList {
		if room.SectorX == x && room.SectorY == y {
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
						SectorX:   x,
						SectorY:   y,
						SectorNum: y*3 + x,
						Connect:   false,
						Visited:   false,
					}

					l.Rooms[y][x] = room

					l.RoomsList = append(l.RoomsList, room)

					l.addRoomToMap(room)

					countRooms++
				}
			}
		}
	}

	sort.Slice(l.RoomsList, func(i, j int) bool { return l.RoomsList[i].SectorNum < l.RoomsList[j].SectorNum })
}

func (l *Level) addRoomToMap(room *Room) {
	for i := room.Y; i < room.Y+room.Height; i++ {
		for j := room.X; j < room.X+room.Width; j++ {
			l.Cells[i][j].Symbol = symFloor
			l.Cells[i][j].IType = "floor"
		}
	}

	for i := room.X - 1; i <= room.X+room.Width; i++ {
		l.Cells[room.Y-1][i].Symbol = symWall
		l.Cells[room.Y-1][i].IType = "wall"
		l.Cells[room.Y+room.Height][i].Symbol = symWall
		l.Cells[room.Y+room.Height][i].IType = "wall"
	}

	for i := room.Y; i <= room.Y+room.Height; i++ {
		l.Cells[i][room.X-1].Symbol = symWall
		l.Cells[i][room.X-1].IType = "wall"
		l.Cells[i][room.X+room.Width].Symbol = symWall
		l.Cells[i][room.X+room.Width].IType = "wall"
	}
}
