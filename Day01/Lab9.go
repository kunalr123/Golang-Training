package main

import (
	"fmt"
)

func accept(name string, age int) {

	defer func() {
		r := recover()
		fmt.Println("Recovered in accept", r)
	}()

	if age > 100 {
		panic("MY CUSTOM  panic")
	}

	fmt.Println("name is", name, "and age is", age)

}

func main() {

	defer func() {
		r := recover()
		fmt.Println("Recovered in main", r)
	}()
	var name string
	var age int
	fmt.Println("Enter the name :")
	fmt.Scanln(&name)
	fmt.Println("Enter the age :")
	fmt.Scanln(&age)

	accept(name, age)

}
