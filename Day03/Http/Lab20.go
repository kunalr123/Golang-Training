// package main

// import (
// 	"fmt"
// 	"net/http"
// )

// func main() {

// 	http.HandleFunc("/emp", func(w http.ResponseWriter, r *http.Request) {
// 		fmt.Fprintf(w, "Hello, %q", r.URL.Path)
// 		fmt.Println("Method:", r.Method)
// 	})

// 	fmt.Println("Starting server on 8080")
// 	http.ListenAndServe(":8080", nil)

// }
