package main

import (
	"fmt"
	"sync"
)

// const count = 1000

// func main() {
// 	go helper("-")
// 	go helper("*")
// 	go helper("x")
// 	//Option 1 - Sleep
// 	// time.Sleep(5 * time.Second)
// 	// time.Sleep(time.Duration(rand.Intn(5)) * time.Second)
// 	//Option 2 - input

// }
// func helper(str string) {
// 	for i := 0; i < count; i++ {
// 		fmt.Print(str)
// 	}
// }

// const count = 10

// var ch = ""

// func main() {
// 	go helper("Pizza")
// 	go helper("Pasta")
// 	go helper("Burger")
// 	//Option 1 - Sleep
// 	//time.Sleep(5 * time.Second)
// 	//Option 2 - input
// 	i := 0
// 	fmt.Println("Enter a number to continue")
// 	fmt.Scanln(&i)
// }
// func helper(str string) {
// 	for i := 0; i < count && ch == ""; i++ {
// 		fmt.Println(str, " ", i)
// 		time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
// 	}
// 	if ch == "" {
// 		ch = str
// 		fmt.Println("Finished...... ", ch)
// 	}
// }

// var wg sync.WaitGroup

// const count = 1000

// func main() {
// 	wg.Add(3)
// 	go func() {
// 		defer wg.Done()
// 		helper("-")
// 	}()
// 	go func() {
// 		defer wg.Done()
// 		go helper("*")
// 	}()
// 	go func() {
// 		defer wg.Done()
// 		go helper("x")
// 	}()

// 	fmt.Println("Just before wait ")
// 	wg.Wait()
// 	fmt.Println("Done Main !!")
// }
// func helper(str string) {
// 	for i := 0; i < count; i++ {
// 		fmt.Print(str)
// 	}
// }

var wg sync.WaitGroup

const count = 1000

func main() {
	wg.Go(func() {
		helper("-")
	})
	wg.Go(func() {
		helper("x")
	})
	wg.Go(func() {
		helper("o")
	})
	fmt.Println("Just before wait ")
	wg.Wait()
	fmt.Println("Done Main !!")
}
func helper(str string) {
	for i := 0; i < count; i++ {
		fmt.Print(str)
	}

}
