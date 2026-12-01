package main

// func swap(a1, b1 string) (string, string) {
// 	println("Before swapping :", a1, b1)
// 	println("After Swapping :", b1, a1)
// 	return b1, a1
// }

// func main() {
// 	swap("siemens", "Teams")

// }

import (
	"fmt"
	"os"
)

func swapStrings(first, second string) (string, string) {
	return second, first
}
func main() {
	s1, s2 := swapStrings("Hello", "World")
	fmt.Println("After swapping: ", s1, s2)

	fmt.Println("OS Args:", os.Args)
	sum := 0
	for i := 1; i < len(os.Args); i++ {
		sum += len(os.Args[i])
	}
	fmt.Println("OS Args Sum ", sum)

	fmt.Println("OS Args Length:", len(os.Args))
	//func Hostname() (name string, err error)
	hostname, _ := os.Hostname()
	fmt.Println("Hostname:", hostname)

}
