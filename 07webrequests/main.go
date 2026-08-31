package main

import (
	"fmt"
	"io"
	"net/http"
)

const url string = "http://localhost:3000"

func main() {
	fmt.Println("web starts here")
	response, err := http.Get(url)
	checkErr(err)
	fmt.Printf("response Type is: %T \n", response)
	data, err := io.ReadAll(response.Body)
	checkErr(err)
	content := string(data)
	fmt.Printf("content of respons is: %s \n", content)
	defer response.Body.Close()

}

func checkErr(err error) {
	if err != nil {
		panic(err)
	}
}
