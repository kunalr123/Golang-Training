package main

import (
	"fmt"
	"strconv"
)

func divide(s1, s2 string) (int, error) {

	fmt.Println("divide function called with arguments:", s1, s2)
	n1, err := strconv.Atoi(s1)
	if err != nil {
		fmt.Println("Invalid first number:", s1)
		return 0, err
	}

	n2, err := strconv.Atoi(s2)
	if err != nil {
		fmt.Println("Invalid second number:", s2)
		return 0, err
	}
	if n2 == 0 {
		panic("division by zero is not allowed")
	}

	return n1 / n2, nil
}
