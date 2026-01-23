package main

import (
	"fmt"
	"src/domain"
)

func main() {
	level := domain.CreateLevel(1)

	fmt.Println(level)
}
