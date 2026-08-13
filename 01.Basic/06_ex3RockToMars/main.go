package main

import "fmt"

func main() {
	const hoursADay = 24
	var days = 28
	var distance = 56000000 // km to Mars from Earth

	fmt.Println(distance/(days*hoursADay), "km/h")
}
