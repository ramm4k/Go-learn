package main

import "fmt"

func main() {
	num := 6

	switch num%2 == 0 {
	case true:
		fmt.Println("even value")
	case false:
		fmt.Println("odd value")
	}

	word := "a b c d"
	for _, ch := range word {
		switch ch {
		case 'a', 'e', 'i', 'o', 'u':
			fmt.Printf("%c — гласная\n", ch)
		default:
			fmt.Printf("%c — согласная или символ\n", ch)
		}
	}
}
