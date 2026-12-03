package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type MyStructC struct {
	Colors []struct {
		Name string `json:"name"`
		Hex  string `json:"hex"`
		Rgb  struct {
			R int `json:"r"`
			G int `json:"g"`
			B int `json:"b"`
		} `json:"rgb"`
		Category string `json:"category"`
	} `json:"colors"`
}

func main() {
	resp, err := http.Get("https://jsonlint.com/datasets/colors.json")

	fmt.Println("Resp", resp, "err", err)
	fmt.Println("status", resp.Status, resp.StatusCode)

	//func ReadAll(r Reader) ([]byte, error)

	barr, err := io.ReadAll(resp.Body)

	if err != nil {
		fmt.Println("read error:", err)
		return
	}
	defer resp.Body.Close()

	fmt.Println(string(barr))

	//func Unmarshal(data []byte, v any) error

	myc := MyStructC{}

	err1 := json.Unmarshal(barr, &myc)

	fmt.Println("error is:", err1)

	fmt.Println(myc.Colors[9])
	fmt.Println(myc.Colors[9].Name, myc.Colors[9].Rgb.R, myc.Colors[9].Rgb.G, myc.Colors[9].Rgb.B, myc.Colors[9].Name)

}
