package main

import (
	"fmt"
	//"math/rand"
	"src/domain"
)

func main() {
	player := domain.CreatePlayer(1, 1)
	for i := range 5 {
		enemy := domain.CreateRandomEnemy(1, i, i)
		fmt.Println(enemy)
	}
	fmt.Println(player)

}
