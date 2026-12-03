package main

import (
	"io"
	"log"
	"net/http"
)

func main() {
	h1 := func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "Hello from a HandleFunc #1!\n")
	}
	h2 := func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "Hello from a HandleFunc #2!\n")

		switch r.Method {
		case http.MethodGet:
			io.WriteString(w, "GET: read employees\n")
		case http.MethodPost:
			io.WriteString(w, "POST: insert employee\n")
		case http.MethodPut:
			io.WriteString(w, "PUT: update employee\n")
		case http.MethodDelete:
			io.WriteString(w, "DELETE: delete employee\n")
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}

	http.HandleFunc("/", h1)

	http.HandleFunc("/emp", h2)
	log.Fatal(http.ListenAndServe(":8080", nil))

}

// http/localhost:8080/index -> info html page

// http/localhost:8080/emp -> HandleFunction 	{

// 					Swtich case
// 						GET
// 						POST
// 						PUT
// DELETE
