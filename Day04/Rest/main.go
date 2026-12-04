package main

import (
	"fmt"
	"httpdemo/controllers"
	"io"
	"net/http"

	"github.com/magiconair/properties"
)

var Str string

func main() {
	h1 := func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, "<h1>Index Page -> /emps is exposed </h1>")
	}
	http.HandleFunc("/", h1)
	http.HandleFunc("/emps", controllers.Processemps)
	fmt.Println("Starting Server on 8080")
	err := http.ListenAndServe(":8080", nil)
	fmt.Println("Error starting server ", err)
}

func connectionstring() string {
	p := properties.MustLoadFile("mydb.properties", properties.UTF8)
	str := fmt.Sprintf(
		"host=%s port=%d dbname=%s user=%s password=%s connect_timeout=40 sslmode=prefer",
		p.GetString("dbhost", "localhost"),
		p.GetInt("dbport", 5432),
		p.GetString("dbname", ""),
		p.GetString("dbuser", ""),
		p.GetString("dbpassword", ""),
	)
	return str
}
