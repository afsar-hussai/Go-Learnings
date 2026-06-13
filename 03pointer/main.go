package main

import (
	"fmt"
)

func not_change_value(num int) {
	fmt.Println(num)
	num = 100
}

func change_value(num *int) {

	fmt.Println(num)
	*num = 100
}

func main() {

	x := 25

	p := &x

	fmt.Printf("x value: %d\nx memory address: %v\n", x, p)

	not_change_value(x)
	fmt.Printf("After un changed function execution x value: %d\n", x)
	change_value(&x)

	fmt.Printf("After changed function execution x value: %d\n", x)

}
