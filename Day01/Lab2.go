package main

import "fmt"

func test(str string) string {
	fmt.Println("test function called with argument:", str)
	return "Hello," + str
}

func main() {

	var a1 int //golang assigns a1 =0
	var a2 int = 100
	println("Value of a1: ", a1)
	println("Value of a2: ", a2)

	var b = 10
	fmt.Println("value of b: ", b)

	c := 10 //must declared and assigned
	fmt.Println("Value of c:", c)

	str := "Hello"
	fmt.Println("Value of str:", str)

	// c := 12
	// fmt.Println("Value of c:", c)

	// c, str := 20 , "World"
	// fmt.Println("Value of c1:", c, "Value of str1:", str)

	c1, str := 20, "World"
	fmt.Println("Value of c1:", c1, "Value of str1:", str)

	// a,b,c := 1,"aaa",30.00
	// fmt.Println("Value of a:", a, "Value of b1:", b, "Value of c:", c)

	a, b1, c := 1, "aaa", 30.00
	fmt.Println("Value of a:", a, "Value of b1:", b1, "Value of c:", c)

	fmt.Println("Return value with a:", test("a"))

}
