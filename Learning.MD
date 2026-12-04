Day 01 
- main should be main - no changes 
- go.dev - std library - docs 
- SET GOOS= windows / linux 
- fmt.println(a ..any)

command 
- go run main.go  - run
- go build main.go - bserve executable

-- Lab02
- any one variable should be new not all, left side of :=
- integaer pe string or vice versa ,assign nahi kar sakte - value erroe pe show karega
- if declared assign a value - mandatory 
- func pe bol do ki kya return karna hai, string ya int sab func test() string {}


--Lab03,04
- sum,_ -- for not using seocnd wlaa
- multiple returns

-- first alphabet of function -capital - public
-- Args - prints all cmd line arguments 
-- A Tour of GO 

-- Bloat Factor - how many lines for if that right

- defer - called at last of the function - prints at last 
- recover - like a catch - error handled 




- []int{2,34,5}
- s := make([]int,i)  -- both are slices 



--method called n main we dont know from which intrface it is coming
-- stringer is a type that describe itself as a string. fmt package look for the nterface


-go mod  init name - go.mod file created
-go mod tidy - check all files for external dependency, download in GOPATH, extra file go.sum and aslo modify go.mod

go run . - run from folders, all files

- exe file must be in config only while executing
  config and exe file both in same 


- wg.Done should be in each function of main when calling


json- unmarshal

- database/Sql  - collection of interfaces and predesined structured - multiple implementation 
- object - object relationall mapping

--postgres 
- pq (github.com/lib/pq)
- postgres (gorm.io/driver/postgres)

-go mod edit -replace mycalclib=..\mycalclib



cmd>go mod init test 
cmd>go test . 
cmd>go test .  -v 


- cover in go tool
go test . -cover  -> 	show %age 
	go test . -coverprofile  test.out =?	will create test.out file 
	go tool cover -html=test.out -o test.html -> will convert out to html 

cmd>go test . -bench=. -v
cmd>go test . -bench=. -v  -test.count=100



-Docker ----
Lab2 - docker 
	search for docker playground, connect to https://labs.iximiuz.com/
	terminalwindow>mkdir tmp 
	terminalwindow>cd tmp 
	>echo "" > dockerfile 
	>echo "" > hello.go 
edit using editor 
dockerfile
----------------------------
FROM golang
WORKDIR /usr/src/app
COPY hello.go /usr/src/app
EXPOSE 8080
RUN go build hello.go
CMD ["go", "run","/usr/src/app/hello.go"]
----------------------------
hello.go 
----------------------------

package main

import (
	"fmt"
	"net/http"
	"io"
)

func main() {
	h1 := func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "Hello from index page #1!\n")
	}
	h2 := func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "Emp Function  #2!\n")
		switch r.Method{
		case http.MethodGet:
			io.WriteString(w, "GET  Function  #2!\n")
		case http.MethodPost:
			io.WriteString(w, "Post  Function  #2!\n")
		case http.MethodPut:
			io.WriteString(w, "PUT  Function  #2!\n")
		case http.MethodDelete:
			io.WriteString(w, "delete  Function  #2!\n")
		default:
			io.WriteString(w, "Methodnot allowed  Function  #2!\n")		
		}
	}
	http.HandleFunc("/", h1)
	http.HandleFunc("/emp", h2)
	fmt.Println("Starting server on 8080")
	http.ListenAndServe(":8080", nil)

}
-----------------
terminalwindowintmp>go build . -t mygo 
terminalwindowintmp>docker images 
	confirm mygo image is created 
terminalwindowintmp>docker run -d -P 8080:8080 mygo 
other terminal or same>curl localhost:8080
other terminal or same>curl localhost:8080/emp 
other terminal or same>curl -X POST localhost:8080/emp 