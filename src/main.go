package main

import (
	//"math/rand"
	"src/domain"
)

func main() {
	level := domain.InitLevel(1)
	level.GenerateLevel()
	level.PrintMap()

}
