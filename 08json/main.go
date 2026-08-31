package main

import (
	"encoding/json"
	"fmt"
)

type Course struct {
	Name     string   `json:"course_name"`
	Price    int      `json:"price"`
	Platform string   `json:"website"`
	Password string   `json:"-"` // Hides this field from JSON output
	Tags     []string `json:"tags,omitempty"`
}

func main() {
	fmt.Println("Json Practice")
	encodeJson()

}
func encodeJson() {
	lcoData := []Course{
		{Name: "React JS Bootcamp", Price: 299, Platform: "LearnCodeOnline", Password: "abc123", Tags: []string{"web-dev", "js"}},
		{Name: "MERN Bootcamp", Price: 199, Platform: "LearnCodeOnline", Password: "bcd123", Tags: []string{"full-stack", "react"}},
		{Name: "Angular Bootcamp", Price: 299, Platform: "LearnCodeOnline", Password: "xyz123", Tags: nil}, // nil tag to test omit-empty
	}

	data, err := json.MarshalIndent(lcoData, "", "\t")
	checkErr(err)

	fmt.Println("Data is: ", string(data))

}

func checkErr(err error) {
	if err != nil {
		panic(err)
	}
}
