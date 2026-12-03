package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	file, err := os.OpenFile("test.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal("Cannot open log file:", err)
	}
	defer file.Close()

	logger := log.New(file, "logger: ", log.LstdFlags)

	logger.Print("Hello, log file!")
	logger.Println("Application started")
	logger.Printf("User %s logged in with id %d", "Alice", 101)

	fmt.Println("Logs written to test.log")
}
