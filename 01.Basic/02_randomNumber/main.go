package main

import (
	"fmt"
	"math/rand"
)

func main() {
	first := rand.Intn(10) + 1
	second := rand.Intn(10) + 1

	fmt.Println("Первое число:", first)
	fmt.Println("Второе число:", second)
}
