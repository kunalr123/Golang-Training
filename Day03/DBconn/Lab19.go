package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"github.com/magiconair/properties"
)

func main() {

	p := properties.MustLoadFile("mydb.properties", properties.UTF8)
	host := p.MustGetString("dbhost")
	port := p.GetInt("dbport", 5432)
	dbname := p.MustGetString("dbname")
	user := p.MustGetString("dbuser")
	password := p.GetString("dbpassword", "")

	connStr := fmt.Sprintf("host=%s port=%d dbname=%s user=%s password='%s' sslmode=disable",
		host, port, dbname, user, password)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("open error: ", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("connection error: ", err)
	}
	defer db.Close()
	// fmt.Println("host=%s port=%d dbname=%s user=%s password='%s' sslmode=disable",
	// 	host, port, dbname, user, password)
	fmt.Println("Connected to PostgreSQL successfully")

	empdao := EmpDao{}
	for i := 1; i <= 5; i++ {
		e := Emp{Empno: i, Ename: fmt.Sprintf("Emp-%d", i), Salary: 30000 + float64(i*1000)}
		empdao.Insert(db, e)
	}
	emp := Emp{2, "Second", 222.22}
	err = empdao.Update(db, emp)
	fmt.Println("Error UPdate =", err)

	norows := empdao.Delete(db, 4)
	fmt.Println("Rows delete ", norows)
	for _, v := range empdao.Read(db) {
		fmt.Println(v)
	}
}
