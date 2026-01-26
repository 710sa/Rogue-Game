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
}

type Corridor struct {
	Points []Position
	Type   int
}

// func CreateRoom(num, x, y, width, height int) *Room {
// 	room := &Room{
// 		X:      x,
// 		Y:      y,
// 		width:  width,
// 		height: height,
// 	}
// 	enemyPosX := rand.Intn(width - 1)
// 	enemyPosY := rand.Intn(height - 1)
// 	itemPosX := rand.Intn(width - 1)
// 	itemPosY := rand.Intn(height - 1)
// 	room.enemies = append(room.enemies, CreateRandomEnemy(num, enemyPosX, enemyPosY))
// 	room.items = append(room.items, CreateRandomItem(num, itemPosX, itemPosY))
// 	return room
// }
