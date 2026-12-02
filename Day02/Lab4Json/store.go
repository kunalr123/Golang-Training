package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func store(e []Emp) {
	fmt.Println("store function called with :", e)
	//func Marshal(v any) ([]byte, error)
	barr, err := json.Marshal(e)
	fmt.Println("json.Marshal returned :", string(barr), err)

	os.WriteFile("emp2.json", barr, os.ModePerm)
}

func read() []Emp {
	barr, err := os.ReadFile("emp2.json")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return []Emp{}
	}
	empslice := []Emp{}
	json.Unmarshal(barr, &empslice)
	fmt.Println("json.Unmarshal returned :", empslice)
	return empslice
}

/*
func store(e Emp) {
	fmt.Println("store function called with :", e)
	//func Marshal(v any) ([]byte, error)
	barr, err:=json.Marshal(e)
	fmt.Println("json.Marshal returned :", string( barr), err)

	os.WriteFile("emp1.json", barr, os.ModePerm)
}
func read() Emp {
	barr, err := os.ReadFile("emp1.json")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return Emp{}
	}
	emp := Emp{}
	json.Unmarshal(barr, &emp)
	fmt.Println("json.Unmarshal returned :", emp)
	return emp
}
*/
