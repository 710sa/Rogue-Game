package main

import (
	//"math/rand"
	"src/domain"
)

func main() {
	level := domain.InitLevel(1)
	level.GenerateRooms()
	level.GeneratePlayerAndEnemies()
	level.PrintMap()
	//fmt.Println(level.Map)
	// player := domain.CreatePlayer(1, 1)
	// for i := range 5 {
	// 	enemy := domain.CreateRandomEnemy(1, i, i)
	// 	fmt.Println(enemy)
	// }
	// fmt.Println(player)

}
