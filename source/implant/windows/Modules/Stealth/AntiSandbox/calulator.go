package AntiSandbox

import "fmt"

func Calulator() {
	fmt.Println("print your 1. number")
	var number1 int
	var number2 int
	fmt.Scan(&number1) 
	fmt.Println("print your 2. number")
	fmt.Scan(&number2) 
	fmt.Println("+:", number1 + number2)
	fmt.Println("-:", number1+number2)
	fmt.Println("/:", number1+number2)
	fmt.Println("*:", number1+number2)
}