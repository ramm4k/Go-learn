package main
import (
	"math"
	"fmt"
)
func main(){
var pi64 = math.Pi
var pi32 float32 = math.Pi
 
fmt.Println(pi64) // Выводит: 3.141592653589793              
fmt.Println(pi32) // Выводит: 3.1415927

third := 1.0 / 3
fmt.Println(third) // Выводит: 0.3333333333333333        
fmt.Printf("%v\n", third) // Выводит: 0.3333333333333333 
fmt.Printf("%f\n", third) // Выводит: 0.333333   
fmt.Printf("%.3f\n", third) // Выводит: 0.333
fmt.Printf("%7.2f\n", third) // 
}
