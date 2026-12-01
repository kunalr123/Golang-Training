package main

import "fmt"

func sum(a int, b int) int {
	fmt.Println("the sum of a,b: ", a, b)
	return a + b
}

func sub(a, b int) int {
	fmt.Println("sub function called with arguments:", a, b)
	return a - b
}

func calc(a, b int) (int, int) {
	fmt.Println("calc function called with arguments:", a, b)
	return a + b, a - b

}

func calc1(a, b int) (mult, div int) {
	mult, div = a*b, a/b
	return
}

func main() {
	fmt.Println("Sum of 10 and 20 is:", sum(10, 20))
	fmt.Println("Subtraction of 20 and 10 is:", sub(20, 10))

	//    add,sub := calc(10, 20)
	//    fmt.Println("Sum  of 10 and 20 is:",add ,sub)  //if both want

	add, _ := calc(10, 20)
	fmt.Println("Sum  of 10 and 20 is:", add) //only one want

	// mult, _ := calc1(100, 20)
	// fmt.Println("Multiplication and Division of 10 and 20 is:", mult)

	mult, div := calc1(100, 20)
	fmt.Println("Multiplication and Division of 10 and 20 is:", mult, div)

}
