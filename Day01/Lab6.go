package main

import "fmt"

//Libary functions  - function as a arguments
func process(a, b int, pf func(int, int) int) {
	fmt.Println("process function called with arguments:", a, b)
	fmt.Println("Result = ", pf(a, b))
}
func sum(a int, b int) int {
	fmt.Println("sum function called with arguments:", a, b)
	return a + b
}
func sub(a, b int) int {
	fmt.Println("sub function called with arguments:", a, b)
	return a - b
}
func main() {
	a, b := 10, 20
	process(a, b, sum)
	process(a, b, sub)
}
