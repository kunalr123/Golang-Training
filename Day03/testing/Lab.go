package main

import "fmt"

func calc1(a, b int) (mult, div int) {
	mult, div = a*b, a/b
	return
}

func sum(a int, b int) int {
	fmt.Println("sum function called with arguments:", a, b)
	return a + b
}
func main() {
	fmt.Println("Sum of 10 and 20 is:", sum(10, 20))

	mult, div := calc1(100, 20)
	fmt.Println("Multiplication and Division of 10 and 20 is:", mult, div)
}
