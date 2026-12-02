package main

import "fmt"

type EmpMgr struct {
	emps []Emp
}

func (em *EmpMgr) Add(e Emp) {
	fmt.Println("Add function called with :", e)
	em.emps = append(em.emps, e)
}

func (em *EmpMgr) List() []Emp {
	fmt.Println("List function called")
	return em.emps
}
