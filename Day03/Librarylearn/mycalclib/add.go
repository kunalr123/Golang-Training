package calc

import "fmt"

func Add(a, b int) int {
	fmt.Println("Add invoked with ", a, b)
	return a + b
}
