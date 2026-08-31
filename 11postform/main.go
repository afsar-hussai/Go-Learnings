package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func main() {
	fmt.Println("Post Practicing")
	myUrl := "http://localhost:3000/api/json"
	performFormPostRequest(myUrl)

}

func performFormPostRequest(myUrl string) {
	myForm := url.Values{}
	myForm.Add("firstname", "sam")
	myForm.Add("lastName", "Choudhary")
	myForm.Add("email", "sam@123")

	res, err := http.PostForm(myUrl, myForm)
	checkErr(err)
	defer res.Body.Close()
	content, err := io.ReadAll(res.Body)
	checkErr(err)
	fmt.Println("Form Post Response is: ", string(content))

}

func checkErr(err error) {
	if err != nil {
		panic(err)
	}
}
