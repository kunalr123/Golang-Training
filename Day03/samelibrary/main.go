package main

import (
	calc "calc/calc"
	"fmt"
)

func main() {
	sum := calc.Add(30, 50)
	fmt.Println("Add returned ", sum)
}
