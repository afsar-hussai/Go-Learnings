package main

import (
	"fmt"
	"net/url"
)

func main() {
	fmt.Println("Url practice starts here")
	rawURL := "https://lco.dev:3000/learn?course_name=reactjs&payment_id=gh12345"

	parsedUrl, err := url.Parse(rawURL)
	checkErr(err)
	fmt.Printf("url is: %s\nit's type is %T\n", parsedUrl, parsedUrl)
	fmt.Println("-----------Here real fields checking-----------")
	fmt.Printf("Scheme is %s\n", parsedUrl.Scheme)
	fmt.Printf("Host is %s\n", parsedUrl.Host)
	fmt.Printf("Path is %s\n", parsedUrl.Path)
	fmt.Printf("RawQuery is %s\n", parsedUrl.RawQuery)
	fmt.Printf("Fragment is %s\n", parsedUrl.Fragment)

	query := parsedUrl.Query()

	fmt.Printf("Query is of type %T\n", query)
	fmt.Printf("Query values are  %s\n", query.Get("course_name"))

	//Creating a url
	fmt.Println("------------------Creating Custom URL----------------------")

	newUrl := &url.URL{
		Scheme:   "https",
		Host:     "localhost",
		Path:     "/api",
		RawQuery: "user=gopher&some=3435",
	}

	constructUrl := newUrl.String()
	fmt.Println(constructUrl)

}

func checkErr(err error) {
	if err != nil {
		panic(err)
	}
}
