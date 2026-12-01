package main

import (
	"fmt"
)

func main() {
	/*	var a [5]int
		fmt.Println("a: ", a , "len(a):", len(a))
		primes := [6]int{2, 3, 5, 7, 11, 13}
		fmt.Println("primes:", primes)
		fmt.Println("primes[0]:", primes[0])
		primes[5]= 4444
		i := 5
		fmt.Println("primes[i]:", primes[i])

		sl1 := primes[:]
		fmt.Println("sl1:", sl1)
		sl1[0] = 1111
		fmt.Println("sl1:", sl1)
		fmt.Println("primes:", primes)
		sl1[2]=1222

		sl2 := []int{12, 13, 15, 17, 111, 113}
		fmt.Println("sl2:", sl2)
	*/
	sl3 := make([]int, 2)
	fmt.Println("sl3:", sl3)
	sl3[0] = 1000
	sl3[1] = 100
	fmt.Println("sl3:", sl3, "len(sl3):", len(sl3), "cap(sl3):", cap(sl3))
	sl3 = append(sl3, 3)
	fmt.Println("sl3:", sl3, "len(sl3):", len(sl3), "cap(sl3):", cap(sl3))

	sl3 = append(sl3, 4)
	fmt.Println("sl3:", sl3, "len(sl3):", len(sl3), "cap(sl3):", cap(sl3))
	sl3 = append(sl3, 5)
	sl3 = append(sl3, 5)
	sl3 = append(sl3, 5)
	sl3 = append(sl3, 5)
	fmt.Println("sl3:", sl3, "len(sl3):", len(sl3), "cap(sl3):", cap(sl3))
	sl3 = append(sl3, 5)
	fmt.Println("sl3:", sl3, "len(sl3):", len(sl3), "cap(sl3):", cap(sl3))

}
