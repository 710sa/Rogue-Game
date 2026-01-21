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
		item := domain.CreateRandomItem(1, i, i)
		fmt.Println("enemy:", enemy)
		fmt.Println("item:", item)
	}
	fmt.Println("player:", player)

}
