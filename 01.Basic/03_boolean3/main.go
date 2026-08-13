package main

import (
    "fmt"
    "strings"
)

func main() {
    fmt.Println("You are in a dark cave.")

    command := "exit outside"
    exit := strings.Contains(command, "outside")

    fmt.Println("You leave the cave:", exit)

    room := "cave"
    if room == "cave" {
        fmt.Println("You are in the cave.")
    } else if room == "mountain" {
        fmt.Println("You are on the mountain.")
    } else {
        fmt.Println("You are at the cave entrance.")
    }

    year := 2000
    leap := year%400 == 0 || (year%4 == 0 && year%100 != 0)
    if leap {
        fmt.Println("2000 is a leap year.")
    } else {
        fmt.Println("2000 is not a leap year.")
    }

    roomName := "lake"
    switch roomName {
    case "cave":
        fmt.Println("Dark cave.")
    case "lake":
        fmt.Println("The ice is solid.")
    default:
        fmt.Println("Nothing found.")
    }
}
