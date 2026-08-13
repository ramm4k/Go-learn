/* package main
import (
    "fmt"
)
func main() {
 
    switch num := 6; num % 2 == 0 { // разделение необязательного оператора
 
    case true:
        fmt.Println("even value")
 
    case false:
        fmt.Println("odd value")
    }
}
*/
/*
package main
import (
	"fmt"
)
func main() {
	w := "a b c \td \nefg hi"

	for _, e := range w{
		switch e{
			case 'a', 'e', 'i', 'o', 'u':
				break
		}
	}
*/

package main 
import "fmt"
func main() { 
 
    var data interface{} 
    
    data = 112523652346.23463246345 //число с плавающей точкой
 
    switch mytype:= data.(type) { // определение типа переменной data
        
    case string: 
        fmt.Println("string")
 
    case bool: 
        fmt.Println("boolean") 
 
    case float64: 
        fmt.Println("float64 type") 
 
    case float32: 
        fmt.Println("float32 type") 
 
    case int: 
        fmt.Println("int") 
 
    default: 
        fmt.Printf("%T", mytype) // вывод типа переменной data
    } 
}
