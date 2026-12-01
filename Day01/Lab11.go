package main

import "fmt"

type Point struct {
	X int
	Y int
}

func (p Point) print() {
	fmt.Println("Print of Point:", p.X, p.Y)
}

func (p *Point) shift(dx int, dy int) {
	p.X += dx
	p.Y += dy
}

func shift(p Point, dx int, dy int) {
	p.X += dx
	p.Y += dy
}
func shiftP(p *Point, dx int, dy int) {
	p.X += dx
	p.Y += dy
}

func main() {
	p1 := Point{}
	fmt.Println("Before p1:", p1)
	p1 = Point{20, 200}
	fmt.Println("Before p1:", p1)
	p1 = Point{Y: 100}
	fmt.Println("After p1:", p1)
	p1 = Point{X: 110, Y: 210}
	fmt.Println("After p1:", p1)

	shift(p1, 10, 10)
	fmt.Println("After shift:", p1)
	shiftP(&p1, 10, 10)
	fmt.Println("After Pointer shift:", p1)

	p2 := Point{X: 50, Y: 500}
	p2.print()
	p2.shift(10, 10)
	p2.print()
}
