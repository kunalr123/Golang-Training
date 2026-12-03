package main

import (
	"database/sql"
	"fmt"
)

type Emp struct {
	Empno  int     `json:empno`
	Ename  string  `json:empname`
	Salary float64 `json:salary`
}

type EmpDao struct {
}

func (dao EmpDao) Insert(db *sql.DB, e Emp) error {
	res, err := db.Exec("INSERT INTO emptable (empno, ename, salary) VALUES ($1, $2, $3)",
		e.Empno, e.Ename, e.Salary)
	fmt.Println("Result:", res, "Error:", err)
	return err
}

func (dao EmpDao) Delete(db *sql.DB, empno int) int64 {
	res, err := db.Exec("DELETE FROM emptable WHERE empno = $1", empno)
	if err != nil {
		fmt.Println("Delete error:", err)
		return 0
	}
	rowsaff, _ := res.RowsAffected()
	return rowsaff

}

func (dao EmpDao) Update(db *sql.DB, e Emp) error {
	res, err := db.Exec("UPDATE emptable SET ename = $1, salary = $2 WHERE empno = $3",
		e.Ename, e.Salary, e.Empno)
	fmt.Println("Result:", res, "Error:", err)
	return err
}

func (dao EmpDao) Read(db *sql.DB) []Emp {
	rows, err := db.Query("SELECT empno, ename, salary FROM emptable ORDER BY empno")
	if err != nil {
		fmt.Println("Read error:", err)
		return nil
	}
	defer rows.Close()

	var emps []Emp
	for rows.Next() {
		var e Emp
		if err := rows.Scan(&e.Empno, &e.Ename, &e.Salary); err != nil {
			fmt.Println("Scan error:", err)
			return emps
		}
		emps = append(emps, e)
	}
	return emps
}
