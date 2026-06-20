package main

import (
	"errors"
	"fmt"
)

func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("Cannot Divisible by 0")
	}
	return a / b, nil
}

func main() {
	div1, err := Divide(10, 5)
	if err != nil {
		fmt.Println("error is ", err)
		return
	}
	fmt.Println(div1)

	div2, err := Divide(10, 0)

	if err != nil {
		fmt.Println("error is ", err)
		return
	}
	fmt.Println(div2)

}
