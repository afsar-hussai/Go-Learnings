package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {
	url := "https://jsonplaceholder.typicode.com/todos/1"

	response, err := http.Get(url)

	if err != nil {
		fmt.Println("Error occured after get ", err)
		return
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		fmt.Println("Status Code is not ok ", response.StatusCode)
		return
	}

	bytesData, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println("error occured in reading stream ", err)
	}

	dataString := string(bytesData)
	fmt.Println(dataString)

}
