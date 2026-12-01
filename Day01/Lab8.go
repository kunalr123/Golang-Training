package main

import (
	"fmt"
	"strconv"
)

func test() {
	//n := 1000
	for i := 0; i < 5; i++ {
		defer fmt.Println("start of test", i)
	}
}
func divide(s1, s2 string) int {
	defer func() {
		r := recover()
		fmt.Println("Recovered in divide", r)
	}()
	fmt.Println("divide function called with arguments:", s1, s2)
	//func Atoi(s string) (int, error)
	n1, err := strconv.Atoi(s1)
	fmt.Println("n1:", n1, "error:", err)
	n2, _ := strconv.Atoi(s2)
	if n2 == 0 {
		panic("MY CUSTOM  zero NOT ALLOWED")
	}
	fmt.Println("after n2 check ")
	return n1 / n2
}
func main() {
	defer fmt.Println("----------Hello ")
	test()
	fmt.Println("Result:", divide("10", "2"))
	fmt.Println("Result:", divide("a10", "2"))
	fmt.Println("Result:", divide("10", "2a"))
	//	fmt.Println("Result:", divide("10", "a"))

}
