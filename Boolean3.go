/*package main
import (
	"fmt"
	"strings"
)

func main() {
    fmt.Println("Вы находитесь в темной пещере.")
 
    var command = "выйти наружу"
    var exit = strings.Contains(command, "наружу")
 
    fmt.Println("Вы покидаете пещеру:", exit) // Выводит: Вы покидаете пещеру: true     
 } */
// var wearShades = true - объявление переменной
// fmt.Println("яблоко" > "банан") - сравнение строк
/*package main
 
import "fmt"
 
func main() {
    var room = "пещера"
 
    if room == "пещера" { /
		fmt.Println("Вы находитесь в темной пещере.")
	}
	else if room == "гора" { // в противном случае, если room равен "гора"                                          
         fmt.Println("Вы находитесь на вершине горы.")
    }
	else if room == "вход"{
		fmt.Println("Вы находитесь у входа в пещеру.")
	}
}
*/
/*
package main
import (
	"fmt"
)
 
func main() {
	fmt.Println("На дворе 2000 год. Он високосный?")
 
	var year = 2000
	var leap = year%400 == 0 || (year%4 == 0 && year%100 != 0)
 
	if leap {
    	    fmt.Println("Этот год високосный!")
	} else {
    	    fmt.Println("К сожалению, нет. Этот год не високосный.")
	}
}
*/
//Оператор switch
/*package main
 
import (
	"fmt"
)
 
func main() {
	var room = "озеро"
 
	switch { // Выражения для каждого случая                                              
	case room == "пещера":
    	    fmt.Println("Вы находитесь в тускло освещенной пещере.")
	case room == "озеро":
    	    fmt.Println("Лед кажется достаточно крепким.")
            fallthrough // Переходит на следующий случай                                     
	case room == "глубина":
            fmt.Println("Вода такая холодная, что сводит кости.")
	}
}
*/
//Задача на поиск случайного заданного числа из промежутка
package main

import(
	"fmt"
	"math/rand"
)
func main(){
	var random = 488

	for{
		var v = rand.Intn(1000)
		if v < random {
			fmt.Println("Случайное число меньше заданного:", v)
		}	else if v > random {
				fmt.Println("Случайное число больше заданного:", v)
		}	else {
				fmt.Println("Случайное число равно заданному:", v)
				break
		}
	}
}
