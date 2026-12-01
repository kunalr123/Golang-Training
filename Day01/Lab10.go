package main

import "fmt"

func shift(x int, y *int) {
	fmt.Println("shift function called with :", x, *y)
	x, *y = x+10, *y+10
	fmt.Println("shift function after modification :", x, *y)
}
func main() {
	i, j := 10, 10
	fmt.Println("Before shift i, j:", i, j)
	shift(i, &j)
	fmt.Println("After shift i, j:", i, j)
}
