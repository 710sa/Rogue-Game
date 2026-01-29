package domain

type Room struct {
	X, Y             int
	Width, Height    int
	sectorNum        int
	sectorX, sectorY int
	StartRoom        bool
	Connected        [4]*Room
	Doors            [4]Position
	//Visited          bool
	connect bool
}

type Corridor struct {
	Points []Position
	Type   int
}
