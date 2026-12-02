package main

import "fmt"

func main() {
	e1 := Emp{Empno: 1001, Ename: "John", Salary: 50000}
	fmt.Println("Before salary increment:", e1)
	e1.IncrSalary(10)
	fmt.Println("After salary increment:", e1)
	mgr := EmpMgr{}
	for i := 1; i <= 5; i++ {
		e := Emp{Empno: i, Ename: fmt.Sprintf("Emp-%d", i), Salary: 30000 + float64(i*1000)}
		fmt.Println("Before salary increment:", e)
		mgr.Add(e)
	}
	for _, v := range mgr.List() {
		fmt.Println(v)
	}
	//store(mgr.List())
	for _, v := range read() {
		fmt.Println(v)
	}

}
