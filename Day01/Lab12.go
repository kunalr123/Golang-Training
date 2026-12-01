package main

import "fmt"

type Emp struct {
	Empno  int
	Ename  string
	Salary float64
}

func (e Emp) Print() {
	fmt.Println("Empno:", e.Empno, "Ename:", e.Ename, "Salary:", e.Salary)
}

func (e *Emp) IncrSalary(percent float64) {
	e.Salary += e.Salary * percent / 100
}

func main() {
	emps := []Emp{
		{Empno: 1, Ename: "Alice", Salary: 1000},
		{Empno: 2, Ename: "Bob", Salary: 1200},
		{Empno: 3, Ename: "Charlie", Salary: 1100},
		{Empno: 4, Ename: "David", Salary: 1300},
		{Empno: 5, Ename: "Eve", Salary: 1250},
	}
	for i := 0; i < len(emps); i++ {
		emps[i].Print()
	}
	fmt.Println("After increment:")
	for i := 0; i < len(emps); i++ {
		emps[i].IncrSalary(10)
		emps[i].Print()
	}
}
