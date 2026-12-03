package main

import (
	"fmt"

	calc "mycalclib"
)

func main() {
	sum := calc.Add(30, 50)
	fmt.Println("Add returned ", sum)

	sub := calc.Sub(30, 50)
	fmt.Println("Add returned ", sub)
}
