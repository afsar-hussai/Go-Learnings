package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {
	fmt.Println("Program starts here")

	content := "This is some content"

	file, err := os.Create("./test1.txt")
	checkErr(err)
	length, err := io.WriteString(file, content)
	length1, err := io.WriteString(file, "\n2nd thing")
	checkErr(err)
	fmt.Println("length is ", length)
	fmt.Println("length is ", length1)
	defer file.Close()
	readFile("./test1.txt")

}

func checkErr(err error) {
	if err != nil {
		panic(err)
	}
}

func readFile(filename string) {
	data_in_byte, err := ioutil.ReadFile(filename)
	checkErr(err)
	fmt.Println("data in bytes is: ", data_in_byte)
	fmt.Println("data in string is: ", string(data_in_byte))

}
