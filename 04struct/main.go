package main

import (
	"fmt"
)

// Defining a struct (same as class in python)

type Details struct {
	Name          string
	AccountNumber int
	Balance       float32
}

func main() {

	//creating an struct object

	acc1 := Details{
		Name:          "Ashu",
		AccountNumber: 2335,
		Balance:       46.56,
	}

	fmt.Println(acc1)

	// ananoumous struct

	acc2 := struct {
		something string
		ph        int
	}{
		something: "just test",
		ph:        464576657,
	}

	fmt.Println("Using ananoumous struct", acc2)

}
