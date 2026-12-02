package main

import (
	"fmt"
	//	"sync"
)

func main() {
	ch := make(chan string, 1)
	go sender(ch)
	go receiver(ch)

	fmt.Println("End of main")
}

func sender(ch chan string) {
	for i := 1; i < 5; i++ {
		ch <- "message"
	}
}
func receiver(ch chan string) {
	for msg := range ch {
		fmt.Println(msg)
	}
}
