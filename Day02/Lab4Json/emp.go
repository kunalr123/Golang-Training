package main

import (
	"fmt"
)

type Emp struct {
	Empno  int     `json:empno`
	Ename  string  `json:ename`
	Salary float64 `json:"salary"`
}

func (e Emp) Print() {
	fmt.Println(" string ------- Empno:", e.Empno, "Ename:", e.Ename, "Salary:", e.Salary)
}

func (e *Emp) IncrSalary(percent float64) {
	e.Salary += e.Salary * percent / 100
}
