package main

import (
	"fmt"
	"math/rand"
)

func main() {
	count := 0
	for count < 5 {
		num := rand.Intn(10) + 1
		fmt.Println("Случайное число:", num)
		count++
	}

	fmt.Println("Вне цикла переменная num уже недоступна.")
}
