package controllers

import (
	"encoding/json"
	"fmt"
	"httpdemo/dbcomm"
	"httpdemo/storage"
	"httpdemo/types"
	"io"
	"net/http"
	// "github.com/magiconair/properties"
)

func Processemps(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		io.WriteString(w, "GET  Function  #2!\n")
		// call - - convert slice to json
		// data := types.Tojson(r.Body)

		// // return json
		// io.WriteString(w, data)
		// return

		getprocess(w, r)

	case http.MethodPost:

		postprocess(w, r)
	case http.MethodPut:
		io.WriteString(w, "PUT  Function  #2!\n")
	case http.MethodDelete:
		io.WriteString(w, "delete  Function  #2!\n")
	default:
		io.WriteString(w, "Methodnot allowed  Function  #2!\n")
	}
}

func getprocess(w http.ResponseWriter, r *http.Request) {
	empdao := storage.EmpDao{connectionstring()}
	empslice := empdao.Read()
	b, err := json.Marshal(empslice)
	if err != nil {
		fmt.Println("error in converting to json", err)
	}
	io.WriteString(w, string(b))
}

func postprocess(w http.ResponseWriter, r *http.Request) {
	empdao := storage.EmpDao{connectionstring()}
	body, err := io.ReadAll(r.Body)
	emp, err1 := types.FromEmpjson(string(body))
	if err != nil || err1 != nil {
		fmt.Println("Body error:", err)
		fmt.Println("JSON error:", err1)

		w.WriteHeader(http.StatusBadRequest)
		return
	}
	fmt.Println("Emp processed ", emp)
	err = empdao.Insert(emp)
	if err != nil {
		w.WriteHeader(http.StatusConflict)
	} else {
		w.WriteHeader(http.StatusCreated)
	}

}
func connectionstring() string {
	// p := properties.MustLoadFile("mydb.properties", properties.UTF8)
	// str := fmt.Sprintf(
	// 	"host=%s port=%d dbname=%s user=%s password=%s connect_timeout=40 sslmode=prefer",
	// 	p.GetString("dbhost", "localhost"),
	// 	p.GetInt("dbport", 5432),
	// 	p.GetString("dbname", ""),
	// 	p.GetString("dbuser", ""),
	// 	p.GetString("dbpassword", ""),
	// )
	// return str

	cfg, err := dbcomm.LoadDB("mydb.properties")
	if err != nil {
		panic(err)
	}
	return cfg.DSN()
}
