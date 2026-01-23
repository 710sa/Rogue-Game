package domain

import "math/rand"

type Level struct {
	num   int
	rooms []Room
}

func CreateLevel(num int) *Level {
	level := Level{
		num: num,
	}
	level.rooms = append(level.rooms, *CreateRoom(num, 2, 2, rand.Intn(4)+1, rand.Intn(4)+1))
	return &level
}
