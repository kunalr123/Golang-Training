package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Bank struct {
	Balance int
	mutex   sync.Mutex
}

func main() {
	bank := Bank{}
	for i := 0; i < 5; i++ {
		go deposit(&bank)
		go withdraw(&bank)
	}
	time.Sleep(15 * time.Second)
}

func deposit(b *Bank) {

	//defer unlock ke sath
	for i := 0; i < 100; i++ {
		b.mutex.Lock()
		bal := b.Balance
		bal += 1
		time.Sleep(time.Duration(rand.Intn(10)) * time.Millisecond)
		b.Balance = bal
		b.mutex.Unlock()
	}
	fmt.Println("In Deposit ", b.Balance)
}
func withdraw(b *Bank) {
	for i := 0; i < 100; i++ {
		b.mutex.Lock()

		bal := b.Balance
		bal -= 1
		time.Sleep(time.Duration(rand.Intn(10)) * time.Millisecond)
		b.Balance = bal
		b.mutex.Unlock()
	}
	fmt.Println("In Withdraw ", b.Balance)
}
