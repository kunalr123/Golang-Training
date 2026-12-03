package calc

import (
	"fmt"
)

func Sub(a, b int) int {
	fmt.Println("Sub invoked with ", a, b)
	return a - b
}
