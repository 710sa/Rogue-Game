package domain

type Room struct {
	X, Y             int
	Width, Height    int
	sectorNum        int
	sectorX, sectorY int
	StartRoom        bool
	Connected        [4]*Room
	Doors            [4]Position
	Visited          bool
	connect          bool
}

type Corridor struct {
	Points []Position
	Type   int
}

func updateVisitedRooms(l *Level) {
	sectionWidth := l.Width / 3
	sectionHeight := l.Height / 3

	pl := l.Player

	room := l.Rooms[pl.pos.Y/sectionHeight][pl.pos.X/sectionWidth]

	if room != nil {
		if pl.pos.Y >= room.Y && pl.pos.X >= room.X && pl.pos.Y < (room.Y+room.Height) && pl.pos.X < (room.X+room.Width) {
			room.Visited = true
		}
	}
}
