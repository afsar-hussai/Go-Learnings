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
	decodeJson()

}
func decodeJson() {
	//simulating web json
	jsonData := []byte(`{
		"course_name": "React JS Bootcamp",
		"price": 299,
		"website": "LearnCodeOnline",
		"tags": ["web-dev", "js"]
	}`)
	isValid := json.Valid(jsonData)
	if isValid {
		fmt.Println("Data is Valid")
		var dataStruct Course
		err := json.Unmarshal(jsonData, &dataStruct)
		checkErr(err)

		fmt.Println("Data is: ", dataStruct)
	} else {
		fmt.Println("error Occured")
	}

	//using unknown data
	var newData map[string]interface{}
	err := json.Unmarshal(jsonData, &newData)
	checkErr(err)
	fmt.Println("Data using for loop and map")

	for key, value := range newData {
		fmt.Printf("key: %s| value: %s | Type: %T\n", key, value, key)
	}

}

func checkErr(err error) {
	if err != nil {
		panic(err)
	}
}
