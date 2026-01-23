package domain

import (
	"math/rand"
)

type Cells struct {
	x, y int
	isRoom bool
}

type Level struct {
	num   int
	rooms []Room
}

func CreateLevel(num int) *Level {
	level := Level{
		num: num,
	}
	template := createRandomTemplate()
	for i := range 3 {
		for j := range 3 {
			if template[i][j].isRoom {
				level.rooms = append(level.rooms, *CreateRoom(1, template[i][j].x, template[i][j].y, rand.Intn(4) + 2, rand.Intn(4) + 2))
			}
		}
	}
	return &level
}
	



func createRandomTemplate() [3][3]Cells {
	count := 0
	template := [3][3]Cells{
	
	{
	{x: 0, y: 0, isRoom: false},
	{x: 25, y: 0, isRoom: false},
	{x: 50, y: 0, isRoom: false},
	},
	{
	{x: 0, y: 25, isRoom: false},
	{x: 25, y: 25, isRoom: false},
	{x: 50, y: 25, isRoom: false},
	},
	{
	{x: 0, y: 50, isRoom: false},
	{x: 25, y: 50, isRoom: false},
	{x: 50, y: 50, isRoom: false},
	},
	}
	for count < 4 {
		count = generateTemplate(&template)

	}
	return template
}

func generateTemplate(template *[3][3]Cells) int {
	count := 0
	for i := range 3 {
		for j := range 3 {
			if count > 6 {
				break
			}
			template[i][j].isRoom = []bool{true, false}[rand.Intn(2)]
			if template[i][j].isRoom {
				count++
			}
		}
	}
	return count
} 
	



