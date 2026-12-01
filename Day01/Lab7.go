package main

import "fmt"

func retfn() func(str string) string {
	return func(str string) string {
		return "Hello, " + str
	}
}

func Adder() func(no int) int {
	sum := 0
	return func(no int) int {
		sum += no
		return sum
	}
}

func main() {
	f1 := retfn()
	fmt.Println("Return value with a:", f1("a"))

	f2 := Adder()
	fmt.Println("Return value with 5:", f2(50))
	fmt.Println("Return value with 5:", f2(10))
	fmt.Println("Return value with 5:", f2(10))
	fmt.Println("Return value with 5:", f2(10))
	fmt.Println("Return value with 5:", f2(10))
	fmt.Println("Return value with 5:", f2(10))
}
