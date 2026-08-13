package main

import (
	"fmt"
	"math/rand"
)

const sencondsPerDay = 86400

func main() {
	distance := 62100000 // km to Mars from Earth
	company := ""
	trip := ""

	fmt.Println("Spaceline        Days Trip type  Price")
	fmt.Println("======================================")

	for count := 0; count < 10; count++ {
		switch rand.Intn(3) {
		case 0:
			company = "SpaceX"
		case 1:
			company = "NASA"
		case 2:
			company = "Blue Origin"
		}
		speed := rand.Intn(15) + 16                   //kms from 16-30
		duration := distance / speed / sencondsPerDay //days
		price := 20.0 + speed

		if rand.Intn(2) == 1 {
			trip = "Round-trip"
			price = price * 2
		} else {
			trip = "One-way"
		}

		fmt.Printf("%-16v %4v %-10v $%4v\n", company, duration, trip, price)
	}

}
