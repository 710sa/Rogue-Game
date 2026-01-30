package domain

type Room struct {
	X, Y             int
	Width, Height    int
	SectorNum        int
	SectorX, SectorY int
	StartRoom        bool
	Connected        [4]*Room
	Doors            [4]Position
	//Visited          bool
	Connect bool
}

type Corridor struct {
	Points []Position
	Type   int
}
