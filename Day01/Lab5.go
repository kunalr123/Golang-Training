package main

import (
	"fmt"
	"sort"
)

func main() {
	/* Accept a number from user and print Fibonacci series till that number
	var cnt int
	fmt.Println("Enter a number ")
	fmt.Scanln(&cnt)
	fmt.Println("Fibonacci series till ", cnt, " is: ")
	n1, n2 := 0, 1
	fmt.Print(n1, " ",n2, " ")
	for n1+n2 < cnt {
		n1, n2 = n2, n1+n2
		fmt.Print(n2, " ")
	}
	*/
	//Accept 5 strings from user and sort and print the same
	var sarr [5]string
	fmt.Println(sarr)
	println("Enter 5 strings ")
	for i := 0; i < len(sarr); i++ {
		fmt.Scanln(&sarr[i])
	}
	sort.Strings(sarr[:])
	fmt.Println("using sort by assiging variables", sarr)

}
