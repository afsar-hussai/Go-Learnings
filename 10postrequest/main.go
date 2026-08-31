package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("Post Practicing")
	myUrl := "http://localhost:3000/api/json"
	performJsonPostRequest(myUrl)

}

func performJsonPostRequest(myUrl string) {
	postBody := strings.NewReader(`{
		"courseName": "Golang Masterclass",
		"price": 0,
		"platform": "LearnCodeOnline"
	}`)
	response, err := http.Post(myUrl, "application/json", postBody)
	checkErr(err)
	defer response.Body.Close()

	responseContent, err := io.ReadAll(response.Body)
	checkErr(err)
	fmt.Println("content is: ", string(responseContent))

}

func checkErr(err error) {
	if err != nil {
		panic(err)
	}
}
