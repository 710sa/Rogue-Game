package domain

type Room struct {
	X, Y             int
	Width, Height    int
	SectorNum        int
	SectorX, SectorY int
	StartRoom        bool
	Connected        [4]*Room
	Doors            [4]Position
	Visited          bool
	Connect          bool
}

type Corridor struct {
	Points []Position
	Type   int
}

func updateVisitedRooms(l *Level) {
	sectionWidth := l.Width / 3
	sectionHeight := l.Height / 3

	pl := l.Player

	room := l.Rooms[pl.Pos.Y/sectionHeight][pl.Pos.X/sectionWidth]

	if room != nil {
		if pl.Pos.Y >= room.Y && pl.Pos.X >= room.X && pl.Pos.Y < (room.Y+room.Height) && pl.Pos.X < (room.X+room.Width) {
			room.Visited = true
		}
	}
}
