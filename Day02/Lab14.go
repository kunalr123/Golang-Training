package main

import "fmt"

// func main() {
// 	p1 := Point{1, 2}
// 	fmt.Println("p1:", p1)
// 	var mycon myconvert
// 	mycon = p1
// 	mycon.print()

// }

// func (p Point) print() {
// 	fmt.Println("print function callled", p)
// }

// type myconvert interface {
// 	print()
// }

// type Point struct {
// 	X, Y int
// }

type Person struct {
	Name string
	age  int
}

func (p Person) string() string {
	return fmt.Sprintf("%s %d", p.Name, p.age)
}

func main() {
	a := Person{"hfd", 2}
	z := Person{"hbfd", 45}

	fmt.Println(a, z)
}
